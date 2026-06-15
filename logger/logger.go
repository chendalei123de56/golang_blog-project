package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

// Log 全局日志实例
var Log *logrus.Logger

// Init 初始化日志配置
func Init() {
	Log = logrus.New()

	// 设置日志格式为 JSON 格式，方便后续分析
	Log.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
	})

	// 设置输出到标准输出
	Log.SetOutput(os.Stdout)

	// 设置日志级别
	Log.SetLevel(logrus.InfoLevel)
}
