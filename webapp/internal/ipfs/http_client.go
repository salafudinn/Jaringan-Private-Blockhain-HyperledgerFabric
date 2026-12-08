package ipfs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"
)

const maxIPFSCatBytes = 50 * 1024 * 1024

// HTTPClient interacts with a Kubo IPFS node via its HTTP RPC API (/api/v0).
type HTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewHTTPClient creates a Kubo HTTP RPC client with bounded timeouts.
func NewHTTPClient(baseURL string, timeout time.Duration) *HTTPClient {
	return &HTTPClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

type addResponse struct {
	Hash string `json:"Hash"`
}

type idResponse struct {
	ID string `json:"ID"`
}

// Add uploads and pins a document on IPFS, returning its CID.
func (c *HTTPClient) Add(ctx context.Context, filename string, data []byte) (string, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return "", fmt.Errorf("create multipart field: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return "", fmt.Errorf("write multipart payload: %w", err)
	}
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("close multipart writer: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v0/add?pin=true", &body)
	if err != nil {
		return "", fmt.Errorf("build ipfs add request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ipfs add returned status %d", resp.StatusCode)
	}

	var parsed addResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1024*1024)).Decode(&parsed); err != nil {
		return "", fmt.Errorf("decode ipfs add response: %w", err)
	}
	if parsed.Hash == "" {
		return "", fmt.Errorf("ipfs add returned empty hash")
	}
	c.registerInMFS(ctx, parsed.Hash, filename)
	return parsed.Hash, nil
}

// registerInMFS copies a pinned CID into IPFS MFS root (/) using the original filename,
// falling back to a timestamp prefix only if that filename already exists in MFS.
func (c *HTTPClient) registerInMFS(ctx context.Context, cid, filename string) {
	base := filepath.Base(strings.ReplaceAll(strings.TrimSpace(filename), "\\", "/"))
	if base == "" || base == "." || base == "/" {
		base = "document"
	}
	if err := c.copyToMFS(ctx, cid, "/"+base); err != nil {
		_ = c.copyToMFS(ctx, cid, fmt.Sprintf("/%d_%s", time.Now().UnixMilli(), base))
	}
}

func (c *HTTPClient) copyToMFS(ctx context.Context, cid, dest string) error {
	endpoint := fmt.Sprintf("/api/v0/files/cp?arg=%s&arg=%s",
		url.QueryEscape("/ipfs/"+cid),
		url.QueryEscape(dest),
	)
	return c.postEmpty(ctx, endpoint)
}

func (c *HTTPClient) postEmpty(ctx context.Context, pathAndQuery string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+pathAndQuery, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ipfs %s returned status %d", pathAndQuery, resp.StatusCode)
	}
	return nil
}

// Cat retrieves raw object bytes for a validated CID from IPFS.
func (c *HTTPClient) Cat(ctx context.Context, cid string) ([]byte, error) {
	endpoint := fmt.Sprintf("%s/api/v0/cat?arg=%s", c.baseURL, url.QueryEscape(cid))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build ipfs cat request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusInternalServerError {
		return nil, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ipfs cat returned status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxIPFSCatBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read ipfs cat response: %w", err)
	}
	if int64(len(data)) > maxIPFSCatBytes {
		return nil, fmt.Errorf("ipfs object exceeds maximum size of %d bytes", maxIPFSCatBytes)
	}
	return data, nil
}

// Health checks Kubo node reachability and returns the node's Peer ID.
func (c *HTTPClient) Health(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v0/id", nil)
	if err != nil {
		return "", fmt.Errorf("build ipfs health request: %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ipfs id returned status %d", resp.StatusCode)
	}
	var parsed idResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1024*1024)).Decode(&parsed); err != nil {
		return "connected", nil
	}
	return parsed.ID, nil
}
