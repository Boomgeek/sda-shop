package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
	"github.com/superdev-tech/sda-shop/backend/internal/service"
)

// fakeAuthService ตอบ error ที่ตั้งไว้ เพื่อเช็กว่า handler แปลง error เป็น status ถูก
type fakeAuthService struct {
	// ฝัง port ทั้งก้อนไว้ ให้ fake นี้เสียบร่องได้ครบทุก method
	// เรื่องที่ test นี้ไม่ได้ใช้เป็น nil ถ้าเผลอเรียกจะ panic ทันที (รู้ตัวเร็ว)
	ServicePort

	err error
}

func (f fakeAuthService) Register(context.Context, string, string, string) (domain.User, error) {
	return domain.User{}, f.err
}

func (f fakeAuthService) Login(context.Context, string, string) (string, domain.User, error) {
	return "", domain.User{}, f.err
}

func (f fakeAuthService) Me(context.Context, int64) (domain.User, error) {
	return domain.User{}, f.err
}

// เรื่องอื่นของ ServicePort ที่ test นี้ไม่ได้ใช้
func (fakeAuthService) CheckHealth(context.Context) (domain.Health, error) {
	return domain.Health{}, nil
}
func (fakeAuthService) ListAllOrders(context.Context) ([]domain.AdminOrder, error) {
	return nil, nil
}

func post(t *testing.T, svcErr error, path, body string) (int, ErrorBody) {
	t.Helper()
	h := New(Ports{ServiceLayer: fakeAuthService{err: svcErr}})
	app := fiber.New()
	app.Post("/register", h.Register)
	app.Post("/login", h.Login)

	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	var got ErrorBody
	_ = json.NewDecoder(res.Body).Decode(&got)
	return res.StatusCode, got
}

const validRegister = `{"name":"สมชาย","email":"somchai@example.com","password":"password1234"}`
const validLogin = `{"email":"somchai@example.com","password":"password1234"}`

func TestAuth_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		path, body string
		wantStatus int
		wantCode   string
	}{
		{"missing field", nil, "/register", `{"email":"a@b.c","password":"password1234"}`, 400, "validation_error"},
		{"bad json", nil, "/register", `{`, 400, "validation_error"},
		{"email taken", service.ErrEmailTaken, "/register", validRegister, 409, "email_taken"},
		{"wrong password", service.ErrInvalidCredentials, "/login", validLogin, 401, "invalid_credentials"},
		{"unexpected", errors.New("pq: connection reset"), "/login", validLogin, 500, "internal_error"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			status, body := post(t, c.err, c.path, c.body)
			if status != c.wantStatus || body.Error.Code != c.wantCode {
				t.Fatalf("want %d %s, got %d %+v", c.wantStatus, c.wantCode, status, body)
			}
			if strings.Contains(body.Error.Message, "connection reset") {
				t.Fatal("500 must not leak internal error")
			}
		})
	}
}
