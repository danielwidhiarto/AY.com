package service

import (
	"chat-service/genproto/chat"
	"chat-service/internal/event"
	"chat-service/internal/redis"
	"chat-service/internal/repository"
	"context"
	"log"
	"math"
	"time"

	"github.com/google/uuid"
)

type ChatService interface {
	CreateChat(ctx context.Context, req *chat.CreateChatRequest) (*chat.CreateChatResponse, error)
	ListConversations(ctx context.Context, req *chat.ListConversationsRequest) (*chat.ListConversationsResponse, error)
	SendMessage(ctx context.Context, req *chat.SendMessageRequest) (*chat.SendMessageResponse, error)
	GetMessages(ctx context.Context, req *chat.GetMessagesRequest) (*chat.GetMessagesResponse, error)
	UnsendMessage(ctx context.Context, req *chat.UnsendMessageRequest) (*chat.UnsendMessageResponse, error)
	DeleteConversation(ctx context.Context, req *chat.DeleteConversationRequest) (*chat.DeleteConversationResponse, error)
	AddPeopleToChat(ctx context.Context, req *chat.AddPeopleRequest) (*chat.AddPeopleResponse, error)
	RemovePeopleFromChat(ctx context.Context, req *chat.RemovePeopleRequest) (*chat.RemovePeopleResponse, error)
	SearchMessages(ctx context.Context, req *chat.SearchMessagesRequest) (*chat.SearchMessagesResponse, error)
}

type chatService struct {
	repo      repository.ChatRepository
	publisher *event.Publisher
}

func NewChatService(repo repository.ChatRepository, pub *event.Publisher) ChatService {
	return &chatService{repo: repo, publisher: pub}
}

func (s *chatService) ListConversations(ctx context.Context,
	req *chat.ListConversationsRequest) (*chat.ListConversationsResponse, error) {

	items, err := s.repo.ListConversations(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	return &chat.ListConversationsResponse{Conversations: items}, nil
}

func (s *chatService) CreateChat(ctx context.Context,
	req *chat.CreateChatRequest) (*chat.CreateChatResponse, error) {

	id := uuid.New().String()
	chatType := "private"
	if len(req.UserIds) > 2 || req.Name != "" {
		chatType = "group"
	}
	if err := s.repo.CreateChat(ctx, id, chatType, req.Name, req.UserIds, time.Now()); err != nil {
		return nil, err
	}
	return &chat.CreateChatResponse{ChatId: id}, nil
}

func (s *chatService) SendMessage(ctx context.Context,
	req *chat.SendMessageRequest) (*chat.SendMessageResponse, error) {

	id := uuid.New().String()
	now := time.Now()

	if err := s.repo.SaveMessage(ctx, id, req.ChatId, req.SenderId,
		req.Content, req.Type, req.Media, now); err != nil {
		return nil, err
	}

	_ = s.publisher.PublishMessage(map[string]interface{}{
		"message_id": id,
		"chat_id":    req.ChatId,
		"sender_id":  req.SenderId,
		"content":    req.Content,
		"type":       req.Type,
		"media":      req.Media,
		"sent_at":    now.Format(time.RFC3339),
	})
	redis.Rdb.Set(ctx, "unsend:"+id, "1", time.Minute)

	return &chat.SendMessageResponse{MessageId: id, SentAt: now.Format(time.RFC3339)}, nil
}

func (s *chatService) GetMessages(ctx context.Context,
	req *chat.GetMessagesRequest) (*chat.GetMessagesResponse, error) {
	return s.repo.FetchMessages(ctx, req.ChatId, req.Page, req.Limit)
}

func (s *chatService) UnsendMessage(ctx context.Context,
	req *chat.UnsendMessageRequest) (*chat.UnsendMessageResponse, error) {

	if ttl, _ := redis.Rdb.TTL(ctx, "unsend:"+req.MessageId).Result(); ttl <= 0 {
		return &chat.UnsendMessageResponse{Success: false, Message: "Unsend expired"}, nil
	}

	ok, err := s.repo.IsUnsendAllowed(ctx, req.MessageId, req.SenderId)
	if err != nil {
		return nil, err
	}
	if !ok {
		return &chat.UnsendMessageResponse{Success: false, Message: "Unauthorized"}, nil
	}

	if err := s.repo.DeleteMessage(ctx, req.MessageId); err != nil {
		return nil, err
	}
	return &chat.UnsendMessageResponse{Success: true, Message: "Message unsent"}, nil
}

func (s *chatService) DeleteConversation(ctx context.Context,
	req *chat.DeleteConversationRequest) (*chat.DeleteConversationResponse, error) {

	// Panggil repository untuk menghapus percakapan
	err := s.repo.DeleteConversation(ctx, req.ChatId, req.UserId)
	if err != nil {
		return &chat.DeleteConversationResponse{
			Success: false,
			Message: "Failed to delete conversation: " + err.Error(),
		}, nil
	}

	return &chat.DeleteConversationResponse{
		Success: true,
		Message: "Conversation deleted successfully",
	}, nil
}

func (s *chatService) AddPeopleToChat(ctx context.Context,
	req *chat.AddPeopleRequest) (*chat.AddPeopleResponse, error) {

	err := s.repo.AddPeopleToChat(ctx, req.ChatId, req.UserIds)
	if err != nil {
		return &chat.AddPeopleResponse{
			Success: false,
			Message: "Failed to add people to chat: " + err.Error(),
		}, nil
	}
	log.Printf("📥 Adding people to chat: chat_id=%s, user_ids=%v", req.ChatId, req.UserIds)

	return &chat.AddPeopleResponse{
		Success: true,
		Message: "People added to chat successfully",
	}, nil
}

func (s *chatService) RemovePeopleFromChat(ctx context.Context,
	req *chat.RemovePeopleRequest) (*chat.RemovePeopleResponse, error) {

	err := s.repo.RemovePeopleFromChat(ctx, req.ChatId, req.UserIds)
	if err != nil {
		return &chat.RemovePeopleResponse{
			Success: false,
			Message: "Failed to remove people from chat: " + err.Error(),
		}, nil
	}

	return &chat.RemovePeopleResponse{
		Success: true,
		Message: "People removed from chat successfully",
	}, nil
}

func (s *chatService) SearchMessages(ctx context.Context, req *chat.SearchMessagesRequest) (*chat.SearchMessagesResponse, error) {
	// Validasi input
	if req.ChatId == "" || req.Query == "" {
		return &chat.SearchMessagesResponse{
			Messages:   []*chat.Message{},
			TotalCount: 0,
			Page:       req.Page,
			TotalPages: 0,
		}, nil
	}

	// Set default values
	page := req.Page
	if page <= 0 {
		page = 1
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}

	// Panggil repository - pastikan method ini ada di repository interface
	messages, totalCount, err := s.repo.SearchMessages(ctx, req.ChatId, req.Query, page, limit)
	if err != nil {
		return nil, err
	}

	// Convert ke protobuf messages
	var pbMessages []*chat.Message
	for _, msg := range messages {
		pbMsg := &chat.Message{
			Id:       msg.Id,
			ChatId:   msg.ChatId,
			SenderId: msg.SenderId,
			Content:  msg.Content,
			Type:     msg.Type,
			SentAt:   msg.SentAt,
		}

		// Convert media jika ada - pastikan struktur Media sesuai
		if msg.Media != nil {
			for _, media := range msg.Media {
				pbMsg.Media = append(pbMsg.Media, &chat.Media{
					Url:  media.Url,
					Type: media.Type,
				})
			}
		}

		pbMessages = append(pbMessages, pbMsg)
	}

	// Hitung total pages
	totalPages := int32(math.Ceil(float64(totalCount) / float64(limit)))

	return &chat.SearchMessagesResponse{
		Messages:   pbMessages,
		TotalCount: totalCount,
		Page:       page,
		TotalPages: totalPages,
	}, nil
}
