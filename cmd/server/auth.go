package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go-gantt-hub/internal/config"
	"go-gantt-hub/internal/models"

	"golang.org/x/crypto/bcrypt"
)

type authUser struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}
type authClaims struct {
	Email string `json:"email"`
	Role  string `json:"role"`
	Exp   int64  `json:"exp"`
}
type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (app application) seedAdmin() error {
	var count int64
	if err := app.db.Model(&models.User{}).Where("email = ?", "administrator").Count(&count).Error; err != nil || count > 0 {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("admin"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return app.db.Create(&models.User{Email: "administrator", PasswordHash: string(hash), Role: "admin"}).Error
}

func signToken(user authUser) (string, error) {
	header, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	claims, err := json.Marshal(authClaims{Email: user.Email, Role: user.Role, Exp: time.Now().Add(24 * time.Hour).Unix()})
	if err != nil {
		return "", err
	}
	encoded := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(claims)
	mac := hmac.New(sha256.New, []byte(config.AppConfig.JWTSecret))
	mac.Write([]byte(encoded))
	return encoded + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func parseToken(token string) (authUser, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return authUser{}, fmt.Errorf("invalid token")
	}
	mac := hmac.New(sha256.New, []byte(config.AppConfig.JWTSecret))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(signature, mac.Sum(nil)) {
		return authUser{}, fmt.Errorf("invalid token")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return authUser{}, err
	}
	var claims authClaims
	if err := json.Unmarshal(payload, &claims); err != nil || claims.Exp < time.Now().Unix() {
		return authUser{}, fmt.Errorf("expired token")
	}
	return authUser{Email: claims.Email, Role: claims.Role}, nil
}

func (app application) loginHandler(w http.ResponseWriter, r *http.Request) {
	var request loginRequest
	if json.NewDecoder(r.Body).Decode(&request) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	var user models.User
	if err := app.db.Where("email = ?", strings.ToLower(strings.TrimSpace(request.Email))).First(&user).Error; err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password)) != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "email atau password salah"})
		return
	}
	publicUser := authUser{Email: user.Email, Role: user.Role}
	token, err := signToken(publicUser)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create token"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": publicUser})
}

func (app application) registerHandler(w http.ResponseWriter, r *http.Request) {
	var request registerRequest
	if json.NewDecoder(r.Body).Decode(&request) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	if request.Email == "" || len(request.Password) < 6 || (request.Role != "editor" && request.Role != "viewer") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "email, password minimal 6 karakter, dan role valid wajib diisi"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create user"})
		return
	}
	if err := app.db.Create(&models.User{Email: request.Email, PasswordHash: string(hash), Role: request.Role}).Error; err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "email sudah digunakan"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": authUser{Email: request.Email, Role: request.Role}})
}

func (app application) requireRoles(next http.HandlerFunc, roles ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		user, err := parseToken(auth)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "login diperlukan"})
			return
		}
		for _, role := range roles {
			if user.Role == role {
				next(w, r)
				return
			}
		}
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "akses tidak diizinkan"})
	}
}
