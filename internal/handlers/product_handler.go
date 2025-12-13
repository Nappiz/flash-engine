package handlers

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Nappiz/flash-engine/internal/repository"
	"github.com/gin-gonic/gin"
)

type LogEntry struct {
	ID        int64  `db:"id" json:"id"`
	Message   string `db:"message" json:"message"`
	Type      string `db:"type" json:"type"`
	CreatedAt string `db:"created_at" json:"time"`
}

func GetLogs(c *gin.Context) {
	db := repository.GetDB()

	logs := []LogEntry{}

	query := "SELECT id, message, type, to_char(created_at, 'HH24:MI:SS') as created_at FROM logs ORDER BY id DESC LIMIT 50"
	err := db.Select(&logs, query)

	if err != nil {
		c.JSON(http.StatusOK, []LogEntry{})
		return
	}

	c.JSON(http.StatusOK, logs)
}

func WriteLog(message string, logType string) {
	db := repository.GetDB()
	go func() {
		db.Exec("INSERT INTO logs (message, type) VALUES ($1, $2)", message, logType)
	}()
}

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

	WriteLog("Admin performed Manual Redis Sync", "warning")

	c.JSON(http.StatusOK, gin.H{"message": "Stok berhasil disinkronisasi ke Redis!"})
}

func GetProductById(c *gin.Context) {
	id := c.Param("id")
	db := repository.GetDB()

	var product struct {
		ID       int64   `db:"id" json:"id"`
		Name     string  `db:"name" json:"name"`
		Quantity int     `db:"quantity" json:"quantity"`
		Price    float64 `db:"price" json:"price"`
	}

	query := "SELECT id, name, quantity, price FROM products WHERE id = $1"
	err := db.Get(&product, query, id)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, product)
}

func GetAllProducts(c *gin.Context) {
	db := repository.GetDB()

	var products []struct {
		ID       int64   `db:"id" json:"id"`
		Name     string  `db:"name" json:"name"`
		Quantity int     `db:"quantity" json:"quantity"`
		Price    float64 `db:"price" json:"price"`
	}

	query := "SELECT id, name, quantity, price FROM products ORDER BY id ASC"
	err := db.Select(&products, query)

	if err != nil {
		c.JSON(http.StatusOK, []interface{}{})
		return
	}

	c.JSON(http.StatusOK, products)
}

func CreateProduct(c *gin.Context) {
	var input struct {
		Name     string  `json:"name" binding:"required"`
		Quantity int     `json:"quantity" binding:"required"`
		Price    float64 `json:"price"` // Opsional
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := repository.GetDB()

	query := `INSERT INTO products (name, quantity, price) VALUES ($1, $2, $3) RETURNING id`
	var newID int64
	err := db.QueryRow(query, input.Name, input.Quantity, input.Price).Scan(&newID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal insert produk"})
		return
	}

	rdb := repository.GetRedis()
	key := fmt.Sprintf("product:%d:stock", newID)
	rdb.Set(context.Background(), key, input.Quantity, 0)

	logMsg := fmt.Sprintf("Created Product: %s (Qty: %d)", input.Name, input.Quantity)
	WriteLog(logMsg, "success")

	c.JSON(http.StatusCreated, gin.H{
		"message":  "Produk berhasil dibuat",
		"id":       newID,
		"name":     input.Name,
		"quantity": input.Quantity,
	})
}

func UpdateProductStock(c *gin.Context) {
	id := c.Param("id")
	var input struct {
		Quantity int `json:"quantity" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Quantity required"})
		return
	}

	db := repository.GetDB()

	_, err := db.Exec("UPDATE products SET quantity = $1 WHERE id = $2", input.Quantity, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update stock"})
		return
	}

	rdb := repository.GetRedis()
	key := fmt.Sprintf("product:%s:stock", id)
	rdb.Set(context.Background(), key, input.Quantity, 0)

	logMsg := fmt.Sprintf("Updated Stock for ID %s to %d", id, input.Quantity)
	WriteLog(logMsg, "info")

	c.JSON(http.StatusOK, gin.H{"message": "Stok updated", "new_stock": input.Quantity})
}
