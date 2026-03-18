package handlers

import (
	"literary-lions-forum/internal/database"
	"literary-lions-forum/internal/middleware"
	"literary-lions-forum/internal/models"
	"literary-lions-forum/internal/utils"
	"net/http"
	"strings"
	"time"
)

type AuthHandler struct {
	renderer *utils.TemplateRenderer
}

func NewAuthHandler(renderer *utils.TemplateRenderer) *AuthHandler {
	return &AuthHandler{renderer: renderer}
}

func (h *AuthHandler) RegisterPage(w http.ResponseWriter, r *http.Request) {
	if middleware.GetUser(r) != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	h.renderer.Render(w, "register.html", &models.PageData{Title: "Join Literary Lions"})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	confirmPassword := r.FormValue("confirm_password")

	var errors []string
	if email == "" || username == "" || password == "" {
		errors = append(errors, "All fields are required")
	}
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		errors = append(errors, "Please enter a valid email address")
	}
	if len(username) < 3 || len(username) > 20 {
		errors = append(errors, "Username must be between 3 and 20 characters")
	}
	if len(password) < 6 {
		errors = append(errors, "Password must be at least 6 characters")
	}
	if password != confirmPassword {
		errors = append(errors, "Passwords do not match")
	}
	if len(errors) == 0 && database.EmailExists(email) {
		errors = append(errors, "Email address is already registered")
	}
	if len(errors) == 0 && database.UsernameExists(username) {
		errors = append(errors, "Username is already taken")
	}

	if len(errors) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		h.renderer.Render(w, "register.html", &models.PageData{
			Title: "Join Literary Lions", Errors: errors,
			Email: email, Username: username,
		})
		return
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	_, err = database.CreateUser(email, username, hashedPassword)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.renderer.Render(w, "register.html", &models.PageData{
			Title:  "Join Literary Lions",
			Errors: []string{"Failed to create account. Please try again."},
		})
		return
	}

	http.Redirect(w, r, "/login?registered=true", http.StatusSeeOther)
}

func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	if middleware.GetUser(r) != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	h.renderer.Render(w, "login.html", &models.PageData{
		Title:      "Welcome Back",
		Registered: r.URL.Query().Get("registered") == "true",
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	user, err := database.GetUserByEmail(email)
	if err != nil || !utils.CheckPassword(user.Password, password) {
		w.WriteHeader(http.StatusUnauthorized)
		h.renderer.Render(w, "login.html", &models.PageData{
			Title: "Welcome Back", Errors: []string{"Invalid email or password"},
			Email: email,
		})
		return
	}

	sessionID := utils.GenerateUUID()
	expiresAt := time.Now().Add(24 * time.Hour)

	if err := database.CreateSession(sessionID, user.ID, expiresAt); err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name: "session_id", Value: sessionID, Path: "/",
		Expires: expiresAt, HttpOnly: true, SameSite: http.SameSiteStrictMode,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		database.DeleteSession(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "session_id", Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
