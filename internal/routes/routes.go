package routes

import (
	"net/http"

	"go-gantt-hub/internal/handlers"
)

type Application interface {
	ListProjects(r *http.Request) (any, error)
	ListProjectTasks(r *http.Request, id string) (any, error)
}

func RegisterRoutes(
	mux *http.ServeMux,
	app Application,
) {

	mux.HandleFunc(
		"GET /health",
		handlers.HealthHandler,
	)

	mux.HandleFunc(
		"GET /api/projects",
		handlers.ProjectHandler(app.ListProjects),
	)

	mux.HandleFunc(
		"GET /api/projects/{id}/gantt",
		handlers.GanttHandler(app.ListProjectTasks),
	)
}