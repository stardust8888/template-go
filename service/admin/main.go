package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "go.uber.org/automaxprocs"
	"go.uber.org/zap"

	"template-go/conf"
	"template-go/db/mysql"
	"template-go/db/redis"
	"template-go/library/minio"
	"template-go/library/snowflake"
	"template-go/logs"
	"template-go/repo"
	"template-go/service/admin/router"
	"template-go/utils"
)

func main() {
	var (
		ctx = context.WithValue(context.Background(), logs.RequestIDKey, "start...")
		err error
	)

	conf.Init()

	logs.InitLogger("admin.log")
	defer logs.Sync()
	logs.Info(ctx, "logs init", zap.String("config", utils.ToJson(conf.GetConfiguration())))

	mysql.Init(conf.GetConfiguration().Mysql)
	mysql.Init(conf.GetConfiguration().MysqlAdmin)
	redis.Init()

	repo.MigrateTables()
	repo.InitSystemConfigToRedis()

	if err = minio.Init(); err != nil {
		logs.Panic(ctx, "MinIO初始化失败", zap.Error(err))
		panic("MinIO初始化失败:" + err.Error())
	}

	snowflake.Init(2)

	engine := gin.New()
	router.RegisterRoutes(engine)

	server := &http.Server{
		Addr:    ":12002",
		Handler: engine,
	}

	go func() {
		if err = server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logs.Fatal(ctx, "HTTP服务器启动失败", zap.Error(err))
		}
	}()
	logs.Info(ctx, "服务器已启动...")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logs.Info(ctx, "正在优雅关闭服务器...")

	time.Sleep(3 * time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err = server.Shutdown(ctx); err != nil {
		logs.Error(ctx, "服务器优雅关闭失败", zap.Error(err))
	} else {
		logs.Info(ctx, "服务器已安全关闭")
	}

	logs.Info(ctx, "服务已退出")
}
