package models

import (
    "time"
)

type User struct {
    ID        uint   `gorm:"primaryKey"`
    GitHubID  string `gorm:"uniqueIndex"`
    Name      string
    AvatarURL string
    ShareAggregates bool
    CreatedAt time.Time
    UpdatedAt time.Time
}

type IntegrationToken struct {
    ID        uint      `gorm:"primaryKey"`
    UserID    uint      `gorm:"index"`
    Provider  string    `gorm:"index"`
    EncToken  []byte
    CreatedAt time.Time
    UpdatedAt time.Time
}

type Draft struct {
    ID        uint      `gorm:"primaryKey"`
    UserID    uint      `gorm:"index"`
    Content   string    `gorm:"type:text"`
    CreatedAt time.Time
    UpdatedAt time.Time
}