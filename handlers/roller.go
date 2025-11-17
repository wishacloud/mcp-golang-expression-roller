package handlers

import (
	"crypto/rand"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RollResponse 骰子响应结构
type RollResponse struct {
	Result int `json:"result"`
}

// RollHandler 处理骰子滚动请求
func RollHandler(c *gin.Context) {
	// 生成随机字节
	randomBytes := make([]byte, 8)
	_, err := rand.Read(randomBytes)
	if err != nil {
		// 如果加密随机数生成失败，返回错误
		c.JSON(http.StatusInternalServerError, RollResponse{
			Result: 0,
		})
		return
	}

	// 将字节转换为 uint64
	randomInt := uint64(randomBytes[0]) | uint64(randomBytes[1])<<8 |
		uint64(randomBytes[2])<<16 | uint64(randomBytes[3])<<24 |
		uint64(randomBytes[4])<<32 | uint64(randomBytes[5])<<40 |
		uint64(randomBytes[6])<<48 | uint64(randomBytes[7])<<56

	// 将随机数映射到 0-100 范围，确保均匀分布
	result := int(randomInt % 101)

	c.JSON(http.StatusOK, RollResponse{
		Result: result,
	})
}