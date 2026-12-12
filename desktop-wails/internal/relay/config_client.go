package relay

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const relayConfigPath = "/config"

func (m *Manager) PostConfig(ctx context.Context, body map[string]any) error {
	if m == nil {
		return fmt.Errorf("relay manager nil")
	}
	token, err := m.FetchHealthToken(ctx)
	if err != nil {
		return err
	}
	return postRelayJSON(ctx, m.client, BaseURL+relayConfigPath, body, token)
}

func postRelayJSON(ctx context.Context, client *http.Client, url string, body any, bearer string) error {
	if client == nil {
		client = &http.Client{Timeout: requestTimeout}
	}
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fmt.Errorf("%s → HTTP %d: %s", url, res.StatusCode, strings.TrimSpace(string(detail)))
	}
	return nil
}