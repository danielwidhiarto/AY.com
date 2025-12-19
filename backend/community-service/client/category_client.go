package client

import (
	categorypb "community-service/genproto/category"

	"google.golang.org/grpc"
)

type CategoryClient struct {
	Client categorypb.CategoryServiceClient
}

func NewCategoryClient(conn *grpc.ClientConn) *CategoryClient {
	return &CategoryClient{
		Client: categorypb.NewCategoryServiceClient(conn),
	}
}
