package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestNewERPNextClientValidation(t *testing.T) {
	for _, test := range []struct {
		name, baseURL, key, secret string
		wantErr                    bool
	}{
		{"valid", "https://erp.example.test/", "key", "secret", false},
		{"missing URL", "", "key", "secret", true},
		{"invalid URL", "://invalid", "key", "secret", true},
		{"missing credentials", "https://erp.example.test", "", "secret", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, err := newERPNextClient(test.baseURL, test.key, test.secret)
			if (err != nil) != test.wantErr { t.Fatalf("err = %v, wantErr %v", err, test.wantErr) }
			if !test.wantErr && client.baseURL != "https://erp.example.test" { t.Fatalf("base URL = %q", client.baseURL) }
		})
	}
}

func TestListProjects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/resource/Project" { t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path) }
		if r.Header.Get("Authorization") != "token key:secret" { t.Fatalf("authorization header = %q", r.Header.Get("Authorization")) }
		if r.URL.Query().Get("limit_page_length") != "500" { t.Fatalf("missing pagination limit") }
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{
			{"name": "PROJ-1", "project_name": "Project One"},
			{"name": "PROJ-2", "project_name": ""},
		}})
	}))
	defer server.Close()

	client, _ := newERPNextClient(server.URL, "key", "secret")
	projects, err := client.listProjects(context.Background())
	if err != nil { t.Fatal(err) }
	if len(projects) != 2 || projects[0] != (project{ID: "PROJ-1", Name: "Project One"}) || projects[1] != (project{ID: "PROJ-2", Name: "PROJ-2"}) {
		t.Fatalf("unexpected projects: %#v", projects)
	}
}

func TestListProjectTasks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		filters := r.URL.Query().Get("filters")
		if filters != `[["project","=","PROJ-1"]]` { t.Fatalf("filters = %s", filters) }
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{
			{"name": "TASK-1", "subject": "Plan", "exp_start_date": "2026-01-01", "exp_end_date": "2026-01-02", "progress": 50.9, "parent_task": "", "is_group": 1, "priority": "High"},
			{"name": "TASK-2", "subject": "Incomplete", "exp_start_date": "", "exp_end_date": "2026-01-02"},
		}})
	}))
	defer server.Close()

	client, _ := newERPNextClient(server.URL, "key", "secret")
	tasks, err := client.listProjectTasks(context.Background(), "PROJ-1")
	if err != nil { t.Fatal(err) }
	if len(tasks) != 1 { t.Fatalf("task count = %d", len(tasks)) }
	want := ganttTask{ID: "TASK-1", Text: "Plan", Start: "2026-01-01", End: "2026-01-02", Progress: 50, Type: "summary", Priority: "High", Open: true}
	if tasks[0] != want { t.Fatalf("task = %#v, want %#v", tasks[0], want) }
}

func TestERPNextMutations(t *testing.T) {
	methods := []string{http.MethodPost, http.MethodPut, http.MethodDelete}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != method { t.Fatalf("method = %s", r.Method) }
				if r.URL.Path != "/api/resource/Task/TASK-1" && r.URL.Path != "/api/resource/Task" { t.Fatalf("path = %s", r.URL.Path) }
				if r.Header.Get("Authorization") != "token key:secret" { t.Fatalf("authorization header = %q", r.Header.Get("Authorization")) }
				if method != http.MethodDelete && r.Header.Get("Content-Type") != "application/json" { t.Fatalf("content type = %q", r.Header.Get("Content-Type")) }
				w.WriteHeader(http.StatusCreated)
			}))
			defer server.Close()
			client, _ := newERPNextClient(server.URL, "key", "secret")
			var err error
			switch method {
			case http.MethodPost: err = client.post(context.Background(), "Task", map[string]string{"subject": "New"}, nil)
			case http.MethodPut: err = client.put(context.Background(), "Task", "TASK-1", map[string]string{"subject": "Updated"}, nil)
			case http.MethodDelete: err = client.delete(context.Background(), "Task", "TASK-1")
			}
			if err != nil { t.Fatal(err) }
		})
	}
}

func TestERPNextReturnsErrorForNon2xxResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "upstream failed", http.StatusBadGateway)
	}))
	defer server.Close()
	client, _ := newERPNextClient(server.URL, "key", "secret")
	if err := client.delete(context.Background(), "Task", "TASK-1"); err == nil || !strings.Contains(err.Error(), "502") {
		t.Fatalf("expected ERPNext HTTP error, got %v", err)
	}
}

func TestListEscapesDoctype(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != "/api/resource/Custom%20Doc" { t.Fatalf("escaped path = %s", r.URL.EscapedPath()) }
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
	}))
	defer server.Close()
	client, _ := newERPNextClient(server.URL, "key", "secret")
	var response frappeListResponse[map[string]any]
	if err := client.list(context.Background(), "Custom Doc", []string{"name"}, url.Values{}, &response); err != nil { t.Fatal(err) }
}
