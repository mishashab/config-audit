package models

type CheckConfigRequest struct {
	Config string `json:"config" example:"name: test\nvalue: 1"`
} // @name CheckConfigRequest

type CheckResponse struct {
	Issues []Issue `json:"issues"`
	Ok     bool    `json:"ok"`
} // @name CheckResponse
