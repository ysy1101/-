package handler

import (
	"context"
	"net/http"
	"strconv"
	"web-gin-service/grpc_client"
	"web-gin-service/proto"

	"github.com/gin-gonic/gin"
)

func CreateJob(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var req proto.CreateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	req.HrId = userID
	resp, err := grpc_client.Client.CreateJob(context.Background(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func UpdateJob(c *gin.Context) {
	userID := c.GetInt64("user_id")
	jobID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "岗位ID无效"})
		return
	}
	var req proto.UpdateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	req.JobId = jobID
	req.HrId = userID
	resp, err := grpc_client.Client.UpdateJob(context.Background(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func DeleteJob(c *gin.Context) {
	userID := c.GetInt64("user_id")
	jobID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "岗位ID无效"})
		return
	}
	resp, err := grpc_client.Client.DeleteJob(context.Background(), &proto.DeleteJobRequest{
		JobId: jobID,
		HrId:  userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// parsePageParams 解析并校验分页参数
func parsePageParams(c *gin.Context) (int32, int32) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	pageSize, err := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	if err != nil || pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return int32(page), int32(pageSize)
}

func GetJobList(c *gin.Context) {
	page, pageSize := parsePageParams(c)
	keyword := c.Query("keyword")

	resp, err := grpc_client.Client.GetJobList(context.Background(), &proto.GetJobListRequest{
		Page:     page,
		PageSize: pageSize,
		Keyword:  keyword,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func GetJobDetail(c *gin.Context) {
	jobID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "岗位ID无效"})
		return
	}
	resp, err := grpc_client.Client.GetJobDetail(context.Background(), &proto.GetJobDetailRequest{JobId: jobID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
