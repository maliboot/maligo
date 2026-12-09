package req

import (
	"encoding/json"
	"testing"
)

func TestReqJSON(t *testing.T) {
	r := Req{UserId: 7, RequestId: "rid-1"}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{`"userId":7`, `"requestId":"rid-1"`} {
		if !contains(s, want) {
			t.Fatalf("marshal 结果 %q 缺少 %q", s, want)
		}
	}

	// 零值字段被 omitempty 省略。
	zero, err := json.Marshal(Req{})
	if err != nil {
		t.Fatal(err)
	}
	if contains(string(zero), "userId") || contains(string(zero), "requestId") {
		t.Fatalf("零值字段应被省略, got %s", zero)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
