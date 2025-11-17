package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"mcp-golang-service/handlers"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestHealthCheck(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "mcp-golang-service",
		})
	})

	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
	assert.Equal(t, "mcp-golang-service", response["service"])
}

func TestCalculatorHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/calculate", handlers.CalculateHandler)

	tests := []struct {
		name           string
		expression     string
		expectedStatus int
		expectedResult interface{}
	}{
		{
			name:           "Valid addition",
			expression:     "2+3",
			expectedStatus: 200,
			expectedResult: float64(5),
		},
		{
			name:           "Valid multiplication with precedence",
			expression:     "2+3*4",
			expectedStatus: 200,
			expectedResult: float64(14),
		},
		{
			name:           "Division by zero",
			expression:     "10/0",
			expectedStatus: 400,
			expectedResult: "NA",
		},
		{
			name:           "Invalid expression",
			expression:     "2++3",
			expectedStatus: 400,
			expectedResult: "NA",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reqBody := map[string]string{"expression": tt.expression}
			body, _ := json.Marshal(reqBody)

			req, _ := http.NewRequest("POST", "/calculate", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response handlers.CalculateResponse
			err := json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedResult, response.Result)
		})
	}
}

func TestRollHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.GET("/roll", handlers.RollHandler)

	req, _ := http.NewRequest("GET", "/roll", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)

	var response handlers.RollResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	// 验证结果在 0-100 范围内
	assert.GreaterOrEqual(t, response.Result, 0)
	assert.LessOrEqual(t, response.Result, 100)
}