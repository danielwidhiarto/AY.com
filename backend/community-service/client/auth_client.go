package client

import (
	pb "community-service/genproto/auth" // sesuaikan path kamu
	"context"

	"google.golang.org/grpc"
)

type AuthClient struct {
	Client pb.AuthServiceClient
}

func NewAuthClient(conn *grpc.ClientConn) *AuthClient {
	return &AuthClient{
		Client: pb.NewAuthServiceClient(conn),
	}
}

// Gunakan ini di service
func (a *AuthClient) BatchGetUserDetails(ctx context.Context, userIDs []int64) ([]*pb.UserSummary, error) {
	// NOTE: user_ids di proto kamu int32, jadi perlu convert dari int64
	var ids32 []int32
	for _, id := range userIDs {
		ids32 = append(ids32, int32(id))
	}
	req := &pb.GetUsersByIdRequest{UserIds: ids32}
	resp, err := a.Client.GetUsersById(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.Users, nil
}
