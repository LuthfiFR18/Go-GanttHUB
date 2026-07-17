package dto

type UpdateTaskRequest struct {
	Subject     string `json:"subject,omitempty"`
	StartDate   string `json:"exp_start_date,omitempty"`
	EndDate     string `json:"exp_end_date,omitempty"`
	ParentTask  string `json:"parent_task,omitempty"`
	IsGroup     *int   `json:"is_group,omitempty"`
	Progress    int    `json:"progress,omitempty"`
	Priority    string `json:"priority,omitempty"`
	Description string `json:"description,omitempty"`
}
