package models

import "time"

type Product struct {
	ID int64 `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
	Quantity int `db:"quantity" json:"quantity"`
	Price float64 `db:"price" json:"price"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type OrderRequest struct {
	UserID    int64 `json:"user_id" binding:"required"`
	ProductID int64 `json:"product_id" binding:"required"`
}