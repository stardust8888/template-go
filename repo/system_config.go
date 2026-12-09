package repo

import (
	"context"
	"strconv"

	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"

	"template-go/db/redis"
	"template-go/logs"
	"template-go/model"
	"template-go/utils/constant"
)

func InitSystemConfigToRedis() {
	systemConfig := &model.SystemConfig{}
	configs, err := systemConfig.GetAll(context.Background())
	if err != nil {
		logs.Error(context.Background(), "加载系统配置失败", zap.Error(err))
		return
	}

	if len(configs) == 0 {
		return
	}

	pipe := redis.GetRedisClient().Pipeline()
	for _, config := range configs {
		valStr, err := jsoniter.MarshalToString(config)
		if err != nil {
			logs.Error(context.Background(), "序列化系统配置失败", zap.String("name", config.Name), zap.Error(err))
			continue
		}
		pipe.Set(context.Background(), config.Name, valStr, redis.ForeverTime)
	}

	if _, err = pipe.Exec(context.Background()); err != nil {
		logs.Error(context.Background(), "写入系统配置到Redis失败", zap.Error(err))
		return
	}

}

// SetSystemConfigToRedis 刷新单条系统配置到内存与 Redis，更新配置后调用
func SetSystemConfigToRedis(ctx context.Context, config *model.SystemConfig) error {
	valStr, err := jsoniter.MarshalToString(config)
	if err != nil {
		return err
	}

	if err = redis.Set(ctx, config.Name, valStr, redis.ForeverTime); err != nil {
		return err
	}

	return nil
}

func GetSystemConfigString(ctx context.Context, name string) string {
	def := ""
	switch name {
	case constant.ConfigSystemString:
		def = ""
	}

	valStr, err := redis.Get(ctx, name)
	if err != nil {
		return def
	}
	md := model.SystemConfig{}
	err = jsoniter.UnmarshalFromString(valStr, &md)
	if err != nil {
		return def
	}

	return md.Value
}

func GetSystemConfigInt(ctx context.Context, name string) int {
	def := 0
	switch name {
	case constant.ConfigSystemInt:
		def = 0
	}

	valStr, err := redis.Get(ctx, name)
	if err != nil {
		return def
	}
	md := model.SystemConfig{}
	err = jsoniter.UnmarshalFromString(valStr, &md)
	if err != nil {
		return def
	}

	val, err := strconv.Atoi(md.Value)
	if err != nil {
		return def
	}

	return val
}

func GetSystemConfigJSON(ctx context.Context, name string) string {
	def := "{}"
	switch name {
	case constant.ConfigSystemJSON:
		def = "{}"
	}

	valStr, err := redis.Get(ctx, name)
	if err != nil {
		return def
	}
	md := model.SystemConfig{}
	err = jsoniter.UnmarshalFromString(valStr, &md)
	if err != nil {
		return def
	}

	return md.Value
}
