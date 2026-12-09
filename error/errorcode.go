// Package error 定义 maligo 的统一业务错误与 5 位错误码体系。
//
// 对齐 OpenEBot 约定：成功 code = 0，错误码为 5 位 int（前 2 位模块 +
// 后 3 位顺序），模块前缀 10 = common、11 = user。HTTP 状态码恒为 200，
// 仅服务器异常（10005）返回 500。
package error

// 模块前缀（5 位错误码的前 2 位）。
const (
	ModuleCommon = 10 // 通用模块
	ModuleUser   = 11 // 用户模块
)

// 错误码常量（5 位 int）。
const (
	// 通用模块（10）
	CodeSuccess               = 0     // 成功
	CodeTimeout               = 10001 // 请求超时
	CodeBadRequest            = 10002 // 客户端错误
	CodeNotFound              = 10003 // 资源未找到
	CodeInvalidParams         = 10004 // 非法的参数
	CodeServerError           = 10005 // 服务器异常
	CodeUnauthorized          = 10006 // 未认证
	CodeNoRepetitionOperation = 10007 // 禁止重复操作
	CodeAccessDenied          = 10008 // 没有权限

	// 用户模块（11）
	CodeUserLoginFailed    = 11001 // 用户或密码错误
	CodeUserTokenInvalid   = 11002 // 非法 token
	CodeUserSessionExpired = 11003 // token 过期
	CodeUserUnauthorized   = 11004 // 未认证, 没有 token
	CodeUserAuthFailed     = 11005 // 认证失败
)

// errMsg 是错误码 -> 消息的注册表。锁保护 map 本身，因为注册表会在
// 应用启动阶段（init）被并发扩展。
var errMsg = &msgRegistry{
	m: map[int]string{
		CodeSuccess:               "ok",
		CodeTimeout:               "请求超时",
		CodeBadRequest:            "客户端错误",
		CodeNotFound:              "资源未找到",
		CodeInvalidParams:         "非法的参数",
		CodeServerError:           "服务器异常",
		CodeUnauthorized:          "未认证",
		CodeNoRepetitionOperation: "禁止重复操作",
		CodeAccessDenied:          "没有权限",
		CodeUserLoginFailed:       "用户或密码错误",
		CodeUserTokenInvalid:      "非法token",
		CodeUserSessionExpired:    "token过期",
		CodeUserUnauthorized:      "未认证,没有token",
		CodeUserAuthFailed:        "认证失败",
	},
}

// InitErrorCodeMsg 注册（或覆盖）错误码对应的消息。业务方通常在 init()
// 中调用，以扩展自己的模块错误码。
func InitErrorCodeMsg(code int, msg string) {
	errMsg.set(code, msg)
}

// Msg 返回错误码对应的消息；未注册时返回空字符串。
func Msg(code int) string {
	return errMsg.get(code)
}
