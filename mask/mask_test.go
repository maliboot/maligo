package mask

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"testing"
)

func TestRsaSignVerify(t *testing.T) {
	pri, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	priDER, err := x509.MarshalPKCS8PrivateKey(pri)
	if err != nil {
		t.Fatal(err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&pri.PublicKey)
	if err != nil {
		t.Fatal(err)
	}

	priStr := base64.StdEncoding.EncodeToString(priDER)
	pubStr := base64.StdEncoding.EncodeToString(pubDER)

	auth := NewRsaAuth(priStr, pubStr)

	sig, err := auth.Sign([]byte("hello"))
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if sig == "" {
		t.Fatal("签名为空")
	}

	if err := auth.Verify(sig, []byte("hello")); err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if err := auth.Verify(sig, []byte("tampered")); err == nil {
		t.Fatal("篡改数据应验签失败")
	}
}

func TestTripleDesRoundtrip(t *testing.T) {
	// 24 字节密钥。
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef01234567"))
	td, err := New3Des(key)
	if err != nil {
		t.Fatalf("New3Des: %v", err)
	}

	enc, err := td.EcbEncrypt([]byte("hello world"))
	if err != nil {
		t.Fatalf("EcbEncrypt: %v", err)
	}

	dec, err := td.EcbDecrypt(enc)
	if err != nil {
		t.Fatalf("EcbDecrypt: %v", err)
	}
	if string(dec) != "hello world" {
		t.Fatalf("roundtrip = %q, want hello world", dec)
	}

	// 随机密钥应为 24 字节。
	sk, err := td.RandomSecretKey()
	if err != nil {
		t.Fatalf("RandomSecretKey: %v", err)
	}
	raw, err := base64.StdEncoding.DecodeString(sk)
	if err != nil || len(raw) != 24 {
		t.Fatalf("RandomSecretKey 应解出 24 字节, got %d bytes err=%v", len(raw), err)
	}
}
