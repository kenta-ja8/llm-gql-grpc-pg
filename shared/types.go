package shared

type MessageRequest struct {
	UserId  string `json:"user_id"`
	Message string `json:"message"`
}

type MessageResponse struct {
	Id         string `json:"id"`
	UserId     string `json:"user_id"`
	Message    string `json:"message"`
	AiResponse string `json:"ai_response"`
	Timestamp  int64  `json:"timestamp"`
}