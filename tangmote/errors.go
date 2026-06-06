package tangmote

import (
	"errors"
	"fmt"
)

// 预定义错误类型。
var (
	ErrUnauthorized = errors.New("未授权：APIKEY 无效或缺失")
	ErrBadRequest   = errors.New("请求参数错误")
	ErrForbidden    = errors.New("资源不足：token 无效/过期或糖粒耗尽")
	ErrServerError  = errors.New("服务端内部异常")
	ErrNetwork      = errors.New("网络请求失败")
	ErrTooManyRetry = errors.New("重试次数已耗尽")
)

// APIError 表示 API 返回的业务错误。
type APIError struct {
	StatusCode int    // HTTP 状态码
	Code       int    // 业务状态码
	Message    string // 错误消息
	Detail     string // 错误详情
	ErrorType  string // 错误类型
	RequestID  string // 请求追踪 ID
}

// Error 实现 error 接口。
func (e *APIError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("[%d] %s: %s (request_id=%s)", e.Code, e.Message, e.Detail, e.RequestID)
	}
	return fmt.Sprintf("[%d] %s (request_id=%s)", e.Code, e.Message, e.RequestID)
}

// Unwrap 支持 errors.Is/As。
func (e *APIError) Unwrap() error {
	switch e.StatusCode {
	case 400:
		return ErrBadRequest
	case 401:
		return ErrUnauthorized
	case 403:
		return ErrForbidden
	case 500:
		return ErrServerError
	default:
		return nil
	}
}

// IsRetryable 判断该错误是否可重试。
func (e *APIError) IsRetryable() bool {
	return e.StatusCode >= 500 || e.StatusCode == 429
}