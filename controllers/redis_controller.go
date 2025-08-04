package controllers

import (
	"github.com/gin-gonic/gin"
	"go-gin-crud/pkg/redis"
	"net/http"
	"time"
)

// RedisSet godoc
// @Summary 保存
// @Description 测试保存
// @Tags default
// @Produce json
// @Success 200
// @Router / [get]
func RedisSet(c *gin.Context) {
	err := redis.SetKey("test_key", "hello", 10*time.Minute)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "set failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "set success"})
}

// RedisGet godoc
// @Summary 获取
// @Description 测试获取
// @Tags default
// @Produce json
// @Success 200
// @Router / [get]
func RedisGet(c *gin.Context) {
	val, err := redis.GetKey("test_key")
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "key not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"value": val})
}

// RedisDel godoc
// @Summary 删除
// @Description 测试删除
// @Tags default
// @Produce json
// @Success 200
// @Router / [get]
func RedisDel(c *gin.Context) {
	err := redis.DeleteKey("test_key")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "delete failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "delete success"})
}
