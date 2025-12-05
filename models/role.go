package models

type Role struct {
	Name        string   `json:"name" binding:"required"`
	Permissions []string `json:"permissions" binding:"required"` // Format: "object:action" e.g. "articles:create"
	UserIDs     []uint   `json:"user_ids"`
}

type Permission struct {
	Object string `json:"object" binding:"required"` // e.g. "articles", "articles_own"
	Action string `json:"action" binding:"required"` // e.g. "create", "read", "update", "delete"
}
