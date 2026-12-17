package router

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/superdev-tech/sda-shop/backend/internal/handler"
	"github.com/superdev-tech/sda-shop/backend/internal/kernel/auth"
	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ---- fake ของ service และ token ไม่ต้องใช้ฐานข้อมูลจริง ----

type fakeHealth struct{ err error }

func (f fakeHealth) CheckHealth(context.Context) (domain.Health, error) {
	if f.err != nil {
		return domain.Health{}, f.err
	}
	return domain.Health{Status: "ok", AppVersion: "9.9.9"}, nil
}

type fakeAuth struct{}

func (fakeAuth) Register(_ context.Context, name, email, _ string) (domain.User, error) {
	return domain.User{ID: 2, Name: name, Email: email, Role: "customer", PasswordHash: "secret-hash"}, nil
}

func (fakeAuth) Login(context.Context, string, string) (string, domain.User, error) {
	return "", domain.User{}, errors.New("not used")
}

func (fakeAuth) Me(_ context.Context, id int64) (domain.User, error) {
	return domain.User{ID: id, Email: "somchai@example.com", Role: "customer"}, nil
}

type fakeOrders struct {
	// ฝัง port ทั้งก้อนไว้ ให้ fake นี้เสียบร่องได้ครบทุก method
	// เรื่องที่ test นี้ไม่ได้ใช้เป็น nil ถ้าเผลอเรียกจะ panic ทันที (รู้ตัวเร็ว)
	handler.OrderPort
}

func (fakeOrders) ListAllOrders(context.Context) ([]domain.AdminOrder, error) {
	return []domain.AdminOrder{}, nil
}

// fakeService ประกอบ fake หลายเรื่องเป็นชิ้นเดียว ให้เสียบร่อง ServiceLayer ได้
// หน้าร้านกับตะกร้ายังไม่มี test ที่นี่ จึงฝัง port เปล่าไว้ให้ครบร่อง
type fakeService struct {
	fakeHealth
	fakeAuth
	fakeOrders
	handler.CategoryPort
	handler.ProductPort
	handler.CartPort
	handler.UploadPort
}

// fakeTokens รับ token เป็นชื่อ role ตรง ๆ เช่น "admin" หรือ "customer"
type fakeTokens struct{}

func (fakeTokens) Verify(token string) (auth.Claims, error) {
	switch token {
	case "admin":
		return auth.Claims{UserID: 1, Role: "admin"}, nil
	case "customer":
		return auth.Claims{UserID: 2, Role: "customer"}, nil
	}
	return auth.Claims{}, auth.ErrInvalidToken
}

func newApp(healthErr error) *fiber.App {
	h := handler.New(handler.Ports{
		ServiceLayer: fakeService{fakeHealth: fakeHealth{err: healthErr}},
	})
	app := fiber.New()
	app.Use(CORS("http://localhost:3000"))
	New(Ports{HandlerLayer: h, Tokens: fakeTokens{}}).Mount(app)
	return app
}

func do(t *testing.T, app *fiber.App, method, path, token, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	_ = json.NewDecoder(res.Body).Decode(&got)
	return res.StatusCode, got
}

func errorCode(body map[string]any) string {
	e, _ := body["error"].(map[string]any)
	code, _ := e["code"].(string)
	return code
}

// ---- test ----

func TestHealthz(t *testing.T) {
	status, body := do(t, newApp(nil), "GET", "/healthz", "", "")
	if status != 200 || body["status"] != "ok" || body["app_version"] != "9.9.9" {
		t.Fatalf("want 200 ok 9.9.9, got %d %v", status, body)
	}
}

func TestHealthzDatabaseDown(t *testing.T) {
	status, body := do(t, newApp(errors.New("down")), "GET", "/healthz", "", "")
	if status != 503 || body["database"] != "down" {
		t.Fatalf("want 503 database down, got %d %v", status, body)
	}
}

func TestUnknownAPIReturns404JSON(t *testing.T) {
	app := newApp(nil)
	req := httptest.NewRequest("GET", "/api/wishlist", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 404 {
		t.Fatalf("want 404, got %d", res.StatusCode)
	}
	if got := res.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("want CORS header for frontend origin, got %q", got)
	}
	var body handler.ErrorBody
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Error.Code != "not_found" || body.Error.Message != "ยังไม่มีเส้นนี้: GET /api/wishlist" {
		t.Fatalf("unexpected 404 body %+v", body)
	}
}

func TestMeWithoutTokenIs401(t *testing.T) {
	status, body := do(t, newApp(nil), "GET", "/api/me", "", "")
	if status != 401 || errorCode(body) != "unauthorized" {
		t.Fatalf("want 401 unauthorized, got %d %v", status, body)
	}
}

func TestMeWithBadTokenIs401(t *testing.T) {
	status, body := do(t, newApp(nil), "GET", "/api/me", "garbage", "")
	if status != 401 || errorCode(body) != "unauthorized" {
		t.Fatalf("want 401 unauthorized, got %d %v", status, body)
	}
}

func TestMeWithToken(t *testing.T) {
	status, body := do(t, newApp(nil), "GET", "/api/me", "customer", "")
	data, _ := body["data"].(map[string]any)
	if status != 200 || data["email"] != "somchai@example.com" {
		t.Fatalf("want 200 with user, got %d %v", status, body)
	}
}

func TestAdminOrdersWithCustomerTokenIs403(t *testing.T) {
	status, body := do(t, newApp(nil), "GET", "/api/admin/orders", "customer", "")
	if status != 403 || errorCode(body) != "forbidden" {
		t.Fatalf("want 403 forbidden, got %d %v", status, body)
	}
}

func TestUploadWithCustomerTokenIs403(t *testing.T) {
	status, body := do(t, newApp(nil), "POST", "/api/admin/uploads", "customer", "")
	if status != 403 || errorCode(body) != "forbidden" {
		t.Fatalf("want 403 forbidden, got %d %v", status, body)
	}
}

func TestAdminOrdersWithAdminTokenReturnsEmptyArray(t *testing.T) {
	status, body := do(t, newApp(nil), "GET", "/api/admin/orders", "admin", "")
	data, ok := body["data"].([]any)
	if status != 200 || !ok || len(data) != 0 {
		t.Fatalf("want 200 with data: [], got %d %v", status, body)
	}
}

func TestRegisterValidation(t *testing.T) {
	status, body := do(t, newApp(nil), "POST", "/api/auth/register", "",
		`{"name":"สมชาย","email":"somchai@example.com","password":"short"}`)
	if status != 400 || errorCode(body) != "validation_error" {
		t.Fatalf("want 400 validation_error, got %d %v", status, body)
	}
}

func TestRegisterHidesPasswordHash(t *testing.T) {
	status, body := do(t, newApp(nil), "POST", "/api/auth/register", "",
		`{"name":"สมชาย","email":"somchai@example.com","password":"password1234"}`)
	data, _ := body["data"].(map[string]any)
	if status != 201 || data["email"] != "somchai@example.com" {
		t.Fatalf("want 201 with user, got %d %v", status, body)
	}
	for k := range data {
		if strings.Contains(strings.ToLower(k), "password") {
			t.Fatalf("response must not contain %q", k)
		}
	}
}

// คลิป 6.3: preflight ของหน้าเว็บ (ส่ง JSON + token) ต้องผ่าน
func TestPreflightAllowsJSONAndToken(t *testing.T) {
	req := httptest.NewRequest("OPTIONS", "/api/cart/items/1", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "PATCH")
	req.Header.Set("Access-Control-Request-Headers", "content-type,authorization")
	res, err := newApp(nil).Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 204 {
		t.Fatalf("want 204 for preflight, got %d", res.StatusCode)
	}
	headers := strings.ToLower(res.Header.Get("Access-Control-Allow-Headers"))
	for _, h := range []string{"content-type", "authorization"} {
		if !strings.Contains(headers, h) {
			t.Fatalf("want %s allowed, got %q", h, headers)
		}
	}
	if !strings.Contains(res.Header.Get("Access-Control-Allow-Methods"), "PATCH") {
		t.Fatalf("want PATCH allowed, got %q", res.Header.Get("Access-Control-Allow-Methods"))
	}
}

// origin อื่นที่ไม่ใช่หน้าเว็บของเรา ไม่ได้ header อนุญาต
func TestPreflightRejectsOtherOrigin(t *testing.T) {
	req := httptest.NewRequest("OPTIONS", "/api/auth/login", nil)
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Access-Control-Request-Method", "POST")
	res, err := newApp(nil).Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("want no CORS header for other origin, got %q", got)
	}
}
