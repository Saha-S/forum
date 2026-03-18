package models

import "time"

type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	Password  string    `json:"-"`
	AvatarURL string    `json:"avatar_url"`
	Bio       string    `json:"bio"`
	CreatedAt time.Time `json:"created_at"`
}

type Session struct {
	ID        string    `json:"id"`
	UserID    int       `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Post struct {
	ID            int        `json:"id"`
	UserID        int        `json:"user_id"`
	Title         string     `json:"title"`
	Content       string     `json:"content"`
	ImageURL      string     `json:"image_url"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	Author        *User      `json:"author"`
	Categories    []Category `json:"categories"`
	Comments      []Comment  `json:"comments"`
	CommentCount  int        `json:"comment_count"`
	Likes         int        `json:"likes"`
	Dislikes      int        `json:"dislikes"`
	UserReaction  int        `json:"user_reaction"` // 0=none, 1=like, -1=dislike
}

type Comment struct {
	ID           int       `json:"id"`
	PostID       int       `json:"post_id"`
	UserID       int       `json:"user_id"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"created_at"`
	Author       *User     `json:"author"`
	Likes        int       `json:"likes"`
	Dislikes     int       `json:"dislikes"`
	UserReaction int       `json:"user_reaction"`
}

type Category struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Emoji       string `json:"emoji"`
	PostCount   int    `json:"post_count"`
}

type Reaction struct {
	ID         int    `json:"id"`
	UserID     int    `json:"user_id"`
	TargetType string `json:"target_type"` // "post" or "comment"
	TargetID   int    `json:"target_id"`
	Value      int    `json:"value"` // 1=like, -1=dislike
}

type PostCategory struct {
	PostID     int `json:"post_id"`
	CategoryID int `json:"category_id"`
}
