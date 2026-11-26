import sqlite3, os
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

DB = os.getenv("DB_PATH", "/data/users.db")
app = FastAPI()

def db():
    c = sqlite3.connect(DB)
    c.row_factory = sqlite3.Row
    return c

with db() as c:
    c.execute("CREATE TABLE IF NOT EXISTS users(id INTEGER PRIMARY KEY AUTOINCREMENT, nombre TEXT, correo TEXT, password TEXT)")

class User(BaseModel):
    nombre: str
    correo: str
    password: str

@app.post("/users", status_code=201)
def crear(u: User):
    with db() as c:
        cur = c.execute("INSERT INTO users(nombre,correo,password) VALUES(?,?,?)", (u.nombre, u.correo, u.password))
        return {"id": cur.lastrowid, "nombre": u.nombre, "correo": u.correo}

@app.get("/users")
def listar():
    with db() as c:
        return [dict(r) for r in c.execute("SELECT id,nombre,correo FROM users")]

@app.get("/users/{id}")
def obtener(id: int):
    with db() as c:
        r = c.execute("SELECT id,nombre,correo FROM users WHERE id=?", (id,)).fetchone()
    if not r:
        raise HTTPException(404, "no encontrado")
    return dict(r)

@app.put("/users/{id}")
def actualizar(id: int, u: User):
    with db() as c:
        c.execute("UPDATE users SET nombre=?,correo=?,password=? WHERE id=?", (u.nombre, u.correo, u.password, id))
    return {"id": id, "nombre": u.nombre, "correo": u.correo}

@app.delete("/users/{id}")
def eliminar(id: int):
    with db() as c:
        c.execute("DELETE FROM users WHERE id=?", (id,))
    return {"eliminado": True}