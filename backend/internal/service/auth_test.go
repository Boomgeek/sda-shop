package service

import (
	"context"
	"errors"
	"testing"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// fakeUsers เก็บผู้ใช้ไว้ใน map แทนตาราง users
type fakeUsers struct {
	// ฝัง port ทั้งก้อนไว้ ให้ fake นี้เสียบร่องได้ครบทุก method
	// เรื่องที่ test นี้ไม่ได้ใช้เป็น nil ถ้าเผลอเรียกจะ panic ทันที (รู้ตัวเร็ว)
	StoragePort

	byEmail map[string]domain.User
}

func newFakeUsers() *fakeUsers { return &fakeUsers{byEmail: map[string]domain.User{}} }

func (f *fakeUsers) CreateUser(_ context.Context, u domain.User) (domain.User, error) {
	if _, ok := f.byEmail[u.Email]; ok {
		return domain.User{}, domain.ErrAlreadyExists
	}
	u.ID = int64(len(f.byEmail) + 1)
	f.byEmail[u.Email] = u
	return u, nil
}

func (f *fakeUsers) FindUserByEmail(_ context.Context, email string) (domain.User, error) {
	if u, ok := f.byEmail[email]; ok {
		return u, nil
	}
	return domain.User{}, domain.ErrNotFound
}

func (f *fakeUsers) FindUserByID(_ context.Context, id int64) (domain.User, error) {
	for _, u := range f.byEmail {
		if u.ID == id {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrNotFound
}

// เรื่องอื่นของ StoragePort ที่ test นี้ไม่ได้ใช้
func (*fakeUsers) AppVersion(context.Context) (string, error) { return "", nil }
func (*fakeUsers) ListAllOrders(context.Context) ([]domain.AdminOrder, error) {
	return nil, nil
}

type fakeTokens struct{}

func (fakeTokens) Issue(int64, string) (string, error) { return "token-123", nil }

func TestAuthService_RegisterThenLogin(t *testing.T) {
	ctx := context.Background()
	svc := New(Ports{StorageLayer: newFakeUsers(), Tokens: fakeTokens{}})

	user, err := svc.Register(ctx, "สมชาย ใจดี", "Somchai@Example.com ", "password1234")
	if err != nil {
		t.Fatal(err)
	}
	if user.Email != "somchai@example.com" || user.Role != domain.RoleCustomer {
		t.Fatalf("unexpected user %+v", user)
	}
	if user.PasswordHash == "password1234" {
		t.Fatal("password must be hashed")
	}

	if _, err := svc.Register(ctx, "ซ้ำ", "somchai@example.com", "password1234"); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("want ErrEmailTaken, got %v", err)
	}

	token, got, err := svc.Login(ctx, "somchai@example.com", "password1234")
	if err != nil || token != "token-123" || got.ID != user.ID {
		t.Fatalf("login failed: %q %+v %v", token, got, err)
	}

	if _, _, err := svc.Login(ctx, "somchai@example.com", "wrong-password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password: want ErrInvalidCredentials, got %v", err)
	}
	if _, _, err := svc.Login(ctx, "nobody@example.com", "password1234"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("unknown email: want ErrInvalidCredentials, got %v", err)
	}

	if _, err := svc.Me(ctx, 999); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("want ErrUserNotFound, got %v", err)
	}
}
