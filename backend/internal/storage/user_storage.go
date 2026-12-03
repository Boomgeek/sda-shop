package storage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// UserStorage อ่านและเขียนตาราง users
type UserStorage struct {
	db *pgxpool.Pool
}

// NewUserStorage สร้าง UserStorage จาก connection pool
func NewUserStorage(db *pgxpool.Pool) *UserStorage {
	return &UserStorage{db: db}
}

// Create เพิ่มผู้ใช้ใหม่ ถ้าอีเมลซ้ำ (ชน UNIQUE) คืน domain.ErrAlreadyExists
func (s *UserStorage) Create(ctx context.Context, u domain.User) (domain.User, error) {
	err := s.db.QueryRow(ctx,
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

// FindByEmail หาผู้ใช้จากอีเมล ไม่พบคืน domain.ErrNotFound
func (s *UserStorage) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	return s.findOne(ctx, `WHERE email = $1`, email)
}

// FindByID หาผู้ใช้จาก id ไม่พบคืน domain.ErrNotFound
func (s *UserStorage) FindByID(ctx context.Context, id int64) (domain.User, error) {
	return s.findOne(ctx, `WHERE id = $1`, id)
}

func (s *UserStorage) findOne(ctx context.Context, where string, arg any) (domain.User, error) {
	var u domain.User
	err := s.db.QueryRow(ctx,
		`SELECT id, email, password_hash, name, role, created_at FROM users `+where, arg,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.Role, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return u, err
}
