package models

// PageData is the base data struct passed to every template.
// This ensures all fields referenced in base.html always exist.
type PageData struct {
	Title          string
	User           *User
	Errors         []string
	SearchQuery    string

	// Home page
	Posts          []Post
	Categories     []Category
	Filter         string
	FilterValue    string
	ActiveCategory *CategoryInfo

	// Single post
	Post *Post

	// Auth pages
	Email      string
	Username   string
	Registered bool

	// Create post
	PostTitle string
	Content   string

	// Profile page
	ProfileUser   *User
	PostCount     int
	CommentCount  int
	LikesReceived int
	IsOwnProfile  bool

	// Error page
	Status  int
	Message string
}

type CategoryInfo struct {
	Name  string
	Emoji string
}
