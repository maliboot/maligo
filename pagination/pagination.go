// Package pagination 定义 maligo 的分页响应体，包装 Laravel Go 的
// pagination.Paginator，字段名对齐 OpenEBot 约定：list/total/pageIndex/pageSize。
package pagination

import (
	lgoPagination "go.laravel.com/pagination"
)

// PageResp 分页响应体。
type PageResp[T any] struct {
	List      []T `json:"list"`
	Total     int `json:"total"`
	PageIndex int `json:"pageIndex"`
	PageSize  int `json:"pageSize"`
}

// NewPageResp 把 Laravel Go 的 Paginator 包装成 OpenEBot 风格的分页响应体。
func NewPageResp[T any](p *lgoPagination.Paginator[T]) *PageResp[T] {
	return &PageResp[T]{
		List:      p.Items(),
		Total:     p.Total(),
		PageIndex: p.CurrentPage(),
		PageSize:  p.PerPage(),
	}
}
