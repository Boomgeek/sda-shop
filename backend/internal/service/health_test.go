package service

import (
	"context"
	"errors"
	"testing"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// fakeSettings ใช้แทนฐานข้อมูลจริง ตอบค่าที่เราตั้งไว้
type fakeSettings struct {
	// ฝัง port ทั้งก้อนไว้ ให้ fake นี้เสียบร่องได้ครบทุก method
	// เรื่องที่ test นี้ไม่ได้ใช้เป็น nil ถ้าเผลอเรียกจะ panic ทันที (รู้ตัวเร็ว)
	StoragePort

	version string
	err     error
}

func (f fakeSettings) AppVersion(context.Context) (string, error) {
	return f.version, f.err
}

// เรื่องอื่นของ StoragePort ที่ test นี้ไม่ได้ใช้
func (fakeSettings) CreateUser(context.Context, domain.User) (domain.User, error) {
	return domain.User{}, nil
}
func (fakeSettings) FindUserByEmail(context.Context, string) (domain.User, error) {
	return domain.User{}, nil
}
func (fakeSettings) FindUserByID(context.Context, int64) (domain.User, error) {
	return domain.User{}, nil
}
func (fakeSettings) ListAllOrders(context.Context) ([]domain.AdminOrder, error) {
	return nil, nil
}

func TestCheckHealth(t *testing.T) {
	svc := New(Ports{StorageLayer: fakeSettings{version: "9.9.9"}})

	got, err := svc.CheckHealth(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "ok" || got.AppVersion != "9.9.9" {
		t.Fatalf("want {ok 9.9.9}, got %+v", got)
	}
}

func TestCheckHealth_DatabaseDown(t *testing.T) {
	down := errors.New("database down")
	svc := New(Ports{StorageLayer: fakeSettings{err: down}})

	if _, err := svc.CheckHealth(context.Background()); !errors.Is(err, down) {
		t.Fatalf("want database error, got %v", err)
	}
}
