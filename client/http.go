package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type HttpClient struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

type RequestBuilder[T any] struct {
	client *HttpClient
	method string
	path   string
	body   *any
	err    error
}

func NewHttp(baseURL, token string) *HttpClient {
	return &HttpClient{
		BaseURL: baseURL,
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func Get[T any](c *HttpClient, path string) *RequestBuilder[T] {
	return &RequestBuilder[T]{
		client: c,
		method: http.MethodGet,
		path:   path,
	}
}
func Post[T any](c *HttpClient, path string, payload any) *RequestBuilder[T] {
	return &RequestBuilder[T]{
		client: c,
		path:   path,
		method: http.MethodPost,
		body:   &payload,
	}
}

func Put[T any](c *HttpClient, path string, payload any) *RequestBuilder[T] {
	return &RequestBuilder[T]{
		client: c,
		method: http.MethodPut,
		path:   path,
		body:   &payload,
	}
}
func Patch[T any](c *HttpClient, path string, payload any) *RequestBuilder[T] {
	return &RequestBuilder[T]{
		method: http.MethodPatch,
		body:   &payload,
		path:   path,
		client: c,
	}
}
func Delete[T any](c *HttpClient, path string) *RequestBuilder[T] {
	return &RequestBuilder[T]{
		method: http.MethodDelete,
		path:   path,
		client: c,
	}
}
func (rb *RequestBuilder[T]) Do(ctx context.Context) (*T, error) {
	fullUrl := fmt.Sprintf("%s%s", rb.client.BaseURL, rb.path)
	var bodyReader io.Reader
	if rb.body != nil {
		buf := new(bytes.Buffer)
		if err := json.NewEncoder(buf).Encode(rb.body); err != nil {
			return nil, fmt.Errorf("failed to encode request body: %w", err)
		}
		bodyReader = buf
	}
	req, err := http.NewRequestWithContext(ctx, rb.method, fullUrl, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("Token %s", rb.client.Token))
	req.Header.Set("Accept", "application/json")
	if rb.body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := rb.client.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("bad status code: %d", resp.StatusCode)
	}
	var result T
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &result, nil
}
