package mysql

import (
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"template-go/conf"
	"template-go/logs"
)

var (
	userDB  *gorm.DB
	adminDB *gorm.DB
)

func Init(config conf.MysqlConfig) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.Username,
		config.Password,
		config.Endpoint,
		config.DBName)

	zapGormLogger := New(logs.Logger(), logger.Config{
		SlowThreshold: 3 * time.Second,
		LogLevel:      logger.Info,
	})

	open, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: zapGormLogger,
	})
	if err != nil {
		panic(fmt.Sprintf("连接数据库失败: %v", err))
	}

	sqlDB, err := open.DB()
	if err != nil {
		panic(fmt.Sprintf("获取数据库对象失败: %v", err))
	}

	sqlDB.SetMaxOpenConns(30)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	switch config.DBName {
	case "web-database":
		userDB = open
	case "admin-database":
		adminDB = open
	}

	return
}

func Close() {

}

func GetUserDB() *gorm.DB {
	return userDB
}

func GetAdminDB() *gorm.DB {
	return adminDB
}
