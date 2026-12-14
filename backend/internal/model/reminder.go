package model

import "time"

type Reminder struct {
	ID            uint         `gorm:"primaryKey" json:"id"`
	UserId        uint         `gorm:"index;not null" json:"user_id"`
	FriendId      uint         `gorm:"index;not null" json:"friend_id"`
	Type          ReminderType `gorm:"type:tinyint;not null" json:"type"`
	Title         string       `gorm:"size:64;not null" json:"title"`
	Date          time.Time    `gorm:"type:date;not null" json:"date"`
	DaysInAdvance int          `gorm:"default:3" json:"days_in_advance"`
	CreatedAt     time.Time    `json:"created_at"`
}

func (Reminder) TableName() string {
	return "reminders"
}
