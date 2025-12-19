package delivery

import (
	"chat-service/genproto/chat"
	"chat-service/internal/service"
	"context"
)

type ChatHandler struct {
	chat.UnimplementedChatServiceServer
	svc service.ChatService
}

func NewChatHandler(s service.ChatService) *ChatHandler {
	return &ChatHandler{svc: s}
}

func (h *ChatHandler) CreateChat(ctx context.Context,
	req *chat.CreateChatRequest) (*chat.CreateChatResponse, error) {
	return h.svc.CreateChat(ctx, req)
}

func (h *ChatHandler) ListConversations(ctx context.Context,
	req *chat.ListConversationsRequest) (*chat.ListConversationsResponse, error) {
	return h.svc.ListConversations(ctx, req)
}

func (h *ChatHandler) SendMessage(ctx context.Context,
	req *chat.SendMessageRequest) (*chat.SendMessageResponse, error) {
	return h.svc.SendMessage(ctx, req)
}

func (h *ChatHandler) GetMessages(ctx context.Context,
	req *chat.GetMessagesRequest) (*chat.GetMessagesResponse, error) {
	return h.svc.GetMessages(ctx, req)
}

func (h *ChatHandler) UnsendMessage(ctx context.Context,
	req *chat.UnsendMessageRequest) (*chat.UnsendMessageResponse, error) {
	return h.svc.UnsendMessage(ctx, req)
}
func (h *ChatHandler) DeleteConversation(ctx context.Context,
	req *chat.DeleteConversationRequest) (*chat.DeleteConversationResponse, error) {
	return h.svc.DeleteConversation(ctx, req)
}

func (h *ChatHandler) AddPeopleToChat(ctx context.Context,
	req *chat.AddPeopleRequest) (*chat.AddPeopleResponse, error) {
	return h.svc.AddPeopleToChat(ctx, req)
}

func (h *ChatHandler) RemovePeopleFromChat(ctx context.Context,
	req *chat.RemovePeopleRequest) (*chat.RemovePeopleResponse, error) {
	return h.svc.RemovePeopleFromChat(ctx, req)
}

func (h *ChatHandler) SearchMessages(ctx context.Context,
	req *chat.SearchMessagesRequest) (*chat.SearchMessagesResponse, error) {
	return h.svc.SearchMessages(ctx, req)
}
