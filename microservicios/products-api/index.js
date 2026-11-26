const express = require("express");
const { DatabaseSync } = require("node:sqlite");

const db = new DatabaseSync(process.env.DB_PATH || "/data/products.db");
db.exec("CREATE TABLE IF NOT EXISTS products(id INTEGER PRIMARY KEY AUTOINCREMENT, nombre TEXT, precio REAL, descripcion TEXT, stock INTEGER)");

const app = express();
app.use(express.json());

app.post("/products", (req, res) => {
  const { nombre, precio, descripcion, stock } = req.body;
  const r = db.prepare("INSERT INTO products(nombre,precio,descripcion,stock) VALUES(?,?,?,?)").run(nombre, precio, descripcion, stock);
  res.status(201).json({ id: Number(r.lastInsertRowid), nombre, precio, descripcion, stock });
});

app.get("/products", (req, res) => res.json(db.prepare("SELECT * FROM products").all()));

app.get("/products/:id", (req, res) => {
  const p = db.prepare("SELECT * FROM products WHERE id=?").get(req.params.id);
  p ? res.json(p) : res.status(404).json({ error: "no encontrado" });
});

app.put("/products/:id", (req, res) => {
  const { nombre, precio, descripcion, stock } = req.body;
  db.prepare("UPDATE products SET nombre=?,precio=?,descripcion=?,stock=? WHERE id=?").run(nombre, precio, descripcion, stock, req.params.id);
  res.json({ id: Number(req.params.id), nombre, precio, descripcion, stock });
});

app.delete("/products/:id", (req, res) => {
  db.prepare("DELETE FROM products WHERE id=?").run(req.params.id);
  res.json({ eliminado: true });
});

app.listen(8003, () => console.log("products api :8003"));