package handlers

import (
	"net/http"
	"strings"
)

// GanttHandler returns the tasks and dependency links for one project.
func GanttHandler(
	listProjectTasks func(r *http.Request, id string) (any, error),
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		projectID := strings.TrimSpace(r.PathValue("id"))
		if projectID == "" {
			WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error": "project id is required",
			})
			return
		}

		tasks, err := listProjectTasks(r, projectID)
		if err != nil {
			WriteERPNextError(w, err)
			return
		}

		WriteJSON(w, http.StatusOK, map[string]any{
			"tasks": tasks,
			"links": []any{},
		})
	}
}
