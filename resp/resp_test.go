package resp

import "testing"

// ExampleVO 演示出参结构体嵌入 resp.Resp 作为标记。
type ExampleVO struct {
	Resp
	ID int64 `json:"id"`
}

func TestEmbed(t *testing.T) {
	v := ExampleVO{ID: 1}
	if v.ID != 1 {
		t.Fatalf("ID = %d", v.ID)
	}
	// 标记基类为空结构体，不引入任何字段。
	var _ = v.Resp
}
