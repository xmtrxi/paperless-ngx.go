package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type HttpClient struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

type RequestBuilder[T any] struct {
	client      *HttpClient
	method      string
	path        string
	body        *any
	query       url.Values
	contentType string
	rawBody     io.Reader
	err         error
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

func (c *HttpClient) NewRequest(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	fullURL, err := c.url(path, nil)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	c.setDefaultHeaders(req)
	return req, nil
}

func (c *HttpClient) Do(req *http.Request) (*http.Response, error) {
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		return nil, statusError(resp)
	}
	return resp, nil
}

func Post[T any](c *HttpClient, path string, payload any) *RequestBuilder[T] {
	return &RequestBuilder[T]{
		client: c,
		path:   path,
		method: http.MethodPost,
		body:   &payload,
	}
}

func Multipart[T any](c *HttpClient, path string, build func(*multipart.Writer) error) *RequestBuilder[T] {
	buf := new(bytes.Buffer)
	writer := multipart.NewWriter(buf)
	err := build(writer)
	if closeErr := writer.Close(); err == nil && closeErr != nil {
		err = closeErr
	}

	return &RequestBuilder[T]{
		client:      c,
		path:        path,
		method:      http.MethodPost,
		rawBody:     buf,
		contentType: writer.FormDataContentType(),
		err:         err,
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

func (rb *RequestBuilder[T]) Query(values url.Values) *RequestBuilder[T] {
	rb.query = values
	return rb
}

func (rb *RequestBuilder[T]) Do(ctx context.Context) (*T, error) {
	if rb.err != nil {
		return nil, rb.err
	}

	fullURL, err := rb.client.url(rb.path, rb.query)
	if err != nil {
		return nil, err
	}

	var bodyReader io.Reader
	if rb.rawBody != nil {
		bodyReader = rb.rawBody
	} else if rb.body != nil {
		buf := new(bytes.Buffer)
		if err := json.NewEncoder(buf).Encode(rb.body); err != nil {
			return nil, fmt.Errorf("failed to encode request body: %w", err)
		}
		bodyReader = buf
	}
	req, err := http.NewRequestWithContext(ctx, rb.method, fullURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	rb.client.setDefaultHeaders(req)
	if rb.body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if rb.contentType != "" {
		req.Header.Set("Content-Type", rb.contentType)
	}
	resp, err := rb.client.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, statusError(resp)
	}
	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	var result T
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &result, nil
}

func (c *HttpClient) url(path string, query url.Values) (string, error) {
	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		return "", fmt.Errorf("base URL is required")
	}
	fullURL, err := url.Parse(base + path)
	if err != nil {
		return "", fmt.Errorf("failed to build request URL: %w", err)
	}
	if len(query) > 0 {
		fullURL.RawQuery = query.Encode()
	}
	return fullURL.String(), nil
}

func (c *HttpClient) setDefaultHeaders(req *http.Request) {
	if c.Token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Token %s", c.Token))
	}
	req.Header.Set("Accept", "application/json")
}

func statusError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	detail := strings.TrimSpace(string(body))
	if detail == "" {
		return fmt.Errorf("bad status code: %d", resp.StatusCode)
	}
	return fmt.Errorf("bad status code: %d: %s", resp.StatusCode, detail)
}
