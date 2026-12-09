package pagination

import (
	"testing"

	lgoPagination "go.laravel.com/pagination"
)

func TestNewPageResp(t *testing.T) {
	p := lgoPagination.New([]string{"a", "b"}, 5, lgoPagination.Page{Number: 1, Size: 2})
	r := NewPageResp(p)

	if len(r.Items) != 2 || r.Items[0] != "a" || r.Items[1] != "b" {
		t.Fatalf("Items = %v", r.Items)
	}
	if r.TotalCount != 5 {
		t.Fatalf("TotalCount = %d, want 5", r.TotalCount)
	}
	if r.TotalPage != 3 {
		t.Fatalf("TotalPage = %d, want 3", r.TotalPage)
	}
	if r.PageIndex != 1 {
		t.Fatalf("PageIndex = %d, want 1", r.PageIndex)
	}
	if r.PageSize != 2 {
		t.Fatalf("PageSize = %d, want 2", r.PageSize)
	}
}
