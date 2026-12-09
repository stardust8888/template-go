package model

type UserLoginLog struct {
	GormModel
	UserID    int    `gorm:"column:user_id;index;comment:用户ID;default:0;not null" json:"userID"`
	LoginIP   string `gorm:"column:login_ip;size:32;comment:登录IP;default:'';not null" json:"loginIP"`
	LoginTime int64  `gorm:"column:login_time;type:timestamp;comment:登录时间;default:null" json:"loginTime"`
	DeviceID  string `gorm:"column:device_id;size:128;comment:设备;default:'';not null" json:"deviceID"`
}

func (*UserLoginLog) TableName() string {
	return "user_login_log"
}
