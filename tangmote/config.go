package tangmote

import (
	"net/http"
	"time"
)

const (
	// DefaultBaseURL 默认 API 基础地址。
	DefaultBaseURL = "https://apix.tangmote.com"
	// DefaultTimeout 默认请求超时。
	DefaultTimeout = 60 * time.Second
	// DefaultMaxRetries 默认最大重试次数。
	DefaultMaxRetries = 3
	// DefaultRetryWaitMin 默认最小重试等待时间。
	DefaultRetryWaitMin = 500 * time.Millisecond
	// DefaultRetryWaitMax 默认最大重试等待时间。
	DefaultRetryWaitMax = 5 * time.Second
)

// Config 客户端配置。
type Config struct {
	// BaseURL API 基础地址，默认 https://apix.tangmote.com
	BaseURL string

	// APIKey 认证密钥（必填）。
	APIKey string

	// HTTPClient 自定义 HTTP 客户端，为 nil 则使用默认客户端。
	HTTPClient *http.Client

	// Timeout 请求超时时间，默认 60s。
	Timeout time.Duration

	// MaxRetries 最大重试次数，默认 3。
	MaxRetries int

	// RetryWaitMin 最小重试等待时间，默认 500ms。
	RetryWaitMin time.Duration

	// RetryWaitMax 最大重试等待时间，默认 5s。
	RetryWaitMax time.Duration
}

// applyDefaults 填充默认值。
func (c *Config) applyDefaults() {
	if c.BaseURL == "" {
		c.BaseURL = DefaultBaseURL
	}
	if c.Timeout <= 0 {
		c.Timeout = DefaultTimeout
	}
	if c.MaxRetries <= 0 {
		c.MaxRetries = DefaultMaxRetries
	}
	if c.RetryWaitMin <= 0 {
		c.RetryWaitMin = DefaultRetryWaitMin
	}
	if c.RetryWaitMax <= 0 {
		c.RetryWaitMax = DefaultRetryWaitMax
	}
	if c.HTTPClient == nil {
		c.HTTPClient = &http.Client{Timeout: c.Timeout}
	}
}

// validate 校验必填配置。
func (c *Config) validate() error {
	if c.APIKey == "" {
		return ErrUnauthorized
	}
	return nil
}