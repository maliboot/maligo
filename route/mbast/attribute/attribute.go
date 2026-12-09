// Package attribute 定义注解对象，从 easycli 的 mbast/attribute 移植。
package attribute

import "strings"

// Attribute 注解。
type Attribute interface {
	Name() string
	FQN() string
	InitArgs(args map[string]string) Attribute
}

// formatMiddlewaresDoc 把逗号分隔的中间件引用串拆成列表，保留大小写
// （如 "user/adapter/http.Auth,user/adapter/http.Log"）。
// 引用格式见 route.Generator.resolveMiddleware。
func formatMiddlewaresDoc(middlewaresDoc string) []string {
	result := make([]string, 0)
	for _, middleware := range strings.Split(middlewaresDoc, ",") {
		middleware = strings.TrimSpace(middleware)
		if middleware != "" {
			result = append(result, middleware)
		}
	}
	return result
}
