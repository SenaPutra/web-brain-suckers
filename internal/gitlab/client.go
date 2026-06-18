package gitlab

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Commit struct {
	ID            string    `json:"id"`
	ShortID       string    `json:"short_id"`
	CommittedDate time.Time `json:"committed_date"`
}
type Client interface {
	GetBranchHead(context.Context, string, string) (Commit, error)
	DownloadRepositoryArchive(context.Context, string, string, string) (io.ReadCloser, error)
}
type HTTPClient struct {
	baseURL, token string
	client         *http.Client
	maxError       int64
}

func New(base, token string, timeout time.Duration) *HTTPClient {
	return &HTTPClient{baseURL: strings.TrimRight(base, "/"), token: token, client: &http.Client{Timeout: timeout}, maxError: 4096}
}
func (c *HTTPClient) GetBranchHead(ctx context.Context, projectID, branch string) (Commit, error) {
	u := fmt.Sprintf("%s/api/v4/projects/%s/repository/branches/%s", c.baseURL, url.PathEscape(projectID), url.PathEscape(branch))
	var out struct {
		Commit Commit `json:"commit"`
	}
	err := c.doJSON(ctx, u, &out)
	return out.Commit, err
}
func (c *HTTPClient) DownloadRepositoryArchive(ctx context.Context, projectID, ref, path string) (io.ReadCloser, error) {
	u := fmt.Sprintf("%s/api/v4/projects/%s/repository/archive.tar.gz?sha=%s", c.baseURL, url.PathEscape(projectID), url.QueryEscape(ref))
	if path != "" {
		u += "&path=" + url.QueryEscape(path)
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	req.Header.Set("PRIVATE-TOKEN", c.token)
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		defer resp.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(resp.Body, c.maxError))
		return nil, fmt.Errorf("gitlab archive failed: status=%d body=%q", resp.StatusCode, string(b))
	}
	return resp.Body, nil
}
func (c *HTTPClient) doJSON(ctx context.Context, u string, v any) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	req.Header.Set("PRIVATE-TOKEN", c.token)
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, c.maxError))
		return fmt.Errorf("gitlab request failed: status=%d body=%q", resp.StatusCode, string(b))
	}
	return json.NewDecoder(resp.Body).Decode(v)
}
