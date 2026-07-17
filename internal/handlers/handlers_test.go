package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-gantt-hub/internal/dto"
)

func TestHealthHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	HealthHandler(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	assertJSONStatus(t, rec, http.StatusOK, map[string]any{"status": "ok"})
}

func TestProjectHandler(t *testing.T) {
	t.Run("returns projects", func(t *testing.T) {
		handler := ProjectHandler(func(*http.Request) (any, error) {
			return []map[string]string{{"id": "PROJ-001", "name": "Website"}}, nil
		})
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest(http.MethodGet, "/api/projects", nil))
		assertJSONStatus(t, rec, http.StatusOK, []any{map[string]any{"id": "PROJ-001", "name": "Website"}})
	})

	t.Run("maps upstream error", func(t *testing.T) {
		handler := ProjectHandler(func(*http.Request) (any, error) { return nil, errors.New("unavailable") })
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest(http.MethodGet, "/api/projects", nil))
		assertJSONStatus(t, rec, http.StatusBadGateway, map[string]any{"error": "failed to load data from ERPNext"})
	})
}

func TestCreateTaskHandler(t *testing.T) {
	t.Run("creates task", func(t *testing.T) {
		var received dto.CreateTaskRequest
		handler := CreateTaskHandler(func(_ context.Context, req dto.CreateTaskRequest) error {
			received = req
			return nil
		})
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest(http.MethodPost, "/api/tasks", strings.NewReader(`{"project":"PROJ-001","subject":"Design"}`)))
		assertJSONStatus(t, rec, http.StatusCreated, map[string]any{"message": "task created successfully"})
		if received.Project != "PROJ-001" || received.Subject != "Design" {
			t.Fatalf("unexpected request: %#v", received)
		}
	})

	t.Run("rejects invalid JSON", func(t *testing.T) {
		handler := CreateTaskHandler(func(context.Context, dto.CreateTaskRequest) error {
			t.Fatal("create task must not be called")
			return nil
		})
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest(http.MethodPost, "/api/tasks", strings.NewReader(`{`)))
		assertJSONStatus(t, rec, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
	})

	t.Run("maps upstream error", func(t *testing.T) {
		handler := CreateTaskHandler(func(context.Context, dto.CreateTaskRequest) error { return errors.New("unavailable") })
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest(http.MethodPost, "/api/tasks", strings.NewReader(`{}`)))
		assertJSONStatus(t, rec, http.StatusBadGateway, map[string]any{"error": "failed to load data from ERPNext"})
	})
}

func TestUpdateTaskHandler(t *testing.T) {
	t.Run("updates task", func(t *testing.T) {
		var id string
		handler := UpdateTaskHandler(func(_ context.Context, taskID string, req dto.UpdateTaskRequest) error {
			id = taskID
			if req.Subject != "Updated" { t.Fatalf("unexpected request: %#v", req) }
			return nil
		})
		req := httptest.NewRequest(http.MethodPut, "/api/tasks/TASK-1", strings.NewReader(`{"subject":"Updated"}`))
		req.SetPathValue("id", " TASK-1 ")
		rec := httptest.NewRecorder()
		handler(rec, req)
		assertJSONStatus(t, rec, http.StatusOK, map[string]any{"message": "task updated successfully"})
		if id != "TASK-1" { t.Fatalf("got id %q", id) }
	})

	t.Run("requires task ID", func(t *testing.T) {
		handler := UpdateTaskHandler(func(context.Context, string, dto.UpdateTaskRequest) error { t.Fatal("must not be called"); return nil })
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest(http.MethodPut, "/api/tasks/", nil))
		assertJSONStatus(t, rec, http.StatusBadRequest, map[string]any{"error": "task id is required"})
	})
}

func TestDeleteTaskHandler(t *testing.T) {
	t.Run("deletes task", func(t *testing.T) {
		var id string
		handler := DeleteTaskHandler(func(_ context.Context, taskID string) error { id = taskID; return nil })
		req := httptest.NewRequest(http.MethodDelete, "/api/tasks/TASK-1", nil)
		req.SetPathValue("id", "TASK-1")
		rec := httptest.NewRecorder()
		handler(rec, req)
		assertJSONStatus(t, rec, http.StatusOK, map[string]any{"message": "task deleted successfully"})
		if id != "TASK-1" { t.Fatalf("got id %q", id) }
	})

	t.Run("requires task ID", func(t *testing.T) {
		handler := DeleteTaskHandler(func(context.Context, string) error { t.Fatal("must not be called"); return nil })
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest(http.MethodDelete, "/api/tasks/", nil))
		assertJSONStatus(t, rec, http.StatusBadRequest, map[string]any{"error": "task id is required"})
	})
}

func TestGanttHandler(t *testing.T) {
	t.Run("returns task and empty link collections", func(t *testing.T) {
		handler := GanttHandler(func(_ *http.Request, id string) (any, error) {
			if id != "PROJ-001" { t.Fatalf("got id %q", id) }
			return []map[string]string{{"id": "TASK-1"}}, nil
		})
		req := httptest.NewRequest(http.MethodGet, "/api/projects/PROJ-001/gantt", nil)
		req.SetPathValue("id", "PROJ-001")
		rec := httptest.NewRecorder()
		handler(rec, req)
		assertJSONStatus(t, rec, http.StatusOK, map[string]any{"tasks": []any{map[string]any{"id": "TASK-1"}}, "links": []any{}})
	})

	t.Run("requires project ID", func(t *testing.T) {
		handler := GanttHandler(func(*http.Request, string) (any, error) { t.Fatal("must not be called"); return nil, nil })
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest(http.MethodGet, "/api/projects//gantt", nil))
		assertJSONStatus(t, rec, http.StatusBadRequest, map[string]any{"error": "project id is required"})
	})
}

func assertJSONStatus(t *testing.T, rec *httptest.ResponseRecorder, status int, want any) {
	t.Helper()
	if rec.Code != status { t.Fatalf("status = %d, want %d; body=%s", rec.Code, status, rec.Body) }
	if contentType := rec.Header().Get("Content-Type"); contentType != "application/json" { t.Fatalf("Content-Type = %q", contentType) }
	var got any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil { t.Fatalf("invalid JSON response: %v", err) }
	wantBytes, _ := json.Marshal(want)
	var normalizedWant any
	_ = json.Unmarshal(wantBytes, &normalizedWant)
	if !jsonEqual(got, normalizedWant) { t.Fatalf("body = %#v, want %#v", got, normalizedWant) }
}

func jsonEqual(a, b any) bool {
	aBytes, _ := json.Marshal(a)
	bBytes, _ := json.Marshal(b)
	return string(aBytes) == string(bBytes)
}
