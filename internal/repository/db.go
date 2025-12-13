package repository

import (
	"log"
	"time"

	"github.com/jmoiron/sqlx"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var DB *sqlx.DB

func InitDB(dataSourceName string) {
	var err error

	DB, err = sqlx.Connect("pgx", dataSourceName)
	if err != nil {
		log.Fatal("Gagal konek ke database: ", err)
	}

	DB.SetMaxOpenConns(20)
	DB.SetMaxIdleConns(10)
	DB.SetConnMaxLifetime(time.Minute * 5)

	if err = DB.Ping(); err != nil {
		log.Fatal("Database gak respons: ", err)
	}

	log.Println("🚀 Sukses konek ke PostgreSQL Local!")
}

func GetDB() *sqlx.DB {
	return DB
}
