package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"go-gantt-hub/internal/dto"
)

func CreateTaskHandler(
	createTask func(context.Context, dto.CreateTaskRequest) error,
) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		var req dto.CreateTaskRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error": "invalid request body",
			})
			return
		}

		if err := createTask(r.Context(), req); err != nil {
			WriteERPNextError(w, err)
			return
		}

		WriteJSON(w, http.StatusCreated, map[string]string{
			"message": "task created successfully",
		})
	}
}

func UpdateTaskHandler(
	updateTask func(context.Context, string, dto.UpdateTaskRequest) error,
) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		taskID := strings.TrimSpace(r.PathValue("id"))
		if taskID == "" {
			WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error": "task id is required",
			})
			return
		}

		var req dto.UpdateTaskRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error": "invalid request body",
			})
			return
		}

		if err := updateTask(r.Context(), taskID, req); err != nil {
			WriteERPNextError(w, err)
			return
		}

		WriteJSON(w, http.StatusOK, map[string]string{
			"message": "task updated successfully",
		})
	}
}

func DeleteTaskHandler(
	deleteTask func(context.Context, string) error,
) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		taskID := strings.TrimSpace(r.PathValue("id"))
		if taskID == "" {
			WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error": "task id is required",
			})
			return
		}

		if err := deleteTask(r.Context(), taskID); err != nil {
			WriteERPNextError(w, err)
			return
		}

		WriteJSON(w, http.StatusOK, map[string]string{
			"message": "task deleted successfully",
		})
	}
}
