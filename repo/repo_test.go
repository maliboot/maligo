package repo

import (
	"context"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/pagination"

	"github.com/maliboot/maligo/do"
)

// userDO 测试用 DO。
type userDO struct {
	do.DataObject
	Name string `db:"name"`
}

// TableName 固定表名，避免依赖复数化规则。
func (userDO) TableName() string { return "users" }

func setup(t *testing.T) context.Context {
	t.Helper()
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatalf("打开内存 sqlite 失败: %v", err)
	}
	ctx := conn.Context(context.Background())
	_, err = db.Exec(ctx, `CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		deleted_at DATETIME NULL
	)`)
	if err != nil {
		t.Fatalf("建表失败: %v", err)
	}
	return ctx
}

func TestCRUD(t *testing.T) {
	ctx := setup(t)
	r := New[userDO]()

	// Create 回填自增主键。
	u := userDO{Name: "alice"}
	if err := r.Create(ctx, &u); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if u.ID == 0 {
		t.Fatal("Create 后 ID 应为自增值")
	}

	// Find。
	got, err := r.Find(ctx, u.ID)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if got.Name != "alice" {
		t.Fatalf("Find.Name = %q, want alice", got.Name)
	}

	// First。
	first, err := r.First(ctx, [][]string{{"name", "alice"}})
	if err != nil {
		t.Fatalf("First: %v", err)
	}
	if first.ID != u.ID {
		t.Fatalf("First.ID = %d, want %d", first.ID, u.ID)
	}

	// Update。
	if err := r.Update(ctx, u.ID, db.Values{"name": "bob"}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, _ = r.Find(ctx, u.ID)
	if got.Name != "bob" {
		t.Fatalf("Update 后 Name = %q, want bob", got.Name)
	}

	// Get。
	list, err := r.Get(ctx, [][]string{{"name", "bob"}}, 0)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(list) != 1 || list[0].Name != "bob" {
		t.Fatalf("Get 结果 = %+v", list)
	}

	// Paginate。
	pg, err := r.Paginate(ctx, pagination.Page{Number: 1, Size: 10}, nil, "")
	if err != nil {
		t.Fatalf("Paginate: %v", err)
	}
	if pg.Total() != 1 || len(pg.Items()) != 1 {
		t.Fatalf("Paginate total=%d items=%d", pg.Total(), len(pg.Items()))
	}

	// Delete（软删除）。
	n, err := r.Delete(ctx, u.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if n != 1 {
		t.Fatalf("Delete 影响 %d 行, want 1", n)
	}

	// 软删后 Find 应查不到（自动过滤 deleted_at IS NULL）。
	if _, err := r.Find(ctx, u.ID); err == nil {
		t.Fatal("软删后 Find 应返回 NotFoundError")
	}
}

func TestWithTransaction(t *testing.T) {
	ctx := setup(t)
	r := New[userDO]()

	err := r.WithTransaction(ctx, func(txCtx context.Context) error {
		u := userDO{Name: "tx"}
		if err := r.Create(txCtx, &u); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WithTransaction: %v", err)
	}

	list, err := r.Get(ctx, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("事务提交后应有 1 条记录, got %d", len(list))
	}
}
