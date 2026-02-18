package limiter

import (
	"context"
	"fmt"
	"os"

	"github.com/redis/go-redis/v9"
)

// LoadLuaScript reads the Lua script from the provided path.
func LoadLuaScript(path string) (string, error) {
	scriptBytes, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read Lua script at %s: %w", path, err)
	}
	return string(scriptBytes), nil
}

// PrepareShard connects to a Redis address and loads the Lua script.
func PrepareShard(ctx context.Context, addr string, luaScript string) (*redis.Client, string, error) {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	sha, err := client.ScriptLoad(ctx, luaScript).Result()
	if err != nil {
		return nil, "", fmt.Errorf("failed to load script into %s: %w", addr, err)
	}

	return client, sha, nil
}
