package database

import (
	"literary-lions-forum/internal/models"
)

func CreateUser(email, username, hashedPassword string) (int64, error) {
	result, err := DB.Exec(
		`INSERT INTO users (email, username, password) VALUES (?, ?, ?)`,
		email, username, hashedPassword,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetUserByEmail(email string) (*models.User, error) {
	user := &models.User{}
	err := DB.QueryRow(
		`SELECT id, email, username, password, avatar_url, bio, created_at FROM users WHERE email = ?`,
		email,
	).Scan(&user.ID, &user.Email, &user.Username, &user.Password, &user.AvatarURL, &user.Bio, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func GetUserByID(id int) (*models.User, error) {
	user := &models.User{}
	err := DB.QueryRow(
		`SELECT id, email, username, password, avatar_url, bio, created_at FROM users WHERE id = ?`,
		id,
	).Scan(&user.ID, &user.Email, &user.Username, &user.Password, &user.AvatarURL, &user.Bio, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func GetUserByUsername(username string) (*models.User, error) {
	user := &models.User{}
	err := DB.QueryRow(
		`SELECT id, email, username, password, avatar_url, bio, created_at FROM users WHERE username = ?`,
		username,
	).Scan(&user.ID, &user.Email, &user.Username, &user.Password, &user.AvatarURL, &user.Bio, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func UpdateUserProfile(userID int, bio, avatarURL string) error {
	_, err := DB.Exec(
		`UPDATE users SET bio = ?, avatar_url = ? WHERE id = ?`,
		bio, avatarURL, userID,
	)
	return err
}

func EmailExists(email string) bool {
	var count int
	DB.QueryRow(`SELECT COUNT(*) FROM users WHERE email = ?`, email).Scan(&count)
	return count > 0
}

func UsernameExists(username string) bool {
	var count int
	DB.QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, username).Scan(&count)
	return count > 0
}
