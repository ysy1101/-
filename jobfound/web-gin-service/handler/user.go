package handler

import (
	"context"
	"net/http"
	"web-gin-service/grpc_client"
	"web-gin-service/proto"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {
	var req proto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	resp, err := grpc_client.Client.Register(context.Background(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func Login(c *gin.Context) {
	var req proto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	resp, err := grpc_client.Client.Login(context.Background(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func GetUserInfo(c *gin.Context) {
	userID := c.GetInt64("user_id")
	resp, err := grpc_client.Client.GetUserInfo(context.Background(), &proto.GetUserInfoRequest{UserId: userID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func UpdateUserInfo(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var req proto.UpdateUserInfoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	req.UserId = userID
	resp, err := grpc_client.Client.UpdateUserInfo(context.Background(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// getUserID 辅助函数：从context获取user_id（仅从JWT解析结果获取）
func getUserID(c *gin.Context) int64 {
	id, _ := c.Get("user_id")
	if uid, ok := id.(int64); ok {
		return uid
	}
	return 0
}

// getRole 辅助函数：从context获取role
func getRole(c *gin.Context) int32 {
	role, _ := c.Get("role")
	if r, ok := role.(int32); ok {
		return r
	}
	return 0
}
