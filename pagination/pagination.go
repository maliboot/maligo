// Package pagination 定义 maligo 的分页响应体，包装 Laravel Go 的
// pagination.Paginator，字段名对齐基础抽象：pageIndex/pageSize/totalCount/totalPage/items。
package pagination

import (
	lgoPagination "go.laravel.com/pagination"
)

// PageResp 分页响应体。
type PageResp[T any] struct {
	PageIndex  int   `json:"pageIndex"`
	PageSize   int   `json:"pageSize"`
	TotalCount int   `json:"totalCount"`
	TotalPage  int   `json:"totalPage"`
	Items      []T   `json:"items"`
}

// NewPageResp 把 Laravel Go 的 Paginator 包装成分页响应体。
func NewPageResp[T any](p *lgoPagination.Paginator[T]) *PageResp[T] {
	return &PageResp[T]{
		PageIndex:  p.CurrentPage(),
		PageSize:   p.PerPage(),
		TotalCount: p.Total(),
		TotalPage:  p.LastPage(),
		Items:      p.Items(),
	}
}
