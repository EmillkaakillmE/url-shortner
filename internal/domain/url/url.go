package url

import (
	"time"

	"gorm.io/gorm"
)

type URL struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	Alias      string `gorm:"size:255;not null;uniqueIndex" json:"alias"`
	Url        string `gorm:"type:text;not null" json:"url"`
	ClickCount int    `gorm:"default:0" json:"click_count"`
}

func (URL) TableName() string {
	return "urls"
}
