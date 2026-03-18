package database

import (
	"literary-lions-forum/internal/models"
	"time"
)

func CreateSession(sessionID string, userID int, expiresAt time.Time) error {
	// Delete any existing sessions for this user
	_, err := DB.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	if err != nil {
		return err
	}

	_, err = DB.Exec(
		`INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`,
		sessionID, userID, expiresAt,
	)
	return err
}

func GetSession(sessionID string) (*models.Session, error) {
	session := &models.Session{}
	err := DB.QueryRow(
		`SELECT id, user_id, expires_at FROM sessions WHERE id = ? AND expires_at > ?`,
		sessionID, time.Now(),
	).Scan(&session.ID, &session.UserID, &session.ExpiresAt)
	if err != nil {
		return nil, err
	}
	return session, nil
}

func DeleteSession(sessionID string) error {
	_, err := DB.Exec(`DELETE FROM sessions WHERE id = ?`, sessionID)
	return err
}

func DeleteExpiredSessions() error {
	_, err := DB.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, time.Now())
	return err
}
