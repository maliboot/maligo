package attribute

import (
	"log"
	"strings"
)

// RequestMapping 注解：标记动作方法与 HTTP 方法，可带 auth 与 middlewares。
// 形如 #[RequestMapping("create", "post")] 或
// #[RequestMapping(path:"create", methods:"post",
// auth:"user/adapter/http.Auth", middlewares:"user/adapter/http.Log")]。
type RequestMapping struct {
	Path        string
	Methods     []string
	Auth        string
	Middlewares []string
}

// Name 返回注解名。
func (r *RequestMapping) Name() string { return "RequestMapping" }

// FQN 返回注解全限定名。
func (r *RequestMapping) FQN() string { return "RequestMapping" }

// InitArgs 解析注解参数（支持位置参数或命名参数）。
func (r *RequestMapping) InitArgs(args map[string]string) Attribute {
	if path, ok := args["0"]; ok {
		r.Path = path
		if methods, ok := args["1"]; ok {
			r.Methods = r.formatMethodsDoc(methods)
		} else {
			log.Printf("注解[RequestMapping]参数异常, Path:[%s], args:%v", r.Path, args)
			return r
		}
		if auth, ok := args["2"]; ok {
			r.Auth = auth
		}
		if middlewares, ok := args["3"]; ok {
			r.Middlewares = formatMiddlewaresDoc(middlewares)
		}

		return r
	}

	if path, ok := args["path"]; ok {
		r.Path = path
	}
	if methods, ok := args["methods"]; ok {
		r.Methods = r.formatMethodsDoc(methods)
	}
	if auth, ok := args["auth"]; ok {
		r.Auth = auth
	}
	if middlewares, ok := args["middlewares"]; ok {
		r.Middlewares = formatMiddlewaresDoc(middlewares)
	}
	return r
}

func (r *RequestMapping) formatMethodsDoc(methodsDoc string) []string {
	return strings.Split(strings.ToUpper(methodsDoc), ",")
}

// GetPathByPrefix 结合控制器前缀得到完整路径；路径以 / 开头时视为绝对路径。
func (r *RequestMapping) GetPathByPrefix(prefix string) string {
	if len(r.Path) > 0 && r.Path[0] == '/' {
		return r.Path
	}

	return prefix + "/" + r.Path
}
