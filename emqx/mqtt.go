// Package emqx MQTT 客户端封装，从 mago 的 emqx/ 移植（底层 paho.mqtt.golang，
// 无 Laravel Go 原生替代）。日志从 hertz hlog 改为标准库 log/slog。
package emqx

import (
	"context"
	"fmt"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Config MQTT 连接配置。
type Config struct {
	Enable   bool
	Host     string
	Port     int
	Username string
	Password string
}

// MQTT MQTT 客户端。
type MQTT struct {
	cfg Config

	client     mqtt.Client
	msgHandler mqtt.MessageHandler
	status     bool
}

// NewMQTT 构造 MQTT 客户端；未启用时返回 nil。
func NewMQTT(cfg Config) *MQTT {
	if !cfg.Enable {
		return nil
	}

	mqtt.ERROR = NewMQTTLog(LevelError)
	mqtt.WARN = NewMQTTLog(LevelWarn)
	mqtt.CRITICAL = NewMQTTLog(LevelError)
	return &MQTT{cfg: cfg}
}

// SetMsgHandler 设置默认消息回调。
func (m *MQTT) SetMsgHandler(handler mqtt.MessageHandler) {
	m.msgHandler = handler
}

// GetStatus 返回连接状态。
func (m *MQTT) GetStatus() bool {
	return m.status
}

// Start 建立连接。
func (m *MQTT) Start(_ context.Context) error {
	opts := mqtt.NewClientOptions().AddBroker(fmt.Sprintf("%s:%d", m.cfg.Host, m.cfg.Port)).
		SetClientID(fmt.Sprintf("%s_%d", "emqx_sdk", time.Now().Unix()))

	opts.SetKeepAlive(60 * time.Second)
	if m.msgHandler != nil {
		opts.SetDefaultPublishHandler(m.msgHandler)
	}
	opts.SetUsername(m.cfg.Username)
	opts.SetPassword(m.cfg.Password)

	c := mqtt.NewClient(opts)
	token := c.Connect()
	if token.Wait() && token.Error() != nil {
		return token.Error()
	}

	m.client = c
	m.status = true
	return nil
}

// Stop 断开连接。
func (m *MQTT) Stop(_ context.Context) error {
	time.Sleep(time.Second * 3)
	if m.client != nil {
		m.client.Disconnect(250)
	}
	return nil
}

// Subscribe 订阅主题。
func (m *MQTT) Subscribe(topic string, qos byte, callback mqtt.MessageHandler) error {
	if token := m.client.Subscribe(topic, qos, callback); token.Wait() && token.Error() != nil {
		return token.Error()
	}
	return nil
}

// Unsubscribe 取消订阅。
func (m *MQTT) Unsubscribe(topic string) error {
	if token := m.client.Unsubscribe(topic); token.Wait() && token.Error() != nil {
		return token.Error()
	}
	return nil
}

// Publish 发布消息。
func (m *MQTT) Publish(topic string, qos byte, retained bool, data interface{}) bool {
	return m.RawPublish(topic, qos, retained, data)
}

// RawPublish 发布原生消息。
func (m *MQTT) RawPublish(topic string, qos byte, retained bool, payload interface{}) bool {
	token := m.client.Publish(topic, qos, retained, payload)
	if token.Error() != nil {
		logError("mqtt.publish失败.0, topic:%s, payload:%v, err:%+v", topic, payload, token.Error())
		return false
	}
	res := token.WaitTimeout(time.Second * 5)
	if !res {
		logError("mqtt.publish失败.1, topic:%s, payload:%v, err:%+v", topic, payload, token.Error())
	}
	return res
}
