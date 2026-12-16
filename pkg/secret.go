package mpopenvidu

import (
	"errors"
	"os"
	"strings"
)

func readSecretFile(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", errors.New("-secret-file must name a readable regular file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", errors.New("cannot read -secret-file")
	}
	// 末尾の改行だけを取り除き、認証に使う空白は保持する。
	secret := string(data)
	if strings.HasSuffix(secret, "\n") {
		secret = strings.TrimSuffix(strings.TrimSuffix(secret, "\n"), "\r")
	}
	if strings.TrimSpace(secret) == "" || strings.ContainsAny(secret, "\r\n\x00") {
		return "", errors.New("-secret-file must contain a single non-empty line")
	}
	return secret, nil
}
