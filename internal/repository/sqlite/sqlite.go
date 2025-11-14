package sqlite

import (
	"database/sql"
	"example/solid/internal/repository/model"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

// структура для хранения БД
type SQLiteRepo struct {
	db *sql.DB
}

// создаем новый объект типа SQLiteRepo
func New(dbName string) *SQLiteRepo {

	// создаем подключение к БД с указанными параметрами
	db, err := sql.Open("sqlite3", dbName)
	if err != nil {
		log.Fatal(err)
	}
	//проверям и если надо создаем таблицу для хранения заказов
	_, err = db.Exec(`
CREATE TABLE IF NOT EXISTS orders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    customer TEXT NOT NULL,
    products TEXT NOT NULL,
    total REAL NOT NULL,
    status TEXT NOT NULL
)`)
	if err != nil {
		log.Fatal(err)
	}

	return &SQLiteRepo{db: db}
}

func (s *SQLiteRepo) Write(order *model.Order) error {
	// Добалвение нового заказа в БД
	_, err := s.db.Exec(
		"INSERT INTO orders (customer, products, total, status) VALUES (?, ?, ?, ?)",
		order.Customer, fmt.Sprintf("%v", order.Products), order.Total, "pending",
	)
	if err != nil {
		return err
	} else {
		return nil
	}
}
