package main

import (
	"fmt"
	"go-gacha-service/global"
	"go-gacha-service/initialize"
	"go-gacha-service/internal/handler"
	"go-gacha-service/internal/service"
	"go-gacha-service/pb"
	"net"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func main() {

	initialize.InitConfig()
	initialize.InitLogger()
	initialize.InitMongo()
	initialize.InitRedis()

	playerService := &service.PlayerService{}
	gameHandler := &handler.GameHandler{Service: playerService}

	lis, _ := net.Listen("tcp", fmt.Sprintf(":%d", viper.GetInt("server.port")))
	grpcServer := grpc.NewServer()

	// 注册我们写好的 service
	userSvc := service.NewPlayerService(global.MongoClient, global.Redis)
	pb.RegisterPlayerServiceServer(grpcServer, userSvc)

	// 2. 在后台协程启动 gRPC
	go func() {
		global.Log.Info("gRPC 服务启动在 :50051")
		if err := grpcServer.Serve(lis); err != nil {
			global.Log.Fatal("gRPC 启动失败", zap.Error(err))
		}
	}()

	r := gin.Default()
	api := r.Group("/api")
	{
		// POST /api/gacha
		api.POST("/gacha", gameHandler.Gacha)
		api.POST("/login", gameHandler.Login)
		api.GET("/profile", gameHandler.GetProfile)
	}

	addr := fmt.Sprintf(":%d", global.ServerConfigObj.Server.Port)
	global.Log.Info("服务器启动成功", zap.String("addr", addr))

	if err := r.Run(addr); err != nil {
		global.Log.Fatal("启动失败", zap.Error(err))
	}
}
