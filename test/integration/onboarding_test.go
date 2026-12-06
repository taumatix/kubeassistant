//go:build integration

package integration

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// onboard turns a freshly started Home Assistant into one the suite can use:
// an owner account, an access token for this run, and an MQTT config entry
// connected to the broker. It returns the token, which is never logged.
//
// Every endpoint and body below was read from the Home Assistant 2026.11.3
// source in the pinned image, under /usr/src/homeassistant/homeassistant:
//
//   - components/onboarding/views.py, UserOnboardingView: POST
//     /api/onboarding/users, unauthenticated, {name, username, password,
//     client_id, language}, answers {auth_code}.
//   - components/auth/__init__.py, TokenView: POST /auth/token, form encoded,
//     grant_type=authorization_code with code and client_id, answers
//     {access_token, expires_in: 1800, ...}. client_id must be a URL that
//     indieauth.verify_client_id accepts; Home Assistant's own URL is.
//   - components/config/config_entries.py, ConfigManagerFlowIndexView and
//     ConfigManagerFlowResourceView: POST /api/config/config_entries/flow
//     {handler} starts a flow, POST .../flow/{flow_id} submits a step.
//   - components/mqtt/config_flow.py, async_step_user goes straight to
//     async_step_broker outside the Supervisor; CONFIG_DATAFLOW_SCHEMA and
//     OTHER_SETTINGS_SCHEMA give the broker step's fields, and
//     async_validate_broker_settings connects to the broker before creating
//     the entry.
//   - components/config/config_entries.py, ConfigManagerEntryIndexView: GET
//     /api/config/config_entries/entry?domain=mqtt lists entries with state.
//
// The access token lives 30 minutes, which bounds a run; the suite takes a few.
func onboard(ctx context.Context, haURL, brokerHost string) (string, error) {
	clientID := haURL + "/"
	password, err := randomHex(16)
	if err != nil {
		return "", err
	}

	var created struct {
		AuthCode string `json:"auth_code"`
	}
	if err := postJSON(ctx, haURL+"/api/onboarding/users", "", map[string]string{
		"name":      "Integration",
		"username":  "integration",
		"password":  password,
		"client_id": clientID,
		"language":  "en",
	}, &created); err != nil {
		return "", fmt.Errorf("creating the owner (is this Home Assistant already onboarded?): %w", err)
	}

	form := url.Values{
		"grant_type": {"authorization_code"},
		"code":       {created.AuthCode},
		"client_id":  {clientID},
	}
	var tokens struct {
		AccessToken string `json:"access_token"`
	}
	if err := do(ctx, http.MethodPost, haURL+"/auth/token", "",
		"application/x-www-form-urlencoded", strings.NewReader(form.Encode()), &tokens); err != nil {
		return "", fmt.Errorf("exchanging the auth code: %w", err)
	}
	token := tokens.AccessToken
	if token == "" {
		return "", errors.New("exchanging the auth code: no access token in the answer")
	}

	var flow struct {
		FlowID string `json:"flow_id"`
		StepID string `json:"step_id"`
	}
	if err := postJSON(ctx, haURL+"/api/config/config_entries/flow", token,
		map[string]string{"handler": "mqtt"}, &flow); err != nil {
		return "", fmt.Errorf("starting the MQTT config flow: %w", err)
	}
	if flow.StepID != "broker" {
		return "", fmt.Errorf("the MQTT config flow opened on step %q, want broker", flow.StepID)
	}
	var result struct {
		Type   string            `json:"type"`
		Errors map[string]string `json:"errors"`
	}
	if err := postJSON(ctx, haURL+"/api/config/config_entries/flow/"+flow.FlowID, token, map[string]any{
		"broker":   brokerHost,
		"port":     1883,
		"protocol": "5",
		"other_settings": map[string]any{
			"set_client_cert": false,
			"set_ca_cert":     "off",
			"transport":       "tcp",
		},
	}, &result); err != nil {
		return "", fmt.Errorf("submitting the MQTT broker step: %w", err)
	}
	if result.Type != "create_entry" {
		return "", fmt.Errorf("the MQTT broker step answered %q with errors %v", result.Type, result.Errors)
	}

	deadline := time.Now().Add(60 * time.Second)
	for {
		var entries []struct {
			State string `json:"state"`
		}
		if err := do(ctx, http.MethodGet, haURL+"/api/config/config_entries/entry?domain=mqtt", token,
			"", nil, &entries); err != nil {
			return "", fmt.Errorf("reading the MQTT config entry: %w", err)
		}
		if len(entries) == 1 && entries[0].State == "loaded" {
			return token, nil
		}
		if time.Now().After(deadline) {
			return "", fmt.Errorf("the MQTT config entry did not load within 60s: %+v", entries)
		}
		time.Sleep(time.Second)
	}
}

func randomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func postJSON(ctx context.Context, url, token string, body, into any) error {
	encoded, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return do(ctx, http.MethodPost, url, token, "application/json", bytes.NewReader(encoded), into)
}

// do sends one request and decodes a 200 answer into into. An error carries
// the status and body, which for these endpoints never hold a credential.
func do(ctx context.Context, method, url, token, contentType string, body io.Reader, into any) error {
	request, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return err
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	answer, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s %s: %s: %s", method, request.URL.Path, response.Status, answer)
	}
	return json.Unmarshal(answer, into)
}
