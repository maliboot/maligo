// Package repo 定义 maligo 的仓储抽象：把 AbstractRepository /
// CmdRepository / QryRepository 合并为单一仓储，直接操作 DO（去掉 Entity）。
//
// 底层使用 Laravel Go 的 model.Query 构建查询、db.Transaction 管理事务，
// 分页复用 pagination.Paginator。读取自动过滤软删（deleted_at IS NULL），
// 删除为软删除（写 deleted_at）。
package repo

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"github.com/maliboot/maligo/do"
)

// Repository 仓储接口：CRUD + 分页 + 事务。
type Repository[T do.Model] interface {
	Find(ctx context.Context, id int64) (*T, error)
	First(ctx context.Context, where [][]string) (*T, error)
	Last(ctx context.Context, where [][]string) (*T, error)
	Get(ctx context.Context, where [][]string, limit int) ([]T, error)
	Paginate(ctx context.Context, page pagination.Page, where [][]string, orderByRaw string) (*pagination.Paginator[T], error)
	Create(ctx context.Context, m *T) error
	Update(ctx context.Context, id int64, values db.Values) error
	Delete(ctx context.Context, ids ...int64) (int64, error)
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

// AbstractRepository 仓储实现。零值可用，无内部状态；连接取自 ctx（Laravel Go
// 约定），因此天然支持 db.Transaction 内共享事务。
type AbstractRepository[T do.Model] struct{}

// New 构造仓储。返回类型是抽象实现本身，业务方通过结构体嵌入或类型别名复用。
func New[T do.Model]() *AbstractRepository[T] {
	return &AbstractRepository[T]{}
}

// base 返回一个已过滤软删行的查询构建器。
func (r *AbstractRepository[T]) base(ctx context.Context) *model.Builder[T] {
	return model.Query[T]().WhereNull("deleted_at")
}

// pk 返回泛型 DO 的主键列名，供排序/更新/删除按主键定位时使用，
// 避免硬编码 "id"。
func (r *AbstractRepository[T]) pk() string {
	return (*new(T)).PrimaryKey()
}

// Find 按主键查找单条记录；未命中返回 *db.NotFoundError。
func (r *AbstractRepository[T]) Find(ctx context.Context, id int64) (*T, error) {
	m, err := r.base(ctx).Find(ctx, id)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// First 按条件取第一条记录；未命中返回 *db.NotFoundError。
func (r *AbstractRepository[T]) First(ctx context.Context, where [][]string) (*T, error) {
	m, err := r.apply(r.base(ctx), where).First(ctx)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// Last 按条件取最后一条（主键倒序）记录；未命中返回 *db.NotFoundError。
func (r *AbstractRepository[T]) Last(ctx context.Context, where [][]string) (*T, error) {
	m, err := r.apply(r.base(ctx), where).OrderByDesc(r.pk()).First(ctx)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// Get 按条件查询；limit <= 0 时不限量。
func (r *AbstractRepository[T]) Get(ctx context.Context, where [][]string, limit int) ([]T, error) {
	b := r.apply(r.base(ctx), where)
	if limit > 0 {
		b = b.Limit(limit)
	}
	return b.Get(ctx)
}

// Paginate 分页查询。orderByRaw 为空时按主键倒序。
func (r *AbstractRepository[T]) Paginate(ctx context.Context, page pagination.Page, where [][]string, orderByRaw string) (*pagination.Paginator[T], error) {
	b := r.apply(r.base(ctx), where)
	if orderByRaw != "" {
		b = b.OrderByRaw(orderByRaw)
	} else {
		b = b.OrderByDesc(r.pk())
	}
	return b.Paginate(ctx, page)
}

// Create 插入一条记录；写入后回填自增主键与时间戳。
func (r *AbstractRepository[T]) Create(ctx context.Context, m *T) error {
	return model.Create(ctx, m)
}

// Update 按主键更新指定列；自动维护 updated_at。
func (r *AbstractRepository[T]) Update(ctx context.Context, id int64, values db.Values) error {
	_, err := r.base(ctx).WhereEq(r.pk(), id).Update(ctx, values)
	return err
}

// Delete 软删除：写入 deleted_at（并自动维护 updated_at），返回受影响行数。
func (r *AbstractRepository[T]) Delete(ctx context.Context, ids ...int64) (int64, error) {
	ids = slices.DeleteFunc(ids, func(id int64) bool { return id == 0 })
	if len(ids) == 0 {
		return 0, nil
	}
	return r.base(ctx).WhereIn(r.pk(), ids).Update(ctx, db.Values{"deleted_at": time.Now()})
}

// WithTransaction 在事务中执行 fn；fn 返回错误即整体回滚。
// 直接复用 Laravel Go 的 db.Transaction，连接取自 ctx。
func (r *AbstractRepository[T]) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return db.Transaction(ctx, fn)
}

// apply 把 [][]string 条件翻译到 Laravel Go 查询构建器。
// 条件项至少两元素：[列, 值]（= 值）或 [列, 操作符, 值]；空项或单元素项
// 不足以构成条件，直接跳过。
// 操作符支持：=、!=、>、>=、<、<=、IN、NOT IN、RAW、LIKE 等；IN 的值
// 为逗号分隔字符串。
func (r *AbstractRepository[T]) apply(b *model.Builder[T], where [][]string) *model.Builder[T] {
	for _, v := range where {
		switch len(v) {
		case 0, 1:
			continue
		case 2:
			b = b.WhereEq(v[0], v[1])
		default:
			op := strings.ToUpper(v[1])
			switch op {
			case "RAW":
				b = b.WhereRaw(v[0])
			case "IN":
				b = b.WhereIn(v[0], splitList(v[2]))
			case "NOT IN":
				b = b.WhereNotIn(v[0], splitList(v[2]))
			case "NULL":
				b = b.WhereNull(v[0])
			case "NOT NULL":
				b = b.WhereNotNull(v[0])
			default:
				b = b.Where(v[0], v[1], v[2])
			}
		}
	}
	return b
}

// splitList 把逗号分隔的字符串切成 []string（IN 条件写法）。
func splitList(v any) []string {
	s, ok := v.(string)
	if !ok {
		return nil
	}
	return strings.Split(s, ",")
}
