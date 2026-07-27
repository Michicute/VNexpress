package chat

import (
	"context"
	"encoding/json"

	"github.com/Michicute/VNexpress/internal/database/sqlc"
	"github.com/Michicute/VNexpress/internal/llm"
	"github.com/Michicute/VNexpress/internal/tools"
	"github.com/jackc/pgx/v5/pgtype"
)

type Service struct {
	queries *sqlc.Queries
	llm     *llm.OpenAIClient
	tools   *tools.Runner
}

func NewService(queries *sqlc.Queries, llmClient *llm.OpenAIClient, toolRunner *tools.Runner) *Service {
	return &Service{
		queries: queries,
		llm:     llmClient,
		tools:   toolRunner,
	}
}

func (s *Service) CreateSession(ctx context.Context, userID int64, title string) (sqlc.ChatSession, error) {
	if title == "" {
		title = "New chat"
	}

	return s.queries.CreateChatSession(ctx, sqlc.CreateChatSessionParams{
		UserID: userID,
		Title:  title,
	})
}

func (s *Service) ListSessions(ctx context.Context, userID int64) ([]sqlc.ChatSession, error) {
	sessions, err := s.queries.ListChatSessions(ctx, userID)
	if err != nil {
		return nil, err
	}

	if sessions == nil {
		sessions = []sqlc.ChatSession{}
	}

	return sessions, nil
}

func (s *Service) GetSession(ctx context.Context, sessionID int64, userID int64) (sqlc.ChatSession, error) {
	return s.queries.GetChatSession(ctx, sqlc.GetChatSessionParams{
		ID:     sessionID,
		UserID: userID,
	})
}

func (s *Service) AddMessage(ctx context.Context, sessionID int64, role string, content string, toolName string, metadata map[string]any) (sqlc.ChatMessage, error) {
	if metadata == nil {
		metadata = map[string]any{}
	}

	rawMetadata, err := json.Marshal(metadata)
	if err != nil {
		return sqlc.ChatMessage{}, err
	}

	return s.queries.CreateChatMessage(ctx, sqlc.CreateChatMessageParams{
		SessionID:    sessionID,
		Role:         role,
		Content:      content,
		ToolName:     textValue(toolName),
		MetadataJson: rawMetadata,
	})
}

func (s *Service) ListMessages(ctx context.Context, sessionID int64) ([]sqlc.ChatMessage, error) {
	messages, err := s.queries.ListChatMessages(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	if messages == nil {
		messages = []sqlc.ChatMessage{}
	}

	return messages, nil
}

func textValue(value string) pgtype.Text {
	if value == "" {
		return pgtype.Text{}
	}

	return pgtype.Text{
		String: value,
		Valid:  true,
	}
}

func (s *Service) ReplyWithModel(ctx context.Context, sessionID int64, userContent string) (sqlc.ChatMessage, error) {
	messages, err := s.ListMessages(ctx, sessionID)
	if err != nil {
		return sqlc.ChatMessage{}, err
	}

	llmMessages := []llm.ChatMessage{
		{
			Role:    "system",
			Content: "Bạn là chatbot đọc báo VnExpress. Trả lời ngắn gọn bằng tiếng Việt.",
		},
	}

	for _, message := range messages {
		if message.Role == "user" || message.Role == "assistant" {
			llmMessages = append(llmMessages, llm.ChatMessage{
				Role:    message.Role,
				Content: message.Content,
			})
		}
	}

	llmMessages = append(llmMessages, llm.ChatMessage{
		Role:    "user",
		Content: userContent,
	})

	reply, err := s.llm.Chat(ctx, llmMessages)
	if err != nil {
		return sqlc.ChatMessage{}, err
	}

	return s.AddMessage(ctx, sessionID, "assistant", reply, "", nil)
}

func (s *Service) ReplyWithTools(ctx context.Context, sessionID int64) (sqlc.ChatMessage, error) {
	messages, err := s.ListMessages(ctx, sessionID)
	if err != nil {
		return sqlc.ChatMessage{}, err
	}

	llmMessages := []llm.ChatCompletionMessage{
		{
			Role: "system",
			Content: `Bạn là chatbot đọc báo VnExpress.

Quy tắc:
- Khi user muốn đọc tin mới nhất, gọi tool crawl_latest_articles.
- Khi user tìm theo từ khóa, gọi tool search_articles.
- Khi user muốn đọc/chọn một bài cụ thể bằng ID, gọi tool get_article_content.
- Khi trả danh sách bài, luôn hiển thị article ID rõ ràng theo format: [ID: 123] Tiêu đề.
- Không bịa bài báo. Chỉ dùng dữ liệu từ tool.
- Trả lời bằng tiếng Việt, ngắn gọn, dễ đọc.
- Khi get_article_content trả về readUrl, hãy đưa link local đó cho user để mở đọc.`,
		},
	}

	for _, message := range messages {
		if message.Role == "user" || message.Role == "assistant" {
			llmMessages = append(llmMessages, llm.ChatCompletionMessage{
				Role:    message.Role,
				Content: message.Content,
			})
		}
	}

	firstReply, err := s.llm.ChatWithTools(ctx, llmMessages, tools.OpenAITools())
	if err != nil {
		return sqlc.ChatMessage{}, err
	}

	if len(firstReply.ToolCalls) == 0 {
		return s.AddMessage(ctx, sessionID, "assistant", firstReply.Content, "", nil)
	}

	llmMessages = append(llmMessages, firstReply)

	for _, toolCall := range firstReply.ToolCalls {
		result, err := s.tools.Run(ctx, toolCall.Function.Name, toolCall.Function.Arguments)
		if err != nil {
			return sqlc.ChatMessage{}, err
		}

		rawResult, err := json.Marshal(result)
		if err != nil {
			return sqlc.ChatMessage{}, err
		}

		_, err = s.AddMessage(
			ctx,
			sessionID,
			"tool",
			string(rawResult),
			toolCall.Function.Name,
			map[string]any{
				"toolCallId": toolCall.ID,
			},
		)
		if err != nil {
			return sqlc.ChatMessage{}, err
		}

		llmMessages = append(llmMessages, llm.ChatCompletionMessage{
			Role:       "tool",
			ToolCallID: toolCall.ID,
			Name:       toolCall.Function.Name,
			Content:    string(rawResult),
		})
	}

	finalReply, err := s.llm.ChatWithTools(ctx, llmMessages, nil)
	if err != nil {
		return sqlc.ChatMessage{}, err
	}

	return s.AddMessage(ctx, sessionID, "assistant", finalReply.Content, "", nil)
}

func (s *Service) DeleteSession(ctx context.Context, sessionID int64, userID int64) error {
	return s.queries.DeleteChatSession(ctx, sqlc.DeleteChatSessionParams{
		ID:     sessionID,
		UserID: userID,
	})
}

func (s *Service) UpdateSessionTitle(ctx context.Context, sessionID int64, userID int64, title string) error {
	return s.queries.UpdateChatSessionTitle(ctx, sqlc.UpdateChatSessionTitleParams{
		ID:     sessionID,
		UserID: userID,
		Title:  title,
	})
}
