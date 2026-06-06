package tangmote

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"time"
)

// Client 糖粒 API 客户端，线程安全。
type Client struct {
	config     Config
	httpClient *http.Client
	baseURL    string
}

// NewClient 创建客户端实例。apiKey 为必填参数。
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	cfg := Config{
		APIKey: apiKey,
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	cfg.applyDefaults()
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &Client{
		config:     cfg,
		httpClient: cfg.HTTPClient,
		baseURL:    cfg.BaseURL,
	}, nil
}

// ============================================================================
// Option 模式
// ============================================================================

// Option 客户端配置选项函数。
type Option func(*Config)

// WithBaseURL 设置自定义 BaseURL。
func WithBaseURL(url string) Option {
	return func(c *Config) {
		c.BaseURL = url
	}
}

// WithHTTPClient 设置自定义 HTTP 客户端。
func WithHTTPClient(client *http.Client) Option {
	return func(c *Config) {
		c.HTTPClient = client
	}
}

// WithTimeout 设置请求超时。
func WithTimeout(d time.Duration) Option {
	return func(c *Config) {
		c.Timeout = d
		c.HTTPClient = &http.Client{Timeout: d}
	}
}

// WithMaxRetries 设置最大重试次数。
func WithMaxRetries(n int) Option {
	return func(c *Config) {
		c.MaxRetries = n
	}
}

// ============================================================================
// 内部 HTTP 方法
// ============================================================================

// DoJSON 执行 JSON 请求并解析 JSON 响应。可供子包调用。
func (c *Client) DoJSON(ctx context.Context, method, path string, body, result any) error {
	reqBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("序列化请求体失败: %w", err)
	}

	resp, err := c.DoRequest(ctx, method, path, bytes.NewReader(reqBody), "application/json")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return c.parseError(resp)
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("解析响应失败: %w", err)
		}
	}
	return nil
}

// DoRequest 执行带重试的 HTTP 请求，返回原始 *http.Response。
func (c *Client) DoRequest(ctx context.Context, method, path string, body io.Reader, contentType string) (*http.Response, error) {
	url := c.baseURL + path

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			wait := c.retryBackoff(attempt)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(wait):
			}
		}

		req, err := http.NewRequestWithContext(ctx, method, url, body)
		if err != nil {
			return nil, fmt.Errorf("创建请求失败: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		req.Header.Set("Accept", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			if attempt == c.config.MaxRetries {
				return nil, fmt.Errorf("%w: %v", ErrNetwork, err)
			}
			continue
		}

		// 仅对 5xx 和 429 进行重试
		if resp.StatusCode < 500 && resp.StatusCode != 429 {
			return resp, nil
		}

		// 可重试状态码，读取 body 后关闭
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()

		if attempt == c.config.MaxRetries {
			// 最后一次重试，重新发起并返回
			if seeker, ok := body.(io.Seeker); ok {
				seeker.Seek(0, io.SeekStart)
			}
			return c.httpClient.Do(req)
		}
	}

	return nil, ErrTooManyRetry
}

// retryBackoff 指数退避 + 随机抖动。
func (c *Client) retryBackoff(attempt int) time.Duration {
	base := float64(c.config.RetryWaitMin) * math.Pow(2, float64(attempt-1))
	jitter := rand.Float64() * float64(c.config.RetryWaitMin)
	d := time.Duration(base + jitter)
	if d > c.config.RetryWaitMax {
		d = c.config.RetryWaitMax
	}
	return d
}

// parseError 解析 API 错误响应。
func (c *Client) parseError(resp *http.Response) error {
	var errResp APIErrorResponse
	body, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(body, &errResp)

	apiErr := &APIError{
		StatusCode: resp.StatusCode,
		Code:       errResp.Code,
		Message:    errResp.Message,
		Detail:     errResp.Error.Detail,
		ErrorType:  errResp.ErrorType,
		RequestID:  errResp.RequestID,
	}

	if apiErr.Message == "" {
		apiErr.Message = http.StatusText(resp.StatusCode)
	}
	return apiErr
}

// DoStream 执行 SSE 流式请求，返回 response body reader。
func (c *Client) DoStream(ctx context.Context, method, path string, body any) (io.ReadCloser, error) {
	reqBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("序列化请求体失败: %w", err)
	}

	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNetwork, err)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		return nil, c.parseError(resp)
	}

	return resp.Body, nil
}

// APIKey 返回当前客户端使用的 APIKey。
func (c *Client) APIKey() string {
	return c.config.APIKey
}
