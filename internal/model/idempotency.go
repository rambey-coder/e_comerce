package model

import (
	"time"
)

type IdempotencyKey struct {
	Key            string    `json:"key"`
	RequestHash    string    `json:"request_hash"`
	UserId         int64     `json:"user_id"`
	ResponseStatus int       `json:"response_status"`
	ResponseBody   []byte    `json:"response_body"`
	CreatedAt      time.Time `json:"created_at"`
}
