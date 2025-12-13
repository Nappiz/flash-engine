package handlers

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Nappiz/flash-engine/internal/repository"
)

func PurchaseProduct(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req struct {
		ProductID int64 `json:"product_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Product ID required"})
		return
	}

	rdb := repository.GetRedis()
	ctx := context.Background()

	productKey := fmt.Sprintf("product:%d:stock", req.ProductID)

	res, err := rdb.Eval(ctx, repository.AtomicDecrScript, []string{productKey}).Int()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Redis Error: " + err.Error()})
		return
	}

	if res == -1 {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "DATA STOK TIDAK DITEMUKAN DI REDIS",
			"hint":  "Pastikan admin sudah menjalankan endpoint POST /sync",
		})
		return
	}

	if res == 0 {
		c.JSON(http.StatusConflict, gin.H{"message": "REDIS: BARANG HABIS BOS!"})
		return
	}

	db := repository.GetDB()
	tx, err := db.Beginx()
	if err != nil {
		rdb.Incr(ctx, productKey)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB Transaction Error"})
		return
	}
	defer tx.Rollback()

	_, err = tx.Exec("UPDATE products SET quantity = quantity - 1 WHERE id = $1 AND quantity > 0", req.ProductID)
	if err != nil {
		rdb.Incr(ctx, productKey) // Balikin stok Redis
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update DB"})
		return
	}

	_, err = tx.Exec("INSERT INTO orders (user_id, product_id, status) VALUES ($1, $2, 'success')", userID.(int64), req.ProductID)
	if err != nil {
		rdb.Incr(ctx, productKey)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal insert order"})
		return
	}

	if err := tx.Commit(); err != nil {
		rdb.Incr(ctx, productKey)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal commit"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "BERHASIL (Powered by Redis)!",
		"product_id": req.ProductID,
	})
}
