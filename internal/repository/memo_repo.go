package repository

import (
	"time"

	"lab3/internal/entity"

	"gorm.io/gorm"
)

// MemoRepository 备忘录仓储接口，对应 MemoService 的各 RPC 方法
type MemoRepository interface {
	// Create 创建备忘录 (对应 CreateMemo)
	Create(memo *entity.Memo) error
	// Update 更新备忘录 (对应 UpdateMemo)
	Update(memo *entity.Memo) error
	// FindByID 按 ID 查询单条备忘录 (对应 DeleteMemo 的前置查询)
	FindByID(id uint) (*entity.Memo, error)
	// List 分页列表查询 (对应 ListMemos)
	// status: nil 表示不过滤; keyword: 模糊匹配 title 和 content
	// 时间范围: nil 表示不过滤，值为 Unix 秒级时间戳
	List(userID uint, status *string, keyword *string, page, pageSize int,
		startTimeAfter, startTimeBefore, endTimeAfter, endTimeBefore *int64) ([]entity.Memo, int64, error)
	// Delete 按 ID 软删除 (对应 DeleteMemo)
	Delete(id uint) error
	// BatchDeleteByStatus 按状态批量软删除 (对应 BatchDeleteMemos)
	BatchDeleteByStatus(userID uint, status string) (int64, error)
}

type memoRepo struct {
	db *gorm.DB
}

// NewMemoRepository 创建 MemoRepository 实例
func NewMemoRepository(db *gorm.DB) MemoRepository {
	return &memoRepo{db: db}
}

// Create 创建备忘录
func (r *memoRepo) Create(memo *entity.Memo) error {
	return r.db.Create(memo).Error
}

// Update 更新备忘录（使用 Save 全量更新，配合 handler 层先查后改）
func (r *memoRepo) Update(memo *entity.Memo) error {
	return r.db.Save(memo).Error
}

// FindByID 按主键 ID 查询（不包含已软删除的记录）
func (r *memoRepo) FindByID(id uint) (*entity.Memo, error) {
	var memo entity.Memo
	err := r.db.First(&memo, id).Error
	if err != nil {
		return nil, err
	}
	return &memo, nil
}

// List 分页查询备忘录列表
// 支持按 status 过滤、按 keyword 模糊搜索 title/content
func (r *memoRepo) List(userID uint, status *string, keyword *string, page, pageSize int,
	startTimeAfter, startTimeBefore, endTimeAfter, endTimeBefore *int64) ([]entity.Memo, int64, error) {
	var memos []entity.Memo
	var total int64

	query := r.db.Model(&entity.Memo{}).Where("user_id = ?", userID)

	// 按状态过滤
	if status != nil {
		query = query.Where("status = ?", *status)
	}

	// 按关键词模糊搜索标题和内容
	if keyword != nil && *keyword != "" {
		like := "%" + *keyword + "%"
		query = query.Where("title LIKE ? OR content LIKE ?", like, like)
	}

	// 时间范围过滤
	if startTimeAfter != nil {
		query = query.Where("start_time >= ?", time.Unix(*startTimeAfter, 0))
	}
	if startTimeBefore != nil {
		query = query.Where("start_time <= ?", time.Unix(*startTimeBefore, 0))
	}
	if endTimeAfter != nil {
		query = query.Where("end_time >= ?", time.Unix(*endTimeAfter, 0))
	}
	if endTimeBefore != nil {
		query = query.Where("end_time <= ?", time.Unix(*endTimeBefore, 0))
	}

	// 先统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询，按创建时间倒序
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&memos).Error; err != nil {
		return nil, 0, err
	}

	return memos, total, nil
}

// Delete 按 ID 软删除（GORM 自动设置 deleted_at）
func (r *memoRepo) Delete(id uint) error {
	return r.db.Delete(&entity.Memo{}, id).Error
}

// BatchDeleteByStatus 按状态批量软删除，返回受影响行数
func (r *memoRepo) BatchDeleteByStatus(userID uint, status string) (int64, error) {
	result := r.db.Where("user_id = ? AND status = ?", userID, status).Delete(&entity.Memo{})
	return result.RowsAffected, result.Error
}
