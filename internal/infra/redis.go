package infra

import (
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct{ client *redis.Client }

func NewCache() Cache {
	return Cache{redis.NewClient(&redis.Options{Addr: "redis:6379", DialTimeout: 300 * time.Millisecond, MaxRetries: -1})}
}

func (c Cache) Get(key string) []byte { b, _ := c.client.Get(bg, key).Bytes(); return b }

func (c Cache) Put(key string, b []byte) { c.client.Set(bg, key, b, time.Minute) }
