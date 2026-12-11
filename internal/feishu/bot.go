// internal/feishu/bot.go
package feishu

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/NoSpringNoRain/go-tiny-claw/internal/engine"
	"github.com/NoSpringNoRain/go-tiny-claw/internal/schema"
	"github.com/larksuite/oapi-sdk-go/v3/event/dispatcher"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"

	lark "github.com/larksuite/oapi-sdk-go/v3"
)

// FeishuBot wraps the Feishu bot configuration and its core message flow
type FeishuBot struct {
	client    *lark.Client
	appID     string
	appSecret string
	engine    *engine.AgentEngine // reference to the core engine
	workDir   string              // workspace each chat's session works in
}

func NewFeishuBot(eng *engine.AgentEngine, workDir string) *FeishuBot {
	appID := os.Getenv("FEISHU_APP_ID")
	appSecret := os.Getenv("FEISHU_APP_SECRET")

	if appID == "" || appSecret == "" {
		log.Fatal("Please set FEISHU_APP_ID and FEISHU_APP_SECRET")
	}

	// Create the official Feishu client
	client := lark.NewClient(appID, appSecret)

	return &FeishuBot{
		client:    client,
		appID:     appID,
		appSecret: appSecret,
		engine:    eng,
		workDir:   workDir,
	}
}

// GetEventDispatcher is registered with the HTTP server and handles POST events from Feishu
func (b *FeishuBot) GetEventDispatcher() *dispatcher.EventDispatcher {
	encryptKey := os.Getenv("FEISHU_ENCRYPT_KEY")
	verifyToken := os.Getenv("FEISHU_VERIFY_TOKEN")

	// Build the dispatcher with the official SDK and listen for "message received" events
	handler := dispatcher.NewEventDispatcher(verifyToken, encryptKey).
		OnP2MessageReceiveV1(func(ctx context.Context, event *larkim.P2MessageReceiveV1) error {
			// The Feishu message body is JSON, so we roughly extract the text from it.
			// Kept simple here: strip the leading/trailing JSON wrapper around the text.
			contentStr := *event.Event.Message.Content
			contentStr = strings.TrimPrefix(contentStr, `{"text":"`)
			contentStr = strings.TrimSuffix(contentStr, `"}`)

			chatId := *event.Event.Message.ChatId
			log.Printf("[Feishu] Received message in chat %s: %s\n", chatId, contentStr)

			// [Concurrency]: never block the HTTP callback after receiving a message.
			// Run each agent task in its own goroutine!
			go b.handleAgentRun(chatId, contentStr)

			return nil
		}).
		OnP2MessageReadV1(func(ctx context.Context, event *larkim.P2MessageReadV1) error {
			// Message-read events are ignored silently (to keep the logs clean)
			return nil
		})

	return handler
}

// handleAgentRun bridges Feishu and the underlying engine
func (b *FeishuBot) handleAgentRun(chatId string, prompt string) {
	// Create a dedicated Reporter for this chat
	reporter := &FeishuReporter{
		client: b.client,
		chatId: chatId,
	}

	// Each chat keeps its own session (history), keyed by chat ID
	session := engine.GlobalSessionMgr.GetOrCreate(chatId, b.workDir)
	session.Append(schema.Message{Role: schema.RoleUser, Content: prompt})

	// Start the engine!
	err := b.engine.Run(context.Background(), session, reporter)
	if err != nil {
		reporter.sendMsg(fmt.Sprintf("❌ Agent run crashed: %v", err))
	}
}

// ==========================================
// FeishuReporter: formats engine output and sends it to Feishu
// ==========================================
type FeishuReporter struct {
	client *lark.Client
	chatId string
}

// sendMsg wraps the Feishu OpenAPI call that sends a card/text message
func (r *FeishuReporter) sendMsg(text string) {
	// Build the text message content
	textContent := map[string]string{
		"text": text,
	}
	contentBytes, _ := json.Marshal(textContent)
	contentStr := string(contentBytes)

	msgReq := larkim.NewCreateMessageReqBuilder().
		ReceiveIdType(larkim.CreateMessageV1ReceiveIDTypeChatId).
		Body(larkim.NewCreateMessageReqBodyBuilder().
			ReceiveId(r.chatId).
			MsgType(larkim.MsgTypeText).
			Content(contentStr).
			Build()).
		Build()

	_, _ = r.client.Im.Message.Create(context.Background(), msgReq)
}

func (r *FeishuReporter) OnThinking(ctx context.Context) {
	// Send only a lightweight hint to avoid flooding the chat
	r.sendMsg("🤔 The model is thinking...")
}

func (r *FeishuReporter) OnToolCall(ctx context.Context, toolName string, args string) {
	r.sendMsg(fmt.Sprintf("🛠️ **Running tool**: `%s`\nArguments: `%s`", toolName, args))
}

func (r *FeishuReporter) OnToolResult(ctx context.Context, toolName string, result string, isError bool) {
	if isError {
		r.sendMsg(fmt.Sprintf("⚠️ **Tool error** (%s):\n%s", toolName, result))
	} else {
		// On success, report only the status, not the full output
		r.sendMsg(fmt.Sprintf("✅ **Tool succeeded** (%s)", toolName))
	}
}

func (r *FeishuReporter) OnMessage(ctx context.Context, content string) {
	// Send the model's final plain-text answer to the user
	r.sendMsg(content)
}

// Compile-time check: FeishuReporter implements the Reporter interface
var _ engine.Reporter = (*FeishuReporter)(nil)
