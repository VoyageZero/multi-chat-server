package models

import (
	"time"
)
// Chat Message payload model
type ChatMessage struct {
	Username	string
	DisplayName	string
	TargetChannel string
	Body 	[]string	
	UTCTime	Time
}
