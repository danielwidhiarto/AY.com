package handler

import (
	"context"
	"log"

	pb "thread-service/genproto/thread"
	"thread-service/internal/repository"
)

type ThreadHandler struct {
	pb.UnimplementedThreadServiceServer
	Repo *repository.ThreadRepository
}

func NewThreadHandler(repo *repository.ThreadRepository) *ThreadHandler {
	return &ThreadHandler{Repo: repo}
}

func (h *ThreadHandler) ListUserThreads(ctx context.Context, req *pb.UserRequest) (*pb.ThreadList, error) {
	threads, err := h.Repo.GetThreadsByUser(ctx, req.UserId)
	if err != nil {
		log.Println("❌ ListUserThreads error:", err)
		return nil, err
	}
	if threads == nil {
		threads = []*pb.Thread{} // ⬅️ fix di sini
	}
	return &pb.ThreadList{Threads: threads}, nil
}

func (h *ThreadHandler) CreateThread(ctx context.Context, req *pb.CreateThreadRequest) (*pb.Thread, error) {
	thread, err := h.Repo.Create(ctx, req)
	if err != nil {
		log.Println("❌ Failed to create thread:", err)
		return nil, err
	}
	return thread, nil
}

func (h *ThreadHandler) GetThreadById(ctx context.Context, req *pb.GetThreadRequest) (*pb.Thread, error) {
	thread, err := h.Repo.GetByID(ctx, req.Id)
	if err != nil {
		log.Println("❌ Failed to get thread:", err)
		return nil, err
	}
	return thread, nil
}
