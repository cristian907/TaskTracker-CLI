package auth

import (
	"encoding/json"
	"errors"
	"os"

	"task-cli/internal/storage"
)

const sessionFile = ".session.json"

type Session struct {
	Username string `json:"username"`
}

// Login verifies the user credentials and, if correct,
// creates a session file (.session.json) to keep them logged in.
func Login(username, password string) error {

	err := storage.VerifyCredentials(username, password)
	if err != nil {
		return err
	}

	session := Session{Username: username}
	data, err := json.MarshalIndent(session, "", " ")
	if err != nil {
		return err
	}

	return os.WriteFile(sessionFile, data, 0644)
}

// GetCurrentUser reads the session file to determine which user
// is currently logged in. Returns an error if there's no active session.
func GetCurrentUser() (string, error) {
	if _, err := os.Stat(sessionFile); errors.Is(err, os.ErrNotExist) {
		return "", errors.New("No active session. Use 'task-cli login <username> <password>'")
	}

	data, err := os.ReadFile(sessionFile)
	if err != nil {
		return "", err
	}

	var session Session
	if err := json.Unmarshal(data, &session); err != nil {
		return "", errors.New("Corrupt session file, please login again")
	}

	return session.Username, nil
}

// LogOut closes the current session by deleting the session file (.session.json).
// If the file no longer exists, it ignores the error and returns nil.
func LogOut() error {
	err := os.Remove(sessionFile)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}