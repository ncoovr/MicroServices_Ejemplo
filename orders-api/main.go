package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

type Order struct {
	ID           int64   `json:"id"`
	CustomerName string  `json:"customer_name"`
	Item         string  `json:"item"`
	Quantity     int     `json:"quantity"`
	Total        float64 `json:"total"`
	Status       string  `json:"status"`
}

var (
	db       *sql.DB
	dbEngine string
	dbPath   string
	dbName   string
)

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func initDB() {
	var err error
	if dbEngine == "postgres" {
		host := getEnv("DB_HOST", "localhost")
		port := getEnv("DB_PORT", "5432")
		user := getEnv("DB_USER", "postgres")
		pass := getEnv("DB_PASSWORD", "")
		dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=require",
			host, port, user, pass, dbName)
		db, err = sql.Open("postgres", dsn)
	} else {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
			log.Fatalf("error creating data dir: %v", err)
		}
		db, err = sql.Open("sqlite", dbPath)
	}
	if err != nil {
		log.Fatalf("error opening db: %v", err)
	}

	idCol := "INTEGER PRIMARY KEY AUTOINCREMENT"
	if dbEngine == "postgres" {
		idCol = "SERIAL PRIMARY KEY"
	}

	query := fmt.Sprintf(`
	CREATE TABLE IF NOT EXISTS orders (
		id %s,
		customer_name TEXT NOT NULL,
		item TEXT NOT NULL,
		quantity INTEGER NOT NULL,
		total DOUBLE PRECISION NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending'
	);`, idCol)

	if _, err := db.Exec(query); err != nil {
		log.Fatalf("error creating table: %v", err)
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	database := dbPath
	if dbEngine == "postgres" {
		database = dbName
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status":    "ok",
		"service":   "orders-api",
		"db_engine": dbEngine,
		"database":  database,
	})
}

func createOrderHandler(w http.ResponseWriter, r *http.Request) {
	var o Order
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if o.CustomerName == "" || o.Item == "" || o.Quantity <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "customer_name, item, and quantity > 0 are required"})
		return
	}
	if o.Status == "" {
		o.Status = "pending"
	}

	if dbEngine == "postgres" {
		err := db.QueryRow(
			"INSERT INTO orders (customer_name, item, quantity, total, status) VALUES ($1, $2, $3, $4, $5) RETURNING id",
			o.CustomerName, o.Item, o.Quantity, o.Total, o.Status,
		).Scan(&o.ID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	} else {
		res, err := db.Exec(
			"INSERT INTO orders (customer_name, item, quantity, total, status) VALUES (?, ?, ?, ?, ?)",
			o.CustomerName, o.Item, o.Quantity, o.Total, o.Status,
		)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		o.ID, _ = res.LastInsertId()
	}

	writeJSON(w, http.StatusCreated, o)
}

func listOrdersHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, customer_name, item, quantity, total, status FROM orders ORDER BY id")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	orders := []Order{}
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.CustomerName, &o.Item, &o.Quantity, &o.Total, &o.Status); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		orders = append(orders, o)
	}
	writeJSON(w, http.StatusOK, orders)
}

func getOrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	q := "SELECT id, customer_name, item, quantity, total, status FROM orders WHERE id = ?"
	if dbEngine == "postgres" {
		q = "SELECT id, customer_name, item, quantity, total, status FROM orders WHERE id = $1"
	}

	var o Order
	err = db.QueryRow(q, id).Scan(&o.ID, &o.CustomerName, &o.Item, &o.Quantity, &o.Total, &o.Status)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func updateOrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	var o Order
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if o.Status == "" {
		o.Status = "pending"
	}

	q := "UPDATE orders SET customer_name = ?, item = ?, quantity = ?, total = ?, status = ? WHERE id = ?"
	if dbEngine == "postgres" {
		q = "UPDATE orders SET customer_name = $1, item = $2, quantity = $3, total = $4, status = $5 WHERE id = $6"
	}

	res, err := db.Exec(q, o.CustomerName, o.Item, o.Quantity, o.Total, o.Status, id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
		return
	}
	o.ID = id
	writeJSON(w, http.StatusOK, o)
}

func deleteOrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	q := "DELETE FROM orders WHERE id = ?"
	if dbEngine == "postgres" {
		q = "DELETE FROM orders WHERE id = $1"
	}

	res, err := db.Exec(q, id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}

func main() {
	dbEngine = strings.ToLower(getEnv("DB_ENGINE", "sqlite"))
	dbPath = getEnv("DB_PATH", "/data/orders.db")
	dbName = getEnv("DB_NAME", "orders_db")
	port := getEnv("PORT", "8002")

	initDB()
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("POST /orders", createOrderHandler)
	mux.HandleFunc("GET /orders", listOrdersHandler)
	mux.HandleFunc("GET /orders/{id}", getOrderHandler)
	mux.HandleFunc("PUT /orders/{id}", updateOrderHandler)
	mux.HandleFunc("DELETE /orders/{id}", deleteOrderHandler)

	log.Printf("orders-api listening on :%s (engine: %s)", port, dbEngine)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}