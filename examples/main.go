// Package main 演示糖粒 Go SDK 的核心用法。
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/tangmote/sdk-go/tangmote"
	"github.com/tangmote/sdk-go/tangmote/chat"
	"github.com/tangmote/sdk-go/tangmote/codes"
	"github.com/tangmote/sdk-go/tangmote/deviation"
)

func main() {
	apiKey := os.Getenv("TANGMOTE_API_KEY")
	if apiKey == "" {
		log.Fatal("请设置环境变量 TANGMOTE_API_KEY")
	}

	ctx := context.Background()

	client, err := tangmote.NewClient(apiKey)
	if err != nil {
		log.Fatal(err)
	}

	// ============================================================
	// 示例 1：最简对话（自动检测 + 非流式）
	// ============================================================
	fmt.Println("=== 示例1: SimpleChat ===")
	messages := []tangmote.Message{
		{Role: "user", Content: "推荐几本 AI 相关的书"},
	}
	result, err := chat.SimpleChat(ctx, client, messages)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("AI: %s\n\n", result.Content)

	// ============================================================
	// 示例 2：带模块 code 的对话
	// ============================================================
	fmt.Println("=== 示例2: 带 code 对话 ===")
	messages2 := []tangmote.Message{
		{Role: "user", Content: "衣柜太乱了，怎么收纳整理？"},
	}
	result2, err := chat.SimpleChat(ctx, client, messages2, codes.HomeDaily)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("AI: %s\n\n", result2.Content)

	// ============================================================
	// 示例 3：手动两步流程（检测 + 对话）
	// ============================================================
	fmt.Println("=== 示例3: 手动两步流程 ===")
	messages3 := []tangmote.Message{
		{Role: "user", Content: "推荐几本 AI 相关的书"},
		{Role: "assistant", Content: "推荐《深度学习》《统计学习方法》..."},
		{Role: "user", Content: "今天晚饭吃什么？"},
	}

	// 步骤 1: 检测话题偏离
	detectData, err := deviation.Detect(ctx, client, messages3, "deepseek-chat")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("话题偏离: %v, 说明: %s\n", detectData.IsDeviation, detectData.Msg)

	// 步骤 2: 对话补全
	req := &tangmote.ChatRequest{
		Messages:    messages3,
		DetectToken: detectData.DetectToken,
	}
	chatResult, err := chat.Complete(ctx, client, req)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("AI: %s\n\n", chatResult.Content)

	// ============================================================
	// 示例 4：流式对话
	// ============================================================
	fmt.Println("=== 示例4: 流式对话 ===")
	messages4 := []tangmote.Message{
		{Role: "user", Content: "用 100 字介绍量子计算"},
	}
	streamCh, err := chat.SimpleChatStream(ctx, client, messages4)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Print("AI: ")
	for event := range streamCh {
		if event.Error != nil {
			log.Fatal(event.Error)
		}
		if event.Done {
			break
		}
		for _, choice := range event.Chunk.Choices {
			fmt.Print(choice.Delta.Content)
		}
	}
	fmt.Println("")

	// ============================================================
	// 示例 5：Pipeline 自动流程（推荐）
	// ============================================================
	fmt.Println("=== 示例5: Pipeline ===")
	pipeResult, err := chat.Pipeline(ctx, client, &tangmote.ChatRequest{
		Messages: []tangmote.Message{
			{Role: "user", Content: "如何养成早起的习惯？"},
		},
		Code: codes.HabitBuilding,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("AI: %s\n\n", pipeResult.Content)

	// ============================================================
	// 示例 6：带高级参数
	// ============================================================
	fmt.Println("=== 示例6: 高级参数 ===")
	temp := 0.7
	maxTokens := 500
	advResult, err := chat.Pipeline(ctx, client, &tangmote.ChatRequest{
		Messages: []tangmote.Message{
			{Role: "user", Content: "写一首关于夏天的五言绝句"},
		},
		Temperature: &temp,
		MaxTokens:   &maxTokens,
		Model:       "deepseek-chat",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("AI: %s\n\n", advResult.Content)

	// ============================================================
	// 示例 7：自定义配置
	// ============================================================
	fmt.Println("=== 示例7: 自定义配置 ===")
	customClient, err := tangmote.NewClient(apiKey,
		tangmote.WithBaseURL("https://apix.tangmote.com"),
		tangmote.WithMaxRetries(5),
	)
	if err != nil {
		log.Fatal(err)
	}
	customResult, err := chat.SimpleChat(ctx, customClient, []tangmote.Message{
		{Role: "user", Content: "你好，介绍一下你自己"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("AI: %s\n", customResult.Content)
}
