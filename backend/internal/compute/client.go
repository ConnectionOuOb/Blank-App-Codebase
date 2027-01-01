package compute

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/ConnectionOuOb/Blank-App-Codebase/backend/internal/scene"
)

const maxResponseBytes = 8 << 20

type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

type FieldRequest struct {
	Resolution uint32  `json:"resolution"`
	Frequency  float64 `json:"frequency"`
	Phase      float64 `json:"phase"`
}

type remoteError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func NewClient(baseURL, token string, timeout time.Duration) *Client {
	return &Client{
		baseURL: baseURL,
		token:   token,
		http: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *Client) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/healthz", nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("compute health status %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) Compute(ctx context.Context, in FieldRequest) (scene.Scene, error) {
	payload, err := json.Marshal(in)
	if err != nil {
		return scene.Scene{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/compute", bytes.NewReader(payload))
	if err != nil {
		return scene.Scene{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Compute-Token", c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return scene.Scene{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return scene.Scene{}, err
	}
	if len(body) > maxResponseBytes {
		return scene.Scene{}, fmt.Errorf("compute response exceeds %d bytes", maxResponseBytes)
	}
	if resp.StatusCode != http.StatusOK {
		var remote remoteError
		if json.Unmarshal(body, &remote) == nil && remote.Error.Code != "" {
			return scene.Scene{}, fmt.Errorf("%s: %s", remote.Error.Code, remote.Error.Message)
		}
		return scene.Scene{}, fmt.Errorf("compute status %d", resp.StatusCode)
	}
	var out scene.Scene
	if err := json.Unmarshal(body, &out); err != nil {
		return scene.Scene{}, err
	}
	if err := out.Validate(); err != nil {
		return scene.Scene{}, err
	}
	return out, nil
}
