// Package tangmote 提供糖粒 API 的 Go SDK，支持话题偏离检测与 AI 对话补全。
package tangmote

import "time"

// ============================================================================
// 通用类型
// ============================================================================

// Message 对话消息。
type Message struct {
	Role    string `json:"role"`    // 角色：user / assistant / system
	Content string `json:"content"` // 消息文本内容
}

// APIResponse 通用 API 响应外层结构。
type APIResponse[T any] struct {
	Success   bool   `json:"success"`
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Data      T      `json:"data,omitempty"`
	Timestamp int64  `json:"timestamp"`
	RequestID string `json:"request_id"`
}

// APIErrorDetail 错误详情。
type APIErrorDetail struct {
	Detail string `json:"detail,omitempty"`
}

// APIErrorResponse 错误响应。
type APIErrorResponse struct {
	Success   bool           `json:"success"`
	Code      int            `json:"code"`
	Message   string         `json:"message"`
	Error     APIErrorDetail `json:"error,omitempty"`
	ErrorType string         `json:"error_type,omitempty"`
	Timestamp int64          `json:"timestamp"`
	RequestID string         `json:"request_id"`
}

// ============================================================================
// 话题偏离检测 (POST /api/deviation/detect)
// ============================================================================

// DetectRequest 话题偏离检测请求。
type DetectRequest struct {
	Messages []Message `json:"messages"` // 对话消息列表
	Model    string    `json:"model"`    // 模型名称
}

// DetectData 话题偏离检测响应数据。
type DetectData struct {
	DetectToken string `json:"detect_token"` // 检测令牌，用于后续对话
	IsDeviation bool   `json:"is_deviation"` // 是否偏离话题
	Msg         string `json:"msg,omitempty"` // 检测结果说明
}

// DetectResponse 话题偏离检测完整响应。
type DetectResponse = APIResponse[DetectData]

// ============================================================================
// AI 对话补全 (POST /api/chat/completions)
// ============================================================================

// ChatRequest AI 对话补全请求。
type ChatRequest struct {
	Messages        []Message `json:"messages"`                   // 对话消息列表，至少 1 条
	Code            string    `json:"code,omitempty"`             // 提示词编码
	DetectToken     string    `json:"detect_token,omitempty"`     // 偏离检测令牌
	Stream          bool      `json:"stream,omitempty"`           // 是否启用 SSE 流式输出
	Model           string    `json:"model,omitempty"`            // 模型名称
	Temperature     *float64  `json:"temperature,omitempty"`      // 采样温度
	MaxTokens       *int      `json:"max_tokens,omitempty"`       // 最大输出 token 数
	TopP            *float64  `json:"top_p,omitempty"`            // 核采样概率
	ReasoningEffort string    `json:"reasoning_effort,omitempty"` // 推理力度
	SessionID       string    `json:"session_id,omitempty"`       // 会话 ID
}

// ChatChoice 单条回复选项。
type ChatChoice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"` // stop / length / content_filter
}

// ChatData 对话补全响应数据（非流式）。
type ChatData struct {
	ID        string       `json:"id"`
	Object    string       `json:"object"` // 固定 chat.completion
	Created   int64        `json:"created"`
	Model     string       `json:"model"`
	SessionID string       `json:"session_id,omitempty"`
	Choices   []ChatChoice `json:"choices"`
}

// ChatResponse 对话补全完整响应（非流式）。
type ChatResponse = APIResponse[ChatData]

// ============================================================================
// 流式 SSE 类型
// ============================================================================

// StreamDelta 流式增量消息。
type StreamDelta struct {
	Role    string `json:"role,omitempty"`
	Content string `json:"content,omitempty"`
}

// StreamChoice 流式单条选择。
type StreamChoice struct {
	Index        int          `json:"index"`
	Delta        StreamDelta  `json:"delta"`
	FinishReason *string      `json:"finish_reason"`
}

// StreamChunk 流式 SSE 单条数据块。
type StreamChunk struct {
	ID        string         `json:"id"`
	Object    string         `json:"object"`
	Created   int64          `json:"created"`
	Model     string         `json:"model"`
	SessionID string         `json:"session_id,omitempty"`
	Choices   []StreamChoice `json:"choices"`
}

// ============================================================================
// 对话结果（统一流式/非流式输出）
// ============================================================================

// ChatResult 统一对话结果，兼容流式与非流式。
type ChatResult struct {
	ID        string    // 对话唯一标识
	Model     string    // 使用的模型名称
	SessionID string    // 会话 ID
	Content   string    // 完整回复内容
	FinishReason string // 结束原因
	Created   time.Time // 创建时间
}