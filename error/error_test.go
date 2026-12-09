package error

import "testing"

func TestMsgRegistry(t *testing.T) {
	if got := Msg(CodeSuccess); got != "ok" {
		t.Fatalf("Msg(CodeSuccess) = %q, want %q", got, "ok")
	}
	if got := Msg(CodeServerError); got != "服务器异常" {
		t.Fatalf("Msg(CodeServerError) = %q, want %q", got, "服务器异常")
	}
	if got := Msg(99999); got != "" {
		t.Fatalf("Msg(99999) = %q, want empty", got)
	}

	InitErrorCodeMsg(12001, "自定义错误")
	if got := Msg(12001); got != "自定义错误" {
		t.Fatalf("after InitErrorCodeMsg, Msg(12001) = %q, want %q", got, "自定义错误")
	}
}

func TestAppError(t *testing.T) {
	e := New(CodeInvalidParams)
	if e.Code != CodeInvalidParams || e.Msg != "非法的参数" {
		t.Fatalf("New(CodeInvalidParams) = %+v", e)
	}
	if e.Error() != "非法的参数" {
		t.Fatalf("Error() = %q", e.Error())
	}
	if e.StatusCode() != 200 {
		t.Fatalf("StatusCode() = %d, want 200", e.StatusCode())
	}

	if New(CodeServerError).StatusCode() != 500 {
		t.Fatalf("CodeServerError StatusCode() should be 500")
	}

	e2 := NewMsg(CodeUserLoginFailed, "账号或密码不正确")
	if e2.Code != CodeUserLoginFailed || e2.Msg != "账号或密码不正确" {
		t.Fatalf("NewMsg = %+v", e2)
	}
	if e2.WithMsg("覆盖消息").Msg != "覆盖消息" {
		t.Fatalf("WithMsg not applied")
	}
}
