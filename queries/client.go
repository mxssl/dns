// Package queries talks to the DNS-LG API.
package queries

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// APIURL is the DNS-LG API endpoint. The API is only served over plain HTTP.
var APIURL = "http://www.dns-lg.com"

// maxResponseSize caps how much of a response body is read.
const maxResponseSize = 1 << 20 // 1 MiB

var httpClient = &http.Client{Timeout: 30 * time.Second}

// APIError is returned when the API answers with a non-2xx status code.
// Body holds the response body when the API returned valid JSON.
type APIError struct {
	StatusCode int
	Status     string
	Body       []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("dns-lg api: %s", e.Status)
}

// Record queries resolver for records of type recordType for domain and
// returns the raw JSON answer.
func Record(ctx context.Context, resolver, recordType, domain string) ([]byte, error) {
	u, err := url.JoinPath(APIURL, resolver, domain, recordType)
	if err != nil {
		return nil, fmt.Errorf("build request url: %w", err)
	}
	return get(ctx, u)
}

// ReversePTR queries resolver for the reverse (PTR) record of ip and returns
// the raw JSON answer.
func ReversePTR(ctx context.Context, resolver, ip string) ([]byte, error) {
	u, err := url.JoinPath(APIURL, resolver, "x", ip)
	if err != nil {
		return nil, fmt.Errorf("build request url: %w", err)
	}
	return get(ctx, u)
}

func get(ctx context.Context, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("query dns-lg api: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		apiErr := &APIError{StatusCode: resp.StatusCode, Status: resp.Status}
		if jsontext.Value(body).IsValid() {
			apiErr.Body = body
		}
		return nil, apiErr
	}

	if !jsontext.Value(body).IsValid() {
		return nil, fmt.Errorf("dns-lg api: response is not valid JSON")
	}
	return body, nil
}
