package utils

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"myproject/config"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

var (
	ossClient   *oss.Client
	ossInitOnce sync.Once
	ossInitErr  error
)

// initOSSOnce 使用 sync.Once 保证线程安全的单次初始化
func initOSSOnce() error {
	ossInitOnce.Do(func() {
		cfg := config.Load()

		if cfg.OSSEndpoint == "" || cfg.OSSAccessKey == "" || cfg.OSSSecretKey == "" || cfg.OSSBucket == "" {
			ossInitErr = fmt.Errorf("OSS配置不完整，请检查环境变量")
			return
		}

		client, err := oss.New(cfg.OSSEndpoint, cfg.OSSAccessKey, cfg.OSSSecretKey)
		if err != nil {
			ossInitErr = fmt.Errorf("初始化OSS失败: %v", err)
			return
		}
		ossClient = client
	})
	return ossInitErr
}

// GetBucket 获取Bucket实例（线程安全）
func GetBucket() (*oss.Bucket, error) {
	if err := initOSSOnce(); err != nil {
		return nil, err
	}

	cfg := config.Load()
	return ossClient.Bucket(cfg.OSSBucket)
}

// GenerateUploadSignURL 生成上传签名URL
func GenerateUploadSignURL(objectKey string, expireSeconds int64) (string, error) {
	bucket, err := GetBucket()
	if err != nil {
		return "", err
	}

	signedURL, err := bucket.SignURL(objectKey, oss.HTTPPut, expireSeconds)
	if err != nil {
		return "", fmt.Errorf("生成签名URL失败: %v", err)
	}

	return signedURL, nil
}

// GenerateDownloadSignURL 生成下载签名URL
func GenerateDownloadSignURL(objectKey string, expireSeconds int64) (string, error) {
	bucket, err := GetBucket()
	if err != nil {
		return "", err
	}

	signedURL, err := bucket.SignURL(objectKey, oss.HTTPGet, expireSeconds)
	if err != nil {
		return "", fmt.Errorf("生成下载签名URL失败: %v", err)
	}

	return signedURL, nil
}

// UploadFile 服务端直传文件内容到 OSS
func UploadFile(objectKey string, data []byte) error {
	bucket, err := GetBucket()
	if err != nil {
		return err
	}
	return bucket.PutObject(objectKey, bytes.NewReader(data))
}

// ValidateFileType 校验文件类型（只允许PDF/DOC/DOCX）
func ValidateFileType(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	allowed := []string{".pdf", ".doc", ".docx"}
	for _, a := range allowed {
		if ext == a {
			return true
		}
	}
	return false
}

// GenerateObjectKey 生成OSS存储路径
// 格式: resumes/{userID}/{timestamp}_{userID}_{originalFilename}
func GenerateObjectKey(userID int64, originalFilename string) string {
	ext := filepath.Ext(originalFilename)
	timestamp := time.Now().Unix()
	return fmt.Sprintf("resumes/%d/%d_%d%s", userID, userID, timestamp, ext)
}
