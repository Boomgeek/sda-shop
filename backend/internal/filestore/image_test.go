package filestore

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

func TestSaveImage(t *testing.T) {
	// server ปลอมแทน Supabase Storage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Method != "POST" || r.URL.Path != "/storage/v1/object/product-images/a.png" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("apikey") != "sb_secret_test" || r.Header.Get("Content-Type") != "image/png" || string(body) != "png-data" {
			t.Errorf("unexpected headers or body: %v %q", r.Header, body)
		}
	}))
	defer srv.Close()

	a := New(Ports{HTTP: srv.Client(), BaseURL: srv.URL + "/", SecretKey: "sb_secret_test"})
	url, err := a.SaveImage(context.Background(), "a.png", "image/png", []byte("png-data"))
	if err != nil {
		t.Fatal(err)
	}
	if want := srv.URL + "/storage/v1/object/public/product-images/a.png"; url != want {
		t.Fatalf("want %s, got %s", want, url)
	}
}

func TestSaveImage_NotConfigured(t *testing.T) {
	_, err := New(Ports{}).SaveImage(context.Background(), "a.png", "image/png", nil)
	if !errors.Is(err, domain.ErrNotConfigured) {
		t.Fatalf("want ErrNotConfigured, got %v", err)
	}
}

func TestSaveImage_SupabaseError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "Bucket not found", http.StatusBadRequest)
	}))
	defer srv.Close()

	a := New(Ports{HTTP: srv.Client(), BaseURL: srv.URL, SecretKey: "sb_secret_test"})
	_, err := a.SaveImage(context.Background(), "a.png", "image/png", nil)
	if err == nil || !strings.Contains(err.Error(), "Bucket not found") {
		t.Fatalf("want Supabase error, got %v", err)
	}
	if strings.Contains(err.Error(), "sb_secret_test") {
		t.Fatal("error must not contain the secret key")
	}
}
