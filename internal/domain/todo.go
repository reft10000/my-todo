package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

type Status string

const (
	StatusPending    Status = "pending"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

// MaxTitleLength はDBの title カラム (varchar(255)) に合わせた文字数上限
const MaxTitleLength = 255

const MaxDescriptionLength = 1000

type Todo struct {
	ID          uuid.UUID
	Title       string
	Description string
	Status      Status
	DueDate     *time.Time
	CreatedAt   time.Time
}

func NewTodo(title, description string, dueDate *time.Time) (*Todo, error) {
	if !isValidTitle(title) {
		return nil, ErrInvalidTitle
	}
	if !isValidDescription(description) {
		return nil, ErrInvalidDescription
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, errors.New("failed to generate uuid")
	}

	return &Todo{
		ID:          id,
		Title:       title,
		Description: description,
		Status:      StatusPending,
		DueDate:     dueDate,
		CreatedAt:   time.Now(),
	}, nil
}

func (t *Todo) ChangeTitle(title string) error {
	if !isValidTitle(title) {
		return ErrInvalidTitle
	}
	t.Title = title
	return nil
}

func (t *Todo) ChangeDescription(description string) error {
	if !isValidDescription(description) {
		return ErrInvalidDescription
	}
	t.Description = description
	return nil
}

func (t *Todo) ChangeDueDate(dueDate *time.Time) {
	t.DueDate = dueDate
}

func (t *Todo) ChangeStatus(status Status) error {
	if !status.isValid() {
		return ErrInvalidStatus
	}
	t.Status = status
	return nil
}

func ParseStatus(s string) (Status, error) {
	status := Status(s)
	if !status.isValid() {
		return "", ErrInvalidStatus
	}
	return status, nil
}

func (s Status) isValid() bool {
	switch s {
	case StatusPending, StatusInProgress, StatusDone:
		return true
	}
	return false
}

func isValidTitle(title string) bool {
	return strings.TrimSpace(title) != "" && utf8.RuneCountInString(title) <= MaxTitleLength
}

func isValidDescription(description string) bool {
	return utf8.RuneCountInString(description) <= MaxDescriptionLength
}
