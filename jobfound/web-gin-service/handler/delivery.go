package handler

import (
	"context"
	"net/http"
	"web-gin-service/grpc_client"
	"web-gin-service/proto"

	"github.com/gin-gonic/gin"
)

func DeliverResume(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var req proto.DeliverResumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	req.UserId = userID
	resp, err := grpc_client.Client.DeliverResume(context.Background(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func GetDeliveryList(c *gin.Context) {
	userID := c.GetInt64("user_id")
	role := getRole(c)
	page, pageSize := parsePageParams(c)

	resp, err := grpc_client.Client.GetDeliveryList(context.Background(), &proto.GetDeliveryListRequest{
		UserId:   userID,
		Role:     role,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
