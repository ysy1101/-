package handler

import (
	"context"
	"net/http"
	"strconv"
	"web-gin-service/grpc_client"
	"web-gin-service/proto"

	"github.com/gin-gonic/gin"
)

func ChatAI(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var req proto.ChatAIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	req.HrId = userID
	resp, err := grpc_client.Client.ChatAI(context.Background(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func GetConversationHistory(c *gin.Context) {
	userID := c.GetInt64("user_id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	resp, err := grpc_client.Client.GetConversationHistory(context.Background(), &proto.GetConversationHistoryRequest{
		HrId:  userID,
		Limit: int32(limit),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
