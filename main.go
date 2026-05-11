package main

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed dist/*
var frontendFiles embed.FS

func main() {
	// 创建 Gin 路由引擎
	r := gin.Default()

	// 1. 提供 /dashboard/health 接口
	r.GET("/micro-app/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"header": c.Request.Header,
		})
	})

	// 2. 嵌入前端静态资源并提供访问接口
	// 获取嵌入文件系统的子目录 dist
	distFS, err := fs.Sub(frontendFiles, "dist/apps/web")
	if err != nil {
		panic("failed to get sub filesystem: " + err.Error())
	}

	// 注册静态文件服务，路径为 /dashboard
	r.StaticFS("/micro-app/drawnix", http.FS(distFS))

	// r.GET("/dashboard", func(c *gin.Context) {
	// 	c.JSON(http.StatusOK, gin.H{
	// 		"status": "healthy",
	// 		"header": c.Request.Header,
	// 	})
	// })

	// 启动服务
	r.Run(":8080")
}
