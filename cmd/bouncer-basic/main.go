package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"rate-limiter/internal/limiter"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

var (
	ctx       = context.Background()
	rdb       *redis.Client
	luaScript string
	scriptSha string
)

func init() {
	var err error
	luaScript, err = limiter.LoadLuaScript("lua/rate_limit.lua")
	if err != nil {
		panic(err)
	}

	rdb, scriptSha, err = limiter.PrepareShard(ctx, "localhost:6379", luaScript)
	if err != nil {
		panic(err)
	}
	fmt.Println("🚀 Basic Bouncer (Refactored) ready!")
}

func rateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetHeader("X-User-ID")
		if userID == "" {
			userID = "anonymous"
		}

		now := time.Now().Unix()
		windowSize := 60
		maxRequests := 10

		result, err := rdb.EvalSha(ctx, scriptSha, []string{"ratelimit:" + userID}, now, windowSize, maxRequests).Result()

		if err != nil && err.Error() == "NOSCRIPT No matching script. Please use EVAL." {
			fmt.Println("⚠️ Script lost! Reloading...")
			scriptSha, _ = rdb.ScriptLoad(ctx, luaScript).Result()
			result, err = rdb.EvalSha(ctx, scriptSha, []string{"ratelimit:" + userID}, now, windowSize, maxRequests).Result()
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Redis connection error"})
			c.Abort()
			return
		}

		if result.(int64) == 0 {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":       "Slow down! Rate limit exceeded.",
				"retry_after": 60,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func main() {
	r := gin.Default()

	r.GET("/api/protected", rateLimitMiddleware(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Request successful! Welcome to the refactored basic area.",
			"user_id": c.GetHeader("X-User-ID"),
		})
	})

	r.Run(":8080")
}
