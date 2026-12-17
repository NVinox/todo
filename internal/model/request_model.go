package model

type RequsetError struct {
	Status     string   `json:"status"`
	StatusCode int      `json:"status_code"`
	Errors     []string `json:"errors"`
}
