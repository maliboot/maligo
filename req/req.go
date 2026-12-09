// Package req 定义入参基类。
package req

// Req 入参基类：业务入参结构体嵌入本结构即可获得可选的 UserId / RequestId。
// 对应 mago 的 AbstractDTO（改名 req，去掉 dto 命名）。
type Req struct {
	UserId    uint64 `json:"userId,omitempty" query:"userId"`
	RequestId string `json:"requestId,omitempty" query:"requestId"`
}
