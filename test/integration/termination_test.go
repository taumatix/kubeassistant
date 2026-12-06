//go:build integration

package integration

import (
	"bytes"
	"errors"
	"io"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
)

// These tests run the real cmd/kubeassistant binary, because what they check
// is its wiring: the Last Will it registers, and what it does when its
// connection comes back.

// TestAKilledOperatorLeavesItsEntitiesUnavailable: SIGKILL runs no shutdown
// code, so only the broker publishing the operator's Last Will can tell Home
// Assistant the entities are gone.
func TestAKilledOperatorLeavesItsEntitiesUnavailable(t *testing.T) {
	_, cfg, k8s := apiServer(t)
	operator := startOperator(t, cfg, brokerURL(t))
	h := newNamespacedHarness(t, k8s)
	h.bind(t, "killed", map[string]kubeassistantv1.BindingEntity{
		"replicas": replicasEntity("number.integration_killed_replicas"),
	})
	awaitAvailable(t, "number.integration_killed_replicas")

	require.NoError(t, operator.Process.Signal(syscall.SIGKILL))

	awaitUnavailable(t, "number.integration_killed_replicas")
}

// TestADroppedConnectionRecoversAvailability: a connection that drops without
// a DISCONNECT fires the Will, and the client reconnects by itself. The
// retained "offline" stays on the broker until the operator says otherwise,
// so the reconnect has to say it.
func TestADroppedConnectionRecoversAvailability(t *testing.T) {
	_, cfg, k8s := apiServer(t)
	proxy := newCuttableProxy(t, brokerURL(t))
	startOperator(t, cfg, "tcp://"+proxy.addr())
	h := newNamespacedHarness(t, k8s)
	h.bind(t, "dropped", map[string]kubeassistantv1.BindingEntity{
		"replicas": replicasEntity("number.integration_dropped_replicas"),
	})
	awaitAvailable(t, "number.integration_dropped_replicas")

	proxy.cut(true)
	awaitUnavailable(t, "number.integration_dropped_replicas")

	proxy.cut(false)
	awaitAvailable(t, "number.integration_dropped_replicas")
}

func awaitUnavailable(t *testing.T, entityID string) {
	t.Helper()
	require.Eventually(t, func() bool {
		state, found := haGet(t, entityID)
		return found && state == "unavailable"
	}, 60*time.Second, time.Second, "Home Assistant still shows %s available", entityID)
}

var (
	buildOnce sync.Once
	binary    string
	buildErr  error
)

// operatorBinary builds cmd/kubeassistant once per run.
func operatorBinary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "kubeassistant-integration-bin")
		if err != nil {
			buildErr = err
			return
		}
		binary = filepath.Join(dir, "kubeassistant")
		build := exec.Command("go", "build", "-o", binary, "./cmd/kubeassistant")
		build.Dir = filepath.Join("..", "..")
		if out, err := build.CombinedOutput(); err != nil {
			buildErr = errors.New(string(out))
		}
	})
	require.NoError(t, buildErr, "building cmd/kubeassistant")
	return binary
}

// startOperator runs the operator binary against the API server and broker,
// and kills it at cleanup. Its log is printed if the test fails.
func startOperator(t *testing.T, cfg *rest.Config, broker string, flags ...string) *exec.Cmd {
	t.Helper()
	kubeconfig := filepath.Join(t.TempDir(), "kubeconfig")
	writeKubeconfig(t, cfg, kubeconfig)

	var log bytes.Buffer
	// No --sweep-allow-empty unless a test asks: the sweep runs before the
	// test's binding exists, and would clear earlier tests' devices while
	// racing this one's first publish. Refused, it only logs.
	args := append([]string{
		"--broker", broker,
		"--client-id", "kubeassistant-" + t.Name(),
		"--metrics-bind-address", "0",
		"--health-probe-bind-address", "0",
		"--sweep-settle", "500ms",
	}, flags...)
	cmd := exec.Command(operatorBinary(t), args...)
	cmd.Env = append(os.Environ(), "KUBECONFIG="+kubeconfig)
	cmd.Stdout = &log
	cmd.Stderr = &log
	require.NoError(t, cmd.Start())
	exited := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		<-exited
		if t.Failed() {
			t.Logf("operator log:\n%s", log.String())
		}
	})
	return cmd
}

func writeKubeconfig(t *testing.T, cfg *rest.Config, path string) {
	t.Helper()
	kubeconfig := clientcmdapi.NewConfig()
	kubeconfig.Clusters["envtest"] = &clientcmdapi.Cluster{
		Server:                   cfg.Host,
		CertificateAuthorityData: cfg.CAData,
	}
	kubeconfig.AuthInfos["envtest"] = &clientcmdapi.AuthInfo{
		ClientCertificateData: cfg.CertData,
		ClientKeyData:         cfg.KeyData,
		Token:                 cfg.BearerToken,
	}
	kubeconfig.Contexts["envtest"] = &clientcmdapi.Context{Cluster: "envtest", AuthInfo: "envtest"}
	kubeconfig.CurrentContext = "envtest"
	require.NoError(t, clientcmd.WriteToFile(*kubeconfig, path))
}

// cuttableProxy forwards TCP to the broker and can drop every connection
// through it the way a lost network does: no MQTT DISCONNECT, just a reset.
type cuttableProxy struct {
	listener net.Listener
	target   string

	mu      sync.Mutex
	down    bool
	pairs   map[net.Conn]net.Conn
	stopped bool
}

func newCuttableProxy(t *testing.T, broker string) *cuttableProxy {
	t.Helper()
	parsed, err := url.Parse(broker)
	require.NoError(t, err)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	p := &cuttableProxy{listener: listener, target: parsed.Host, pairs: map[net.Conn]net.Conn{}}
	go p.serve()
	t.Cleanup(func() {
		p.mu.Lock()
		p.stopped = true
		p.mu.Unlock()
		_ = listener.Close()
		p.cut(true)
	})
	return p
}

func (p *cuttableProxy) addr() string { return p.listener.Addr().String() }

// cut drops every open connection and, while down, every new one.
func (p *cuttableProxy) cut(down bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.down = down
	if !down {
		return
	}
	for client, broker := range p.pairs {
		reset(client)
		reset(broker)
		delete(p.pairs, client)
	}
}

func (p *cuttableProxy) serve() {
	for {
		client, err := p.listener.Accept()
		if err != nil {
			return
		}
		p.mu.Lock()
		if p.down || p.stopped {
			p.mu.Unlock()
			reset(client)
			continue
		}
		broker, err := net.Dial("tcp", p.target)
		if err != nil {
			p.mu.Unlock()
			reset(client)
			continue
		}
		p.pairs[client] = broker
		p.mu.Unlock()
		go p.pipe(client, broker)
		go p.pipe(broker, client)
	}
}

// pipe copies one direction. When either side ends, both are closed, so an
// operator that dies closes its broker connection without a DISCONNECT too.
func (p *cuttableProxy) pipe(from, to net.Conn) {
	_, _ = io.Copy(to, from)
	_ = from.Close()
	_ = to.Close()
}

// reset closes a connection with an RST rather than a FIN.
func reset(conn net.Conn) {
	if tcp, ok := conn.(*net.TCPConn); ok {
		_ = tcp.SetLinger(0)
	}
	_ = conn.Close()
}
