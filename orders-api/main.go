package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "modernc.org/sqlite"
)

type Order struct {
	ID        int    `json:"id"`
	Item      string `json:"item"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

var db *sql.DB

func main() {
	os.MkdirAll("/app/data", os.ModePerm)
	var err error
	db, err = sql.Open("sqlite", "/app/data/orders.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			item TEXT NOT NULL,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", createOrder)
	mux.HandleFunc("GET /orders", listOrders)
	mux.HandleFunc("GET /orders/{id}", getOrder)
	mux.HandleFunc("PUT /orders/{id}", updateOrderStatus)
	mux.HandleFunc("DELETE /orders/{id}", deleteOrder)

	log.Println("Orders API escuchando en :8002")
	log.Fatal(http.ListenAndServe(":8002", mux))
}

func writeJSON(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}

func createOrder(w http.ResponseWriter, r *http.Request) {
	var o Order
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}
	if o.Status == "" {
		o.Status = "pending"
	}
	o.CreatedAt = time.Now().Format(time.RFC3339)

	res, err := db.Exec("INSERT INTO orders (item, status, created_at) VALUES (?, ?, ?)", o.Item, o.Status, o.CreatedAt)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	o.ID = int(id)
	writeJSON(w, http.StatusCreated, o)
}

func listOrders(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, item, status, created_at FROM orders")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	orders := []Order{}
	for rows.Next() {
		var o Order
		rows.Scan(&o.ID, &o.Item, &o.Status, &o.CreatedAt)
		orders = append(orders, o)
	}
	writeJSON(w, http.StatusOK, orders)
}

func getOrder(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var o Order
	err := db.QueryRow("SELECT id, item, status, created_at FROM orders WHERE id = ?", id).Scan(&o.ID, &o.Item, &o.Status, &o.CreatedAt)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Pedido no encontrado"})
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func updateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}
	res, _ := db.Exec("UPDATE orders SET status = ? WHERE id = ?", body.Status, id)
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Pedido no encontrado"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "status": body.Status})
}

func deleteOrder(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	res, _ := db.Exec("DELETE FROM orders WHERE id = ?", id)
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Pedido no encontrado"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Pedido eliminado"})
}