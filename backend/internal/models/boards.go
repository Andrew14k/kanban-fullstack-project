package models

type Board struct {
	BoardID int64  `json:"board_id"`
	Name    string `json:"board_name"`
	UserID  int64  `json:"user_id"`
	Lists   []*List `json:"lists"`
}
