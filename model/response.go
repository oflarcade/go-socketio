package model

type ApiResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	TimeStamp string `json:"timeStamp"`
	Error     string `json:"error"`
	Message   string `json:"message"`
	Path      string `json:"path"`
	Code      int    `json:"code"`
}
