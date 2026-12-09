package model

import (
	"context"
	"template-go/db/mysql"
)

type AdminLoginLog struct {
	GormModel
	AdminID   int    `gorm:"column:admin_id;index;comment:管理员ID;default:0;not null" json:"adminID"`
	LoginIP   string `gorm:"column:login_ip;size:32;comment:登录IP;default:'';not null" json:"loginIP"`
	LoginTime int64  `gorm:"column:login_time;comment:登录时间;default:null" json:"loginTime"`
	DeviceID  string `gorm:"column:device_id;size:128;comment:设备ID;default:'';not null" json:"deviceID"`
}

func (*AdminLoginLog) TableName() string {
	return "admin_login_log"
}

func (md *AdminLoginLog) Create(ctx context.Context) error {
	return mysql.GetAdminDB().WithContext(ctx).Create(md).Error
}
