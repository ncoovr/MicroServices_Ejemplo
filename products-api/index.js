const express = require("express");
const fs = require("fs");
const path = require("path");
const { Pool } = require("pg");
const { DatabaseSync } = require("node:sqlite");

const PORT = Number(process.env.PORT || 8003);
const DB_ENGINE = (process.env.DB_ENGINE || "sqlite").toLowerCase();
const DB_PATH = process.env.DB_PATH || "/data/products.db";
const DB_NAME = process.env.DB_NAME || "products_db";

let sqliteDb = null;
let pgPool = null;

async function initDb() {
  if (DB_ENGINE === "postgres") {
    pgPool = new Pool({
      host: process.env.DB_HOST || "localhost",
      port: Number(process.env.DB_PORT || 5432),
      user: process.env.DB_USER || "postgres",
      password: process.env.DB_PASSWORD || "",
      database: DB_NAME,
      ssl: { rejectUnauthorized: false },
    });
    await pgPool.query(`
      CREATE TABLE IF NOT EXISTS products (
        id SERIAL PRIMARY KEY,
        name TEXT NOT NULL,
        description TEXT DEFAULT '',
        price DOUBLE PRECISION NOT NULL,
        stock INTEGER NOT NULL DEFAULT 0
      )
    `);
  } else {
    fs.mkdirSync(path.dirname(DB_PATH), { recursive: true });
    sqliteDb = new DatabaseSync(DB_PATH);
    sqliteDb.exec(`
      CREATE TABLE IF NOT EXISTS products (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        description TEXT DEFAULT '',
        price REAL NOT NULL,
        stock INTEGER NOT NULL DEFAULT 0
      )
    `);
  }
}

const app = express();
app.use(express.json());

app.get("/health", (req, res) => {
  res.json({
    status: "ok",
    service: "products-api",
    db_engine: DB_ENGINE,
    database: DB_ENGINE === "postgres" ? DB_NAME : DB_PATH,
  });
});

app.post("/products", async (req, res) => {
  const { name, description = "", price, stock = 0 } = req.body;
  if (!name || price === undefined || price < 0) {
    return res.status(400).json({ error: "name and valid price are required" });
  }

  try {
    if (DB_ENGINE === "postgres") {
      const result = await pgPool.query(
        "INSERT INTO products (name, description, price, stock) VALUES ($1, $2, $3, $4) RETURNING id, name, description, price, stock",
        [name, description, price, stock]
      );
      return res.status(201).json(result.rows[0]);
    }
    const stmt = sqliteDb.prepare(
      "INSERT INTO products (name, description, price, stock) VALUES (?, ?, ?, ?)"
    );
    const result = stmt.run(name, description, price, stock);
    res.status(201).json({
      id: Number(result.lastInsertRowid),
      name,
      description,
      price,
      stock,
    });
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

app.get("/products", async (req, res) => {
  try {
    if (DB_ENGINE === "postgres") {
      const result = await pgPool.query(
        "SELECT id, name, description, price, stock FROM products ORDER BY id"
      );
      return res.json(result.rows);
    }
    const rows = sqliteDb
      .prepare("SELECT id, name, description, price, stock FROM products ORDER BY id")
      .all();
    res.json(rows);
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

app.get("/products/:id", async (req, res) => {
  try {
    if (DB_ENGINE === "postgres") {
      const result = await pgPool.query(
        "SELECT id, name, description, price, stock FROM products WHERE id = $1",
        [req.params.id]
      );
      if (result.rows.length === 0) {
        return res.status(404).json({ error: "Product not found" });
      }
      return res.json(result.rows[0]);
    }
    const row = sqliteDb
      .prepare("SELECT id, name, description, price, stock FROM products WHERE id = ?")
      .get(req.params.id);
    if (!row) {
      return res.status(404).json({ error: "Product not found" });
    }
    res.json(row);
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

app.put("/products/:id", async (req, res) => {
  const { name, description = "", price, stock = 0 } = req.body;
  if (!name || price === undefined || price < 0) {
    return res.status(400).json({ error: "name and valid price are required" });
  }

  try {
    if (DB_ENGINE === "postgres") {
      const result = await pgPool.query(
        "UPDATE products SET name = $1, description = $2, price = $3, stock = $4 WHERE id = $5 RETURNING id, name, description, price, stock",
        [name, description, price, stock, req.params.id]
      );
      if (result.rows.length === 0) {
        return res.status(404).json({ error: "Product not found" });
      }
      return res.json(result.rows[0]);
    }
    const stmt = sqliteDb.prepare(
      "UPDATE products SET name = ?, description = ?, price = ?, stock = ? WHERE id = ?"
    );
    const result = stmt.run(name, description, price, stock, req.params.id);
    if (result.changes === 0) {
      return res.status(404).json({ error: "Product not found" });
    }
    res.json({ id: Number(req.params.id), name, description, price, stock });
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

app.delete("/products/:id", async (req, res) => {
  try {
    if (DB_ENGINE === "postgres") {
      const result = await pgPool.query(
        "DELETE FROM products WHERE id = $1",
        [req.params.id]
      );
      if (result.rowCount === 0) {
        return res.status(404).json({ error: "Product not found" });
      }
      return res.json({ deleted: true, id: Number(req.params.id) });
    }
    const result = sqliteDb
      .prepare("DELETE FROM products WHERE id = ?")
      .run(req.params.id);
    if (result.changes === 0) {
      return res.status(404).json({ error: "Product not found" });
    }
    res.json({ deleted: true, id: Number(req.params.id) });
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

initDb()
  .then(() => {
    app.listen(PORT, "0.0.0.0", () => {
      console.log(`products-api listening on :${PORT} (engine: ${DB_ENGINE})`);
    });
  })
  .catch((err) => {
    console.error("Error initializing DB:", err);
    process.exit(1);
  });