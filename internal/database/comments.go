package database

import "literary-lions-forum/internal/models"

func CreateComment(postID, userID int, content string) (int64, error) {
	result, err := DB.Exec(
		`INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)`,
		postID, userID, content,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetCommentsByPostID(postID int, currentUserID int) ([]models.Comment, error) {
	rows, err := DB.Query(`
		SELECT c.id, c.post_id, c.user_id, c.content, c.created_at,
			u.id, u.username, u.avatar_url,
			COALESCE((SELECT COUNT(*) FROM reactions WHERE target_type='comment' AND target_id=c.id AND value=1), 0),
			COALESCE((SELECT COUNT(*) FROM reactions WHERE target_type='comment' AND target_id=c.id AND value=-1), 0),
			COALESCE((SELECT value FROM reactions WHERE target_type='comment' AND target_id=c.id AND user_id=?), 0)
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC
	`, currentUserID, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var c models.Comment
		c.Author = &models.User{}
		err := rows.Scan(
			&c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt,
			&c.Author.ID, &c.Author.Username, &c.Author.AvatarURL,
			&c.Likes, &c.Dislikes, &c.UserReaction,
		)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, nil
}
