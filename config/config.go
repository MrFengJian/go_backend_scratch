package config

import (
	"backend_scratch/internal/vars"
	"fmt"
	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
	"log"
	"path/filepath"
	"sync"
)

var appConfig *appConf
var once sync.Once
var locker sync.RWMutex

func init() {
	once.Do(func() {
		loadConfig()
	})
}

func loadConfig() {
	// 自动解析环境变量来覆盖配置文件
	viper.AutomaticEnv()

	conf := viper.New()
	fmt.Println(vars.BasePath)
	conf.AddConfigPath(filepath.Join(vars.BasePath, "config"))
	conf.SetConfigName("config")
	conf.SetConfigType("yaml")

	if err := conf.ReadInConfig(); err != nil {
		log.Fatal("failed to read config ", err)
	}
	appConfig = new(appConf)
	if err := conf.Unmarshal(appConfig); err != nil {
		log.Fatal("invalid config value", err)
	}
	conf.OnConfigChange(func(changeEvent fsnotify.Event) {
		if changeEvent.Op.String() == "WRITE" {
			log.Println("config.yml is changed,reload")
			if err := conf.ReadInConfig(); err != nil {
				log.Fatal("failed to read config ", err)
			}
			locker.Lock()
			defer locker.Unlock()
			appConfig = new(appConf)
			if err := conf.Unmarshal(appConfig); err != nil {
				log.Fatal("invalid config value", err)
			}
		}
	})
	conf.WatchConfig()
}

func GetAppConfig() *appConf {
	locker.RLock()
	defer locker.RUnlock()
	return appConfig
}

type appConf struct {
	AppName              string
	AppDebug             bool
	AppLang              string
	MaxRequestsPerSecond int
	Http                 struct {
		Address string
		Port    int
	}
	Trace struct {
		Request bool
		Sql     bool
	}
	Prometheus bool
	Logging    struct {
		Level      string
		OutputPath string
		MaxBackups int
		MaxSize    int
		MaxAge     int
		AccessLog  string
	}
	Debug struct {
		PrettyResponse bool
		ShowSql        bool
	}
	Cache struct {
		Type string
		TTL  int
	}
	Auth struct {
		JwtIssuerKey   string
		JwtSignKey     string
		ExpiredMinutes int
		ModelPath      string
	}
	Db struct {
		Type               string
		Url                string
		MaxOpenConnections int
		MaxIdleConnections int
		ConnMaxLifeTime    int
	}
	Mail struct {
		Host string
		Port int
		User string
		Pass string
		To   string
	}
}
