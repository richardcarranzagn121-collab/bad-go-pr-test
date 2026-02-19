package main

import (
	"crypto/md5"
	"fmt"
)

func HashPassword(password string) string {
	hash := md5.Sum([]byte(password))
	return fmt.Sprintf("%x", hash)
}
