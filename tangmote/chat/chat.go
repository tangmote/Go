// Package chat 提供 AI 对话补全功能，支持流式（SSE）与非流式输出。
package chat

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/tangmote/sdk-go/tangmote"
	"github.com/tangmote/sdk-go/tangmote/deviation"
)

// Complete 执行非流式 AI 对话补全。
func Complete(ctx context.Context, client *tangmote.Client, req *tangmote.ChatRequest) (*tangmote.ChatResult, error) {
	req.Stream = false

	var resp tangmote.ChatResponse
	if err := client.DoJSON(ctx, "POST", "/api/chat/completions", req, &resp); err != nil {
		return nil, err
	}

	if !resp.Success {
		return nil, &tangmote.APIError{
			StatusCode: resp.Code,
			Code:       resp.Code,
			Message:    resp.Message,
			RequestID:  resp.RequestID,
		}
	}

	return toResult(&resp.Data), nil
}

// Stream 执行流式（SSE）AI 对话补全，通过 channel 返回增量数据块。
// 调用方需消费 channel 直到它关闭。
func Stream(ctx context.Context, client *tangmote.Client, req *tangmote.ChatRequest) (<-chan StreamEvent, error) {
	req.Stream = true

	body, err := client.DoStream(ctx, "POST", "/api/chat/completions", req)
	if err != nil {
		return nil, err
	}

	ch := make(chan StreamEvent, 10)
	go decodeSSE(ctx, body, ch)
	return ch, nil
}

// StreamEvent 流式事件。
type StreamEvent struct {
	Chunk *tangmote.StreamChunk // 数据块，为 nil 时表示流结束或出错
	Error error                 // 错误信息
	Done  bool                  // 是否为最后一条事件
}

// CompleteStream 流式对话补全，阻塞直到流结束，返回完整拼接结果。
func CompleteStream(ctx context.Context, client *tangmote.Client, req *tangmote.ChatRequest) (*tangmote.ChatResult, error) {
	ch, err := Stream(ctx, client, req)
	if err != nil {
		return nil, err
	}

	result := &tangmote.ChatResult{}
	for event := range ch {
		if event.Error != nil {
			return nil, event.Error
		}
		if event.Done {
			break
		}
		c := event.Chunk
		if result.ID == "" {
			result.ID = c.ID
			result.Model = c.Model
			result.SessionID = c.SessionID
			result.Created = time.Unix(c.Created, 0)
		}
		for _, choice := range c.Choices {
			result.Content += choice.Delta.Content
			if choice.FinishReason != nil {
				result.FinishReason = *choice.FinishReason
			}
		}
	}

	return result, nil
}

// ============================================================================
// SSE 解码
// ============================================================================

var (
	errStreamClosed = errors.New("stream closed")
	errInvalidChunk = errors.New("invalid SSE chunk")
)

// decodeSSE 解码 SSE 事件流。
func decodeSSE(ctx context.Context, body io.ReadCloser, ch chan<- StreamEvent) {
	defer close(ch)
	defer body.Close()

	reader := bufio.NewReader(body)

	for {
		select {
		case <-ctx.Done():
			ch <- StreamEvent{Error: ctx.Err(), Done: true}
			return
		default:
		}

		line, err := reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				ch <- StreamEvent{Done: true}
			} else {
				ch <- StreamEvent{Error: err, Done: true}
			}
			return
		}

		line = strings.TrimSpace(line)

		// 跳过空行和注释
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}

		// 解析 "data: ..." 格式
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")

		// SSE 标准结束标记
		if data == "[DONE]" {
			ch <- StreamEvent{Done: true}
			return
		}

		var chunk tangmote.StreamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			ch <- StreamEvent{Error: errInvalidChunk, Done: true}
			return
		}

		ch <- StreamEvent{Chunk: &chunk}
	}
}

// ============================================================================
// 管道（Pipeline）：检测 + 对话一体化
// ============================================================================

// Pipeline 执行完整的"检测 + 对话"流程。
// 先调用话题偏离检测，再将 detect_token 传入对话补全。
func Pipeline(ctx context.Context, client *tangmote.Client, req *tangmote.ChatRequest) (*tangmote.ChatResult, error) {
	if req.DetectToken == "" && len(req.Messages) > 1 {
		detectData, err := deviation.Detect(ctx, client, req.Messages, req.Model)
		if err != nil {
			return nil, err
		}
		req.DetectToken = detectData.DetectToken
	}
	return Complete(ctx, client, req)
}

// PipelineStream 执行完整的"检测 + 流式对话"流程，返回 channel。
func PipelineStream(ctx context.Context, client *tangmote.Client, req *tangmote.ChatRequest) (<-chan StreamEvent, error) {
	if req.DetectToken == "" && len(req.Messages) > 1 {
		detectData, err := deviation.Detect(ctx, client, req.Messages, req.Model)
		if err != nil {
			return nil, err
		}
		req.DetectToken = detectData.DetectToken
	}
	return Stream(ctx, client, req)
}

// PipelineCompleteStream 执行完整的"检测 + 流式对话"流程，阻塞并返回完整结果。
func PipelineCompleteStream(ctx context.Context, client *tangmote.Client, req *tangmote.ChatRequest) (*tangmote.ChatResult, error) {
	if req.DetectToken == "" && len(req.Messages) > 1 {
		detectData, err := deviation.Detect(ctx, client, req.Messages, req.Model)
		if err != nil {
			return nil, err
		}
		req.DetectToken = detectData.DetectToken
	}
	return CompleteStream(ctx, client, req)
}

// SimpleChat 最简对话：自动检测 + 非流式。
func SimpleChat(ctx context.Context, client *tangmote.Client, messages []tangmote.Message, code ...string) (*tangmote.ChatResult, error) {
	req := &tangmote.ChatRequest{Messages: messages}
	if len(code) > 0 {
		req.Code = code[0]
	}
	return Pipeline(ctx, client, req)
}

// SimpleChatStream 最简流式对话：自动检测 + 流式。
func SimpleChatStream(ctx context.Context, client *tangmote.Client, messages []tangmote.Message, code ...string) (<-chan StreamEvent, error) {
	req := &tangmote.ChatRequest{Messages: messages}
	if len(code) > 0 {
		req.Code = code[0]
	}
	return PipelineStream(ctx, client, req)
}

// ============================================================================
// 辅助函数
// ============================================================================

func toResult(data *tangmote.ChatData) *tangmote.ChatResult {
	result := &tangmote.ChatResult{
		ID:        data.ID,
		Model:     data.Model,
		SessionID: data.SessionID,
		Created:   time.Unix(data.Created, 0),
	}
	if len(data.Choices) > 0 {
		result.Content = data.Choices[0].Message.Content
		result.FinishReason = data.Choices[0].FinishReason
	}
	return result
}
