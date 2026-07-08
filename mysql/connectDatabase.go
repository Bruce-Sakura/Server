package mysql

import (
	"database/sql"
	"fmt"
	"log"
)

// ConnectDatabase 连接到 MySQL 数据库并返回连接实例
func ConnectDatabase(config Config) *sql.DB {
	// 构造连接字符串
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.Username,
		config.mysql.Host,
		config.mysql.Port,
		config.mysql.Database,
	)
	// 连接到数据库
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("连接数据库时出错: %v", err) // 处理连接错误
	}

	// 测试连接
	if err := db.Ping(); err != nil {
		log.Fatalf("无法连接到数据库: %v", err) // 处理 ping 错误
	}

	return db // 返回数据库连接实例
}
