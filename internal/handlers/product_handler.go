package handlers

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Nappiz/flash-engine/internal/repository"
	"github.com/gin-gonic/gin"
)

func SyncStock(c *gin.Context) {
	db := repository.GetDB()
	rdb := repository.GetRedis()
	ctx := context.Background()

	rows, err := db.Query("SELECT id, quantity FROM products")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var qty int
		rows.Scan(&id, &qty)

		key := fmt.Sprintf("product:%d:stock", id)
		rdb.Set(ctx, key, qty, 0)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Stok berhasil disinkronisasi ke Redis!"})
}
