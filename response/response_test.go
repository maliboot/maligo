package response

import (
	"errors"
	"testing"

	maliErr "github.com/maliboot/maligo/error"
)

func TestOk(t *testing.T) {
	r := Ok(map[string]any{"id": 1})
	if r.Code != 0 || r.Msg != "ok" {
		t.Fatalf("Ok() = %+v", r)
	}
	if r.Status() != 200 {
		t.Fatalf("Status() = %d, want 200", r.Status())
	}

	// data 为 nil 时填成空对象，保证 data 恒为对象而非 null。
	r2 := Ok(nil)
	if _, ok := r2.Data.(map[string]any); !ok {
		t.Fatalf("Ok(nil).Data 应为 map[string]any, got %T", r2.Data)
	}
}

func TestFail(t *testing.T) {
	r := Fail(maliErr.New(maliErr.CodeInvalidParams))
	if r.Code != maliErr.CodeInvalidParams || r.Msg != "非法的参数" {
		t.Fatalf("Fail(AppError) = %+v", r)
	}
	if r.Status() != 200 {
		t.Fatalf("Status() = %d, want 200", r.Status())
	}

	r2 := Fail(errors.New("boom"))
	if r2.Code != maliErr.CodeServerError || r2.Msg != "boom" {
		t.Fatalf("Fail(plain error) = %+v", r2)
	}
	if r2.Status() != 500 {
		t.Fatalf("server error Status() = %d, want 500", r2.Status())
	}
}

func TestFailCode(t *testing.T) {
	r := FailCode(maliErr.CodeUserLoginFailed, "")
	if r.Code != maliErr.CodeUserLoginFailed || r.Msg != "用户或密码错误" {
		t.Fatalf("FailCode with empty msg = %+v", r)
	}
}
