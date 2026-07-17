package main

import (
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"go-gantt-hub/internal/models"

	"gorm.io/gorm"
)

const maxCoverImageSize = 5 << 20 // 5 MiB

func (app application) projectCoverHandler(w http.ResponseWriter, r *http.Request) {
	projectID := strings.TrimSpace(r.PathValue("id"))
	if projectID == "" {
		http.Error(w, "project id is required", http.StatusBadRequest)
		return
	}

	var workspace models.ProjectWorkspace
	err := app.db.Where("erp_project_id = ?", projectID).First(&workspace).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || len(workspace.CoverImageData) == 0 {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load project cover"})
		return
	}

	w.Header().Set("Content-Type", workspace.CoverImageContentType)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(workspace.CoverImageData); err != nil {
		log.Printf("write project cover: %v", err)
	}
}

func (app application) uploadProjectCoverHandler(w http.ResponseWriter, r *http.Request) {
	projectID := strings.TrimSpace(r.PathValue("id"))
	if projectID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "project id is required"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxCoverImageSize)
	if err := r.ParseMultipartForm(maxCoverImageSize); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "image must be 5 MB or smaller"})
		return
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "image file is required"})
		return
	}
	defer file.Close()

	imageData, err := io.ReadAll(io.LimitReader(file, maxCoverImageSize+1))
	if err != nil || len(imageData) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid image file"})
		return
	}
	if len(imageData) > maxCoverImageSize {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "image must be 5 MB or smaller"})
		return
	}

	contentType := http.DetectContentType(imageData)
	switch contentType {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "image must be JPEG, PNG, GIF, or WebP"})
		return
	}

	workspace := models.ProjectWorkspace{ERPProjectID: projectID}
	if err := app.db.Where("erp_project_id = ?", projectID).FirstOrCreate(&workspace).Error; err != nil {
		log.Printf("create project workspace: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to save project cover"})
		return
	}

	workspace.CoverImageData = imageData
	workspace.CoverImageContentType = contentType
	if err := app.db.Save(&workspace).Error; err != nil {
		log.Printf("save project cover: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to save project cover"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "project cover saved"})
}
