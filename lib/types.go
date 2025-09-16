package lib

import "fiber-pg/db/models"

type JSONResponse struct {
	Error   bool   `json:"error"`
	Data    any    `json:"data"`
	Message string `json:"message"`
}

type AuthResultData struct {
	User  models.User `json:"user"`
	Token string      `json:"user_token"`
}
