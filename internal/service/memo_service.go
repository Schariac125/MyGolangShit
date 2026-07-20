package service

import (
	"errors"
	"time"

	"lab3/internal/entity"
	"lab3/internal/repository"
)

// 合法的备忘录状态
const (
	StatusPending  = "pending"
	StatusApproved = "approved"
)

type MemoService struct {
	repo            repository.MemoRepository
	deFaultPageSize int
	maxPageSize     int
}

func NewMemoService(repo repository.MemoRepository, defaultPageSize, maxPageSize int) *MemoService {
	return &MemoService{
		repo:            repo,
		deFaultPageSize: defaultPageSize,
		maxPageSize:     maxPageSize,
	}
}

// ========================== CreateMemo ==========================

// CreateMemo 创建备忘录
// startTime / endTime 为可选的 Unix 秒级时间戳
func (s *MemoService) CreateMemo(userId uint, title, content string, status string, startTime, endTime *int64) (*entity.Memo, error) {
	// 默认状态
	if status == "" {
		status = StatusPending
	}
	if status != StatusPending && status != StatusApproved {
		return nil, errors.New("invalid status: must be 'pending' or 'approved'")
	}

	// 转换可选时间戳
	var start, end *time.Time
	if startTime != nil {
		t := time.Unix(*startTime, 0)
		start = &t
	}
	if endTime != nil {
		t := time.Unix(*endTime, 0)
		end = &t
	}

	memo := &entity.Memo{
		Title:     title,
		Content:   content,
		Status:    status,
		UserID:    userId,
		StartTime: start,
		EndTime:   end,
	}
	if err := s.repo.Create(memo); err != nil {
		return nil, err
	}
	return memo, nil
}

// ========================== UpdateMemo ==========================

// UpdateMemo 更新备忘录（仅更新传入的非 nil 字段）
func (s *MemoService) UpdateMemo(id uint, userId uint, title, content, status *string, startTime, endTime *int64) (*entity.Memo, error) {
	// 1. 查出现有记录
	memo, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("备忘录不存在")
	}

	// 2. 归属校验：仅允许修改自己的备忘录
	if memo.UserID != userId {
		return nil, errors.New("无权修改该备忘录")
	}

	// 3. 按需更新字段
	if title != nil {
		memo.Title = *title
	}
	if content != nil {
		memo.Content = *content
	}
	if status != nil {
		if *status != StatusPending && *status != StatusApproved {
			return nil, errors.New("invalid status: must be 'pending' or 'approved'")
		}
		memo.Status = *status
	}
	if startTime != nil {
		t := time.Unix(*startTime, 0)
		memo.StartTime = &t
	}
	if endTime != nil {
		t := time.Unix(*endTime, 0)
		memo.EndTime = &t
	}

	// 4. 持久化
	if err := s.repo.Update(memo); err != nil {
		return nil, err
	}
	return memo, nil
}

// ========================== DeleteMemo ==========================

// DeleteMemo 按 ID 软删除备忘录
func (s *MemoService) DeleteMemo(id uint, userId uint) error {
	memo, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("备忘录不存在")
	}
	if memo.UserID != userId {
		return errors.New("无权删除该备忘录")
	}
	return s.repo.Delete(id)
}

// ========================== BatchDeleteByStatus ==========================

// BatchDeleteByStatus 按状态批量软删除备忘录
// 返回本次删除的条数
func (s *MemoService) BatchDeleteByStatus(userId uint, status string) (int64, error) {
	if status != StatusPending && status != StatusApproved {
		return 0, errors.New("invalid status: must be 'pending' or 'approved'")
	}
	return s.repo.BatchDeleteByStatus(userId, status)
}

// ========================== List ==========================

// List 分页查询备忘录列表，支持 status / keyword / 时间范围筛选
func (s *MemoService) List(userId uint, status *string, keyword *string, page, pageSize int, startTimeAfter, startTimeBefore, endTimeAfter, endTimeBefore *int64) ([]entity.Memo, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = s.deFaultPageSize
	}
	if pageSize > s.maxPageSize {
		pageSize = s.maxPageSize
	}
	return s.repo.List(userId, status, keyword, page, pageSize, startTimeAfter, startTimeBefore, endTimeAfter, endTimeBefore)
}
