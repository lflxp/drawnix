package run

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// 嵌入 web 目录下所有文件
//
//go:embed web/*
var assetsFS embed.FS

func RunDraw(ip, port string) {
	r := gin.Default()

	// 添加 CORS 中间件，允许所有来源和常用方法
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 提取 web 子目录
	subFS, err := fs.Sub(assetsFS, "web")
	if err != nil {
		log.Fatalf("无法获取子文件系统: %v", err)
	}

	// 静态文件服务，使用 embed.FS
	r.StaticFS("/", http.FS(subFS))

	// 健康检查接口
	// r.GET("/health", func(c *gin.Context) {
	// 	c.JSON(http.StatusOK, gin.H{"status": "ok"})
	// })

	addr := fmt.Sprintf("%s:%s", ip, port)
	log.Printf("服务器启动: http://%s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Gin 启动失败: %v", err)
	}
}
