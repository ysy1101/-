package handler

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"web-gin-service/grpc_client"
	"web-gin-service/proto"

	"github.com/gin-gonic/gin"
)

func GetUploadSign(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var req proto.GetUploadSignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	req.UserId = userID
	resp, err := grpc_client.Client.GetUploadSign(context.Background(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func UploadResume(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var req proto.UploadResumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	req.UserId = userID
	resp, err := grpc_client.Client.UploadResume(context.Background(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func GetResumeList(c *gin.Context) {
	userID := c.GetInt64("user_id")
	page, pageSize := parsePageParams(c)

	resp, err := grpc_client.Client.GetResumeList(context.Background(), &proto.GetResumeListRequest{
		UserId:   userID,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// UploadResumeFile 服务端代理上传（前端 → web → gRPC → OSS）
func UploadResumeFile(c *gin.Context) {
	userID := c.GetInt64("user_id")
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "未收到文件"})
		return
	}
	defer file.Close()

	fileData, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "读取文件失败"})
		return
	}

	resp, err := grpc_client.Client.UploadResumeFile(context.Background(), &proto.UploadResumeFileRequest{
		UserId:   userID,
		FileName: header.Filename,
		FileData: fileData,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func DeleteResume(c *gin.Context) {
	userID := c.GetInt64("user_id")
	resumeID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "简历ID无效"})
		return
	}
	resp, err := grpc_client.Client.DeleteResume(context.Background(), &proto.DeleteResumeRequest{
		UserId:   userID,
		ResumeId: resumeID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
