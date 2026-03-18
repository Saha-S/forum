package handlers

import (
	"fmt"
	"io"
	"literary-lions-forum/internal/database"
	"literary-lions-forum/internal/middleware"
	"literary-lions-forum/internal/models"
	"literary-lions-forum/internal/utils"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type PostHandler struct {
	renderer *utils.TemplateRenderer
}

func NewPostHandler(renderer *utils.TemplateRenderer) *PostHandler {
	return &PostHandler{renderer: renderer}
}

func (h *PostHandler) HomePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		h.ErrorPage(w, r, http.StatusNotFound, "Page not found")
		return
	}

	user := middleware.GetUser(r)
	userID := 0
	if user != nil {
		userID = user.ID
	}

	filter := r.URL.Query().Get("filter")
	filterValue := r.URL.Query().Get("value")
	searchQuery := r.URL.Query().Get("q")

	if (filter == "created" || filter == "liked") && user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	posts, err := database.GetPosts(userID, filter, filterValue, searchQuery)
	if err != nil {
		h.ErrorPage(w, r, http.StatusInternalServerError, "Failed to load posts")
		return
	}

	categories, _ := database.GetAllCategories()

	data := &models.PageData{
		Title:       "Literary Lions Forum",
		User:        user,
		Posts:       posts,
		Categories:  categories,
		Filter:      filter,
		FilterValue: filterValue,
		SearchQuery: searchQuery,
	}

	if filter == "category" && filterValue != "" {
		catID, _ := strconv.Atoi(filterValue)
		if cat, err := database.GetCategoryByID(catID); err == nil {
			data.ActiveCategory = &models.CategoryInfo{Name: cat.Name, Emoji: cat.Emoji}
		}
	}

	h.renderer.Render(w, "home.html", data)
}

func (h *PostHandler) CreatePostPage(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	categories, _ := database.GetAllCategories()
	h.renderer.Render(w, "create_post.html", &models.PageData{
		Title:      "Create New Post",
		User:       user,
		Categories: categories,
	})
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	r.ParseMultipartForm(10 << 20) // 10 MB max

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	categoryStrs := r.Form["categories"]

	var errors []string
	if title == "" {
		errors = append(errors, "Title is required")
	}
	if len(title) > 200 {
		errors = append(errors, "Title must be less than 200 characters")
	}
	if content == "" {
		errors = append(errors, "Content is required")
	}
	if len(categoryStrs) == 0 {
		errors = append(errors, "Please select at least one category")
	}

	if len(errors) > 0 {
		categories, _ := database.GetAllCategories()
		w.WriteHeader(http.StatusBadRequest)
		h.renderer.Render(w, "create_post.html", &models.PageData{
			Title: "Create New Post", User: user,
			Categories: categories, Errors: errors,
			PostTitle: title, Content: content,
		})
		return
	}

	imageURL := ""
	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		ext := strings.ToLower(filepath.Ext(header.Filename))
		allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
		if allowed[ext] {
			os.MkdirAll("static/uploads", 0755)
			filename := fmt.Sprintf("%d_%d%s", user.ID, time.Now().UnixNano(), ext)
			dst, err := os.Create(filepath.Join("static/uploads", filename))
			if err == nil {
				defer dst.Close()
				io.Copy(dst, file)
				imageURL = "/static/uploads/" + filename
			}
		}
	}

	var categoryIDs []int
	for _, s := range categoryStrs {
		id, err := strconv.Atoi(s)
		if err == nil {
			categoryIDs = append(categoryIDs, id)
		}
	}

	postID, err := database.CreatePost(user.ID, title, content, imageURL, categoryIDs)
	if err != nil {
		h.ErrorPage(w, r, http.StatusInternalServerError, "Failed to create post")
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}

func (h *PostHandler) ViewPost(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/post/")
	postID, err := strconv.Atoi(idStr)
	if err != nil {
		h.ErrorPage(w, r, http.StatusNotFound, "Post not found")
		return
	}

	user := middleware.GetUser(r)
	userID := 0
	if user != nil {
		userID = user.ID
	}

	post, err := database.GetPostByID(postID, userID)
	if err != nil {
		h.ErrorPage(w, r, http.StatusNotFound, "Post not found")
		return
	}

	h.renderer.Render(w, "post.html", &models.PageData{
		Title: post.Title + " - Literary Lions",
		User:  user,
		Post:  post,
	})
}

func (h *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := middleware.GetUser(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	postID, err := strconv.Atoi(r.FormValue("post_id"))
	if err != nil {
		h.ErrorPage(w, r, http.StatusBadRequest, "Invalid post")
		return
	}

	err = database.DeletePost(postID, user.ID)
	if err != nil {
		h.ErrorPage(w, r, http.StatusForbidden, "You can only delete your own posts")
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *PostHandler) ErrorPage(w http.ResponseWriter, r *http.Request, status int, message string) {
	user := middleware.GetUser(r)
	w.WriteHeader(status)
	h.renderer.Render(w, "error.html", &models.PageData{
		Title:   fmt.Sprintf("%d Error", status),
		User:    user,
		Status:  status,
		Message: message,
	})
}
