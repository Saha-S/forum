package database

import (
	"database/sql"
	"literary-lions-forum/internal/models"
	"strings"
)

func CreatePost(userID int, title, content, imageURL string, categoryIDs []int) (int64, error) {
	tx, err := DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(
		`INSERT INTO posts (user_id, title, content, image_url) VALUES (?, ?, ?, ?)`,
		userID, title, content, imageURL,
	)
	if err != nil {
		return 0, err
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	for _, catID := range categoryIDs {
		_, err = tx.Exec(
			`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`,
			postID, catID,
		)
		if err != nil {
			return 0, err
		}
	}

	return postID, tx.Commit()
}

func GetPosts(currentUserID int, filter string, filterValue string, searchQuery string) ([]models.Post, error) {
	query := `
		SELECT DISTINCT p.id, p.user_id, p.title, p.content, p.image_url, p.created_at, p.updated_at,
			u.id, u.username, u.avatar_url,
			COALESCE((SELECT COUNT(*) FROM reactions WHERE target_type='post' AND target_id=p.id AND value=1), 0) as likes,
			COALESCE((SELECT COUNT(*) FROM reactions WHERE target_type='post' AND target_id=p.id AND value=-1), 0) as dislikes,
			COALESCE((SELECT value FROM reactions WHERE target_type='post' AND target_id=p.id AND user_id=?), 0) as user_reaction,
			COALESCE((SELECT COUNT(*) FROM comments WHERE post_id=p.id), 0) as comment_count
		FROM posts p
		JOIN users u ON p.user_id = u.id
	`

	var args []interface{}
	args = append(args, currentUserID)

	switch filter {
	case "category":
		query += ` JOIN post_categories pc ON p.id = pc.post_id WHERE pc.category_id = ?`
		args = append(args, filterValue)
	case "created":
		query += ` WHERE p.user_id = ?`
		if filterValue != "" {
			args = append(args, filterValue)
		} else {
			args = append(args, currentUserID)
		}
	case "liked":
		query += ` JOIN reactions r ON r.target_type='post' AND r.target_id=p.id AND r.user_id=? AND r.value=1 WHERE 1=1`
		args = append(args, currentUserID)
	default:
		query += ` WHERE 1=1`
	}

	if searchQuery != "" {
		query += ` AND (LOWER(p.title) LIKE ? OR LOWER(p.content) LIKE ?)`
		sq := "%" + strings.ToLower(searchQuery) + "%"
		args = append(args, sq, sq)
	}

	query += ` ORDER BY p.created_at DESC`

	rows, err := DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		p.Author = &models.User{}
		err := rows.Scan(
			&p.ID, &p.UserID, &p.Title, &p.Content, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt,
			&p.Author.ID, &p.Author.Username, &p.Author.AvatarURL,
			&p.Likes, &p.Dislikes, &p.UserReaction, &p.CommentCount,
		)
		if err != nil {
			return nil, err
		}

		categories, err := GetPostCategories(p.ID)
		if err == nil {
			p.Categories = categories
		}

		posts = append(posts, p)
	}
	return posts, nil
}

func GetPostByID(postID int, currentUserID int) (*models.Post, error) {
	p := &models.Post{}
	p.Author = &models.User{}

	err := DB.QueryRow(`
		SELECT p.id, p.user_id, p.title, p.content, p.image_url, p.created_at, p.updated_at,
			u.id, u.username, u.avatar_url,
			COALESCE((SELECT COUNT(*) FROM reactions WHERE target_type='post' AND target_id=p.id AND value=1), 0),
			COALESCE((SELECT COUNT(*) FROM reactions WHERE target_type='post' AND target_id=p.id AND value=-1), 0),
			COALESCE((SELECT value FROM reactions WHERE target_type='post' AND target_id=p.id AND user_id=?), 0)
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.id = ?
	`, currentUserID, postID).Scan(
		&p.ID, &p.UserID, &p.Title, &p.Content, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt,
		&p.Author.ID, &p.Author.Username, &p.Author.AvatarURL,
		&p.Likes, &p.Dislikes, &p.UserReaction,
	)
	if err != nil {
		return nil, err
	}

	categories, _ := GetPostCategories(p.ID)
	p.Categories = categories

	comments, _ := GetCommentsByPostID(p.ID, currentUserID)
	p.Comments = comments

	return p, nil
}

func GetPostCategories(postID int) ([]models.Category, error) {
	rows, err := DB.Query(`
		SELECT c.id, c.name, c.description, c.emoji
		FROM categories c
		JOIN post_categories pc ON c.id = pc.category_id
		WHERE pc.post_id = ?
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.Emoji); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

func GetAllCategories() ([]models.Category, error) {
	rows, err := DB.Query(`
		SELECT c.id, c.name, c.description, c.emoji,
			COALESCE((SELECT COUNT(*) FROM post_categories WHERE category_id = c.id), 0) as post_count
		FROM categories c
		ORDER BY c.name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.Emoji, &c.PostCount); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

func GetCategoryByID(id int) (*models.Category, error) {
	c := &models.Category{}
	err := DB.QueryRow(
		`SELECT id, name, description, emoji FROM categories WHERE id = ?`, id,
	).Scan(&c.ID, &c.Name, &c.Description, &c.Emoji)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// GetUserPostCount returns the number of posts by a user
func GetUserPostCount(userID int) int {
	var count int
	DB.QueryRow(`SELECT COUNT(*) FROM posts WHERE user_id = ?`, userID).Scan(&count)
	return count
}

// GetUserCommentCount returns the number of comments by a user
func GetUserCommentCount(userID int) int {
	var count int
	DB.QueryRow(`SELECT COUNT(*) FROM comments WHERE user_id = ?`, userID).Scan(&count)
	return count
}

// GetUserLikesReceived returns total likes received on posts and comments
func GetUserLikesReceived(userID int) int {
	var count int
	DB.QueryRow(`
		SELECT COUNT(*) FROM reactions r
		WHERE r.value = 1 AND (
			(r.target_type = 'post' AND r.target_id IN (SELECT id FROM posts WHERE user_id = ?))
			OR
			(r.target_type = 'comment' AND r.target_id IN (SELECT id FROM comments WHERE user_id = ?))
		)
	`, userID, userID).Scan(&count)
	return count
}

func DeletePost(postID int, userID int) error {
	result, err := DB.Exec(`DELETE FROM posts WHERE id = ? AND user_id = ?`, postID, userID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
