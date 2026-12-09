// Package resp 定义出参基类。
package resp

// Resp 出参基类：业务出参（view object）结构体嵌入本结构作为标记，
// 对应 mago 的 AbstractViewObject（改名 resp，去掉 vo 命名）。
type Resp struct{}
