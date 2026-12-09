package router

import (
	"github.com/gin-gonic/gin"

	"template-go/service/admin/controller/system"
)

func registerSystemRouter(router *gin.RouterGroup) {
	systemRouter := router.Group("/system")
	systemRouter.GET("/config/list", system.GetConfigList)
	systemRouter.GET("/config/name", system.GetConfigByName)
	systemRouter.POST("/config/update", system.UpdateConfigByName)
}
