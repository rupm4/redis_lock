package redis_lock

import (
	"context"
	"errors"
	"fmt"
	"time"

	redis_v9 "github.com/redis/go-redis/v9"
)

type goClient struct {
	Client *redis_v9.Client
}

func NewGoClient(network, address, password string, opts ...ClientOption) *goClient {
	options := &ClientOptions{
		network:  network,
		address:  address,
		password: password,
	}

	for _, opt := range opts {
		opt(options)
	}

	client := redis_v9.NewClient(&redis_v9.Options{
		Network:        options.network,
		Addr:           options.address,
		Password:       options.password,
		MaxActiveConns: options.maxActive,
		MaxIdleConns:   options.maxIdle,
	})

	return &goClient{
		Client: client,
	}
}

func (c *goClient) SetNEX(ctx context.Context, key, value string, expireSeconds int64) (int64, error) {
	if key == "" || value == "" {
		return -1, errors.New("redis SET keyNX or value can't be empty")
	}

	result, err := c.Client.SetArgs(ctx, key, value, redis_v9.SetArgs{
		Mode: "NX",                                                      // 仅当key不存在时设置
		TTL:  time.Duration(time.Duration(expireSeconds) * time.Second), // 设置过期时间
	}).Result()

	if err != nil {
		return -1, err
	}

	if result == "OK" {
		return 1, nil
	}

	return 0, nil
}

func (c *goClient) Eval(ctx context.Context, src string, keyCount int, keysAndArgs []interface{}) (interface{}, error) {
	var keys []string
	var args []interface{}

	if keyCount > 0 {
		keys = make([]string, keyCount)
		for i := 0; i < keyCount; i++ {
			if str, ok := keysAndArgs[i].(string); ok {
				keys[i] = str
			} else {
				keys[i] = fmt.Sprintf("%v", keysAndArgs[i])
			}
		}
	}

	if len(keysAndArgs) > keyCount {
		args = keysAndArgs[keyCount:]
	}

	return c.Client.Eval(ctx, src, keys, args).Result()
}
