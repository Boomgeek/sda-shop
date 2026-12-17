package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
	"github.com/superdev-tech/sda-shop/backend/internal/service"
)

type fakeUploadService struct {
	ServicePort

	err error
}

func (f fakeUploadService) UploadImage(_ context.Context, data []byte) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return "https://files.example.com/" + string(data), nil
}

func upload(t *testing.T, svcErr error, field string) (int, string) {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile(field, "tea.png")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte("image-data"))
	_ = form.Close()

	app := fiber.New()
	app.Post("/uploads", New(Ports{ServiceLayer: fakeUploadService{err: svcErr}}).UploadImage)
	req := httptest.NewRequest("POST", "/uploads", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	var got json.RawMessage
	_ = json.NewDecoder(res.Body).Decode(&got)
	return res.StatusCode, string(got)
}

func TestUploadImage(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		field      string
		wantStatus int
		wantBody   string
	}{
		{"ok", nil, "file", 201, `{"data":{"url":"https://files.example.com/image-data"}}`},
		{"wrong field", nil, "image", 400, `"validation_error"`},
		{"too large", service.ErrImageTooLarge, "file", 400, `"validation_error"`},
		{"wrong type", service.ErrImageType, "file", 400, `"validation_error"`},
		{"not configured", domain.ErrNotConfigured, "file", 503, `"upload_not_ready"`},
		{"unexpected", errors.New("Bucket not found"), "file", 500, `"internal_error"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			status, body := upload(t, c.err, c.field)
			if status != c.wantStatus || !strings.Contains(body, c.wantBody) {
				t.Fatalf("want %d %s, got %d %s", c.wantStatus, c.wantBody, status, body)
			}
			if strings.Contains(body, "Bucket not found") {
				t.Fatal("500 must not leak internal error")
			}
		})
	}
}
