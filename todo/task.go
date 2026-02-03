package todo

import "time"

type Task struct {
	Title       string
	Description string
	Completed   bool

	CreatedAt   time.Time
	CompletedAt *time.Time
}

func NewTask(title string, description string) Task {
	return Task{
		Title:       title,
		Description: description,
		Completed:   false,

		CreatedAt:   time.Now(),
		CompletedAt: nil,
	}
}

func (task *Task) Complete() {
	completeTime := time.Now()

	task.Completed = true
	task.CompletedAt = &completeTime
}

func (task *Task) Uncomplete() {
	task.Completed = false
	task.CompletedAt = nil
}
