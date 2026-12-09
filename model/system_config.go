package model

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"template-go/db/mysql"
)

type SystemConfig struct {
	GormModel
	Name  string `gorm:"column:name;size:64;uniqueIndex;comment:名称;default:'';not null" json:"name"`
	Desc  string `gorm:"column:desc;size:512;comment:描述;default:'';not null" json:"desc"`
	Kind  int    `gorm:"column:kind;type:tinyint;comment:值类型 0:字符串 1:数字 2:json;default:0;not null" json:"kind"`
	Value string `gorm:"column:value;size:1024;comment:值;default:'';not null" json:"value"`
	Show  int    `gorm:"column:show;type:tinyint;comment:是否展示 0:不展示 1:展示;default:0;not null" json:"show"`
}

func (*SystemConfig) TableName() string {
	return "system_config"
}

const (
	SystemConfigKindString = 0
	SystemConfigKindNumber = 1
	SystemConfigKindJSON   = 2
)

func (md *SystemConfig) GetByID(ctx context.Context, ID int) error {
	err := mysql.GetAdminDB().WithContext(ctx).Where("id = ?", ID).Take(md).Error
	return err
}

func (md *SystemConfig) GetAll(ctx context.Context) ([]*SystemConfig, error) {
	all := make([]*SystemConfig, 0)
	err := mysql.GetAdminDB().WithContext(ctx).Find(&all).Error
	return all, err
}

func (md *SystemConfig) GetByName(ctx context.Context, name string) error {
	err := mysql.GetAdminDB().WithContext(ctx).Where("name = ?", name).Take(md).Error
	return err
}

func (md *SystemConfig) ExistByName(ctx context.Context, name string) (bool, error) {
	err := mysql.GetAdminDB().WithContext(ctx).Where("name = ?", name).Take(md).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (md *SystemConfig) GetByPage(ctx context.Context, where map[string]any, page, size int, order string) ([]*SystemConfig, int, error) {
	list := make([]*SystemConfig, 0)
	tx := mysql.GetAdminDB().WithContext(ctx).Table(md.TableName()).Where(where)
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

func (md *SystemConfig) UpdateByID(ctx context.Context, ID int, update map[string]any) (int, error) {
	tx := mysql.GetAdminDB().WithContext(ctx).Table(md.TableName()).Where("id = ?", ID).Updates(update)
	return int(tx.RowsAffected), tx.Error
}
