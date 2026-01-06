package dal

import (
	"DelayedNotifier/common"
	"gorm.io/gorm"
	"time"
)

type NotifyEntity struct {
	gorm.Model
	Id                   int `gorm:"primary_key;auto_increment"`
	SendTime             time.Time
	Text                 string
	MethodSendingMessage common.MethodSendingMessage
	IsSend               bool
}
