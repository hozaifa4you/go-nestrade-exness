// Package exness provides a JSON HTTP client foundation for Exness APIs.
package exness

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Client sends JSON requests to an Exness API base URL.
type Client struct {
	baseURL    *url.URL
	httpClient *http.Client
}

// HTTPError describes a non-successful HTTP response.
type HTTPError struct {
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("exness: unexpected HTTP status %d", e.StatusCode)
	}
	return fmt.Sprintf("exness: unexpected HTTP status %d: %s", e.StatusCode, e.Body)
}

// NewClient creates a client for baseURL. A nil HTTP client uses http.DefaultClient.
func NewClient(baseURL string, httpClient *http.Client) (*Client, error) {
	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("exness: parse base URL: %w", err)
	}
	if (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") ||
		parsedURL.Host == "" || parsedURL.User != nil ||
		parsedURL.RawQuery != "" || parsedURL.Fragment != "" {
		return nil, errors.New("exness: base URL must be an HTTP(S) URL without credentials, query, or fragment")
	}

	parsedURL.Path = strings.TrimRight(parsedURL.Path, "/") + "/"
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	return &Client{baseURL: parsedURL, httpClient: httpClient}, nil
}

// Do sends a JSON request to a relative endpoint and decodes a successful
// response into response. Pass nil for request or response when not needed.
func (c *Client) Do(ctx context.Context, method, endpoint string, request, response any) error {
	endpointURL, err := url.Parse(endpoint)
	if err != nil {
		return fmt.Errorf("exness: parse endpoint: %w", err)
	}
	if endpointURL.IsAbs() || endpointURL.Host != "" || strings.HasPrefix(endpointURL.Path, "/") {
		return errors.New("exness: endpoint must be a relative URL")
	}
	for _, segment := range strings.Split(endpointURL.Path, "/") {
		if segment == "." || segment == ".." {
			return errors.New("exness: endpoint must not contain dot segments")
		}
	}

	targetURL := c.baseURL.ResolveReference(endpointURL)
	var body io.Reader
	if request != nil {
		encoded, err := json.Marshal(request)
		if err != nil {
			return fmt.Errorf("exness: encode request: %w", err)
		}
		body = bytes.NewReader(encoded)
	}

	httpRequest, err := http.NewRequestWithContext(ctx, method, targetURL.String(), body)
	if err != nil {
		return fmt.Errorf("exness: create request: %w", err)
	}
	httpRequest.Header.Set("Accept", "application/json")
	if request != nil {
		httpRequest.Header.Set("Content-Type", "application/json")
	}

	httpResponse, err := c.httpClient.Do(httpRequest)
	if err != nil {
		return fmt.Errorf("exness: send request: %w", err)
	}
	defer httpResponse.Body.Close()

	if httpResponse.StatusCode < http.StatusOK || httpResponse.StatusCode >= http.StatusMultipleChoices {
		errorBody, err := io.ReadAll(io.LimitReader(httpResponse.Body, 1<<20))
		if err != nil {
			return fmt.Errorf("exness: read error response: %w", err)
		}
		return &HTTPError{StatusCode: httpResponse.StatusCode, Body: strings.TrimSpace(string(errorBody))}
	}
	if response == nil {
		_, err = io.Copy(io.Discard, httpResponse.Body)
		return err
	}
	if err := json.NewDecoder(httpResponse.Body).Decode(response); err != nil {
		return fmt.Errorf("exness: decode response: %w", err)
	}
	return nil
}
