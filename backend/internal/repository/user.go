package repository

import (
	"github.com/jmoiron/sqlx"
	"github.com/yourorg/projectmgmt/internal/domain"
)

type UserRepo struct{ db *sqlx.DB }

func NewUserRepo(db *sqlx.DB) *UserRepo { return &UserRepo{db} }

func (r *UserRepo) Create(u *domain.User) error {
	return r.db.QueryRowx(
		`INSERT INTO users (name,email,password,role) VALUES ($1,$2,$3,$4) RETURNING id,created_at`,
		u.Name, u.Email, u.Password, u.Role,
	).Scan(&u.ID, &u.CreatedAt)
}

func (r *UserRepo) FindByEmail(email string) (*domain.User, error) {
	u := &domain.User{}
	err := r.db.Get(u, `SELECT * FROM users WHERE email=$1`, email)
	return u, err
}

func (r *UserRepo) FindByID(id int) (*domain.User, error) {
	u := &domain.User{}
	err := r.db.Get(u, `SELECT * FROM users WHERE id=$1`, id)
	return u, err
}

func (r *UserRepo) List(page, limit int) ([]domain.User, int, error) {
	var users []domain.User
	var total int
	offset := (page - 1) * limit
	if err := r.db.Get(&total, `SELECT COUNT(*) FROM users`); err != nil {
		return nil, 0, err
	}
	err := r.db.Select(&users, `SELECT * FROM users ORDER BY id LIMIT $1 OFFSET $2`, limit, offset)
	return users, total, err
}
