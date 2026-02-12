package gateway

import (
	"go-gacha-service/pb"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// internal/gateway/client.go
var GachaClient pb.PlayerServiceServer

func InitGRPCClient() {
	// 建立连接
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("无法连接 gRPC 服务: %v", err)
	}
	// 注意：这里的 conn 不能 Close，因为它是全局复用的
	GachaClient = pb.NewGachaServiceClient(conn)
}
