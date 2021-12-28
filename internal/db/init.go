package db

import (
	"backend_scratch/config"
	"backend_scratch/internal/db/dto"
	"backend_scratch/internal/vars"
	"backend_scratch/pkg/logging"
	"backend_scratch/pkg/tools"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
	_ "github.com/jinzhu/gorm/dialects/postgres"
	_ "github.com/jinzhu/gorm/dialects/sqlite"
	"go.uber.org/zap"
	"os"
	"path/filepath"
	"sync"
)

var conn *gorm.DB
var once sync.Once

func init() {
	once.Do(func() {
		appConfig := config.GetAppConfig()
		dbType := appConfig.Db.Type
		dbUrl := appConfig.Db.Url
		if dbType == "sqlite3" || dbType == "sqlite" {
			fullPath := filepath.Join(vars.BasePath, dbUrl)
			if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
				logging.Logger.Fatal("failed to prepare sqlite db dir ", zap.Error(err))
			}
		}
		var err error
		conn, err = gorm.Open(dbType, dbUrl)
		if err != nil {
			logging.Logger.Fatal("failed to open db connection", zap.Error(err))
			return
		}
		// 显示SQL语句
		if appConfig.Debug.ShowSql {
			conn = conn.Debug()
		}
		if dbType == "mysql" {
			conn.Set("gorm:table_options", "ENGINE=InnoDB CHARSET=utf8mb4")
		}
		if appConfig.Db.MaxOpenConnections != 0 {
			conn.DB().SetMaxOpenConns(appConfig.Db.MaxOpenConnections)
		}
		if appConfig.Db.MaxIdleConnections != 0 {
			conn.DB().SetMaxIdleConns(appConfig.Db.MaxIdleConnections)
		}
		if err := conn.AutoMigrate(&dto.Version{}, &dto.User{}).Error; err != nil {
			panic(err)
		}
		initialDb()
	})
}

func initialDb() {
	version := dto.Version{}
	if err := conn.First(&version).Error; err != nil {
		if !gorm.IsRecordNotFoundError(err) {
			panic(err)
		}
	}
	if version.Version == 0 {
		tx := conn.Begin()
		var err error
		defer func() {
			if err1 := recover(); err1 != nil {
				logging.SugarLogger.Errorf("unexpected error breaks db initial [%v]", err)
				tx.Rollback()
			} else if err != nil {
				logging.SugarLogger.Errorf("error breaks db initial [%v]", err)
				tx.Rollback()
			} else {
				tx.Commit()
			}
		}()

		user := &dto.User{
			Username: "admin",
			Password: tools.GenerateHashPassword("admin"),
		}
		if err = tx.Create(user).Error; err != nil {
			logging.SugarLogger.Errorf("failed to create default admin [%v]", err)
			return
		}
		version.Version = 1
		if err = tx.Create(&version).Error; err != nil {
			logging.SugarLogger.Errorf("failed to update version [%v]", err)
			return
		}
	}
}

func GetDbHandler() *gorm.DB {
	return conn
}
