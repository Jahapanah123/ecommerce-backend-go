package repository

import (
	"context"
	"ecommerce/internal/models"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (u *UserRepository) CreateUser(email, password string) (*models.User, error) {

	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	var query string = `
	INSERT INTO users(email , password_hash )
	VALUES ($1, $2)
	RETURNING id, email, role, created_at
	`
	var user models.User

	err := u.db.QueryRow(ctx, query, email, password).Scan(
		&user.ID,
		&user.Email,
		&user.Role,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *UserRepository) LoginUser(email string) (*models.User, error) {
	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	var query string = `
	select id, email, password_hash, role, created_at
	FROM users
	WHERE email = $1
	`
	var user models.User

	err := u.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *UserRepository) GetUserByEmail(email string) (*models.User, error) {

	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	var query string = `
	SELECT id, email, role, created_at
	FROM users
	WHERE email = $1
	`
	var user models.User

	err := u.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Role,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *UserRepository) GetUserByID(id int) (*models.User, error) {
	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string = `
		SELECT id, email, password_hash, role, created_at
		FROM users
		WHERE id = $1
	`
	var user models.User

	err := u.db.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *UserRepository) UpdateUserEmail(id int, email string) (*models.User, error) {

	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string = `
		UPDATE users
		SET email = $1
		WHERE id = $2
		RETURNING id, email, role
	`
	var user models.User

	err := u.db.QueryRow(ctx, query, email, id).Scan(
		&user.ID,
		&user.Email,
		&user.Role,
	)

	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *UserRepository) UpdateUserPassword(id int, password string) (*models.User, error) {

	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string = `
		UPDATE users
		SET password_hash = $1
		WHERE id = $2
		RETURNING id, email, role
	`
	var user models.User

	err := u.db.QueryRow(ctx, query, password, id).Scan(
		&user.ID,
		&user.Email,
		&user.Role,
	)

	if err != nil {
		return nil, err
	}
	return &user, nil
}
