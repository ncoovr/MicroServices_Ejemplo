import os
import sqlite3
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

app = FastAPI(title="Users API")
DB_PATH = "/app/data/users.db"

def get_db():
    os.makedirs(os.path.dirname(DB_PATH), exist_ok=True)
    conn = sqlite3.connect(DB_PATH)
    conn.row_factory = sqlite3.Row
    return conn

def init_db():
    with get_db() as conn:
        conn.execute("""
            CREATE TABLE IF NOT EXISTS users (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                name TEXT NOT NULL,
                email TEXT UNIQUE NOT NULL,
                password TEXT NOT NULL
            )
        """)

init_db()

class UserCreate(BaseModel):
    name: str
    email: str
    password: str

@app.post("/users", status_code=201)
def create_user(user: UserCreate):
    try:
        with get_db() as conn:
            cur = conn.execute(
                "INSERT INTO users (name, email, password) VALUES (?, ?, ?)",
                (user.name, user.email, user.password)
            )
            return {"id": cur.lastrowid, "name": user.name, "email": user.email}
    except sqlite3.IntegrityError:
        raise HTTPException(status_code=400, detail="El correo ya existe")

@app.get("/users")
def list_users():
    with get_db() as conn:
        rows = conn.execute("SELECT id, name, email FROM users").fetchall()
        return [dict(row) for row in rows]

@app.get("/users/{user_id}")
def get_user(user_id: int):
    with get_db() as conn:
        row = conn.execute("SELECT id, name, email FROM users WHERE id = ?", (user_id,)).fetchone()
        if not row:
            raise HTTPException(status_code=404, detail="Usuario no encontrado")
        return dict(row)

@app.put("/users/{user_id}")
def update_user(user_id: int, user: UserCreate):
    with get_db() as conn:
        cur = conn.execute(
            "UPDATE users SET name = ?, email = ?, password = ? WHERE id = ?",
            (user.name, user.email, user.password, user_id)
        )
        if cur.rowcount == 0:
            raise HTTPException(status_code=404, detail="Usuario no encontrado")
        return {"id": user_id, "name": user.name, "email": user.email}

@app.delete("/users/{user_id}")
def delete_user(user_id: int):
    with get_db() as conn:
        cur = conn.execute("DELETE FROM users WHERE id = ?", (user_id,))
        if cur.rowcount == 0:
            raise HTTPException(status_code=404, detail="Usuario no encontrado")
        return {"message": "Usuario eliminado"}