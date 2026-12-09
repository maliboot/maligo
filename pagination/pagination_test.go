package pagination

import (
	"testing"

	lgoPagination "go.laravel.com/pagination"
)

func TestNewPageResp(t *testing.T) {
	p := lgoPagination.New([]string{"a", "b"}, 5, lgoPagination.Page{Number: 1, Size: 2})
	r := NewPageResp(p)

	if len(r.List) != 2 || r.List[0] != "a" || r.List[1] != "b" {
		t.Fatalf("List = %v", r.List)
	}
	if r.Total != 5 {
		t.Fatalf("Total = %d, want 5", r.Total)
	}
	if r.PageIndex != 1 {
		t.Fatalf("PageIndex = %d, want 1", r.PageIndex)
	}
	if r.PageSize != 2 {
		t.Fatalf("PageSize = %d, want 2", r.PageSize)
	}
}
