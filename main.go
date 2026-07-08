package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	configloader "server/load"
)

func main() {
	// 读取配置
	config := configloader.ReadConfig("config.json") // 读取配置，不再处理错误
	// 输出整个配置
	fmt.Printf("配置内容: %+v\n", config) // 使用 %+v 输出结构体的详细内容

	// 连接数据库
	//db := mysql.ConnectDatabase(config)

	// 创建 Gin 路由
	router := gin.Default()

	// 定义 /ping 路由
	router.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong") // 返回 "pong" 字符串
	})

	// 启动 HTTP 服务器
	if err := router.Run("127.0.0.1:9080"); err != nil {
		fmt.Printf("启动服务器时出错: %v\n", err)
	}
}
