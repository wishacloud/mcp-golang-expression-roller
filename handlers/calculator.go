package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/Knetic/govaluate"
)

// CalculateRequest 计算请求结构
type CalculateRequest struct {
	Expression string `json:"expression" binding:"required"`
}

// CalculateResponse 计算响应结构
type CalculateResponse struct {
	Result interface{} `json:"result"`
}

// CalculateHandler 处理数学表达式计算
func CalculateHandler(c *gin.Context) {
	var req CalculateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, CalculateResponse{
			Result: "NA",
		})
		return
	}

	// 检查是否包含除以零的情况
	if containsDivisionByZero(req.Expression) {
		c.JSON(http.StatusBadRequest, CalculateResponse{
			Result: "NA",
		})
		return
	}

	// 创建表达式评估器
	expression, err := govaluate.NewEvaluableExpression(req.Expression)
	if err != nil {
		c.JSON(http.StatusBadRequest, CalculateResponse{
			Result: "NA",
		})
		return
	}

	// 评估表达式
	result, err := expression.Evaluate(nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, CalculateResponse{
			Result: "NA",
		})
		return
	}

	// 检查结果是否为数值
	switch v := result.(type) {
	case float64:
		// 检查是否为整数
		if v == float64(int(v)) {
			c.JSON(http.StatusOK, CalculateResponse{
				Result: int(v),
			})
		} else {
			c.JSON(http.StatusOK, CalculateResponse{
				Result: v,
			})
		}
	case int64:
		c.JSON(http.StatusOK, CalculateResponse{
			Result: int(v),
		})
	case int:
		c.JSON(http.StatusOK, CalculateResponse{
			Result: v,
		})
	default:
		c.JSON(http.StatusBadRequest, CalculateResponse{
			Result: "NA",
		})
	}
}

// containsDivisionByZero 检查表达式是否包含除以零的情况
func containsDivisionByZero(expression string) bool {
	// 简单检查明显的除以零模式
	expr := strings.ReplaceAll(strings.ReplaceAll(expression, " ", ""), "\t", "")

	// 检查 /0 或 /0.0 模式
	if strings.Contains(expr, "/0") {
		// 需要确保是真的除以零，而不是以0开头的数字
		parts := strings.Split(expr, "/")
		for i := 1; i < len(parts); i++ {
			if len(parts[i]) > 0 {
				// 检查除数是否以0开头
				if parts[i][0] == '0' {
					// 如果是纯0或者0.开头
					if parts[i] == "0" || strings.HasPrefix(parts[i], "0.") {
						return true
					}
				}
			}
		}
	}

	return false
}