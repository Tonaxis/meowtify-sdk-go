package meowtify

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

// ClientOptions configures a Meowtify API client.
type ClientOptions struct {
	// APIURL is an alias for BaseURL used by the high-level SDK API.
	APIURL string

	// BaseURL is the Meowtify API origin, for example http://localhost:8080.
	BaseURL string

	// ClientToken is used for client-authenticated routes such as /v1/links.
	ClientToken string

	// ConsumerToken is a deprecated alias for ClientToken kept for older
	// callers. Prefer ClientToken.
	ConsumerToken string

	// ProviderToken is used for provider-authenticated routes such as /v1/notify.
	ProviderToken string

	// HTTPClient is the client used to execute requests. http.DefaultClient is
	// used when this field is nil.
	HTTPClient *http.Client

	// Headers are added to every request before SDK-managed headers are applied.
	Headers http.Header
}

// Client is a small typed HTTP client for the Meowtify API.
//
// It owns URL construction, JSON encoding and decoding, bearer-token
// authentication, and typed API errors while leaving cancellation and deadlines
// to the context passed into each method.
type Client struct {
	baseURL       string
	clientToken   string
	providerToken string
	httpClient    *http.Client
	headers       http.Header
}

// NewClient creates a Meowtify API client from options.
func NewClient(options ClientOptions) (*Client, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(options.BaseURL), "/")
	if baseURL == "" {
		baseURL = strings.TrimRight(strings.TrimSpace(options.APIURL), "/")
	}
	if baseURL == "" {
		return nil, errors.New("BaseURL or APIURL is required")
	}

	if _, err := url.ParseRequestURI(baseURL); err != nil {
		return nil, fmt.Errorf("invalid BaseURL: %w", err)
	}

	httpClient := options.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	clientToken := options.ClientToken
	if clientToken == "" {
		clientToken = options.ConsumerToken
	}

	return &Client{
		baseURL:       baseURL,
		clientToken:   clientToken,
		providerToken: options.ProviderToken,
		httpClient:    httpClient,
		headers:       cloneHeader(options.Headers),
	}, nil
}

// Health calls GET /health.
//
// This endpoint is unauthenticated and checks whether the HTTP server is alive.
func (c *Client) Health(ctx context.Context) (HealthStatus, error) {
	var status HealthStatus
	err := c.request(ctx, http.MethodGet, "/health", "", nil, &status)
	return status, err
}

// Ready calls GET /ready.
//
// This endpoint is unauthenticated and checks whether the API can reach its
// required dependencies. Readiness failures are returned as APIError values.
func (c *Client) Ready(ctx context.Context) (HealthStatus, error) {
	var status HealthStatus
	err := c.request(ctx, http.MethodGet, "/ready", "", nil, &status)
	return status, err
}

// Notify calls POST /v1/notify with the configured provider token.
func (c *Client) Notify(ctx context.Context, input NotifyInput) (NotifyResult, error) {
	if c.providerToken == "" {
		return NotifyResult{}, errors.New("ProviderToken is required for this request")
	}

	var result NotifyResult
	err := c.request(ctx, http.MethodPost, "/v1/notify", c.providerToken, input, &result)
	return result, err
}

// CreateLink calls POST /v1/links with the configured client token.
func (c *Client) CreateLink(ctx context.Context, input CreateLinkInput) (Link, error) {
	if c.clientToken == "" {
		return Link{}, errors.New("ClientToken is required for this request")
	}

	var link Link
	err := c.request(ctx, http.MethodPost, "/v1/links", c.clientToken, input, &link)
	return link, err
}

// ListLinks calls GET /v1/links with optional consumer and producer filters.
func (c *Client) ListLinks(ctx context.Context, options ListLinksOptions) ([]Link, error) {
	if c.clientToken == "" {
		return nil, errors.New("ClientToken is required for this request")
	}

	query := url.Values{}
	if options.ConsumerID != "" {
		query.Set("consumer_id", options.ConsumerID)
	}
	if options.ConsumerType != "" {
		query.Set("consumer_type", options.ConsumerType)
	}
	if options.ProducerType != "" {
		query.Set("producer_type", options.ProducerType)
	}
	if options.ProducerID != "" {
		query.Set("producer_id", options.ProducerID)
	}

	path := "/v1/links"
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}

	var links []Link
	err := c.request(ctx, http.MethodGet, path, c.clientToken, nil, &links)
	return links, err
}

// GetLink calls GET /v1/links/{id}.
func (c *Client) GetLink(ctx context.Context, id string) (Link, error) {
	if c.clientToken == "" {
		return Link{}, errors.New("ClientToken is required for this request")
	}

	var link Link
	err := c.request(ctx, http.MethodGet, "/v1/links/"+url.PathEscape(id), c.clientToken, nil, &link)
	return link, err
}

// UpdateLink calls PATCH /v1/links/{id}.
func (c *Client) UpdateLink(ctx context.Context, id string, input UpdateLinkInput) (Link, error) {
	if c.clientToken == "" {
		return Link{}, errors.New("ClientToken is required for this request")
	}

	var link Link
	err := c.request(ctx, http.MethodPatch, "/v1/links/"+url.PathEscape(id), c.clientToken, input, &link)
	return link, err
}

// DeleteLink calls DELETE /v1/links/{id}.
func (c *Client) DeleteLink(ctx context.Context, id string) error {
	if c.clientToken == "" {
		return errors.New("ClientToken is required for this request")
	}

	return c.request(ctx, http.MethodDelete, "/v1/links/"+url.PathEscape(id), c.clientToken, nil, nil)
}

// RegisterProvider calls POST /v1/providers/register with the configured
// provider token.
func (c *Client) RegisterProvider(ctx context.Context, input RegisterProviderInput) (Provider, error) {
	if c.providerToken == "" {
		return Provider{}, errors.New("ProviderToken is required for this request")
	}

	var provider Provider
	err := c.request(ctx, http.MethodPost, "/v1/providers/register", c.providerToken, input, &provider)
	return provider, err
}

// UnregisterProvider calls POST /v1/providers/{type}/{id}/unregister with the
// configured provider token.
func (c *Client) UnregisterProvider(ctx context.Context, providerType string, providerID string) error {
	if c.providerToken == "" {
		return errors.New("ProviderToken is required for this request")
	}

	path := "/v1/providers/" + url.PathEscape(providerType) + "/" + url.PathEscape(providerID) + "/unregister"
	return c.request(ctx, http.MethodPost, path, c.providerToken, nil, nil)
}

// ListProviders calls GET /v1/providers with an available provider or client
// token. ProviderToken is preferred when both are configured.
func (c *Client) ListProviders(ctx context.Context) ([]Provider, error) {
	token := c.providerToken
	if token == "" {
		token = c.clientToken
	}
	if token == "" {
		return nil, errors.New("ProviderToken or ClientToken is required for this request")
	}

	var providers []Provider
	err := c.request(ctx, http.MethodGet, "/v1/providers", token, nil, &providers)
	return providers, err
}

func (c *Client) request(ctx context.Context, method string, path string, token string, body any, target any) error {
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request body: %w", err)
		}
		reader = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return err
	}

	req.Header = cloneHeader(c.headers)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return nil
	}

	responseBody, err := readResponseBody(resp)
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{
			Status: resp.StatusCode,
			Body:   responseBody,
			Msg:    extractErrorMessage(responseBody, resp.StatusCode),
		}
	}

	if target == nil {
		return nil
	}

	payload, err := json.Marshal(responseBody)
	if err != nil {
		return err
	}

	return json.Unmarshal(payload, target)
}

func readResponseBody(resp *http.Response) (any, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if len(body) == 0 {
		return nil, nil
	}

	contentType := resp.Header.Get("Content-Type")
	if strings.Contains(contentType, "application/json") {
		var decoded any
		if err := json.Unmarshal(body, &decoded); err != nil {
			return nil, err
		}
		return decoded, nil
	}

	return string(body), nil
}

func extractErrorMessage(body any, status int) string {
	if fields, ok := body.(map[string]any); ok {
		if value, ok := fields["error"].(string); ok && value != "" {
			return value
		}
	}

	return fmt.Sprintf("meowtify API request failed with status %d", status)
}

func cloneHeader(source http.Header) http.Header {
	target := http.Header{}
	for key, values := range source {
		for _, value := range values {
			target.Add(key, value)
		}
	}
	return target
}
