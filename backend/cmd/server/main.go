package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {

	// 启动gin 增加中间件 控制错误main
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	log.Printf("程序启动 监听端口 8080")

	if err := r.Run(":8080"); err != nil {
		fmt.Println("程序启动失败： %v", err)
	}
}
