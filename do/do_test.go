package do

import (
	"reflect"
	"testing"

	"go.laravel.com/db"
)

// userDO 演示具体 DO：嵌入 DataObject 并追加业务字段。
type userDO struct {
	DataObject
	Name string `db:"name"`
}

func TestColumns(t *testing.T) {
	fields := db.Fields(reflect.TypeFor[userDO]())
	cols := make(map[string]bool, len(fields))
	for _, f := range fields {
		cols[f.Column] = true
	}
	for _, want := range []string{"id", "created_at", "updated_at", "deleted_at", "name"} {
		if !cols[want] {
			t.Errorf("缺少列 %q，实际列映射: %v", want, cols)
		}
	}
}

func TestPrimaryKeyValue(t *testing.T) {
	d := DataObject{ID: 42}
	if d.PrimaryKey() != "id" {
		t.Fatalf("PrimaryKey() = %q, want id", d.PrimaryKey())
	}
	if d.PrimaryValue() != 42 {
		t.Fatalf("PrimaryValue() = %d, want 42", d.PrimaryValue())
	}
}

// 编译期断言：嵌入 DataObject 的类型满足 Model 约束。
var _ Model = userDO{}
