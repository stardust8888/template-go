package repo

import (
	"context"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"template-go/conf"
	"template-go/db/mysql"
	"template-go/logs"
	"template-go/model"
	"template-go/utils"
)

func MigrateTables() {
	if conf.GetConfiguration().Mysql.Migrate == 1 {
		err := MigrateUserTables(mysql.GetUserDB())
		if err != nil {
			logs.Error(context.Background(), "MigrateUserTables", zap.Error(err))
		}
	}
	if conf.GetConfiguration().MysqlAdmin.Migrate == 1 {
		err := MigrateAdminTables(mysql.GetAdminDB())
		if err != nil {
			logs.Error(context.Background(), "MigrateAdminTables", zap.Error(err))
		}
	}
}

func MigrateAdminTables(db *gorm.DB) error {
	err := db.AutoMigrate(
		&model.Admin{},
		&model.Role{},
		&model.AdminRole{},
		&model.Menu{},
		&model.RoleMenu{},
		&model.AdminLoginLog{},
		&model.AdminOperationLog{},
		&model.SystemConfig{},
	)
	if err != nil {
		return err
	}

	//admin
	err = db.FirstOrCreate(
		&model.Admin{GormModel: model.GormModel{ID: 1}, Username: "superadmin", Status: 1, IsSuper: 1, RealName: "张三丰",
			Password: utils.MD5("2664173ffc6c00744dfb3cd0e0295c6d"), //Qwer12356
		}).Error
	if err != nil {
		return err
	}

	return nil
}

func MigrateUserTables(db *gorm.DB) error {
	err := db.AutoMigrate(
		&model.User{},
		&model.Message{},
		&model.UserFeedback{},
	)
	if err != nil {
		return err
	}
	return nil
}
