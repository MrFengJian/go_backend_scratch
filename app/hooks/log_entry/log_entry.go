package log_entry

import "go.uber.org/zap/zapcore"

//单条日志就是一个结构体格式，本函数拦截每一条日志，您可以进行后续处理，例如：推送到阿里云日志、ElasticSearch等
func NewLogEntry(entry zapcore.Entry) error {
	// 看需要，将entry进行异步或者同步的推送，
	//go func(entry zapcore.Entry) {
	//
	//}(entry)
	return nil
}
