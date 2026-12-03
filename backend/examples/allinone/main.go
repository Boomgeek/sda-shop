// ตัวอย่างที่ "ไม่ควรทำ": เส้น POST /api/auth/login แบบรวมทุกอย่างไว้ในไฟล์เดียว ฟังก์ชันเดียว
//
// โค้ดนี้ทำงานได้จริง และตอบเหมือนเส้น login ใน cmd/api ทุกอย่าง
// แต่ทุกหน้าที่มาปนกันอยู่ใน handler ตัวเดียว ทั้งอ่าน config ต่อฐานข้อมูล ตรวจ input
// เขียน SQL เทียบรหัสผ่าน ออก JWT และจัดรูป error
// ใช้เทียบกับโค้ดจริงในคลิป 4.2 ว่าการแบ่งชั้นช่วยอะไร (อ่าน README.md ในโฟลเดอร์นี้)
//
// ลองรัน: หยุด make dev-be ก่อน แล้ว
//
//	cd backend && go run ./examples/allinone
//
// จากนั้นยิง Bruno 02-account → เข้าสู่ระบบ ได้ผลเหมือนเดิม
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

// db เป็นตัวแปร global ใครในไฟล์นี้ก็หยิบไปใช้ได้ (ปัญหาที่ 1 ใน README)
var db *pgxpool.Pool

func main() {
	_ = godotenv.Load("../.env")

	var err error
	db, err = pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	app := fiber.New()

	app.Post("/api/auth/login", func(c *fiber.Ctx) error {
		// 1) อ่าน body
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": fiber.Map{
				"code": "validation_error", "message": "อ่าน body ไม่ได้ ต้องส่งเป็น JSON"}})
		}

		// 2) ตรวจ input
		email := strings.ToLower(strings.TrimSpace(body.Email))
		if email == "" || body.Password == "" {
			return c.Status(400).JSON(fiber.Map{"error": fiber.Map{
				"code": "validation_error", "message": "ต้องกรอก email และ password ให้ครบ"}})
		}

		// 3) ค้นผู้ใช้ในฐานข้อมูล ด้วย SQL ที่เขียนอยู่ใน handler ตรง ๆ
		var (
			id                       int64
			name, role, passwordHash string
		)
		err := db.QueryRow(c.Context(),
			`SELECT id, name, role, password_hash FROM users WHERE email = $1`, email,
		).Scan(&id, &name, &role, &passwordHash)
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(401).JSON(fiber.Map{"error": fiber.Map{
				"code": "invalid_credentials", "message": "อีเมลหรือรหัสผ่านไม่ถูกต้อง"}})
		}
		if err != nil {
			log.Println(err)
			return c.Status(500).JSON(fiber.Map{"error": fiber.Map{
				"code": "internal_error", "message": "ระบบขัดข้อง ลองใหม่อีกครั้ง"}})
		}

		// 4) เทียบรหัสผ่าน
		if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(body.Password)) != nil {
			return c.Status(401).JSON(fiber.Map{"error": fiber.Map{
				"code": "invalid_credentials", "message": "อีเมลหรือรหัสผ่านไม่ถูกต้อง"}})
		}

		// 5) ออก JWT โดยอ่าน secret จาก environment ตรงนี้เลย
		now := time.Now()
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub":  strconv.FormatInt(id, 10),
			"role": role,
			"iat":  now.Unix(),
			"exp":  now.Add(24 * time.Hour).Unix(),
		}).SignedString([]byte(os.Getenv("JWT_SECRET")))
		if err != nil {
			log.Println(err)
			return c.Status(500).JSON(fiber.Map{"error": fiber.Map{
				"code": "internal_error", "message": "ระบบขัดข้อง ลองใหม่อีกครั้ง"}})
		}

		// 6) ตอบกลับ
		return c.JSON(fiber.Map{"data": fiber.Map{
			"token": token,
			"user":  fiber.Map{"id": id, "email": email, "name": name, "role": role},
		}})
	})

	log.Fatal(app.Listen(":8080"))
}
