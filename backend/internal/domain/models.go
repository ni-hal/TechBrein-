package domain

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

type Role string

const (
	RoleAdmin     Role = "admin"
	RoleDeveloper Role = "developer"
)

type User struct {
	ID        int       `db:"id"        json:"id"`
	Name      string    `db:"name"      json:"name"`
	Email     string    `db:"email"     json:"email"`
	Password  string    `db:"password"  json:"-"`
	Role      Role      `db:"role"      json:"role"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type Project struct {
	ID          int       `db:"id"          json:"id"`
	Name        string    `db:"name"        json:"name"`
	Description string    `db:"description" json:"description"`
	CreatedBy   int       `db:"created_by"  json:"created_by"`
	CreatedAt   time.Time `db:"created_at"  json:"created_at"`
}

type TaskStatus string

const (
	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"
)

type Task struct {
	ID          int        `db:"id"          json:"id"`
	Title       string     `db:"title"       json:"title"`
	Description string     `db:"description" json:"description"`
	Status      TaskStatus `db:"status"      json:"status"`
	ProjectID   int        `db:"project_id"  json:"project_id"`
	AssignedTo  *int       `db:"assigned_to" json:"assigned_to"`
	DueDate     *time.Time `db:"due_date"    json:"due_date"`
	CreatedAt   time.Time  `db:"created_at"  json:"created_at"`
}

// Request / Response DTOs

type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type CreateUserRequest struct {
	Name     string `json:"name"     binding:"required"`
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Role     Role   `json:"role"     binding:"required,oneof=admin developer"`
}

type CreateProjectRequest struct {
	Name        string `json:"name"        binding:"required"`
	Description string `json:"description"`
}

type UpdateProjectRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateTaskRequest struct {
	Title       string     `json:"title"       binding:"required"`
	Description string     `json:"description"`
	ProjectID   int        `json:"project_id"  binding:"required"`
	AssignedTo  *int       `json:"assigned_to"`
	DueDate     *time.Time `json:"due_date"`
}

type AssignTaskRequest struct {
	AssignedTo int `json:"assigned_to" binding:"required"`
}

type UpdateTaskStatusRequest struct {
	Status TaskStatus `json:"status" binding:"required,oneof=todo in_progress done"`
}

type TaskFilter struct {
	ProjectID  *int
	Status     *TaskStatus
	AssignedTo *int
	Page       int
	Limit      int
}

type Pagination struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

type PagedResponse struct {
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}

type Claims struct {
	UserID int  `json:"user_id"`
	Role   Role `json:"role"`
}
