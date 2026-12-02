package utils

import (
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"github.com/xxtea/xxtea-go/xxtea"
	"io"
	"strings"
)

// Encrypt 加密
func Encrypt(key, data string) string {
	encryptData := xxtea.Encrypt([]byte(data), []byte(key))
	n := base64.StdEncoding.EncodeToString(encryptData)
	n = strings.ReplaceAll(n, "+", "-")
	n = strings.ReplaceAll(n, "/", "_")
	n = strings.ReplaceAll(n, "=", ".")
	return n
}

// Decrypt 解密
func Decrypt(key, data string) string {
	n := strings.ReplaceAll(data, ".", "=")
	n = strings.ReplaceAll(n, "_", "/")
	n = strings.ReplaceAll(n, "-", "+")

	buf, err := base64.StdEncoding.DecodeString(n)
	if err != nil {
		return ""
	}
	decryptData := xxtea.Decrypt(buf, []byte(key))
	return string(decryptData)
}

func DecryptE(key, data string) (string, error) {
	n := strings.ReplaceAll(data, ".", "=")
	n = strings.ReplaceAll(n, "_", "/")
	n = strings.ReplaceAll(n, "-", "+")

	buf, err := base64.StdEncoding.DecodeString(n)
	if err != nil {
		return "", err
	}
	decryptData := xxtea.Decrypt(buf, []byte(key))
	return string(decryptData), nil
}

func Md5(content string) string {
	h := md5.New()
	_, _ = io.WriteString(h, content)
	return fmt.Sprintf("%x", h.Sum(nil))
}
