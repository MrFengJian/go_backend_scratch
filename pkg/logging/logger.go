package logging

import (
	"backend_scratch/config"
	"backend_scratch/pkg/logging/log_entry"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
	"os"
	"sync"
)

var Logger *zap.Logger
var SugarLogger *zap.SugaredLogger

var once sync.Once

func init() {
	// 初始化日志
	once.Do(func() {
		initLogger()
	})
}

func initLogger() {
	appConfig := config.GetAppConfig()
	encoderConfig := zap.NewDevelopmentEncoderConfig()
	level := zap.InfoLevel
	switch appConfig.Logging.Level {
	case "DEBUG":
		level = zap.DebugLevel
	case "INFO":
		level = zap.InfoLevel
	case "WARN":
		level = zap.WarnLevel
	default:
		level = zap.InfoLevel
	}
	// RFC3339     = "2006-01-02T15:04:05Z07:00"
	encoderConfig.EncodeTime = zapcore.RFC3339TimeEncoder
	encoderConfig.FunctionKey = "func"
	encoder := zapcore.NewJSONEncoder(encoderConfig) // 日志编码

	cores := make([]zapcore.Core, 0)
	// 日志输出到console上
	consoleWriter := zapcore.AddSync(os.Stdout)
	consoleCore := zapcore.NewCore(encoder, consoleWriter, level)
	cores = append(cores, consoleCore)

	// 组合输出至文件，文件滚动
	if !appConfig.AppDebug && appConfig.Logging.OutputPath != "" {
		lumberJackLogger := &lumberjack.Logger{
			Filename:   appConfig.Logging.OutputPath, //日志文件的位置
			MaxSize:    appConfig.Logging.MaxSize,    //在进行切割之前，日志文件的最大大小（以MB为单位）
			MaxBackups: appConfig.Logging.MaxBackups, //保留旧文件的最大个数
			MaxAge:     appConfig.Logging.MaxAge,     //保留旧文件的最大天数
			Compress:   true,                         //是否压缩/归档旧文件
		}
		fileWriter := zapcore.AddSync(lumberJackLogger)
		// 开始初始化zap日志核心参数，
		//参数一：编码器
		//参数二：写入器，输出写出
		//参数三：参数级别，debug级别支持后续调用的所有函数写日志，如果是 fatal 高级别，则级别>=fatal 才可以写日志
		fileCore := zapcore.NewCore(encoder, fileWriter, level)
		cores = append(cores, fileCore)
	}
	tee := zapcore.NewTee(cores...)
	Logger = zap.New(tee, zap.AddCaller(), zap.Hooks(log_entry.NewLogEntry))
	SugarLogger = Logger.Sugar()
}

func Debug(s string, field ...zap.Field) {
	Logger.Debug(s, field...)
}

func Info(msg string, field ...zap.Field) {
	Logger.Info(msg, field...)
}

func Warnf(template string, args ...interface{}) {
	SugarLogger.Warnf(template, args...)
}

func Error(s string, field ...zap.Field) {
	Logger.Error(s, field...)
}

func Errorf(template string, args ...interface{}) {
	SugarLogger.Errorf(template, args...)
}

func Fatal(s string, field ...zap.Field) {
	Logger.Fatal(s, field...)
}

func Fatalf(template string, args ...interface{}) {
	SugarLogger.Fatalf(template, args...)
}

func Infof(template string, args ...interface{}) {
	SugarLogger.Infof(template, args...)
}
