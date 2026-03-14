package models

import "time"

// User represents a user entity stored in Redis.
type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateUserRequest is the payload for creating a new user.
type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Validate checks that the required fields are present and well-formed.
func (r *CreateUserRequest) Validate() map[string]string {
	errors := make(map[string]string)

	if r.Name == "" {
		errors["name"] = "name is required"
	} else if len(r.Name) > 255 {
		errors["name"] = "name must be 255 characters or less"
	}

	if r.Email == "" {
		errors["email"] = "email is required"
	} else if len(r.Email) > 255 {
		errors["email"] = "email must be 255 characters or less"
	}

	if len(errors) > 0 {
		return errors
	}
	return nil
}
