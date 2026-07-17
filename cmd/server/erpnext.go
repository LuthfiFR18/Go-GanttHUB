package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go-gantt-hub/internal/dto"
)

type erpNextClient struct {
	baseURL string
	apiKey  string
	secret  string
	http    *http.Client
}

type frappeListResponse[T any] struct {
	Data []T `json:"data"`
}

type erpNextProject struct {
	Name        string `json:"name"`
	ProjectName string `json:"project_name"`
}

type erpNextTask struct {
	Name       string  `json:"name"`
	Subject    string  `json:"subject"`
	StartDate  string  `json:"exp_start_date"`
	EndDate    string  `json:"exp_end_date"`
	Progress   float64 `json:"progress"`
	ParentTask string  `json:"parent_task"`
	IsGroup    int     `json:"is_group"`
	Priority   string  `json:"priority"`
}

func newERPNextClient(baseURL, apiKey, secret string) (*erpNextClient, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("ERPNEXT_BASE_URL is required")
	}
	if _, err := url.ParseRequestURI(baseURL); err != nil {
		return nil, fmt.Errorf("invalid ERPNEXT_BASE_URL: %w", err)
	}
	if strings.TrimSpace(apiKey) == "" || strings.TrimSpace(secret) == "" {
		return nil, fmt.Errorf("ERPNEXT_API_KEY and ERPNEXT_API_SECRET are required")
	}

	return &erpNextClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		secret:  secret,
		http:    &http.Client{Timeout: 15 * time.Second},
	}, nil
}

func (client *erpNextClient) listProjects(ctx context.Context) ([]project, error) {
	var response frappeListResponse[erpNextProject]
	if err := client.list(ctx, "Project", []string{"name", "project_name"}, nil, &response); err != nil {
		return nil, err
	}

	projects := make([]project, 0, len(response.Data))
	for _, item := range response.Data {
		name := item.ProjectName
		if name == "" {
			name = item.Name
		}
		projects = append(projects, project{ID: item.Name, Name: name})
	}
	return projects, nil
}

func (client *erpNextClient) listProjectTasks(ctx context.Context, projectID string) ([]ganttTask, error) {
	filters := [][]string{{"project", "=", projectID}}
	var response frappeListResponse[erpNextTask]
	fields := []string{"name", "subject", "exp_start_date", "exp_end_date", "progress", "parent_task", "is_group", "priority"}
	if err := client.list(ctx, "Task", fields, filters, &response); err != nil {
		return nil, err
	}

	tasks := make([]ganttTask, 0, len(response.Data))
	for _, item := range response.Data {
		if item.StartDate == "" || item.EndDate == "" {
			continue
		}

		taskType := "task"
		if item.IsGroup == 1 {
			taskType = "summary"
		}
		tasks = append(tasks, ganttTask{
			ID:       item.Name,
			Text:     item.Subject,
			Start:    item.StartDate,
			End:      item.EndDate,
			Progress: int(item.Progress),
			Type:     taskType,
			Parent:   item.ParentTask,
			Priority: item.Priority,
			Open:     item.IsGroup == 1,
		})
	}
	return tasks, nil
}

func (client *erpNextClient) list(ctx context.Context, doctype string, fields []string, filters any, target any) error {
	encodedFields, err := json.Marshal(fields)
	if err != nil {
		return fmt.Errorf("encode fields: %w", err)
	}

	query := url.Values{}
	query.Set("fields", string(encodedFields))
	query.Set("limit_page_length", "500")
	query.Set("order_by", "modified desc")
	if filters != nil {
		encodedFilters, err := json.Marshal(filters)
		if err != nil {
			return fmt.Errorf("encode filters: %w", err)
		}
		query.Set("filters", string(encodedFilters))
	}

	requestURL := fmt.Sprintf("%s/api/resource/%s?%s", client.baseURL, url.PathEscape(doctype), query.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "token "+client.apiKey+":"+client.secret)
	req.Header.Set("Accept", "application/json")

	resp, err := client.http.Do(req)
	if err != nil {
		return fmt.Errorf("request ERPNext: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("ERPNext returned %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("decode ERPNext response: %w", err)
	}
	return nil
}

func (client *erpNextClient) post(ctx context.Context, doctype string, body any, target any) error {

	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal body: %w", err)
	}

	url := fmt.Sprintf("%s/api/resource/%s", client.baseURL, doctype)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		strings.NewReader(string(payload)),
	)

	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "token "+client.apiKey+":"+client.secret)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {

		body, _ := io.ReadAll(resp.Body)

		return fmt.Errorf(
			"ERPNext returned %s : %s",
			resp.Status,
			string(body),
		)
	}

	if target != nil {
		return json.NewDecoder(resp.Body).Decode(target)
	}

	return nil
}

func (client *erpNextClient) createTask(
	ctx context.Context,
	req dto.CreateTaskRequest,
) error {

	return client.post(
		ctx,
		"Task",
		req,
		nil,
	)
}

func (client *erpNextClient) put(
	ctx context.Context,
	doctype string,
	name string,
	body any,
	target any,
) error {

	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal body: %w", err)
	}

	requestURL := fmt.Sprintf(
		"%s/api/resource/%s/%s",
		client.baseURL,
		url.PathEscape(doctype),
		url.PathEscape(name),
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPut,
		requestURL,
		strings.NewReader(string(payload)),
	)

	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "token "+client.apiKey+":"+client.secret)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.http.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 300 {

		body, _ := io.ReadAll(resp.Body)

		return fmt.Errorf(
			"ERPNext returned %s : %s",
			resp.Status,
			string(body),
		)
	}

	if target != nil {
		return json.NewDecoder(resp.Body).Decode(target)
	}

	return nil
}

func (client *erpNextClient) updateTask(
	ctx context.Context,
	taskID string,
	req dto.UpdateTaskRequest,
) error {

	return client.put(
		ctx,
		"Task",
		taskID,
		req,
		nil,
	)
}

func (client *erpNextClient) delete(
	ctx context.Context,
	doctype string,
	name string,
) error {

	requestURL := fmt.Sprintf(
		"%s/api/resource/%s/%s",
		client.baseURL,
		url.PathEscape(doctype),
		url.PathEscape(name),
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodDelete,
		requestURL,
		nil,
	)

	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "token "+client.apiKey+":"+client.secret)

	resp, err := client.http.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 300 {

		body, _ := io.ReadAll(resp.Body)

		return fmt.Errorf(
			"ERPNext returned %s : %s",
			resp.Status,
			string(body),
		)
	}

	return nil
}

func (client *erpNextClient) deleteTask(
	ctx context.Context,
	taskID string,
) error {

	return client.delete(
		ctx,
		"Task",
		taskID,
	)
}
