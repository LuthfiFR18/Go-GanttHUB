package dto

type CreateTaskRequest struct {
	Project     string `json:"project"`
	Subject     string `json:"subject"`
	StartDate   string `json:"exp_start_date"`
	EndDate     string `json:"exp_end_date"`
	ParentTask  string `json:"parent_task,omitempty"`
	IsGroup     int    `json:"is_group"`
	Priority    string `json:"priority,omitempty"`
	Description string `json:"description,omitempty"`
}
