package mysql

import (
	"testing"

	"template-go/conf"
	"template-go/logs"
)

func TestInit(t *testing.T) {
	conf.Init()
	logs.InitLogger("test.log")

	Init(conf.GetConfiguration().Mysql)
}
