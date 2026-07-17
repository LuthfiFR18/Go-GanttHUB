package main

import (
	"encoding/json"
	"log"
	"net/http"

	"go-gantt-hub/internal/config"
	"go-gantt-hub/internal/database"
	"go-gantt-hub/internal/handlers"

	"gorm.io/gorm"
)

type project struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ganttTask struct {
	ID       string `json:"id"`
	Text     string `json:"text"`
	Start    string `json:"start"`
	End      string `json:"end"`
	Progress int    `json:"progress"`
	Type     string `json:"type"`
	Parent   string `json:"parent,omitempty"`
	Priority string `json:"priority"`
	Open     bool   `json:"open,omitempty"`
}

type application struct {
	erpNext *erpNextClient
	db      *gorm.DB
}

func main() {

	config.Load()

	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}

	if err := database.AutoMigrate(db); err != nil {
		log.Fatal(err)
	}

	cfg := config.AppConfig

	erpNext, err := newERPNextClient(
		cfg.ERPBaseURL,
		cfg.ERPAPIKey,
		cfg.ERPAPISecret,
	)
	if err != nil {
		log.Fatal(err)
	}

	app := application{
		erpNext: erpNext,
		db:      db,
	}
	if err := app.seedAdmin(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	// Health
	mux.HandleFunc("/health", handlers.HealthHandler)
	mux.HandleFunc("POST /api/auth/login", app.loginHandler)
	mux.HandleFunc("POST /api/auth/register", app.requireRoles(app.registerHandler, "admin"))

	// Projects
	mux.HandleFunc("GET /api/projects", app.requireRoles(app.projectsHandler, "admin", "editor", "viewer"))

	// Gantt
	mux.HandleFunc("GET /api/projects/{id}/gantt", app.requireRoles(app.ganttHandler, "admin", "editor", "viewer"))
	mux.HandleFunc("GET /api/projects/{id}/cover", app.projectCoverHandler)
	mux.HandleFunc("PUT /api/projects/{id}/cover", app.requireRoles(app.uploadProjectCoverHandler, "admin", "editor"))

	// Task CRUD
	mux.HandleFunc("POST /api/tasks", app.requireRoles(handlers.CreateTaskHandler(app.erpNext.createTask), "admin", "editor"))
	mux.HandleFunc("PUT /api/tasks/{id}", app.requireRoles(handlers.UpdateTaskHandler(app.erpNext.updateTask), "admin", "editor"))
	mux.HandleFunc("DELETE /api/tasks/{id}", app.requireRoles(handlers.DeleteTaskHandler(app.erpNext.deleteTask), "admin", "editor"))

	log.Printf("Go Gantt Hub API listening on :%s", cfg.AppPort)
	log.Fatal(http.ListenAndServe(":"+cfg.AppPort, mux))
}

func (app application) projectsHandler(w http.ResponseWriter, r *http.Request) {

	projects, err := app.erpNext.listProjects(r.Context())

	if err != nil {
		writeERPNextError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, projects)
}

func (app application) ganttHandler(w http.ResponseWriter, r *http.Request) {

	projectID := r.PathValue("id")

	if projectID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "project id is required",
		})
		return
	}

	tasks, err := app.erpNext.listProjectTasks(r.Context(), projectID)

	if err != nil {
		writeERPNextError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"tasks": tasks,
		"links": []any{},
	})
}

func writeERPNextError(w http.ResponseWriter, err error) {

	log.Printf("ERPNext request: %v", err)

	writeJSON(w, http.StatusBadGateway, map[string]string{
		"error": "failed to load data from ERPNext",
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}
