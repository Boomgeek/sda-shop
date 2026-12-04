package storage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ตุ่มเรื่องตาราง users

// CreateUser เพิ่มผู้ใช้ใหม่ ถ้าอีเมลซ้ำ (ชน UNIQUE) คืน domain.ErrAlreadyExists
func (a *Adapter) CreateUser(ctx context.Context, u domain.User) (domain.User, error) {
	err := a.ports.DB.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, name, role)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, created_at`,
		u.Email, u.PasswordHash, u.Name, u.Role,
	).Scan(&u.ID, &u.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // 23505 = unique_violation
			return domain.User{}, domain.ErrAlreadyExists
		}
		return domain.User{}, err
	}
	return u, nil
}

// FindUserByEmail หาผู้ใช้จากอีเมล ไม่พบคืน domain.ErrNotFound
func (a *Adapter) FindUserByEmail(ctx context.Context, email string) (domain.User, error) {
	return a.findUser(ctx, `WHERE email = $1`, email)
}

// FindUserByID หาผู้ใช้จาก id ไม่พบคืน domain.ErrNotFound
func (a *Adapter) FindUserByID(ctx context.Context, id int64) (domain.User, error) {
	return a.findUser(ctx, `WHERE id = $1`, id)
}

func (a *Adapter) findUser(ctx context.Context, where string, arg any) (domain.User, error) {
	var u domain.User
	err := a.ports.DB.QueryRow(ctx,
		`SELECT id, email, password_hash, name, role, created_at FROM users `+where, arg,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.Role, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return u, err
}
