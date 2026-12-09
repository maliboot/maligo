// Package attribute 定义注解对象，从 easycli 的 mbast/attribute 移植。
package attribute

import "strings"

// Attribute 注解。
type Attribute interface {
	Name() string
	FQN() string
	InitArgs(args map[string]string) Attribute
}

// formatMiddlewaresDoc 把逗号分隔的中间件列表转成导入路径形式。
func formatMiddlewaresDoc(middlewaresDoc string) []string {
	var result = make([]string, 0)
	for _, middleware := range strings.Split(strings.ToUpper(middlewaresDoc), ",") {
		result = append(result, formatImport(middleware))
	}
	return result
}

// formatImport 把点分隔的导入串转成斜杠分隔。
func formatImport(importStr string) string {
	if strings.Contains(importStr, ".") {
		return strings.ReplaceAll(importStr, ".", "/")
	}
	return importStr
}
