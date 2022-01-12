package db

import (
	"backend_scratch/config"
	"backend_scratch/internal/constants"
	"backend_scratch/internal/db/dto"
	"backend_scratch/internal/db/plugins"
	"backend_scratch/internal/vars"
	"backend_scratch/pkg/logging"
	"backend_scratch/pkg/pass"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	_ "gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	_ "gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	_ "gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"os"
	"path/filepath"
	"sync"
)

var db *gorm.DB
var once sync.Once

func init() {
	once.Do(func() {
		appConfig := config.GetAppConfig()
		dbType := appConfig.Db.Type
		dbUrl := appConfig.Db.Url
		var dialector gorm.Dialector
		var err error
		switch dbType {
		case "sqlite3", "sqlite":
			fullPath := filepath.Join(vars.BasePath, dbUrl)
			if err = os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
				logging.Fatal("failed to prepare sqlite db dir ", zap.Error(err))
				panic(err)
			}
			dialector = sqlite.Open(dbUrl)
			break
		case "mysql":
			dialector = mysql.Open(dbUrl)
		case "postgres":
			dialector = postgres.Open(dbUrl)
		default:
			panic(errors.New("unsupported db type:" + dbType))
		}

		db, err = gorm.Open(dialector, &gorm.Config{
			PrepareStmt: true,
		})
		if err != nil {
			logging.Fatal("failed to open db connection", zap.Error(err))
			panic(err)
		}
		// 显示SQL语句
		if appConfig.Debug.ShowSql {
			db = db.Debug()
		}
		if dbType == "mysql" {
			db.Set("gorm:table_options", "ENGINE=InnoDB CHARSET=utf8mb4")
		}
		sqlDB, err := db.DB()
		if err != nil {
			logging.Fatal("failed to open db db", zap.Error(err))
			panic(err)
		}

		// 设置连接池 用于设置最大打开的连接数，默认值为0表示不限制.设置最大的连接数，可以避免并发太高导致连接mysql出现too many connections的错误。
		sqlDB.SetMaxOpenConns(appConfig.Db.MaxOpenConnections)
		// 设置最大连接数 用于设置闲置的连接数.设置闲置的连接数则当开启的一个连接使用完成后可以放在池里等候下一次使用。
		sqlDB.SetMaxIdleConns(appConfig.Db.MaxIdleConnections)
		// 设置最大连接超时
		sqlDB.SetMaxIdleConns(appConfig.Db.ConnMaxLifeTime)

		// 使用插件
		if appConfig.Trace.Sql {
			if err = db.Use(&plugins.TracePlugin{}); err != nil {
				logging.Fatal("failed to use trace plugin", zap.Error(err))
				panic(err)
			}
		}
		if err = db.AutoMigrate(&dto.Version{}, &dto.User{}, &dto.Role{}); err != nil {
			panic(err)
		}
		initialDb()
	})
}

func initialDb() {
	version := dto.Version{}
	if err := db.First(&version).Error; err != nil {
		if err != gorm.ErrRecordNotFound {
			panic(err)
		}
	}
	if version.Version == 0 {
		tx := db.Begin()
		var err error
		defer func() {
			if err1 := recover(); err1 != nil {
				logging.Errorf("unexpected error breaks db initial [%v]", err)
				tx.Rollback()
			} else if err != nil {
				logging.Errorf("error breaks db initial [%v]", err)
				tx.Rollback()
			} else {
				tx.Commit()
			}
		}()

		users := []dto.User{
			{
				Username: constants.DefaultAdmin,
				Password: pass.GenerateHashPassword(constants.DefaultPassword),
				State:    constants.StateNormal,
				Role:     constants.DefaultAdmin,
			},
			{
				Username: constants.DefaultUserRole,
				Password: pass.GenerateHashPassword(constants.DefaultPassword),
				State:    constants.StateNormal,
				Role:     constants.DefaultUserRole,
			},
		}
		if err = tx.Create(users).Error; err != nil {
			logging.Errorf("failed to create default users [%v]", err)
			return
		}

		roles := []dto.Role{
			{
				Name:  constants.DefaultAdmin,
				State: constants.StateNormal,
			},
			{
				Name:  constants.DefaultUserRole,
				State: constants.StateNormal,
			},
		}

		if err = tx.Create(roles).Error; err != nil {
			logging.Errorf("failed to create default roles [%v]", err)
			return
		}

		version.Version = 1
		if err = tx.Create(&version).Error; err != nil {
			logging.Errorf("failed to update version [%v]", err)
			return
		}
	}
}

func GetDbHandler() *gorm.DB {
	return db
}

func Close() error {
	if db == nil {
		return nil
	}
	conn, err := db.DB()
	if err != nil {
		logging.Error("failed to get db conn", zap.Error(err))
		return err
	}
	if err = conn.Close(); err != nil {
		logging.Fatal("failed to close db conn", zap.Error(err))
		return err
	}
	return nil
}
