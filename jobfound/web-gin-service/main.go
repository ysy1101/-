package main

import (
	"log"
	"web-gin-service/config"
	"web-gin-service/grpc_client"
	"web-gin-service/handler"
	"web-gin-service/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化gRPC客户端连接
	if err := grpc_client.Init(); err != nil {
		log.Fatalf("Failed to connect gRPC server: %v", err)
	}
	defer grpc_client.Close()

	// 创建Gin引擎
	r := gin.Default()

	// 全局跨域中间件
	r.Use(middleware.CORSMiddleware())

	// ====== 公开路由（无需JWT） ======
	api := r.Group("/api")
	{
		api.POST("/register", handler.Register)
		api.POST("/login", handler.Login)
		api.GET("/jobs", handler.GetJobList)
		api.GET("/jobs/:id", handler.GetJobDetail)
	}

	// ====== 需要JWT认证的路由 ======
	auth := api.Group("")
	auth.Use(middleware.JWTAuthMiddleware())
	{
		// 用户信息
		auth.GET("/user/info", handler.GetUserInfo)
		auth.PUT("/user/info", handler.UpdateUserInfo)

		// 岗位管理（HR）
		auth.POST("/jobs", handler.CreateJob)
		auth.PUT("/jobs/:id", handler.UpdateJob)
		auth.DELETE("/jobs/:id", handler.DeleteJob)

		// 投递管理
		auth.POST("/deliver", handler.DeliverResume)
		auth.GET("/deliveries", handler.GetDeliveryList)

		// 简历管理
		auth.POST("/resume/upload", handler.UploadResumeFile)
		auth.POST("/resume/upload-sign", handler.GetUploadSign)
		auth.POST("/resume/save", handler.UploadResume)
		auth.GET("/resumes", handler.GetResumeList)
		auth.DELETE("/resumes/:id", handler.DeleteResume)

		// AI对话（HR）
		auth.POST("/ai/chat", handler.ChatAI)
		auth.GET("/ai/history", handler.GetConversationHistory)
	}

	// 启动服务
	log.Printf("Web-gin-service running on %s", cfg.ServerPort)
	if err := r.Run(cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
