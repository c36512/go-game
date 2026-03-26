package model

type ChatModel struct {
	NChatId int     `form:"nChatId" json:"nChatId"`
	NCost   float64 `form:"nCost" json:"nCost"`
}
