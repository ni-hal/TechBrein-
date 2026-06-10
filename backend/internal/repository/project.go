package repository

import (
	"github.com/jmoiron/sqlx"
	"github.com/yourorg/projectmgmt/internal/domain"
)

type ProjectRepo struct{ db *sqlx.DB }

func NewProjectRepo(db *sqlx.DB) *ProjectRepo { return &ProjectRepo{db} }

func (r *ProjectRepo) Create(p *domain.Project) error {
	return r.db.QueryRowx(
		`INSERT INTO projects (name,description,created_by) VALUES ($1,$2,$3) RETURNING id,created_at`,
		p.Name, p.Description, p.CreatedBy,
	).Scan(&p.ID, &p.CreatedAt)
}

func (r *ProjectRepo) FindByID(id int) (*domain.Project, error) {
	p := &domain.Project{}
	err := r.db.Get(p, `SELECT * FROM projects WHERE id=$1`, id)
	return p, err
}

func (r *ProjectRepo) List(page, limit int) ([]domain.Project, int, error) {
	var projects []domain.Project
	var total int
	offset := (page - 1) * limit
	if err := r.db.Get(&total, `SELECT COUNT(*) FROM projects`); err != nil {
		return nil, 0, err
	}
	err := r.db.Select(&projects, `SELECT * FROM projects ORDER BY id LIMIT $1 OFFSET $2`, limit, offset)
	return projects, total, err
}

func (r *ProjectRepo) Update(p *domain.Project) error {
	_, err := r.db.Exec(
		`UPDATE projects SET name=$1, description=$2 WHERE id=$3`,
		p.Name, p.Description, p.ID,
	)
	return err
}

func (r *ProjectRepo) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM projects WHERE id=$1`, id)
	return err
}
