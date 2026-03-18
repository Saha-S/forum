package handlers

import (
	"literary-lions-forum/internal/database"
	"literary-lions-forum/internal/middleware"
	"literary-lions-forum/internal/models"
	"literary-lions-forum/internal/utils"
	"net/http"
	"strconv"
	"strings"
)

type ProfileHandler struct {
	renderer *utils.TemplateRenderer
}

func NewProfileHandler(renderer *utils.TemplateRenderer) *ProfileHandler {
	return &ProfileHandler{renderer: renderer}
}

func (h *ProfileHandler) ViewProfile(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/profile/")
	profileUserID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid user", http.StatusBadRequest)
		return
	}

	profileUser, err := database.GetUserByID(profileUserID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	currentUser := middleware.GetUser(r)
	currentUserID := 0
	if currentUser != nil {
		currentUserID = currentUser.ID
	}

	posts, _ := database.GetPosts(currentUserID, "created", strconv.Itoa(profileUserID), "")

	h.renderer.Render(w, "profile.html", &models.PageData{
		Title:         profileUser.Username + " - Literary Lions",
		User:          currentUser,
		ProfileUser:   profileUser,
		Posts:         posts,
		PostCount:     database.GetUserPostCount(profileUserID),
		CommentCount:  database.GetUserCommentCount(profileUserID),
		LikesReceived: database.GetUserLikesReceived(profileUserID),
		IsOwnProfile:  currentUser != nil && currentUser.ID == profileUserID,
	})
}

func (h *ProfileHandler) EditProfile(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if r.Method == http.MethodGet {
		h.renderer.Render(w, "edit_profile.html", &models.PageData{
			Title: "Edit Profile",
			User:  user,
		})
		return
	}

	bio := strings.TrimSpace(r.FormValue("bio"))
	avatarURL := strings.TrimSpace(r.FormValue("avatar_url"))

	database.UpdateUserProfile(user.ID, bio, avatarURL)
	http.Redirect(w, r, "/profile/"+strconv.Itoa(user.ID), http.StatusSeeOther)
}
