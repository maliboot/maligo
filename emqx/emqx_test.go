package emqx

import (
	"context"
	"testing"
)

func TestNewMQTTDisabled(t *testing.T) {
	if NewMQTT(Config{Enable: false}) != nil {
		t.Fatal("未启用时应返回 nil")
	}
}

func TestNewMQTTLog(t *testing.T) {
	l := NewMQTTLog(LevelError)
	// 不 panic 即可；输出写入默认 logger。
	l.Println("x")
	l.Printf("y %d", 1)
}

// 编译期检查：MQTTLog 满足 paho 的日志接口签名。
var _ interface {
	Println(v ...interface{})
	Printf(format string, v ...interface{})
} = (*MQTTLog)(nil)

// 编译期检查：MQTT 的启动/停止签名。
var _ = func(m *MQTT) {
	_ = m.Start(context.Background())
	_ = m.Stop(context.Background())
	_ = m.GetStatus()
}
