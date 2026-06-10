package service_test

import (
	"testing"
	"time"

	"github.com/yourorg/projectmgmt/internal/domain"
)

// --- Minimal in-memory stub for TaskRepo ---

type stubTaskRepo struct {
	tasks  map[int]*domain.Task
	nextID int
}

func newStubTaskRepo() *stubTaskRepo {
	return &stubTaskRepo{tasks: make(map[int]*domain.Task), nextID: 1}
}

func (r *stubTaskRepo) Create(t *domain.Task) error {
	t.ID = r.nextID
	t.CreatedAt = time.Now()
	r.tasks[t.ID] = t
	r.nextID++
	return nil
}

func (r *stubTaskRepo) FindByID(id int) (*domain.Task, error) {
	t, ok := r.tasks[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *t
	return &cp, nil
}

func (r *stubTaskRepo) List(f domain.TaskFilter) ([]domain.Task, int, error) {
	var out []domain.Task
	for _, t := range r.tasks {
		if f.ProjectID != nil && t.ProjectID != *f.ProjectID {
			continue
		}
		if f.Status != nil && t.Status != *f.Status {
			continue
		}
		if f.AssignedTo != nil && (t.AssignedTo == nil || *t.AssignedTo != *f.AssignedTo) {
			continue
		}
		out = append(out, *t)
	}
	return out, len(out), nil
}

func (r *stubTaskRepo) Update(t *domain.Task) error {
	if _, ok := r.tasks[t.ID]; !ok {
		return domain.ErrNotFound
	}
	r.tasks[t.ID] = t
	return nil
}

func (r *stubTaskRepo) Delete(id int) error {
	delete(r.tasks, id)
	return nil
}

// --- Tests ---

func seedTask(repo *stubTaskRepo) *domain.Task {
	t := &domain.Task{Title: "Test", ProjectID: 1, Status: domain.StatusTodo}
	_ = repo.Create(t)
	return t
}

func TestTaskCreate(t *testing.T) {
	repo := newStubTaskRepo()
	req := domain.CreateTaskRequest{Title: "Setup CI", ProjectID: 1}

	task := &domain.Task{
		Title:     req.Title,
		ProjectID: req.ProjectID,
		Status:    domain.StatusTodo,
	}
	if err := repo.Create(task); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.ID == 0 {
		t.Fatal("expected ID to be set")
	}
	if task.Status != domain.StatusTodo {
		t.Fatalf("expected todo, got %s", task.Status)
	}
}

func TestTaskUpdateStatus(t *testing.T) {
	cases := []struct {
		name      string
		newStatus domain.TaskStatus
	}{
		{"to in_progress", domain.StatusInProgress},
		{"to done", domain.StatusDone},
		{"back to todo", domain.StatusTodo},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newStubTaskRepo()
			task := seedTask(repo)

			task.Status = tc.newStatus
			if err := repo.Update(task); err != nil {
				t.Fatalf("update failed: %v", err)
			}
			got, _ := repo.FindByID(task.ID)
			if got.Status != tc.newStatus {
				t.Fatalf("expected %s, got %s", tc.newStatus, got.Status)
			}
		})
	}
}

func TestTaskAssign(t *testing.T) {
	repo := newStubTaskRepo()
	task := seedTask(repo)

	userID := 42
	task.AssignedTo = &userID
	_ = repo.Update(task)

	got, _ := repo.FindByID(task.ID)
	if got.AssignedTo == nil || *got.AssignedTo != userID {
		t.Fatalf("expected assigned_to=%d", userID)
	}
}

func TestTaskListFilter(t *testing.T) {
	repo := newStubTaskRepo()
	p1, p2 := 1, 2
	s := domain.StatusDone

	repo.Create(&domain.Task{Title: "A", ProjectID: p1, Status: domain.StatusTodo})
	repo.Create(&domain.Task{Title: "B", ProjectID: p1, Status: domain.StatusDone})
	repo.Create(&domain.Task{Title: "C", ProjectID: p2, Status: domain.StatusDone})

	cases := []struct {
		name   string
		filter domain.TaskFilter
		want   int
	}{
		{"by project", domain.TaskFilter{ProjectID: &p1, Page: 1, Limit: 10}, 2},
		{"by status", domain.TaskFilter{Status: &s, Page: 1, Limit: 10}, 2},
		{"by project+status", domain.TaskFilter{ProjectID: &p1, Status: &s, Page: 1, Limit: 10}, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tasks, _, err := repo.List(tc.filter)
			if err != nil {
				t.Fatal(err)
			}
			if len(tasks) != tc.want {
				t.Fatalf("expected %d tasks, got %d", tc.want, len(tasks))
			}
		})
	}
}
