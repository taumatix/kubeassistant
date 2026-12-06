// Package hatest onboards a fresh Home Assistant for end-to-end tests and
// returns an access token for it.
//
// The flow follows homeassistant-go's internal/test harness, which cannot be
// imported from another module: create the owner through the onboarding API,
// or log in when the instance is already onboarded, then exchange the
// authorization code for a token.
package hatest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

// Credentials of the owner the harness creates.
const (
	Username = "kubeassistant"
	Password = "kubeassistant-test"
)

// Token waits for Home Assistant at baseURL to answer, onboards it if it is
// fresh, and returns an access token for the owner. baseURL ends in "/".
func Token(ctx context.Context, baseURL string) (string, error) {
	if !strings.HasSuffix(baseURL, "/") {
		baseURL += "/"
	}
	if err := waitForHTTP(ctx, baseURL+"api/onboarding"); err != nil {
		return "", err
	}
	code, err := onboard(ctx, baseURL)
	var already *alreadyOnboarded
	if errors.As(err, &already) {
		code, err = login(ctx, baseURL)
	}
	if err != nil {
		return "", err
	}
	return exchange(ctx, baseURL, code)
}

type alreadyOnboarded struct{ status int }

func (e *alreadyOnboarded) Error() string {
	return fmt.Sprintf("already onboarded (status %d)", e.status)
}

func waitForHTTP(ctx context.Context, url string) error {
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for %s: %w", url, ctx.Err())
		case <-time.After(time.Second):
		}
	}
}

func onboard(ctx context.Context, baseURL string) (string, error) {
	out := map[string]any{}
	status, err := postJSON(ctx, baseURL+"api/onboarding/users", map[string]string{
		"client_id": baseURL,
		"language":  "en",
		"name":      Username,
		"username":  Username,
		"password":  Password,
	}, &out)
	if err != nil {
		return "", err
	}
	if status == http.StatusForbidden || status == http.StatusBadRequest {
		return "", &alreadyOnboarded{status: status}
	}
	if status != http.StatusOK {
		return "", fmt.Errorf("onboarding the owner: status %d: %v", status, out)
	}
	code, ok := out["auth_code"].(string)
	if !ok {
		return "", fmt.Errorf("onboarding response has no auth_code: %v", out)
	}
	return code, nil
}

func login(ctx context.Context, baseURL string) (string, error) {
	flow := map[string]any{}
	status, err := postJSON(ctx, baseURL+"auth/login_flow", map[string]any{
		"client_id":    baseURL,
		"redirect_uri": baseURL,
		"handler":      []any{"homeassistant", nil},
	}, &flow)
	if err != nil {
		return "", err
	}
	id, ok := flow["flow_id"].(string)
	if status != http.StatusOK || !ok {
		return "", fmt.Errorf("starting the login flow: status %d: %v", status, flow)
	}
	result := map[string]any{}
	status, err = postJSON(ctx, baseURL+"auth/login_flow/"+id, map[string]any{
		"client_id": baseURL,
		"username":  Username,
		"password":  Password,
	}, &result)
	if err != nil {
		return "", err
	}
	code, ok := result["result"].(string)
	if status != http.StatusOK || !ok {
		return "", fmt.Errorf("logging in: status %d: %v", status, result)
	}
	return code, nil
}

func exchange(ctx context.Context, baseURL, code string) (string, error) {
	form := &bytes.Buffer{}
	w := multipart.NewWriter(form)
	for k, v := range map[string]string{
		"client_id":  baseURL,
		"code":       code,
		"grant_type": "authorization_code",
	} {
		if err := w.WriteField(k, v); err != nil {
			return "", err
		}
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"auth/token", form)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("exchanging the authorization code: status %d", resp.StatusCode)
	}
	var token struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &token); err != nil {
		return "", err
	}
	if token.AccessToken == "" {
		return "", fmt.Errorf("token response has no access_token")
	}
	return token.AccessToken, nil
}

func postJSON(ctx context.Context, url string, in, out any) (int, error) {
	body, err := json.Marshal(in)
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, err
	}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, out)
	}
	return resp.StatusCode, nil
}
