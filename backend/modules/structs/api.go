// Package structs holds the JSON request and response types.
package structs

// Credentials is the body of the registration and login endpoints.
type Credentials struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// Token is returned after successful authentication.
type Token struct {
	Token string `json:"token"`
}

// APIError is the body of every API error.
type APIError struct {
	Message string `json:"message"`
}
