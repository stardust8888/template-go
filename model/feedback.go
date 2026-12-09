package model

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"template-go/db/mysql"
)

type UserFeedback struct {
	GormModel
	UserID      int    `gorm:"column:user_id;index;comment:用户ID;default:0;not null" json:"userID"`
	Content     string `gorm:"column:content;size:1024;comment:反馈内容;default:'';not null" json:"content"`
	Reply       string `gorm:"column:reply;size:1024;comment:回复内容;default:'';not null" json:"reply"`
	ReplyAt     int64  `gorm:"column:reply_at;comment:回复时间" json:"replyAt"`
	ReplyStatus int    `gorm:"column:reply_status;type:tinyint;comment:回复状态 0:未回复1:已回复;default:0;not null" json:"replyStatus"`
}

func (*UserFeedback) TableName() string {
	return "user_feedback"
}

func (md *UserFeedback) Create(ctx context.Context) error {
	return mysql.GetUserDB().WithContext(ctx).Create(md).Error
}

func (md *UserFeedback) GetByID(ctx context.Context, ID int) error {
	err := mysql.GetUserDB().WithContext(ctx).Where("id = ?", ID).Take(md).Error
	return err
}

func (md *UserFeedback) ExistByID(ctx context.Context, ID int) (bool, error) {
	err := mysql.GetUserDB().WithContext(ctx).Where("id = ?", ID).Take(md).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (md *UserFeedback) GetByUserID(ctx context.Context, userID int) ([]*UserFeedback, error) {
	list := make([]*UserFeedback, 0)
	err := mysql.GetUserDB().WithContext(ctx).Where("user_id = ?", userID).Find(&list).Error
	return list, err
}

func (md *UserFeedback) GetByPage(ctx context.Context, where map[string]any, page, size int, order string) ([]*UserFeedback, int, error) {
	list := make([]*UserFeedback, 0)
	tx := mysql.GetUserDB().WithContext(ctx).Table(md.TableName()).Where(where)
	total := int64(0)
	err := tx.Count(&total).Error
	if err != nil {
		return list, 0, err
	}
	if total == 0 {
		return list, 0, nil
	}

	err = tx.Offset((page - 1) * size).Limit(size).Order(order).Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, int(total), err
}

func (md *UserFeedback) UpdateByID(ctx context.Context, ID int, update map[string]any) (int, error) {
	tx := mysql.GetUserDB().WithContext(ctx).Table(md.TableName()).Where("id = ?", ID).Updates(update)
	return int(tx.RowsAffected), tx.Error
}
