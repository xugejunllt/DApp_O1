package config

import (
	"crypto/ecdsa"
	"github.com/ethereum/go-ethereum/crypto"
	"log"
)

// Config 存储应用配置
type Config struct {
	PrivateKey string
}

// DefaultConfig 返回默认配置实例
func DefaultConfig() *Config {
	return &Config{
		PrivateKey: "3aaeb8bab0a2bc06e54ad1e79bd15762c75e703ae418255b7b32a2b37a499161", // 测试私钥，请在生产环境中使用环境变量或安全的密钥管理系统
	}
}

// GetPrivateKey 获取私钥实例
func (c *Config) GetPrivateKey() *ecdsa.PrivateKey {
	privateKey, err := crypto.HexToECDSA(c.PrivateKey)
	if err != nil {
		log.Fatalf("无效的私钥: %v", err)
	}
	return privateKey
}