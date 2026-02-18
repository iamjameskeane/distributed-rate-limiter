package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"rate-limiter/internal/limiter"
	"rate-limiter/internal/sharding"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

var (
	ctx        = context.Background()
	shards     []*redis.Client
	luaScript  string
	scriptShas []string
)

func init() {
	fmt.Println("🚀 Initializing Sharded Bouncer (Elastic Mode)...")

	var err error
	luaScript, err = limiter.LoadLuaScript("lua/rate_limit.lua")
	if err != nil {
		panic(err)
	}

	// Dynamic Discovery: Check for REDIS_SHARDS environment variable
	// Format: "redis-0:6379,redis-1:6379,redis-2:6379"
	envShards := os.Getenv("REDIS_SHARDS")
	var shardAddrs []string
	if envShards != "" {
		shardAddrs = strings.Split(envShards, ",")
		fmt.Printf("🔍 Discovered %d shards from environment\n", len(shardAddrs))
	} else {
		// Fallback for local dev
		shardAddrs = []string{"localhost:6379", "localhost:6380", "localhost:6381"}
		fmt.Println("⚠️  No REDIS_SHARDS found, falling back to localhost fleet")
	}

	for _, addr := range shardAddrs {
		client, sha, err := limiter.PrepareShard(ctx, addr, luaScript)
		if err != nil {
			panic(err)
		}
		shards = append(shards, client)
		scriptShas = append(scriptShas, sha)
		fmt.Printf("✅ Shard (%s) ready!\n", addr)
	}
}

func shardedRateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetHeader("X-User-ID")
		if userID == "" {
			userID = "anonymous"
		}

		shardIdx := sharding.GetShardIndex(userID, len(shards))
		targetShard := shards[shardIdx]
		targetSha := scriptShas[shardIdx]

		now := time.Now().Unix()
		windowSize := 60
		maxRequests := 10

		result, err := targetShard.EvalSha(ctx, targetSha, []string{"ratelimit:" + userID}, now, windowSize, maxRequests).Result()

		if err != nil && err.Error() == "NOSCRIPT No matching script. Please use EVAL." {
			fmt.Printf("⚠️ Shard %d lost script! Reloading...\n", shardIdx)
			targetSha, _ = targetShard.ScriptLoad(ctx, luaScript).Result()
			scriptShas[shardIdx] = targetSha
			result, err = targetShard.EvalSha(ctx, targetSha, []string{"ratelimit:" + userID}, now, windowSize, maxRequests).Result()
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Shard communication error"})
			c.Abort()
			return
		}

		if result.(int64) == 0 {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":       fmt.Sprintf("Rate limit exceeded on Shard %d", shardIdx),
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

	r.GET("/api/protected", shardedRateLimitMiddleware(), func(c *gin.Context) {
		userID := c.GetHeader("X-User-ID")
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to the refactored Sharded Area!",
			"user_id": userID,
			"shard":   sharding.GetShardIndex(userID, len(shards)),
		})
	})

	r.Run(":8080")
}
