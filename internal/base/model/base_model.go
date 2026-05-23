package model

import "time"

type GormModel interface {
	GetID() uint32
	GetUUID() string
}

type BaseModel struct {
	ID        uint32    `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID      string    `gorm:"type:uuid;uniqueIndex" json:"uuid"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedBy uint32    `json:"created_by"`
	UpdatedBy uint32    `json:"updated_by"`
}

func (b BaseModel) GetID() uint32   { return b.ID }
func (b BaseModel) GetUUID() string { return b.UUID }
