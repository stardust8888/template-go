package model

type AdminOperationLog struct {
	GormModel
	AdminID   int    `gorm:"column:admin_id;index;comment:管理员ID;default:0;not null" json:"adminID"`
	Operation string `gorm:"column:operation;size:256;comment:操作;default:'';not null" json:"operation"`
	Param     string `gorm:"column:param;size:256;comment:参数;default:'';not null" json:"param"`
	Result    string `gorm:"column:result;size:256;comment:结果;default:'';not null" json:"result"`
}

func (*AdminOperationLog) TableName() string {
	return "admin_operation_log"
}
