package error

import "sync"

// msgRegistry 保存错误码到消息的映射，并发安全。
type msgRegistry struct {
	mu sync.RWMutex
	m  map[int]string
}

func (r *msgRegistry) set(code int, msg string) {
	r.mu.Lock()
	r.m[code] = msg
	r.mu.Unlock()
}

func (r *msgRegistry) get(code int) string {
	r.mu.RLock()
	msg := r.m[code]
	r.mu.RUnlock()
	return msg
}

// AppError 统一业务错误。实现 error 接口，Code 为 5 位错误码，
// Msg 为面向调用方的消息。
type AppError struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// New 用注册表里的默认消息构造错误。
func New(code int) *AppError {
	return &AppError{Code: code, Msg: Msg(code)}
}

// NewMsg 用自定义消息构造错误。
func NewMsg(code int, msg string) *AppError {
	return &AppError{Code: code, Msg: msg}
}

// Error 实现 error 接口。
func (e *AppError) Error() string {
	return e.Msg
}

// WithMsg 返回一个携带自定义消息的新错误，错误码不变。
func (e *AppError) WithMsg(msg string) *AppError {
	return &AppError{Code: e.Code, Msg: msg}
}

// StatusCode 返回该错误应使用的 HTTP 状态码。遵循 OpenEBot 约定：
// HTTP 恒为 200，仅服务器异常（CodeServerError）返回 500。实现该方法后，
// AppError 可直接交给 web.Fail 渲染。
func (e *AppError) StatusCode() int {
	if e.Code == CodeServerError {
		return 500
	}
	return 200
}
