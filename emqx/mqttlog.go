package emqx

import (
	"context"
	"fmt"
	"log/slog"
	"os"
)

// 日志级别，映射到 slog.Level。
const (
	LevelDebug = slog.LevelDebug
	LevelInfo  = slog.LevelInfo
	LevelWarn  = slog.LevelWarn
	LevelError = slog.LevelError
)

// MQTTLog 适配 paho 的 mqtt.Logger 接口（Println/Printf）到 slog。
type MQTTLog struct {
	level slog.Level
	// logger 为 nil 时回退到默认 logger。
	logger *slog.Logger
}

// NewMQTTLog 构造指定级别的 MQTT 日志适配器。
func NewMQTTLog(l slog.Level) *MQTTLog {
	return &MQTTLog{level: l, logger: slog.Default()}
}

// Println 实现 mqtt.Logger。
func (l *MQTTLog) Println(v ...interface{}) {
	l.write(fmt.Sprintln(v...))
}

// Printf 实现 mqtt.Logger。
func (l *MQTTLog) Printf(format string, v ...interface{}) {
	l.write(fmt.Sprintf(format, v...))
}

func (l *MQTTLog) write(msg string) {
	l.safe().Log(context.Background(), l.level, msg, "component", "mqtt")
}

// safe 返回可用 logger，避免 nil 时 panic。
func (l *MQTTLog) safe() *slog.Logger {
	if l.logger != nil {
		return l.logger
	}
	return slog.New(slog.NewTextHandler(os.Stderr, nil))
}

// logError 使用默认 logger 记录 MQTT 错误。
func logError(format string, args ...interface{}) {
	slog.Default().Error(fmt.Sprintf(format, args...))
}
