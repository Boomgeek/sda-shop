// Package auth ออกและตรวจ JWT และ hash รหัสผ่านด้วย bcrypt
// อยู่ใน kernel เพราะทั้ง service (ออก token) และ router (ตรวจ token) ใช้ร่วมกัน
package auth

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TokenTTL คืออายุของ token หลัง login
const TokenTTL = 24 * time.Hour

// ErrInvalidToken เกิดเมื่อ token ผิดรูปแบบ ลายเซ็นไม่ตรง หรือหมดอายุ
var ErrInvalidToken = errors.New("token ไม่ถูกต้องหรือหมดอายุ")

// Claims คือข้อมูลที่เราฝากไว้ใน token: เป็นใคร และมีสิทธิ์อะไร
type Claims struct {
	UserID int64
	Role   string
}

// TokenMaker ออกและตรวจ JWT ด้วย secret เดียวกัน (HS256)
type TokenMaker struct {
	secret []byte
	now    func() time.Time
}

// NewTokenMaker สร้าง TokenMaker จาก JWT_SECRET
func NewTokenMaker(secret string) *TokenMaker {
	return &TokenMaker{secret: []byte(secret), now: time.Now}
}

// Issue ออก token ให้ผู้ใช้ ใส่ id ไว้ใน sub และ role ไว้ใน claim ชื่อ role
func (m *TokenMaker) Issue(userID int64, role string) (string, error) {
	now := m.now()
	claims := jwtClaims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(TokenTTL)),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("ออก token ไม่ได้: %w", err)
	}
	return signed, nil
}

// Verify ตรวจลายเซ็นและวันหมดอายุ แล้วคืน Claims
func (m *TokenMaker) Verify(token string) (Claims, error) {
	var claims jwtClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) {
		return m.secret, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithTimeFunc(m.now),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	return Claims{UserID: userID, Role: claims.Role}, nil
}

// jwtClaims คือหน้าตา claim จริงใน token (ใช้ภายใน package นี้เท่านั้น)
type jwtClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}
