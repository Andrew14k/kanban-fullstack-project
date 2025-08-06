package models

type List struct {
	ListID  int64  `json:"list_id"`
	BoardID int64  `json:"board_id"`
	Name    string `json:"list_name"`
	Cards   []Card `json:"cards"`
}
