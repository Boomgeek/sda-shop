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

func TestCheckHealth(t *testing.T) {
	svc := New(Ports{Settings: fakeSettings{version: "9.9.9"}})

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
	svc := New(Ports{Settings: fakeSettings{err: down}})

	if _, err := svc.CheckHealth(context.Background()); !errors.Is(err, down) {
		t.Fatalf("want database error, got %v", err)
	}
}
