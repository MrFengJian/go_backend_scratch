package cache

import (
	"backend_scratch/config"
	"github.com/allegro/bigcache/v2"
	"time"
)

type cacher interface {
	Set(key string, entry []byte) error
	Delete(key string) error
	Get(key string) ([]byte, error)
}

var cache cacher

func init() {
	appConfig := config.GetAppConfig()
	cacheConfig := bigcache.DefaultConfig(time.Duration(appConfig.Cache.TTL) * time.Minute)
	cache, _ = bigcache.NewBigCache(cacheConfig)
}
