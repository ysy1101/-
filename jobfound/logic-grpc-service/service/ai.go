package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"myproject/config"
	"myproject/database"
	"myproject/model"
	"myproject/proto"
	"strings"
	"sync"
	"time"

	"github.com/cloudwego/eino/schema"

	openai "github.com/cloudwego/eino-ext/components/model/openai"
)

var (
	chatModel     *openai.ChatModel
	chatModelOnce sync.Once
	chatModelErr  error
)

// getChatModel 返回单例 ChatModel（线程安全）
func getChatModel(ctx context.Context) (*openai.ChatModel, error) {
	chatModelOnce.Do(func() {
		cfg := config.Load()
		if cfg.LLMApiKey == "" {
			chatModelErr = fmt.Errorf("LLM_API_KEY未配置")
			return
		}
		chatModel, chatModelErr = openai.NewChatModel(ctx, &openai.ChatModelConfig{
			APIKey:  cfg.LLMApiKey,
			BaseURL: cfg.LLMBaseURL,
			Model:   cfg.LLMModel,
			Timeout: 30 * time.Second,
		})
	})
	return chatModel, chatModelErr
}

// ChatAI AI对话（基于Eino框架）
func (s *RecruitmentService) ChatAI(ctx context.Context, req *proto.ChatAIRequest) (*proto.ChatAIResponse, error) {
	// 1. 验证HR用户存在且角色正确
	var hr model.User
	if err := database.GetDB().First(&hr, req.HrId).Error; err != nil {
		return &proto.ChatAIResponse{Code: 404, Message: "用户不存在"}, nil
	}
	if hr.Role != 1 {
		return &proto.ChatAIResponse{Code: 403, Message: "仅HR可使用AI对话"}, nil
	}

	// 2. 解析用户意图，查询MySQL业务数据
	bizData, err := queryBusinessData(req.HrId, req.Question)
	if err != nil {
		return &proto.ChatAIResponse{Code: 500, Message: "数据查询失败: " + err.Error()}, nil
	}

	// 3. 加载历史对话上下文
	historyMsgs := loadConversationMessages(req.HrId, 10)

	// 4. 拼接业务上下文 + 历史对话 + 用户问题，调用Eino大模型
	answer, err := callLLMWithEino(ctx, historyMsgs, bizData, req.Question)
	if err != nil {
		return &proto.ChatAIResponse{Code: 500, Message: "AI调用失败: " + err.Error()}, nil
	}

	// 5. 保存对话记录（用户提问 + AI回答）
	userMsg := model.AIConversation{HrID: req.HrId, Role: "user", Content: req.Question}
	database.GetDB().Create(&userMsg)
	aiMsg := model.AIConversation{HrID: req.HrId, Role: "assistant", Content: answer}
	database.GetDB().Create(&aiMsg)

	return &proto.ChatAIResponse{Code: 200, Message: "success", Answer: answer}, nil
}

// GetConversationHistory 获取对话历史
func (s *RecruitmentService) GetConversationHistory(ctx context.Context, req *proto.GetConversationHistoryRequest) (*proto.GetConversationHistoryResponse, error) {
	var conversations []model.AIConversation
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 50
	}

	if err := database.GetDB().Where("hr_id = ?", req.HrId).
		Order("created_at ASC").Limit(limit).
		Find(&conversations).Error; err != nil {
		return &proto.GetConversationHistoryResponse{Code: 500, Message: "查询失败: " + err.Error()}, nil
	}

	var messages []*proto.ConversationMessage
	for _, conv := range conversations {
		messages = append(messages, &proto.ConversationMessage{
			Role:      conv.Role,
			Content:   conv.Content,
			CreatedAt: conv.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &proto.GetConversationHistoryResponse{Code: 200, Message: "success", Messages: messages}, nil
}

// loadConversationMessages 加载历史对话为 Eino schema.Message 列表
func loadConversationMessages(hrID int64, limit int) []*schema.Message {
	var conversations []model.AIConversation
	if err := database.GetDB().Where("hr_id = ?", hrID).
		Order("created_at DESC").Limit(limit).
		Find(&conversations).Error; err != nil {
		log.Printf("loadConversation error: %v", err)
		return nil
	}

	if len(conversations) == 0 {
		return nil
	}

	// 反转顺序（时间正序），并构建 user/assistant 交替消息
	var messages []*schema.Message
	for i := len(conversations) - 1; i >= 0; i-- {
		switch conversations[i].Role {
		case "user":
			messages = append(messages, schema.UserMessage(conversations[i].Content))
		case "assistant":
			messages = append(messages, schema.AssistantMessage(conversations[i].Content, nil))
		}
	}
	return messages
}

// queryBusinessData 根据用户问题查询MySQL业务数据
func queryBusinessData(hrID int64, question string) (string, error) {
	question = strings.ToLower(question)
	var result strings.Builder

	// 获取该HR发布的所有岗位
	var jobs []model.Job
	database.GetDB().Where("hr_id = ?", hrID).Find(&jobs)

	if len(jobs) == 0 {
		return "该HR暂未发布任何岗位。", nil
	}

	// 投递总人数
	if strings.Contains(question, "总人数") || strings.Contains(question, "投递人数") || strings.Contains(question, "多少人投递") {
		var jobIDs []int64
		for _, j := range jobs {
			jobIDs = append(jobIDs, j.ID)
		}
		var totalCount int64
		database.GetDB().Model(&model.Delivery{}).Where("job_id IN ?", jobIDs).Count(&totalCount)
		result.WriteString(fmt.Sprintf("您发布的%d个岗位共收到 %d 份投递。\n", len(jobs), totalCount))
	}

	// 单岗位投递统计 / 岗位热度
	if strings.Contains(question, "岗位统计") || strings.Contains(question, "每个岗位") || strings.Contains(question, "热度") || strings.Contains(question, "排名") {
		result.WriteString("各岗位投递统计:\n")
		for _, job := range jobs {
			var count int64
			database.GetDB().Model(&model.Delivery{}).Where("job_id = ?", job.ID).Count(&count)
			status := "在招"
			if job.Status == 2 {
				status = "已下架"
			}
			result.WriteString(fmt.Sprintf("- [%s] %s: %d 人投递\n", status, job.Title, count))
		}
	}

	// 包含岗位名称的具体查询
	for _, job := range jobs {
		if strings.Contains(question, job.Title) || strings.Contains(question, "岗位详情") {
			var count int64
			database.GetDB().Model(&model.Delivery{}).Where("job_id = ?", job.ID).Count(&count)
			result.WriteString(fmt.Sprintf("岗位「%s」详情:\n", job.Title))
			result.WriteString(fmt.Sprintf("- 投递人数: %d\n", count))
			result.WriteString(fmt.Sprintf("- 状态: %s\n", map[int8]string{1: "在招", 2: "已下架"}[job.Status]))
			if job.Description != nil {
				result.WriteString(fmt.Sprintf("- 描述: %s\n", *job.Description))
			}
		}
	}

	// 候选人筛选（按学历、技能等）
	if strings.Contains(question, "候选人") || strings.Contains(question, "筛选") || strings.Contains(question, "学历") || strings.Contains(question, "技能") {
		var jobIDs []int64
		for _, j := range jobs {
			jobIDs = append(jobIDs, j.ID)
		}

		var deliveries []model.Delivery
		database.GetDB().Where("job_id IN ?", jobIDs).Find(&deliveries)

		if len(deliveries) > 0 {
			var userIDs []int64
			for _, d := range deliveries {
				userIDs = append(userIDs, d.UserID)
			}

			var candidates []model.User
			database.GetDB().Where("id IN ?", userIDs).Find(&candidates)

			result.WriteString(fmt.Sprintf("候选人列表（共%d人）:\n", len(candidates)))
			for _, c := range candidates {
				name := c.Username
				if c.RealName != nil && *c.RealName != "" {
					name = *c.RealName
				}
				edu := ""
				if c.Education != nil {
					edu = *c.Education
				}
				school := ""
				if c.School != nil {
					school = *c.School
				}
				skills := ""
				if c.Skills != nil {
					skills = *c.Skills
				}
				result.WriteString(fmt.Sprintf("- %s | 学历: %s | 学校: %s | 技能: %s\n", name, edu, school, skills))
			}
		}
	}

	if result.Len() == 0 {
		// 通用：返回所有岗位汇总数据
		var jobIDs []int64
		for _, j := range jobs {
			jobIDs = append(jobIDs, j.ID)
		}
		var totalCount int64
		database.GetDB().Model(&model.Delivery{}).Where("job_id IN ?", jobIDs).Count(&totalCount)
		result.WriteString(fmt.Sprintf("您共有%d个岗位，总投递%d人。您可以问我: 岗位热度排名、候选人筛选、单岗位统计等。\n", len(jobs), totalCount))

		jobSummary, _ := json.MarshalIndent(jobs, "", "  ")
		result.WriteString("您的岗位数据:\n")
		result.WriteString(string(jobSummary))
	}

	return result.String(), nil
}

// callLLMWithEino 使用Eino框架调用大模型
// ctx 为请求上下文（用于取消传播），historyMsgs 为历史消息列表
func callLLMWithEino(ctx context.Context, historyMsgs []*schema.Message, bizData, question string) (string, error) {
	cfg := config.Load()

	if cfg.LLMApiKey == "" {
		log.Println("[AI] LLM_API_KEY 未配置，使用规则回复模式")
		return generateFallbackResponse(bizData, question), nil
	}

	log.Printf("[AI] 调用大模型: %s / %s", cfg.LLMBaseURL, cfg.LLMModel)

	// 1. 获取单例 ChatModel
	chatModel, err := getChatModel(ctx)
	if err != nil {
		return "", fmt.Errorf("Eino ChatModel不可用: %v", err)
	}

	// 2. 构建系统提示词
	systemPrompt := fmt.Sprintf(`你是一个招聘数据分析助手。请根据以下业务数据回答HR的问题。
只基于提供的数据回答，不要编造信息。用自然、专业的中文回答。

业务数据:
%s`, bizData)

	// 3. 构建消息列表：system prompt + 历史对话(交替user/assistant) + 当前问题
	messages := []*schema.Message{
		schema.SystemMessage(systemPrompt),
	}
	messages = append(messages, historyMsgs...)
	messages = append(messages, schema.UserMessage(question))

	// 4. 调用Eino ChatModel生成回复（使用请求上下文以支持取消）
	resp, err := chatModel.Generate(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("Eino Generate失败: %v", err)
	}

	return resp.Content, nil
}

// generateFallbackResponse 无LLM时基于数据的规则回复
func generateFallbackResponse(bizData, question string) string {
	question = strings.ToLower(question)

	if strings.Contains(question, "总人数") || strings.Contains(question, "多少") {
		return fmt.Sprintf("根据系统数据统计: %s", bizData)
	}
	if strings.Contains(question, "热度") || strings.Contains(question, "排名") {
		return fmt.Sprintf("岗位热度排名如下:\n%s", bizData)
	}
	if strings.Contains(question, "候选人") || strings.Contains(question, "筛选") {
		return fmt.Sprintf("候选人信息如下:\n%s", bizData)
	}

	return fmt.Sprintf("根据您的业务数据:\n%s\n\n如需更智能的分析，请配置LLM_API_KEY后使用。", bizData)
}
