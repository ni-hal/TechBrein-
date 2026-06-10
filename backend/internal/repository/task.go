package repository

import (
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/yourorg/projectmgmt/internal/domain"
)

type TaskRepo struct{ db *sqlx.DB }

func NewTaskRepo(db *sqlx.DB) *TaskRepo { return &TaskRepo{db} }

func (r *TaskRepo) Create(t *domain.Task) error {
	return r.db.QueryRowx(
		`INSERT INTO tasks (title,description,status,project_id,assigned_to,due_date)
		 VALUES ($1,$2,$3,$4,$5,$6) RETURNING id,created_at`,
		t.Title, t.Description, t.Status, t.ProjectID, t.AssignedTo, t.DueDate,
	).Scan(&t.ID, &t.CreatedAt)
}

func (r *TaskRepo) FindByID(id int) (*domain.Task, error) {
	t := &domain.Task{}
	err := r.db.Get(t, `SELECT * FROM tasks WHERE id=$1`, id)
	return t, err
}

func (r *TaskRepo) List(f domain.TaskFilter) ([]domain.Task, int, error) {
	where := []string{}
	args := []interface{}{}
	idx := 1

	if f.ProjectID != nil {
		where = append(where, fmt.Sprintf("project_id=$%d", idx))
		args = append(args, *f.ProjectID)
		idx++
	}
	if f.Status != nil {
		where = append(where, fmt.Sprintf("status=$%d", idx))
		args = append(args, *f.Status)
		idx++
	}
	if f.AssignedTo != nil {
		where = append(where, fmt.Sprintf("assigned_to=$%d", idx))
		args = append(args, *f.AssignedTo)
		idx++
	}

	clause := ""
	if len(where) > 0 {
		clause = "WHERE " + strings.Join(where, " AND ")
	}

	var total int
	countArgs := make([]interface{}, len(args))
	copy(countArgs, args)
	if err := r.db.Get(&total, fmt.Sprintf("SELECT COUNT(*) FROM tasks %s", clause), countArgs...); err != nil {
		return nil, 0, err
	}

	offset := (f.Page - 1) * f.Limit
	args = append(args, f.Limit, offset)
	query := fmt.Sprintf("SELECT * FROM tasks %s ORDER BY id LIMIT $%d OFFSET $%d", clause, idx, idx+1)

	var tasks []domain.Task
	err := r.db.Select(&tasks, query, args...)
	return tasks, total, err
}

func (r *TaskRepo) Update(t *domain.Task) error {
	_, err := r.db.Exec(
		`UPDATE tasks SET title=$1,description=$2,status=$3,assigned_to=$4,due_date=$5 WHERE id=$6`,
		t.Title, t.Description, t.Status, t.AssignedTo, t.DueDate, t.ID,
	)
	return err
}

func (r *TaskRepo) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM tasks WHERE id=$1`, id)
	return err
}
