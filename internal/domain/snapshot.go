package domain

import "time"

// Task is the shared task record persisted by the storage SDK.
type Task struct {
	ID          int64      `json:"id"`
	Text        string     `json:"text"`
	Completed   bool       `json:"completed"`
	CreatedAt   time.Time  `json:"createdAt"`
	CompletedAt *time.Time `json:"completedAt"`
	Deleted     bool       `json:"deleted"`
	DeletedAt   *time.Time `json:"deletedAt"`
}

// Snapshot is the persisted state shared by SDKs.
type Snapshot struct {
	Tasks  []Task `json:"tasks"`
	NextID int64  `json:"nextId"`
}
