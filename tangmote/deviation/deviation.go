// Package deviation 提供话题偏离检测功能。
// 在每次 AI 对话前检测用户消息是否偏离对话主线。
package deviation

import (
	"context"

	"github.com/tangmote/sdk-go/tangmote"
)

// Detect 执行话题偏离检测。
// 将对话上下文发送给服务端，判断最新一条用户消息是否偏离话题。
// 返回检测结果，包含 detect_token 用于后续对话补全。
func Detect(ctx context.Context, client *tangmote.Client, messages []tangmote.Message, model string) (*tangmote.DetectData, error) {
	req := &tangmote.DetectRequest{
		Messages: messages,
		Model:    model,
	}

	var resp tangmote.DetectResponse
	if err := client.DoJSON(ctx, "POST", "/api/deviation/detect", req, &resp); err != nil {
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

	return &resp.Data, nil
}
