package models

type TaskStatus string

const (
	StatusPending    TaskStatus = "PENDING"
	StatusProcessing TaskStatus = "PROCESSING"
	StatusCompleted  TaskStatus = "COMPLETED"
	StatusInReview   TaskStatus = "IN_REVIEW"
	StatusReviewed   TaskStatus = "REVIEWED"
)

type Task struct {
	ID       int        `json:"id"`
	Status   TaskStatus `json:"status"`
	Operator string     `json:"operator"`
	Reviewer string     `json:"reviewer"`
}
