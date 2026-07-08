package configloader

import (
	"encoding/json"
	"io/ioutil"
	"log"
)

// MySQLConfig 表示 MySQL 配置
type MySQLConfig struct {
	Username string `json:"username"` // 用户名
	Password string `json:"password"` // 密码
	Host     string `json:"host"`     // 主机
	Port     string `json:"port"`     // 端口
	Database string `json:"database"` // 数据库名称
}

// Config 保存整体配置
type Config struct {
	MySQL MySQLConfig `json:"mysql"` // MySQL 配置
	Root  string      `json:"root"`  // 根用户
}

// ReadConfig 从指定的 JSON 文件读取配置
func ReadConfig(filename string) Config {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		log.Fatalf("读取文件时出错: %v", err) // 处理读取文件错误
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		log.Fatalf("解析 JSON 时出错: %v", err) // 处理解析 JSON 错误
	}

	return config
}
