package models

import (
	"time"
)

type ReadState struct {
	UserID      uint   `gorm:"primaryKey"`
	ArticleHash string `gorm:"primaryKey"` // MD5 of GUID/Link
	PublishAt   time.Time
}
