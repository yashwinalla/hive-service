package handlers

import (
	"context"

	"github.com/hivemindd/hive-service/internal/hive"
	"github.com/hivemindd/hive-service/pkg/hivegrpc"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPCServer struct {
	hivegrpc.UnimplementedHiveServer
	logger      *zap.Logger
	hiveService *hive.HiveClient
}

func NewGRPCServer(logger *zap.Logger, hiveClient *hive.HiveClient) *GRPCServer {
	return &GRPCServer{logger: logger, hiveService: hiveClient}
}

func (g *GRPCServer) GetHive(ctx context.Context, req *hivegrpc.GetHiveRequest) (*hivegrpc.HiveResponse, error) {
	userInfo, err := g.hiveService.GetHiveGrpc(ctx, req.DocumentID)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &hivegrpc.HiveResponse{
		DocumentID:  userInfo.DocumentID,
		Name:        userInfo.Name,
		Description: userInfo.Description,
	}, nil
}
