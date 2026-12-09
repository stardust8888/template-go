package model

import (
	"context"
	"errors"

	"template-go/db/mysql"
	"template-go/utils/x/slicex"

	"gorm.io/gorm"
)

type User struct {
	GormModel
	Username    string `gorm:"column:username;size:64;comment:用户名;default:'';not null" json:"username"`
	Phone       string `gorm:"column:phone;size:64;comment:手机号;default:'';not null" json:"-"`
	PhoneSuffix string `gorm:"column:phone_suffix;size:32;comment:手机号;default:'';not null" json:"-"`
	Wx          string `gorm:"column:wx;size:64;comment:微信;default:'';not null" json:"wx"`
	WxOpenID    string `gorm:"column:wx_open_id;size:64;uniqueIndex;comment:微信openid;default:'';not null" json:"wxOpenID"`
	WxUnionID   string `gorm:"column:wx_union_id;size:64;comment:微信unionid;default:'';not null" json:"-"`
	SessionKey  string `gorm:"column:session_key;size:64;comment:微信sessionkey;default:'';not null" json:"-"`
	Avatar      string `gorm:"column:avatar;size:256;comment:头像;default:'';not null" json:"avatar"`
	Role        int    `gorm:"column:role;type:tinyint;comment:角色 0:未记录1:父亲2:母亲;default:0;not null" json:"role"`
	IsVip       int    `gorm:"column:is_vip;type:tinyint;comment:是否会员 0:否1:是;default:0;not null" json:"isVip"`
	Status      int    `gorm:"column:status;type:tinyint;comment:状态 0:正常1:禁用;default:0;not null" json:"status"`
	RegisterIP  string `gorm:"column:register_ip;size:64;comment:注册ip;default:'';not null" json:"registerIP"`
	Promoter    string `gorm:"column:promoter;size:64;comment:推广人;default:'';not null" json:"promoter"`
}

func (*User) TableName() string {
	return "user"
}

func (md *User) Create(ctx context.Context) error {
	return mysql.GetUserDB().WithContext(ctx).Create(md).Error
}

func (md *User) GetByID(ctx context.Context, ID int) error {
	err := mysql.GetUserDB().WithContext(ctx).Where("id = ?", ID).Take(md).Error
	return err
}

func (md *User) ExistByID(ctx context.Context, ID int) (bool, error) {
	err := mysql.GetUserDB().WithContext(ctx).Where("id = ?", ID).Take(md).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (md *User) ExistByWxOpenID(ctx context.Context, wxOpenID string) (bool, error) {
	err := mysql.GetUserDB().WithContext(ctx).Where("wx_open_id = ?", wxOpenID).Take(md).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (md *User) GetUsersMapByID(ctx context.Context, usersID []int) (map[int]*User, error) {
	users := make([]*User, 0)
	usersID = slicex.RemoveDuplicates(usersID)
	err := mysql.GetUserDB().WithContext(ctx).Where("id IN (?)", usersID).Find(&users).Error
	if err != nil {
		return nil, err
	}
	result := make(map[int]*User, len(users))
	for i := range users {
		result[users[i].ID] = users[i]
	}
	return result, nil
}

func (md *User) UpdateByID(ctx context.Context, ID int, update map[string]any) (int, error) {
	tx := mysql.GetUserDB().WithContext(ctx).Table(md.TableName()).Where("id = ?", ID).Updates(update)
	return int(tx.RowsAffected), tx.Error
}

func (md *User) GetByPage(ctx context.Context, where map[string]any, page, size int, order string) ([]*User, int, error) {
	list := make([]*User, 0)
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
