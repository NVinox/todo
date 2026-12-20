package model

type ResponseErrorDTO struct {
	Status     string   `json:"status"`
	StatusCode int      `json:"status_code"`
	Errors     []string `json:"errors"`
}

type ResponseDataDTO[T any] struct {
	Status     string `json:"status"`
	StatusCode int    `json:"status_code"`
	Data       T      `json:"data"`
}
