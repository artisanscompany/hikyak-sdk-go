// Package hikyak provides a client for the Hikyak API.
package hikyak

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://api.hikyak.com"
	defaultTimeout = 15 * time.Second
	maxRetryDelay  = 2 * time.Second
)

type Config struct {
	ServerToken  string
	AccountToken string
	BaseURL      string
	Timeout      time.Duration
	HTTPClient   *http.Client
}

type Client struct {
	serverToken  string
	accountToken string
	baseURL      string
	timeout      time.Duration
	httpClient   http.Client
}

// New creates a client that can be shared across goroutines.
func New(config Config) (*Client, error) {
	base := config.BaseURL
	if base == "" {
		base = defaultBaseURL
	}
	parsed, err := url.Parse(base)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") ||
		parsed.Hostname() == "" || parsed.User != nil || parsed.ForceQuery || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("hikyak: invalid base URL")
	}
	if strings.TrimSpace(config.ServerToken) == "" && strings.TrimSpace(config.AccountToken) == "" {
		return nil, errors.New("hikyak: a server or account token is required")
	}
	timeout := config.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}
	if timeout < 0 {
		return nil, errors.New("hikyak: timeout must be positive")
	}
	httpClient := http.DefaultClient
	if config.HTTPClient != nil {
		httpClient = config.HTTPClient
	}
	client := *httpClient
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &Client{
		serverToken: config.ServerToken, accountToken: config.AccountToken,
		baseURL: strings.TrimRight(parsed.String(), "/"), timeout: timeout, httpClient: client,
	}, nil
}

// APIError describes an unsuccessful HTTP response. RetryAfter is the original header value.
type APIError struct {
	InvalidConditions []SegmentIssue
	Status            int
	ErrorCode         int    `json:"ErrorCode"`
	Message           string `json:"Message"`
	RequestID         string
	RetryAfter        string
}

func (e *APIError) Error() string {
	if e.ErrorCode != 0 {
		return fmt.Sprintf("hikyak: HTTP %d, ErrorCode %d", e.Status, e.ErrorCode)
	}
	return fmt.Sprintf("hikyak: HTTP %d", e.Status)
}

type operation struct {
	method string
	path   string
}

var (
	sendOperation            = operation{"POST", "/email"}
	batchOperation           = operation{"POST", "/email/batch"}
	templateOperation        = operation{"POST", "/email/withTemplate"}
	outboundOperation        = operation{"GET", "/messages/outbound"}
	outboundDetailsOperation = operation{"GET", "/messages/outbound/{messageid}/details"}
	receiptOperation         = operation{"GET", "/messages/outbound/receipt"}
	inboundOperation         = operation{"GET", "/messages/inbound"}
	inboundDetailsOperation  = operation{"GET", "/messages/inbound/{messageid}/details"}
	rawOperation             = operation{"GET", "/messages/inbound/{messageid}/raw"}
	replyOperation           = operation{"POST", "/messages/inbound/{messageid}/reply"}
	forwardOperation         = operation{"POST", "/messages/inbound/{messageid}/forward"}
)

type requestOptions struct {
	ids     []string
	query   url.Values
	key     string
	accept  string
	account bool
	session string
}

func requestEmpty(ctx context.Context, c *Client, op operation, input any, options requestOptions) error {
	options.accept = "application/json"
	_, err := c.request(ctx, op, input, options)
	return err
}

func requestJSON[T any](ctx context.Context, c *Client, op operation, input any, options requestOptions) (T, error) {
	var result T
	options.accept = "application/json"
	data, err := c.request(ctx, op, input, options)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(data, &result)
	return result, err
}

func (c *Client) request(ctx context.Context, op operation, input any, options requestOptions) ([]byte, error) {
	parts := strings.Split(op.path, "/")
	for i, part := range parts {
		if !strings.HasPrefix(part, "{") {
			continue
		}
		if len(options.ids) == 0 {
			return nil, errors.New("hikyak: missing path ID")
		}
		id := options.ids[0]
		options.ids = options.ids[1:]
		if id == "" || id == "." || id == ".." {
			return nil, errors.New("hikyak: invalid path ID")
		}
		parts[i] = url.PathEscape(id)
	}
	target := c.baseURL + strings.Join(parts, "/")
	if query := options.query.Encode(); query != "" {
		target += "?" + query
	}
	var data []byte
	if input != nil {
		var err error
		data, err = json.Marshal(input)
		if err != nil {
			return nil, err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	for attempt := 0; ; attempt++ {
		body, retry, after, err := c.attempt(ctx, op.method, target, data, options)
		if !retry || op.method != http.MethodGet || attempt == 2 {
			return body, err
		}
		delay := retryDelay(after, attempt)
		if delay > maxRetryDelay {
			return body, err
		}
		if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) <= delay {
			return body, err
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

func (c *Client) attempt(ctx context.Context, method, target string, data []byte, options requestOptions) ([]byte, bool, string, error) {
	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(data))
	if err != nil {
		return nil, false, "", err
	}
	header, token := "X-Postmark-Server-Token", c.serverToken
	if options.account {
		header, token = "X-Postmark-Account-Token", c.accountToken
	}
	if strings.TrimSpace(token) == "" {
		return nil, false, "", fmt.Errorf("hikyak: %s is required", header)
	}
	req.Header.Set(header, token)
	if options.session != "" {
		req.AddCookie(&http.Cookie{Name: "session_token", Value: options.session})
	}
	req.Header.Set("Accept", options.accept)
	if data != nil {
		req.Header.Set("Content-Type", "application/json")
		// A keyed POST must stay non-replayable even inside net/http's transport.
		req.GetBody = nil
	}
	if options.key != "" {
		req.Header.Set("X-Hikyak-Idempotency-Key", options.key)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, false, "", ctx.Err()
		}
		return nil, true, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{
			Status: resp.StatusCode, RequestID: resp.Header.Get("X-Request-Id"),
			RetryAfter: resp.Header.Get("Retry-After"), Message: http.StatusText(resp.StatusCode),
		}
		var payload struct {
			InvalidConditions json.RawMessage `json:"InvalidConditions"`
			ErrorCode         int             `json:"ErrorCode"`
			Message           *string         `json:"Message"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&payload); err == nil {
			apiErr.ErrorCode = payload.ErrorCode
			var issues []SegmentIssue
			if json.Unmarshal(payload.InvalidConditions, &issues) == nil {
				apiErr.InvalidConditions = issues
			}
			if payload.Message != nil {
				apiErr.Message = *payload.Message
			}
		}
		retry := resp.StatusCode == 429 || (resp.StatusCode >= 500 && resp.StatusCode <= 599)
		return nil, retry && ctx.Err() == nil, apiErr.RetryAfter, apiErr
	}
	body, err := io.ReadAll(resp.Body)
	if ctx.Err() != nil {
		return nil, false, "", ctx.Err()
	}
	if err != nil {
		return nil, true, "", err
	}
	return body, false, "", nil
}

func retryDelay(after string, attempt int) time.Duration {
	after = strings.TrimSpace(after)
	if after != "" && strings.IndexFunc(after, func(r rune) bool { return r < '0' || r > '9' }) == -1 {
		seconds, err := strconv.ParseUint(after, 10, 64)
		if err != nil || seconds > uint64(maxRetryDelay/time.Second) {
			return maxRetryDelay + 1
		}
		return time.Duration(seconds) * time.Second
	}
	if when, err := http.ParseTime(after); err == nil {
		return max(0, time.Until(when))
	}
	return (100 * time.Millisecond) << attempt
}
