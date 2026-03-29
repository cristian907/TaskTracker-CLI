package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
)

const usersFile = "users.json"

type User struct {
	Username string `json:"username"`
	PasswordHash string `json:"passwordHash"`
}

// HashPassword takes a plaintext password, hashes it using SHA-256
// and returns the resulting hash in hexadecimal format.
func HashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

// LoadUsers reads the users JSON file and returns a slice of User structures.
// If the file does not exist, it returns an empty slice without error.
func LoadUsers() ([]User, error) {
	if _, err := os.Stat(usersFile); errors.Is(err, os.ErrNotExist) {
		return []User{}, nil
	}

	data, err := os.ReadFile(usersFile)
	if err != nil {
		return nil, err
	}

	var users []User
	if err := json.Unmarshal(data, &users); err != nil {
		return nil, err
	}
	return users, nil
}

// RegisterUser creates a new user with the given username and password and saves it to the file.
// Before saving, it verifies that the user does not exist and hashes the input password.
func RegisterUser(username, password string) error {
	users, err := LoadUsers()
	if err != nil {
		return err
	}

	for _, u := range users {
		if u.Username == username {
			return errors.New("User already exists")
		}
	}

	newUser := User {
		Username: username,
		PasswordHash: HashPassword(password),
	}
	users = append(users, newUser)

	data, err := json.MarshalIndent(users, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(usersFile, data, 0644)
}

// VerifyCredentials checks if the login credentials are valid.
// It converts the given password to a hash and compares it with the saved hash.
func VerifyCredentials(username, password string) error {
	users, err := LoadUsers()
	if err != nil {
		return err
	}

	hashedInput := HashPassword(password)

	for _, u := range users {
		if u.Username == username {
			if u.PasswordHash == hashedInput {
				return nil // Successful login
			}
			return errors.New("Invalid credentials (password)")
		}
	}

	return errors.New("Invalid credentials (user)")
}