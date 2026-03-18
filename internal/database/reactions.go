package database

func ToggleReaction(userID int, targetType string, targetID int, value int) error {
	// Check if reaction already exists
	var existingValue int
	err := DB.QueryRow(
		`SELECT value FROM reactions WHERE user_id = ? AND target_type = ? AND target_id = ?`,
		userID, targetType, targetID,
	).Scan(&existingValue)

	if err != nil {
		// No existing reaction, insert new one
		_, err = DB.Exec(
			`INSERT INTO reactions (user_id, target_type, target_id, value) VALUES (?, ?, ?, ?)`,
			userID, targetType, targetID, value,
		)
		return err
	}

	if existingValue == value {
		// Same reaction, remove it (toggle off)
		_, err = DB.Exec(
			`DELETE FROM reactions WHERE user_id = ? AND target_type = ? AND target_id = ?`,
			userID, targetType, targetID,
		)
		return err
	}

	// Different reaction, update it
	_, err = DB.Exec(
		`UPDATE reactions SET value = ? WHERE user_id = ? AND target_type = ? AND target_id = ?`,
		value, userID, targetType, targetID,
	)
	return err
}

func GetReactionCounts(targetType string, targetID int) (likes int, dislikes int, err error) {
	err = DB.QueryRow(
		`SELECT 
			COALESCE(SUM(CASE WHEN value = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN value = -1 THEN 1 ELSE 0 END), 0)
		FROM reactions WHERE target_type = ? AND target_id = ?`,
		targetType, targetID,
	).Scan(&likes, &dislikes)
	return
}
