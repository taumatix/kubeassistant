// Command docs writes the documentation site into docs/ from the page bodies
// in hack/docs/pages. docs/ is committed and published as it stands by
// .github/workflows/pages.yml; CI runs this command and fails when the folder
// differs from what it writes.
//
// The image version on every page is read from config/default, so the site
// cannot name a release the install does not pin.
package main

import (
	"embed"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed pages/*.html
var pages embed.FS

const (
	site = "https://kubeassistant.taumatix.dev"
	repo = "https://github.com/taumatix/kubeassistant"
)

type page struct {
	slug  string // directory under docs/; "" is the landing page
	title string
	lede  string
}

// guides are listed in the side navigation in this order.
var guides = []page{
	{"install", "Install", "Run the operator from the public image, with or without mirroring."},
	{"bindings", "Device bindings", "Publish Kubernetes objects to Home Assistant, and write its commands back."},
	{"security", "Security", "What a binding can reach, and the RBAC that decides it."},
	{"mirroring", "Mirroring", "Home Assistant devices as Kubernetes objects, readable and operable."},
	{"operating", "Operating", "Flags, TLS, leader election and the broker."},
	{"stability", "Beta and stability", "What beta means here, and what 1.0 waits for."},
}

var head = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>%[1]s</title>
  <meta name="description" content="%[2]s">
  <link rel="canonical" href="%[3]s">
  <link rel="icon" href="/assets/favicon.svg" type="image/svg+xml">
  <link rel="apple-touch-icon" href="/assets/apple-touch-icon.png">
  <meta property="og:title" content="%[4]s">
  <meta property="og:image" content="https://taumatix.dev/assets/og.png">
  <meta property="og:url" content="%[3]s">
  <meta name="twitter:card" content="summary_large_image">
  <link rel="stylesheet" href="/assets/style.css">
  <link rel="stylesheet" href="/assets/docs.css">
</head>
<body>
<header class="site-header">
  <div class="wrap">
    <a class="brand" href="/">
      <img src="/assets/logo.png" width="32" height="32" alt="">
      kubeassistant <small>beta · by Taumatix</small>
    </a>
    <nav class="nav" aria-label="Primary">
      <a href="/install/">Install</a>
      <a href="/bindings/">Bindings</a>
      <a href="/mirroring/">Mirroring</a>
      <a href="https://taumatix.dev/">taumatix.dev</a>
    </nav>
    <div class="header-actions">
      <a class="btn" href="` + repo + `">
        <svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82a7.6 7.6 0 0 1 4 0c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8z"/></svg>
        GitHub
      </a>
      <button class="btn icon-btn" id="theme" type="button" aria-label="Toggle colour theme">
        <svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="M8 1a7 7 0 1 0 0 14V1z"/><circle cx="8" cy="8" r="6.25" fill="none" stroke="currentColor" stroke-width="1.5"/></svg>
      </button>
    </div>
  </div>
</header>
<main>
`

var foot = `</main>
<footer class="site-footer">
  <div class="wrap">
    <div>&copy; 2026 Taumatix. Apache-2.0. Beta software. Not affiliated with Home Assistant or the Open Home Foundation.</div>
    <nav aria-label="Footer">
      <a href="` + repo + `">Source</a>
      <a href="` + repo + `/blob/main/CHANGELOG.md">Changelog</a>
      <a href="` + repo + `/blob/main/UPSTREAM.md">Upstream pins</a>
      <a href="` + repo + `/blob/main/ROADMAP.md">Roadmap</a>
      <a href="https://taumatix.dev/">taumatix.dev</a>
    </nav>
  </div>
</footer>
<script src="/assets/site.js"></script>
<script src="/assets/docs.js"></script>
</body>
</html>
`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "docs:", err)
		os.Exit(1)
	}
}

func run() error {
	version, err := pinnedVersion("config/default/kustomization.yaml")
	if err != nil {
		return err
	}
	out := "docs"

	if err := write(filepath.Join(out, "index.html"), landing(version)); err != nil {
		return err
	}
	for _, g := range guides {
		body, err := body(g.slug, version)
		if err != nil {
			return err
		}
		if err := write(filepath.Join(out, g.slug, "index.html"), guide(g, body)); err != nil {
			return err
		}
	}
	return write(filepath.Join(out, "404.html"), notFound())
}

var newTag = regexp.MustCompile(`(?m)^\s*newTag:\s*(v\S+)\s*$`)

func pinnedVersion(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	m := newTag.FindSubmatch(b)
	if m == nil {
		return "", fmt.Errorf("%s has no newTag", path)
	}
	return string(m[1]), nil
}

func body(slug, version string) (string, error) {
	b, err := pages.ReadFile("pages/" + slug + ".html")
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(string(b), "{{VERSION}}", version), nil
}

func write(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func top(title, desc, path string) string {
	full := title + " · kubeassistant"
	if path == "/" {
		full = "kubeassistant · Kubernetes objects as Home Assistant devices"
	}
	return fmt.Sprintf(head, html.EscapeString(full), html.EscapeString(desc), site+path, html.EscapeString(title))
}

func side(current string) string {
	var b strings.Builder
	b.WriteString("<aside class=\"side\" aria-label=\"Documentation\">\n  <details open>\n    <summary>Documentation</summary>\n    <ul>\n")
	for _, g := range guides {
		aria := ""
		if g.slug == current {
			aria = ` aria-current="page"`
		}
		fmt.Fprintf(&b, "      <li><a href=\"/%s/\"%s>%s</a></li>\n", g.slug, aria, html.EscapeString(g.title))
	}
	b.WriteString("    </ul>\n  </details>\n</aside>\n")
	return b.String()
}

func guide(g page, content string) string {
	var b strings.Builder
	b.WriteString(top(g.title, g.lede, "/"+g.slug+"/"))
	fmt.Fprintf(&b, `<div class="hero compact"><div class="wrap">
  <div class="crumbs"><a href="/">kubeassistant</a></div>
  <h1>%s</h1>
  <p class="lede">%s</p>
</div></div>
<div class="wrap docs">
`, html.EscapeString(g.title), html.EscapeString(g.lede))
	b.WriteString(side(g.slug))
	b.WriteString("  <div class=\"content\">\n")
	b.WriteString(`    <p class="status status-beta"><b>Beta.</b> The CRDs are <code>v1</code>, but until 1.0 a change that cannot be additive is named in the <a href="` + repo + `/blob/main/CHANGELOG.md">changelog</a>. <a href="/stability/">What that means</a>.</p>` + "\n")
	b.WriteString(content)
	b.WriteString("\n  </div>\n</div>\n")
	b.WriteString(foot)
	return b.String()
}

func landing(version string) string {
	var b strings.Builder
	b.WriteString(top("kubeassistant", "A Kubernetes operator that publishes Kubernetes objects to Home Assistant as devices, and mirrors Home Assistant devices back. Beta.", "/"))
	fmt.Fprintf(&b, `<div class="hero">
  <div class="wrap">
    <div class="hero-copy">
      <span class="eyebrow"><span class="dot"></span> Beta · %s</span>
      <h1>Kubernetes objects, as <span class="grad">Home Assistant</span> devices.</h1>
      <p class="lede">A binding selects objects of one kind by label. Each becomes a device in Home Assistant, each entity maps to a field, and Home Assistant's commands are written back into it. Optionally the other way too: Home Assistant devices mirrored into the cluster.</p>
      <div class="hero-actions">
        <a class="btn primary" href="/install/">Install</a>
        <a class="btn" href="/bindings/">Device bindings</a>
      </div>
      <div class="install-chip mono"><span class="prompt">$</span> kubectl apply --server-side -k github.com/taumatix/kubeassistant//config/default?ref=%s</div>
    </div>
    <img class="hero-logo" src="/assets/logo.png" width="360" height="360" alt="Taumatix logo: a robot at the centre of a circuit, with language logos around it">
  </div>
</div>
`, version, version)
	b.WriteString(`<section>
  <div class="wrap">
    <div class="section-head">
      <h2>A binding</h2>
      <p>This turns every Deployment labelled <code>tier: media</code> into a Home Assistant device with a number that scales it and a sensor that reports its ready replicas.</p>
    </div>
    <pre><code>apiVersion: kubeassistant.taumatix.dev/v1
kind: DeviceBinding
metadata: {name: media, namespace: home}
spec:
  target:
    apiVersion: apps/v1
    kind: Deployment
    selector: {matchLabels: {tier: media}}
  device:
    name: "{{ .metadata.name }}"
    manufacturer: Kubernetes
    model: "{{ .kind }}"
  entities:
    replicas:
      platform: number
      path: .spec.replicas
      options: {number: {min: 0, max: 3}}
    ready:
      platform: sensor
      path: .status.readyReplicas</code></pre>
  </div>
</section>
<section class="alt">
  <div class="wrap">
    <div class="section-head">
      <h2>Documentation</h2>
      <p>The same text as the README, split by task.</p>
    </div>
    <div class="cards">
`)
	for _, g := range guides {
		fmt.Fprintf(&b, "      <article class=\"card\"><div class=\"card-top\"><h3><a href=\"/%s/\">%s</a></h3></div><p>%s</p></article>\n",
			g.slug, html.EscapeString(g.title), html.EscapeString(g.lede))
	}
	b.WriteString(`    </div>
  </div>
</section>
<section>
  <div class="wrap">
    <div class="section-head">
      <h2>Beta</h2>
      <p>It is tested against a real Home Assistant, a real broker and a real API server on every pull request, and it has had little use outside those suites. <a href="/stability/">What beta means here</a>.</p>
    </div>
  </div>
</section>
`)
	b.WriteString(foot)
	return b.String()
}

func notFound() string {
	var b strings.Builder
	b.WriteString(top("Not found", "", "/404.html"))
	b.WriteString(`<div class="hero compact"><div class="wrap">
  <h1>Page not found</h1>
  <p class="lede">The documentation has no page here.</p>
  <div class="hero-actions"><a class="btn primary" href="/install/">Install</a><a class="btn" href="/">Home</a></div>
</div></div>
`)
	b.WriteString(foot)
	return b.String()
}
