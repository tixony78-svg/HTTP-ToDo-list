package todo

import "time"

type Task struct {
	Title     string
	Text      string
	Completed bool

	CreatedAt   time.Time
	CompletedAt *time.Time
}

func NewTask(description string, text string) Task {
	return Task{
		Title:     description,
		Text:      text,
		Completed: false,

		CreatedAt:   time.Now(),
		CompletedAt: nil,
	}
}

func (t *Task) Complete() {
	completeTime := time.Now()

	t.Completed = true
	t.CompletedAt = &completeTime
}

func (t *Task) Uncomplete() {
	t.Completed = false
	t.CompletedAt = nil
}
