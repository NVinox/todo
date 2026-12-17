package model

type ResponseError struct {
	Status     string   `json:"status"`
	StatusCode int      `json:"status_code"`
	Errors     []string `json:"errors"`
}

type Data[T any] struct {
	Status     string `json:"status"`
	StatusCode int    `json:"status_code"`
	Data       T      `json:"data"`
}
