package mask

import (
	"bytes"
	"crypto/cipher"
	"crypto/des"
	"crypto/rand"
	"encoding/base64"
	"errors"
)

// TripleDes 3DES ECB 加解密。
type TripleDes interface {
	EcbEncrypt(src []byte) (string, error)
	EcbDecrypt(src64 string) ([]byte, error)
	RandomSecretKey() (string, error)
}

type tripleDes struct {
	block cipher.Block
}

// New3Des 用 base64 编码的 3DES 密钥构造 TripleDes。
func New3Des(secretKey string) (TripleDes, error) {
	decodeKey, err := base64.StdEncoding.DecodeString(secretKey)
	if err != nil {
		return nil, err
	}
	b, err := des.NewTripleDESCipher(decodeKey)
	if err != nil {
		return nil, err
	}

	return &tripleDes{block: b}, nil
}

// EcbEncrypt ECB 加密 + PKCS5Padding。
func (td tripleDes) EcbEncrypt(src []byte) (string, error) {
	bs := td.block.BlockSize()
	origData := PKCS5Padding(src, bs)
	if len(origData)%bs != 0 {
		return "", errors.New("need a multiple of the blocksize")
	}
	out := make([]byte, len(origData))
	dst := out
	for len(origData) > 0 {
		td.block.Encrypt(dst, origData[:bs])
		origData = origData[bs:]
		dst = dst[bs:]
	}

	return base64.StdEncoding.EncodeToString(out), nil
}

// EcbDecrypt ECB 解密 + PKCS5UnPadding。
func (td tripleDes) EcbDecrypt(src64 string) ([]byte, error) {
	src, err := base64.StdEncoding.DecodeString(src64)
	if err != nil {
		return []byte{}, err
	}

	bs := td.block.BlockSize()
	if len(src)%bs != 0 {
		return []byte{}, errors.New("crypto/cipher: input not full blocks")
	}
	out := make([]byte, len(src))
	dst := out
	for len(src) > 0 {
		td.block.Decrypt(dst, src[:bs])
		src = src[bs:]
		dst = dst[bs:]
	}
	out = PKCS5UnPadding(out)
	return out, nil
}

// RandomSecretKey 随机生成 24 字节 3DES 密钥（base64）。
func (td tripleDes) RandomSecretKey() (string, error) {
	key := make([]byte, 24)
	_, err := rand.Read(key)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(key), nil
}

// PKCS5Padding 填充。
func PKCS5Padding(ciphertext []byte, blockSize int) []byte {
	padding := blockSize - len(ciphertext)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(ciphertext, padtext...)
}

// PKCS5UnPadding 去填充。
func PKCS5UnPadding(origData []byte) []byte {
	length := len(origData)
	unpadding := int(origData[length-1])
	return origData[:(length - unpadding)]
}
