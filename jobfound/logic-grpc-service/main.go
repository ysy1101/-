package main

import (
	"fmt"
	"log"
	"myproject/config"
	"myproject/database"
	"myproject/proto"
	"myproject/service"
	"net"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func init() {
	// 最先加载 .env，确保后续 config.Load() 能读到环境变量
	if err := godotenv.Load(); err != nil {
		log.Println("未找到 .env 文件，使用系统环境变量")
	}
}

func main() {
	// 加载配置
	cfg := config.Load()
	log.Printf("DB配置: %s:%s@%s:%s/%s", cfg.DBUser, "****", cfg.DBHost, cfg.DBPort, cfg.DBName)

	// 初始化数据库
	if err := database.InitDB(cfg); err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}
	fmt.Println("Database connected!")

	// 创建 gRPC 服务器
	grpcServer := grpc.NewServer(
		grpc.MaxRecvMsgSize(50 * 1024 * 1024), // 50MB
		grpc.MaxSendMsgSize(50 * 1024 * 1024),
	)

	// 注册服务
	recruitmentService := service.NewRecruitmentService()
	proto.RegisterRecruitmentServiceServer(grpcServer, recruitmentService)

	// 监听端口
	lis, err := net.Listen("tcp", cfg.GRPCPort)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	fmt.Printf("gRPC server running on %s\n", cfg.GRPCPort)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
