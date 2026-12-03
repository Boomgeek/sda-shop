package handler

import (
	"log"

	"github.com/gofiber/fiber/v2"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/auth"
)

// ErrorBody คือรูปแบบ error กลางที่ทุกเส้น API ตอบกลับ
//
//	{"error":{"code":"...","message":"..."}}
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail คือรายละเอียดของ error
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WriteError ตอบ error ในรูปแบบกลาง ใช้ทั้งใน handler และ middleware ของ router
func WriteError(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(ErrorBody{Error: ErrorDetail{Code: code, Message: message}})
}

// ClaimsKey คือชื่อที่ middleware RequireAuth ใช้ฝาก Claims ไว้ใน c.Locals
const ClaimsKey = "claims"

// claimsFrom อ่าน Claims ที่ middleware ฝากไว้ (ไม่มีแปลว่าเส้นนี้ลืมใส่ RequireAuth)
func claimsFrom(c *fiber.Ctx) (auth.Claims, bool) {
	claims, ok := c.Locals(ClaimsKey).(auth.Claims)
	return claims, ok
}

// internalError พิมพ์ error จริงลง log ของ backend (ไว้ตามแก้)
// แล้วตอบ 500 ด้วยข้อความกลาง ๆ ไม่ส่งรายละเอียดภายในออกไปให้ผู้ใช้เห็น
func internalError(c *fiber.Ctx, err error) error {
	log.Printf("%s %s: %v", c.Method(), c.Path(), err)
	return WriteError(c, fiber.StatusInternalServerError, "internal_error", "ระบบขัดข้อง ลองใหม่อีกครั้ง")
}
