package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// GenerateID 生成唯一ID
func GenerateID() string {
	// 生成16字节随机数
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// 如果随机数生成失败，使用时间戳
		return fmt.Sprintf("usr_%d", time.Now().UnixNano())
	}
	return "usr_" + hex.EncodeToString(b)[:16]
}

// GenerateRecordID 生成记录ID
func GenerateRecordID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("rec_%d", time.Now().UnixNano())
	}
	return "rec_" + hex.EncodeToString(b)[:16]
}

// GeneratePartnerID 生成伴侣ID
func GeneratePartnerID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("par_%d", time.Now().UnixNano())
	}
	return "par_" + hex.EncodeToString(b)[:16]
}

// GenerateOrderID 生成订单ID
func GenerateOrderID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("ord_%d", time.Now().UnixNano())
	}
	return "ord_" + hex.EncodeToString(b)[:16]
}

// HashPassword 密码哈希（使用bcrypt）
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// VerifyPassword 验证密码
func VerifyPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// IsValidLockPassword 验证应用锁密码格式（4-6位数字）
func IsValidLockPassword(password string) bool {
	match, _ := regexp.MatchString(`^\d{4,6}$`, password)
	return match
}
