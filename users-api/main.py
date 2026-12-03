import os
import sqlite3
from contextlib import asynccontextmanager
import psycopg2
from psycopg2.extras import RealDictCursor
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

DB_ENGINE = os.getenv("DB_ENGINE", "sqlite").lower()
DB_PATH = os.getenv("DB_PATH", "/data/users.db")
DB_HOST = os.getenv("DB_HOST", "localhost")
DB_PORT = int(os.getenv("DB_PORT", "5432"))
DB_USER = os.getenv("DB_USER", "postgres")
DB_PASSWORD = os.getenv("DB_PASSWORD", "")
DB_NAME = os.getenv("DB_NAME", "users_db")


def get_conn():
    if DB_ENGINE == "postgres":
        return psycopg2.connect(
            host=DB_HOST,
            port=DB_PORT,
            user=DB_USER,
            password=DB_PASSWORD,
            dbname=DB_NAME,
            sslmode="require",
        )
    os.makedirs(os.path.dirname(DB_PATH), exist_ok=True)
    conn = sqlite3.connect(DB_PATH)
    conn.row_factory = sqlite3.Row
    return conn


def init_db():
    conn = get_conn()
    try:
        cur = conn.cursor()
        if DB_ENGINE == "postgres":
            cur.execute(
                """
                CREATE TABLE IF NOT EXISTS users (
                    id SERIAL PRIMARY KEY,
                    name TEXT NOT NULL,
                    email TEXT UNIQUE NOT NULL
                )
                """
            )
        else:
            cur.execute(
                """
                CREATE TABLE IF NOT EXISTS users (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    name TEXT NOT NULL,
                    email TEXT UNIQUE NOT NULL
                )
                """
            )
        conn.commit()
    finally:
        conn.close()


@asynccontextmanager
async def lifespan(app: FastAPI):
    init_db()
    yield


app = FastAPI(title="Users API", lifespan=lifespan)


class UserIn(BaseModel):
    name: str
    email: str


@app.get("/health")
def health():
    return {
        "status": "ok",
        "service": "users-api",
        "db_engine": DB_ENGINE,
        "database": DB_NAME if DB_ENGINE == "postgres" else DB_PATH,
    }


@app.post("/users", status_code=201)
def create_user(user: UserIn):
    conn = get_conn()
    try:
        cur = conn.cursor()
        if DB_ENGINE == "postgres":
            cur.execute(
                "INSERT INTO users (name, email) VALUES (%s, %s) RETURNING id",
                (user.name, user.email),
            )
            new_id = cur.fetchone()[0]
        else:
            cur.execute(
                "INSERT INTO users (name, email) VALUES (?, ?)",
                (user.name, user.email),
            )
            new_id = cur.lastrowid
        conn.commit()
        return {"id": new_id, "name": user.name, "email": user.email}
    except (sqlite3.IntegrityError, psycopg2.errors.UniqueViolation):
        conn.rollback()
        raise HTTPException(status_code=409, detail="Email already exists")
    finally:
        conn.close()


@app.get("/users")
def list_users():
    conn = get_conn()
    try:
        cur = conn.cursor(cursor_factory=RealDictCursor) if DB_ENGINE == "postgres" else conn.cursor()
        cur.execute("SELECT id, name, email FROM users ORDER BY id")
        rows = cur.fetchall()
        return [dict(r) for r in rows]
    finally:
        conn.close()


@app.get("/users/{user_id}")
def get_user(user_id: int):
    conn = get_conn()
    try:
        cur = conn.cursor(cursor_factory=RealDictCursor) if DB_ENGINE == "postgres" else conn.cursor()
        q = "SELECT id, name, email FROM users WHERE id = %s" if DB_ENGINE == "postgres" else "SELECT id, name, email FROM users WHERE id = ?"
        cur.execute(q, (user_id,))
        row = cur.fetchone()
        if not row:
            raise HTTPException(status_code=404, detail="User not found")
        return dict(row)
    finally:
        conn.close()


@app.put("/users/{user_id}")
def update_user(user_id: int, user: UserIn):
    conn = get_conn()
    try:
        cur = conn.cursor()
        q = "UPDATE users SET name = %s, email = %s WHERE id = %s" if DB_ENGINE == "postgres" else "UPDATE users SET name = ?, email = ? WHERE id = ?"
        cur.execute(q, (user.name, user.email, user_id))
        conn.commit()
        if cur.rowcount == 0:
            raise HTTPException(status_code=404, detail="User not found")
        return {"id": user_id, "name": user.name, "email": user.email}
    except (sqlite3.IntegrityError, psycopg2.errors.UniqueViolation):
        conn.rollback()
        raise HTTPException(status_code=409, detail="Email already exists")
    finally:
        conn.close()


@app.delete("/users/{user_id}")
def delete_user(user_id: int):
    conn = get_conn()
    try:
        cur = conn.cursor()
        q = "DELETE FROM users WHERE id = %s" if DB_ENGINE == "postgres" else "DELETE FROM users WHERE id = ?"
        cur.execute(q, (user_id,))
        conn.commit()
        if cur.rowcount == 0:
            raise HTTPException(status_code=404, detail="User not found")
        return {"deleted": True, "id": user_id}
    finally:
        conn.close()