package model

import "gorm.io/gorm"

// User: Ecto Schema と Changeset の定義を構造体タグで管理
type User struct {
	gorm.Model
	Email    string    `gorm:"unique;not null" json:"email"`
	Password string    `json:"-"` // APIレスポンスから除外
	Articles []Article `json:"articles"`
}

// Article: User との 1:N 関係
type Article struct {
	gorm.Model
	Title    string `json:"title" binding:"required"` // binding は Phoenix の validate_required 相当
	Content  string `json:"content" binding:"required"`
	UserID   uint   `json:"user_id"`
	User     User   `json:"user" gorm:"foreignKey:UserID"` // Preload(Ecto.preload) 用
}

// 認証・登録用DTO
type AuthInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}