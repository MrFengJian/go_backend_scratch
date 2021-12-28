package config

import (
	"backend_scratch/internal/vars"
	"fmt"
	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
	"log"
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
	conf.AddConfigPath(vars.BasePath)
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
	AppName  string
	AppDebug bool
	Http     Http
	Logging  Logging
	Debug    Debug
	Token    Token
	Db       Db
}

type Db struct {
	Type               string
	Url                string
	MaxOpenConnections int
	MaxIdleConnections int
}

type Token struct {
	JwtIssuerKey   string
	JwtSignKey     string
	ExpiredMinutes int
}

type Http struct {
	Address string
	Port    int
}

type Logging struct {
	Level      string
	OutputPath string
	MaxBackups int
	MaxSize    int
	MaxAge     int
	AccessLog  string
}

type Debug struct {
	PrettyResponse bool
	ShowSql        bool
}
