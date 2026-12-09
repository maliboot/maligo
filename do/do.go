// Package do 定义数据对象（DO）基类，作为 Laravel Go model 的底座。
//
// 具体 DO 是嵌入了 DataObject 的结构体；Laravel Go 的 model 包会读取其中的
// ID / CreatedAt / UpdatedAt 字段做主键与时间戳自动维护，DeletedAt 用于软删除。
// 表名默认取类型名的复数 snake_case，也可在具体 DO 上实现 TableName() string 覆盖。
package do

import "time"

// DataObject 数据对象基类：id / created_at / updated_at / deleted_at。
// 对应 mago 的 AbstractDataObject（改用 Laravel Go model 约定：ID 为 int64，
// 时间戳为 time.Time，软删字段为 *time.Time）。
type DataObject struct {
	ID        int64      `json:"id" db:"id"`
	CreatedAt time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time  `json:"updatedAt" db:"updated_at"`
	DeletedAt *time.Time `json:"deletedAt,omitempty" db:"deleted_at"`
}

// PrimaryKey 返回主键列名。
func (d DataObject) PrimaryKey() string { return "id" }

// PrimaryValue 返回主键值。
func (d DataObject) PrimaryValue() int64 { return d.ID }

// Model 约束仓储可操作的模型类型：必须嵌入 DataObject（从而拥有主键能力）。
type Model interface {
	PrimaryKey() string
	PrimaryValue() int64
}
