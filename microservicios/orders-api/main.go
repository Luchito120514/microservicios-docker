package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"strconv"

	_ "modernc.org/sqlite"
)

var db *sql.DB

type Order struct {
	ID       int64  `json:"id"`
	Producto string `json:"producto"`
	Cantidad int    `json:"cantidad"`
	Estado   string `json:"estado"`
	Fecha    string `json:"fecha"`
}

func send(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func get(id string) (Order, error) {
	var o Order
	err := db.QueryRow("SELECT id,producto,cantidad,estado,fecha FROM orders WHERE id=?", id).
		Scan(&o.ID, &o.Producto, &o.Cantidad, &o.Estado, &o.Fecha)
	return o, err
}

func main() {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "/data/orders.db"
	}
	db, _ = sql.Open("sqlite", path)
	db.Exec(`CREATE TABLE IF NOT EXISTS orders(id INTEGER PRIMARY KEY AUTOINCREMENT, producto TEXT, cantidad INTEGER, estado TEXT DEFAULT 'pendiente', fecha TEXT DEFAULT CURRENT_TIMESTAMP)`)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		var o Order
		json.NewDecoder(r.Body).Decode(&o)
		res, _ := db.Exec("INSERT INTO orders(producto,cantidad) VALUES(?,?)", o.Producto, o.Cantidad)
		id, _ := res.LastInsertId()
		o, _ = get(strconv.FormatInt(id, 10))
		send(w, 201, o)
	})

	mux.HandleFunc("GET /orders", func(w http.ResponseWriter, r *http.Request) {
		rows, _ := db.Query("SELECT id,producto,cantidad,estado,fecha FROM orders")
		defer rows.Close()
		list := []Order{}
		for rows.Next() {
			var o Order
			rows.Scan(&o.ID, &o.Producto, &o.Cantidad, &o.Estado, &o.Fecha)
			list = append(list, o)
		}
		send(w, 200, list)
	})

	mux.HandleFunc("GET /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		o, err := get(r.PathValue("id"))
		if err != nil {
			send(w, 404, map[string]string{"error": "no encontrado"})
			return
		}
		send(w, 200, o)
	})

	mux.HandleFunc("PUT /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in Order
		json.NewDecoder(r.Body).Decode(&in)
		db.Exec("UPDATE orders SET estado=? WHERE id=?", in.Estado, r.PathValue("id"))
		o, err := get(r.PathValue("id"))
		if err != nil {
			send(w, 404, map[string]string{"error": "no encontrado"})
			return
		}
		send(w, 200, o)
	})

	mux.HandleFunc("DELETE /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		db.Exec("DELETE FROM orders WHERE id=?", r.PathValue("id"))
		send(w, 200, map[string]bool{"eliminado": true})
	})

	http.ListenAndServe(":8002", mux)
}