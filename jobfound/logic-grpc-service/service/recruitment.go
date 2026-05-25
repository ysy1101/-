package service

import (
	"context"
	"myproject/database"
	"myproject/model"
	"myproject/proto"
	"myproject/utils"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type RecruitmentService struct {
	proto.UnimplementedRecruitmentServiceServer
}

func NewRecruitmentService() *RecruitmentService {
	return &RecruitmentService{}
}

// 用户注册
func (s *RecruitmentService) Register(ctx context.Context, req *proto.RegisterRequest) (*proto.RegisterResponse, error) {
	// 1. 检查用户名是否已存在
	var existingUser model.User
	result := database.GetDB().Where("username = ?", req.Username).First(&existingUser)
	if result.Error == nil {
		return &proto.RegisterResponse{
			Code:    400,
			Message: "用户名已存在",
		}, nil
	}

	// 2. 密码加密（使用 bcrypt）
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return &proto.RegisterResponse{
			Code:    500,
			Message: "密码加密失败",
		}, nil
	}

	// 3. 创建用户对象
	user := model.User{
		Username: req.Username,
		Password: string(hashedPassword),
		Role:     int8(req.Role),
	}

	// 可选字段：如果传了手机号和邮箱就赋值
	if req.Phone != "" {
		user.Phone = &req.Phone
	}
	if req.Email != "" {
		user.Email = &req.Email
	}

	// 4. 存入数据库
	if err := database.GetDB().Create(&user).Error; err != nil {
		return &proto.RegisterResponse{
			Code:    500,
			Message: "注册失败: " + err.Error(),
		}, nil
	}

	// 5. 返回成功
	return &proto.RegisterResponse{
		Code:    200,
		Message: "注册成功",
		UserId:  user.ID,
	}, nil
}
func (s *RecruitmentService) Login(ctx context.Context, req *proto.LoginRequest) (*proto.LoginResponse, error) {
	// 1. 根据用户名查用户
	var user model.User
	result := database.GetDB().Where("username = ?", req.Username).First(&user)
	if result.Error != nil {
		return &proto.LoginResponse{
			Code:    401,
			Message: "用户名或密码错误",
		}, nil
	}

	// 2. 对比密码
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return &proto.LoginResponse{
			Code:    401,
			Message: "用户名或密码错误",
		}, nil
	}

	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		return &proto.LoginResponse{
			Code:    500,
			Message: "生成token失败",
		}, nil
	}

	// 4. 返回成功
	return &proto.LoginResponse{
		Code:    200,
		Message: "登录成功",
		Token:   token,
		UserId:  user.ID,
		Role:    int32(user.Role),
	}, nil
}

func (s *RecruitmentService) CreateJob(ctx context.Context, req *proto.CreateJobRequest) (*proto.CreateJobResponse, error) {
	// 1. 验证 HR 是否存在
	var hr model.User
	if err := database.GetDB().First(&hr, req.HrId).Error; err != nil {
		return &proto.CreateJobResponse{
			Code:    400,
			Message: "HR用户不存在",
		}, nil
	}

	// 2. 检查角色是否是 HR
	if hr.Role != 1 {
		return &proto.CreateJobResponse{
			Code:    403,
			Message: "只有HR可以发布岗位",
		}, nil
	}

	// 3. 创建岗位
	job := model.Job{
		HrID:         req.HrId,
		Title:        req.Title,
		Description:  &req.Description,
		Requirements: &req.Requirements,
		Location:     &req.Location,
		SalaryMin:    &req.SalaryMin,
		SalaryMax:    &req.SalaryMax,
		Status:       1, // 默认在招
	}

	if err := database.GetDB().Create(&job).Error; err != nil {
		return &proto.CreateJobResponse{
			Code:    500,
			Message: "创建岗位失败: " + err.Error(),
		}, nil
	}

	return &proto.CreateJobResponse{
		Code:    200,
		Message: "创建成功",
		JobId:   job.ID,
	}, nil
}

func (s *RecruitmentService) UpdateJob(ctx context.Context, req *proto.UpdateJobRequest) (*proto.UpdateJobResponse, error) {
	// 1. 查询岗位是否存在
	var job model.Job
	if err := database.GetDB().First(&job, req.JobId).Error; err != nil {
		return &proto.UpdateJobResponse{
			Code:    404,
			Message: "岗位不存在",
		}, nil
	}

	// 2. 权限校验：只能修改自己发布的岗位
	if job.HrID != req.HrId {
		return &proto.UpdateJobResponse{
			Code:    403,
			Message: "无权修改此岗位",
		}, nil
	}

	// 3. 更新字段（只更新传入了的字段）
	if req.Title != "" {
		job.Title = req.Title
	}
	if req.Description != "" {
		job.Description = &req.Description
	}
	if req.Requirements != "" {
		job.Requirements = &req.Requirements
	}
	if req.Location != "" {
		job.Location = &req.Location
	}
	if req.SalaryMin != 0 {
		job.SalaryMin = &req.SalaryMin
	}
	if req.SalaryMax != 0 {
		job.SalaryMax = &req.SalaryMax
	}
	if req.Status != 0 {
		job.Status = int8(req.Status)
	}

	if err := database.GetDB().Save(&job).Error; err != nil {
		return &proto.UpdateJobResponse{
			Code:    500,
			Message: "更新失败: " + err.Error(),
		}, nil
	}

	return &proto.UpdateJobResponse{
		Code:    200,
		Message: "更新成功",
	}, nil
}

func (s *RecruitmentService) DeleteJob(ctx context.Context, req *proto.DeleteJobRequest) (*proto.DeleteJobResponse, error) {
	// 1. 查询岗位
	var job model.Job
	if err := database.GetDB().First(&job, req.JobId).Error; err != nil {
		return &proto.DeleteJobResponse{
			Code:    404,
			Message: "岗位不存在",
		}, nil
	}

	// 2. 权限校验
	if job.HrID != req.HrId {
		return &proto.DeleteJobResponse{
			Code:    403,
			Message: "无权下架此岗位",
		}, nil
	}

	// 3. 下架（状态改为 2）
	job.Status = 2
	if err := database.GetDB().Save(&job).Error; err != nil {
		return &proto.DeleteJobResponse{
			Code:    500,
			Message: "下架失败: " + err.Error(),
		}, nil
	}

	return &proto.DeleteJobResponse{
		Code:    200,
		Message: "下架成功",
	}, nil
}

func (s *RecruitmentService) GetJobList(ctx context.Context, req *proto.GetJobListRequest) (*proto.GetJobListResponse, error) {
	var jobs []model.Job
	var total int64

	// 构建查询
	query := database.GetDB().Model(&model.Job{}).Where("status = ?", 1) // 只查在招的

	// 关键词搜索
	if req.Keyword != "" {
		query = query.Where("title LIKE ?", "%"+req.Keyword+"%")
	}

	// 获取总数
	query.Count(&total)

	// 分页
	offset := (req.Page - 1) * req.PageSize
	if err := query.Offset(int(offset)).Limit(int(req.PageSize)).Find(&jobs).Error; err != nil {
		return &proto.GetJobListResponse{
			Code:    500,
			Message: "查询失败: " + err.Error(),
		}, nil
	}

	// 转换为 proto 格式
	var jobInfos []*proto.JobInfo
	for _, job := range jobs {
		// 查询发布人姓名
		var hr model.User
		database.GetDB().First(&hr, job.HrID)
		hrName := ""
		if hr.RealName != nil {
			hrName = *hr.RealName
		} else {
			hrName = hr.Username
		}

		jobInfos = append(jobInfos, &proto.JobInfo{
			Id:           job.ID,
			HrId:         job.HrID,
			HrName:       hrName,
			Title:        job.Title,
			Description:  getStringValue(job.Description),
			Requirements: getStringValue(job.Requirements),
			Location:     getStringValue(job.Location),
			SalaryMin:    getInt32Value(job.SalaryMin),
			SalaryMax:    getInt32Value(job.SalaryMax),
			Status:       int32(job.Status),
			CreatedAt:    job.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:    job.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &proto.GetJobListResponse{
		Code:    200,
		Message: "success",
		Jobs:    jobInfos,
		Total:   int32(total),
	}, nil
}

// 辅助函数：处理指针类型的 string
func getStringValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// 辅助函数：处理指针类型的 int32
func getInt32Value(i *int32) int32 {
	if i == nil {
		return 0
	}
	return *i
}

func (s *RecruitmentService) GetJobDetail(ctx context.Context, req *proto.GetJobDetailRequest) (*proto.GetJobDetailResponse, error) {
	var job model.Job
	if err := database.GetDB().First(&job, req.JobId).Error; err != nil {
		return &proto.GetJobDetailResponse{
			Code:    404,
			Message: "岗位不存在",
		}, nil
	}

	// 查询发布人姓名
	var hr model.User
	database.GetDB().First(&hr, job.HrID)
	hrName := ""
	if hr.RealName != nil {
		hrName = *hr.RealName
	} else {
		hrName = hr.Username
	}

	return &proto.GetJobDetailResponse{
		Code:    200,
		Message: "success",
		Job: &proto.JobInfo{
			Id:           job.ID,
			HrId:         job.HrID,
			HrName:       hrName,
			Title:        job.Title,
			Description:  getStringValue(job.Description),
			Requirements: getStringValue(job.Requirements),
			Location:     getStringValue(job.Location),
			SalaryMin:    getInt32Value(job.SalaryMin),
			SalaryMax:    getInt32Value(job.SalaryMax),
			Status:       int32(job.Status),
			CreatedAt:    job.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:    job.UpdatedAt.Format("2006-01-02 15:04:05"),
		},
	}, nil
}

func (s *RecruitmentService) GetUserInfo(ctx context.Context, req *proto.GetUserInfoRequest) (*proto.GetUserInfoResponse, error) {
	var user model.User
	if err := database.GetDB().First(&user, req.UserId).Error; err != nil {
		return &proto.GetUserInfoResponse{
			Code:    404,
			Message: "用户不存在",
		}, nil
	}

	// 构建返回的用户信息
	userInfo := &proto.UserInfo{
		Id:         user.ID,
		Username:   user.Username,
		Role:       int32(user.Role),
		Email:      getStringValue(user.Email),
		Phone:      getStringValue(user.Phone),
		RealName:   getStringValue(user.RealName),
		Education:  getStringValue(user.Education),
		School:     getStringValue(user.School),
		Experience: getStringValue(user.Experience),
		Skills:     getStringValue(user.Skills),
		CreatedAt:  user.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	return &proto.GetUserInfoResponse{
		Code:    200,
		Message: "success",
		User:    userInfo,
	}, nil
}

func (s *RecruitmentService) UpdateUserInfo(ctx context.Context, req *proto.UpdateUserInfoRequest) (*proto.UpdateUserInfoResponse, error) {
	var user model.User
	if err := database.GetDB().First(&user, req.UserId).Error; err != nil {
		return &proto.UpdateUserInfoResponse{
			Code:    404,
			Message: "用户不存在",
		}, nil
	}

	// 只更新传入了的字段
	if req.Phone != "" {
		user.Phone = &req.Phone
	}
	if req.RealName != "" {
		user.RealName = &req.RealName
	}
	if req.Education != "" {
		user.Education = &req.Education
	}
	if req.School != "" {
		user.School = &req.School
	}
	if req.Experience != "" {
		user.Experience = &req.Experience
	}
	if req.Skills != "" {
		user.Skills = &req.Skills
	}

	if err := database.GetDB().Save(&user).Error; err != nil {
		return &proto.UpdateUserInfoResponse{
			Code:    500,
			Message: "更新失败: " + err.Error(),
		}, nil
	}

	return &proto.UpdateUserInfoResponse{
		Code:    200,
		Message: "更新成功",
	}, nil
}

func (s *RecruitmentService) DeliverResume(ctx context.Context, req *proto.DeliverResumeRequest) (*proto.DeliverResumeResponse, error) {
	// 1. 检查用户是否存在
	var user model.User
	if err := database.GetDB().First(&user, req.UserId).Error; err != nil {
		return &proto.DeliverResumeResponse{
			Code:    404,
			Message: "用户不存在",
		}, nil
	}

	// 2. 检查用户角色必须是候选人
	if user.Role != 2 {
		return &proto.DeliverResumeResponse{
			Code:    403,
			Message: "只有候选人可以投递",
		}, nil
	}

	// 3. 检查岗位是否存在且在招
	var job model.Job
	if err := database.GetDB().First(&job, req.JobId).Error; err != nil {
		return &proto.DeliverResumeResponse{
			Code:    404,
			Message: "岗位不存在",
		}, nil
	}
	if job.Status != 1 {
		return &proto.DeliverResumeResponse{
			Code:    400,
			Message: "岗位已下架，无法投递",
		}, nil
	}

	// 4. 检查简历是否存在
	var resume model.Resume
	if err := database.GetDB().First(&resume, req.ResumeId).Error; err != nil {
		return &proto.DeliverResumeResponse{
			Code:    404,
			Message: "简历不存在",
		}, nil
	}

	// 5. 检查简历是否属于该用户
	if resume.UserID != req.UserId {
		return &proto.DeliverResumeResponse{
			Code:    403,
			Message: "无权使用此简历",
		}, nil
	}

	// 6. 检查是否已经投递过（防止重复投递）
	var existingDelivery model.Delivery
	result := database.GetDB().Where("user_id = ? AND job_id = ?", req.UserId, req.JobId).First(&existingDelivery)
	if result.Error == nil {
		return &proto.DeliverResumeResponse{
			Code:    400,
			Message: "您已经投递过此岗位",
		}, nil
	}

	// 7. 创建投递记录
	delivery := model.Delivery{
		UserID:   req.UserId,
		JobID:    req.JobId,
		ResumeID: req.ResumeId,
		Status:   1, // 默认状态：已投递
	}

	if err := database.GetDB().Create(&delivery).Error; err != nil {
		return &proto.DeliverResumeResponse{
			Code:    500,
			Message: "投递失败: " + err.Error(),
		}, nil
	}

	return &proto.DeliverResumeResponse{
		Code:       200,
		Message:    "投递成功",
		DeliveryId: delivery.ID,
	}, nil
}

func (s *RecruitmentService) GetDeliveryList(ctx context.Context, req *proto.GetDeliveryListRequest) (*proto.GetDeliveryListResponse, error) {
	var deliveries []model.Delivery
	var total int64

	query := database.GetDB().Model(&model.Delivery{})

	// 根据角色决定查询逻辑
	if req.Role == 1 {
		// HR：查看自己岗位收到的投递
		// 先查出自己发布的岗位ID
		var jobIDs []int64
		database.GetDB().Model(&model.Job{}).Where("hr_id = ?", req.UserId).Pluck("id", &jobIDs)

		if len(jobIDs) == 0 {
			return &proto.GetDeliveryListResponse{
				Code:       200,
				Message:    "success",
				Deliveries: []*proto.DeliveryInfo{},
				Total:      0,
			}, nil
		}
		query = query.Where("job_id IN ?", jobIDs)
	} else {
		// 候选人：查看自己的投递记录
		query = query.Where("user_id = ?", req.UserId)
	}

	// 获取总数
	query.Count(&total)

	// 分页
	offset := (req.Page - 1) * req.PageSize
	if err := query.Offset(int(offset)).Limit(int(req.PageSize)).Find(&deliveries).Error; err != nil {
		return &proto.GetDeliveryListResponse{
			Code:    500,
			Message: "查询失败: " + err.Error(),
		}, nil
	}

	// 转换为 proto 格式
	var deliveryInfos []*proto.DeliveryInfo
	for _, delivery := range deliveries {
		// 查询岗位信息
		var job model.Job
		database.GetDB().First(&job, delivery.JobID)

		// 查询候选人信息
		var candidate model.User
		database.GetDB().First(&candidate, delivery.UserID)

		// 查询简历并生成OSS下载签名URL
		var resume model.Resume
		database.GetDB().First(&resume, delivery.ResumeID)
		resumeURL := resume.FileName
		if resume.FilePath != "" {
			if downloadURL, err := utils.GenerateDownloadSignURL(resume.FilePath, 1800); err == nil {
				resumeURL = downloadURL
			}
		}

		deliveryInfos = append(deliveryInfos, &proto.DeliveryInfo{
			Id:             delivery.ID,
			JobId:          job.ID,
			JobTitle:       job.Title,
			CandidateId:    candidate.ID,
			CandidateName:  getStringValue(candidate.RealName),
			CandidatePhone: getStringValue(candidate.Phone),
			ResumeUrl:      resumeURL,
			Status:         int32(delivery.Status),
			CreatedAt:      delivery.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &proto.GetDeliveryListResponse{
		Code:       200,
		Message:    "success",
		Deliveries: deliveryInfos,
		Total:      int32(total),
	}, nil
}

// GetUploadSign 获取OSS上传签名URL
func (s *RecruitmentService) GetUploadSign(ctx context.Context, req *proto.GetUploadSignRequest) (*proto.GetUploadSignResponse, error) {
	// 1. 验证用户存在
	var user model.User
	if err := database.GetDB().First(&user, req.UserId).Error; err != nil {
		return &proto.GetUploadSignResponse{
			Code:    404,
			Message: "用户不存在",
		}, nil
	}

	// 2. 验证用户角色（只有候选人可以上传简历）
	if user.Role != 2 {
		return &proto.GetUploadSignResponse{
			Code:    403,
			Message: "只有候选人可以上传简历",
		}, nil
	}

	// 3. 校验文件类型
	if !utils.ValidateFileType(req.Filename) {
		return &proto.GetUploadSignResponse{
			Code:    400,
			Message: "不支持的文件类型，请上传 PDF、DOC 或 DOCX 格式",
		}, nil
	}

	// 4. 生成OSS存储路径
	objectKey := utils.GenerateObjectKey(req.UserId, req.Filename)

	// 5. 生成签名URL（5分钟有效期）
	uploadURL, err := utils.GenerateUploadSignURL(objectKey, 300)
	if err != nil {
		return &proto.GetUploadSignResponse{
			Code:    500,
			Message: "生成上传链接失败: " + err.Error(),
		}, nil
	}

	// 6. 返回签名URL和存储路径
	return &proto.GetUploadSignResponse{
		Code:      200,
		Message:   "success",
		UploadUrl: uploadURL,
		ObjectKey: objectKey,
	}, nil
}

// UploadResume 保存简历记录（前端上传到OSS后调用此接口）
func (s *RecruitmentService) UploadResume(ctx context.Context, req *proto.UploadResumeRequest) (*proto.UploadResumeResponse, error) {
	// 1. 验证用户是候选人
	var user model.User
	if err := database.GetDB().First(&user, req.UserId).Error; err != nil {
		return &proto.UploadResumeResponse{
			Code:    404,
			Message: "用户不存在",
		}, nil
	}
	if user.Role != 2 {
		return &proto.UploadResumeResponse{
			Code:    403,
			Message: "只有候选人可以上传简历",
		}, nil
	}

	// 2. 创建简历记录
	resume := model.Resume{
		UserID:     req.UserId,
		FileName:   req.FileName,
		FilePath:   req.ObjectKey, // OSS存储路径
		FileSize:   &req.FileSize,
		FileType:   &req.FileType,
		UploadedAt: time.Now(),
	}

	if err := database.GetDB().Create(&resume).Error; err != nil {
		return &proto.UploadResumeResponse{
			Code:    500,
			Message: "保存失败: " + err.Error(),
		}, nil
	}

	return &proto.UploadResumeResponse{
		Code:     200,
		Message:  "上传成功",
		ResumeId: resume.ID,
		FilePath: resume.FilePath,
	}, nil
}

// UploadResumeFile 服务端代理上传简历到 OSS
func (s *RecruitmentService) UploadResumeFile(ctx context.Context, req *proto.UploadResumeFileRequest) (*proto.UploadResumeFileResponse, error) {
	var user model.User
	if err := database.GetDB().First(&user, req.UserId).Error; err != nil {
		return &proto.UploadResumeFileResponse{Code: 404, Message: "用户不存在"}, nil
	}
	if user.Role != 2 {
		return &proto.UploadResumeFileResponse{Code: 403, Message: "只有候选人可以上传简历"}, nil
	}
	if !utils.ValidateFileType(req.FileName) {
		return &proto.UploadResumeFileResponse{Code: 400, Message: "不支持的文件类型，请上传 PDF、DOC 或 DOCX 格式"}, nil
	}

	objectKey := utils.GenerateObjectKey(req.UserId, req.FileName)
	if err := utils.UploadFile(objectKey, req.FileData); err != nil {
		return &proto.UploadResumeFileResponse{Code: 500, Message: "OSS上传失败: " + err.Error()}, nil
	}

	fileType := "application/octet-stream"
	fileSize := int32(len(req.FileData))
	resume := model.Resume{
		UserID:     req.UserId,
		FileName:   req.FileName,
		FilePath:   objectKey,
		FileSize:   &fileSize,
		FileType:   &fileType,
		UploadedAt: time.Now(),
	}
	if err := database.GetDB().Create(&resume).Error; err != nil {
		return &proto.UploadResumeFileResponse{Code: 500, Message: "保存失败: " + err.Error()}, nil
	}

	return &proto.UploadResumeFileResponse{Code: 200, Message: "上传成功", ResumeId: resume.ID, FilePath: objectKey}, nil
}

// GetResumeList 获取用户简历列表（含OSS下载签名URL）
func (s *RecruitmentService) GetResumeList(ctx context.Context, req *proto.GetResumeListRequest) (*proto.GetResumeListResponse, error) {
	var user model.User
	if err := database.GetDB().First(&user, req.UserId).Error; err != nil {
		return &proto.GetResumeListResponse{
			Code:    404,
			Message: "用户不存在",
		}, nil
	}

	var resumes []model.Resume
	var total int64

	query := database.GetDB().Model(&model.Resume{}).Where("user_id = ?", req.UserId)
	query.Count(&total)

	offset := (req.Page - 1) * req.PageSize
	if err := query.Offset(int(offset)).Limit(int(req.PageSize)).Order("uploaded_at DESC").Find(&resumes).Error; err != nil {
		return &proto.GetResumeListResponse{
			Code:    500,
			Message: "查询失败: " + err.Error(),
		}, nil
	}

	var resumeInfos []*proto.ResumeInfo
	for _, resume := range resumes {
		// 为每条简历生成下载签名URL（30分钟有效）
		downloadURL, err := utils.GenerateDownloadSignURL(resume.FilePath, 1800)
		if err != nil {
			downloadURL = "" // 签名生成失败时返回空，不中断整个列表
		}

		fileSize := int32(0)
		if resume.FileSize != nil {
			fileSize = *resume.FileSize
		}
		fileType := ""
		if resume.FileType != nil {
			fileType = *resume.FileType
		}

		resumeInfos = append(resumeInfos, &proto.ResumeInfo{
			Id:          resume.ID,
			FileName:    resume.FileName,
			FilePath:    resume.FilePath,
			FileSize:    fileSize,
			FileType:    fileType,
			UploadedAt:  resume.UploadedAt.Format("2006-01-02 15:04:05"),
			DownloadUrl: downloadURL,
		})
	}

	return &proto.GetResumeListResponse{
		Code:     200,
		Message:  "success",
		Resumes:  resumeInfos,
		Total:    int32(total),
	}, nil
}

// DeleteResume 删除简历
func (s *RecruitmentService) DeleteResume(ctx context.Context, req *proto.DeleteResumeRequest) (*proto.DeleteResumeResponse, error) {
	var resume model.Resume
	if err := database.GetDB().First(&resume, req.ResumeId).Error; err != nil {
		return &proto.DeleteResumeResponse{
			Code:    404,
			Message: "简历不存在",
		}, nil
	}

	if resume.UserID != req.UserId {
		return &proto.DeleteResumeResponse{
			Code:    403,
			Message: "无权删除此简历",
		}, nil
	}

	// 硬删除数据库记录（OSS文件保留，可手动清理）
	if err := database.GetDB().Delete(&resume).Error; err != nil {
		return &proto.DeleteResumeResponse{
			Code:    500,
			Message: "删除失败: " + err.Error(),
		}, nil
	}

	return &proto.DeleteResumeResponse{
		Code:    200,
		Message: "删除成功",
	}, nil
}
