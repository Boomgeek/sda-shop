package service

import (
	"context"
	"errors"
	"testing"
)

// fakeSettings ใช้แทนฐานข้อมูลจริง ตอบค่าที่เราตั้งไว้
type fakeSettings struct {
	version string
	err     error
}

func (f fakeSettings) AppVersion(context.Context) (string, error) {
	return f.version, f.err
}

func TestHealthService_Check(t *testing.T) {
	svc := NewHealthService(fakeSettings{version: "9.9.9"})

	got, err := svc.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "ok" || got.AppVersion != "9.9.9" {
		t.Fatalf("want {ok 9.9.9}, got %+v", got)
	}
}

func TestHealthService_CheckDatabaseDown(t *testing.T) {
	down := errors.New("database down")
	svc := NewHealthService(fakeSettings{err: down})

	if _, err := svc.Check(context.Background()); !errors.Is(err, down) {
		t.Fatalf("want database error, got %v", err)
	}
}
