package router

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"

	"github.com/superdev-tech/sda-shop/backend/internal/handler"
	"github.com/superdev-tech/sda-shop/backend/internal/kernel/auth"
)

// CORS อนุญาตให้หน้าเว็บจาก frontendOrigin เรียก API ได้ main.go เป็นคนเสียบเข้า app
//
// ตั้งค่าแบบแคบไว้ก่อน: อนุญาตเฉพาะ GET/HEAD และ header Accept
// request ที่ส่ง JSON (Content-Type: application/json), มี Authorization
// หรือใช้ PATCH/DELETE จะติด CORS preflight ในเบราว์เซอร์
// ซึ่งเราจะมาแก้กันในคลิป 6.3 (ตอนต่อหน้าเว็บจริง)
func CORS(frontendOrigin string) fiber.Handler {
	return cors.New(cors.Config{
		AllowOrigins: frontendOrigin,
		AllowMethods: "GET,HEAD",
		AllowHeaders: "Accept",
	})
}

// RequireAuth ด่านตรวจ token: ต้องมี header Authorization: Bearer <token> ที่ถูกต้อง
// ผ่านแล้วฝาก Claims ไว้ใน c.Locals ให้ handler อ่านต่อ ไม่ผ่านตอบ 401 unauthorized
func RequireAuth(tokens TokenPort) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get(fiber.HeaderAuthorization)
		token, found := strings.CutPrefix(header, "Bearer ")
		if !found || strings.TrimSpace(token) == "" {
			return handler.WriteError(c, fiber.StatusUnauthorized, "unauthorized", "กรุณาเข้าสู่ระบบ")
		}

		claims, err := tokens.Verify(strings.TrimSpace(token))
		if err != nil {
			return handler.WriteError(c, fiber.StatusUnauthorized, "unauthorized", "token ไม่ถูกต้องหรือหมดอายุ กรุณาเข้าสู่ระบบใหม่")
		}

		c.Locals(handler.ClaimsKey, claims)
		return c.Next()
	}
}

// RequireRole ด่านตรวจสิทธิ์: ต้องวางต่อจาก RequireAuth
// role ไม่ตรงตอบ 403 forbidden (รู้ว่าเป็นใคร แต่ไม่มีสิทธิ์)
func RequireRole(role string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, ok := c.Locals(handler.ClaimsKey).(auth.Claims)
		if !ok || claims.Role != role {
			return handler.WriteError(c, fiber.StatusForbidden, "forbidden", "บัญชีนี้ไม่มีสิทธิ์เข้าถึงเส้นนี้")
		}
		return c.Next()
	}
}
