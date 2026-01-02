package model

type OrderMessage struct {
	OrderID int    `json:"orderId"`
	Status  string `json:"status"`
}
