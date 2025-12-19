package main

import (
	pb "category-service/genproto/category"
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *categoryServer) CreateThreadCategory(ctx context.Context, req *pb.CategoryInput) (*pb.CategoryResponse, error) {
	query := `INSERT INTO thread_categories (name, description, created_at) VALUES ($1, $2, $3) RETURNING id`
	var id int
	err := s.DB.Conn.QueryRow(ctx, query, req.Name, req.Description, time.Now()).Scan(&id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Insert failed: %v", err)
	}
	return &pb.CategoryResponse{
		Id:      fmt.Sprint(id),
		Message: "Thread category created",
	}, nil
}

func (s *categoryServer) ListThreadCategories(ctx context.Context, req *emptypb.Empty) (*pb.CategoryList, error) {
	rows, err := s.DB.Conn.Query(ctx, `SELECT id, name, description FROM thread_categories ORDER BY id`)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Query failed: %v", err)
	}
	defer rows.Close()

	var categories []*pb.Category
	for rows.Next() {
		var id int
		var name, desc string
		if err := rows.Scan(&id, &name, &desc); err != nil {
			return nil, status.Errorf(codes.Internal, "Scan failed: %v", err)
		}
		categories = append(categories, &pb.Category{
			Id:          fmt.Sprint(id),
			Name:        name,
			Description: desc,
		})
	}
	return &pb.CategoryList{Categories: categories}, nil
}

func (s *categoryServer) CreateCommunityCategory(ctx context.Context, req *pb.CategoryInput) (*pb.CategoryResponse, error) {
	query := `INSERT INTO community_categories (name, description, created_at) VALUES ($1, $2, $3) RETURNING id`
	var id int
	err := s.DB.Conn.QueryRow(ctx, query, req.Name, req.Description, time.Now()).Scan(&id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Insert failed: %v", err)
	}
	return &pb.CategoryResponse{
		Id:      fmt.Sprint(id),
		Message: "Community category created",
	}, nil
}

func (s *categoryServer) ListCommunityCategories(ctx context.Context, req *emptypb.Empty) (*pb.CategoryList, error) {
	rows, err := s.DB.Conn.Query(ctx, `SELECT id, name, description FROM community_categories ORDER BY id`)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Query failed: %v", err)
	}
	defer rows.Close()

	var categories []*pb.Category
	for rows.Next() {
		var id int
		var name, desc string
		if err := rows.Scan(&id, &name, &desc); err != nil {
			return nil, status.Errorf(codes.Internal, "Scan failed: %v", err)
		}
		categories = append(categories, &pb.Category{
			Id:          fmt.Sprint(id),
			Name:        name,
			Description: desc,
		})
	}
	return &pb.CategoryList{Categories: categories}, nil
}

func (s *categoryServer) UpdateThreadCategory(ctx context.Context, req *pb.UpdateCategoryInput) (*pb.CategoryResponse, error) {
	query := `UPDATE thread_categories SET name = $1, description = $2 WHERE id = $3`
	result, err := s.DB.Conn.Exec(ctx, query, req.Name, req.Description, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Update failed: %v", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return nil, status.Errorf(codes.NotFound, "Thread category not found")
	}

	return &pb.CategoryResponse{
		Id:      req.Id,
		Message: "Thread category updated",
	}, nil
}
func (s *categoryServer) DeleteThreadCategory(ctx context.Context, req *pb.CategoryId) (*pb.CategoryResponse, error) {
	query := `DELETE FROM thread_categories WHERE id = $1`
	result, err := s.DB.Conn.Exec(ctx, query, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Delete failed: %v", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return nil, status.Errorf(codes.NotFound, "Thread category not found")
	}

	return &pb.CategoryResponse{
		Id:      req.Id,
		Message: "Thread category deleted",
	}, nil
}

func (s *categoryServer) UpdateCommunityCategory(ctx context.Context, req *pb.UpdateCategoryInput) (*pb.CategoryResponse, error) {
	query := `UPDATE community_categories SET name = $1, description = $2 WHERE id = $3`
	result, err := s.DB.Conn.Exec(ctx, query, req.Name, req.Description, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Update failed: %v", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return nil, status.Errorf(codes.NotFound, "Community category not found")
	}

	return &pb.CategoryResponse{
		Id:      req.Id,
		Message: "Community category updated",
	}, nil
}

func (s *categoryServer) DeleteCommunityCategory(ctx context.Context, req *pb.CategoryId) (*pb.CategoryResponse, error) {
	query := `DELETE FROM community_categories WHERE id = $1`
	result, err := s.DB.Conn.Exec(ctx, query, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Delete failed: %v", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return nil, status.Errorf(codes.NotFound, "Community category not found")
	}

	return &pb.CategoryResponse{
		Id:      req.Id,
		Message: "Community category deleted",
	}, nil
}
