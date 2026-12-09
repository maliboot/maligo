// Package response 定义 maligo 的统一响应信封 {code,msg,data}。
//
// 成功 code = 0，data 为业务数据；失败时 code 为 5 位错误码，data 恒为空对象。
// 使用 Laravel Go 原生能力：JSON 信封可直接交给 web.JSON 序列化，错误信封
// 可通过 JSONError 转为 *web.Response（服务器异常时 HTTP 500，其余 200）。
package response

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	maliErr "github.com/maliboot/maligo/error"
)

// Resp 统一响应信封。
type Resp struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

// Ok 构造成功响应。data 为 nil 时填充为空对象，保证 data 恒为 JSON 对象而非 null。
func Ok(data any) *Resp {
	if data == nil {
		data = map[string]any{}
	}
	return &Resp{Code: maliErr.CodeSuccess, Msg: maliErr.Msg(maliErr.CodeSuccess), Data: data}
}

// Fail 根据 err 构造失败响应。若 err 是 *maliErr.AppError，则透传其
// Code/Msg；否则按服务器异常（10005）处理，并携带原始错误消息。
func Fail(err error) *Resp {
	var ae *maliErr.AppError
	if errors.As(err, &ae) {
		return FailCode(ae.Code, ae.Msg)
	}
	return FailCode(maliErr.CodeServerError, err.Error())
}

// FailCode 用指定错误码与消息构造失败响应。
func FailCode(code int, msg string) *Resp {
	if msg == "" {
		msg = maliErr.Msg(code)
	}
	return &Resp{Code: code, Msg: msg, Data: map[string]any{}}
}

// Status 返回该响应应使用的 HTTP 状态码：成功与一般业务错误为 200，
// 服务器异常（10005）为 500。
func (r *Resp) Status() int {
	if r.Code == maliErr.CodeServerError {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

// JSON 把 data 包成成功信封并转成 *web.Response。
func JSON(data any) *web.Response {
	return web.JSON(Ok(data))
}

// JSONError 把 err 包成错误信封并转成 *web.Response；服务器异常时 HTTP 500。
func JSONError(err error) *web.Response {
	resp := Fail(err)
	return web.JSON(resp).WithStatus(resp.Status())
}
