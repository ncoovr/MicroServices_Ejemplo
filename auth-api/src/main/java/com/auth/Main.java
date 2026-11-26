package com.auth;

import io.javalin.Javalin;
import java.io.File;
import java.sql.*;
import java.time.Instant;
import java.util.*;

public class Main {
    private static final String DB_URL = "jdbc:sqlite:/app/data/auth.db";

    public static void main(String[] args) throws SQLException {
        new File("/app/data").mkdirs();
        initDb();

        Javalin app = Javalin.create().start(8001);

        app.get("/status", ctx -> ctx.json(Map.of("service", "auth-api", "status", "ok")));

        app.post("/login", ctx -> {
            Map<String, String> body = ctx.bodyAsClass(Map.class);
            String username = body.getOrDefault("username", "");
            String password = body.getOrDefault("password", "");

            boolean valid = validateCredentials(username, password);
            logAttempt(username, valid ? "VALID" : "INVALID");

            if (valid) {
                ctx.status(200).json(Map.of("authenticated", true, "message", "Credenciales validas"));
            } else {
                ctx.status(401).json(Map.of("authenticated", false, "message", "Credenciales invalidas"));
            }
        });

        app.get("/sessions", ctx -> {
            ArrayList logs = new ArrayList();
            try (Connection conn = DriverManager.getConnection(DB_URL);
                 Statement st = conn.createStatement();
                 ResultSet rs = st.executeQuery("SELECT id, username, status, timestamp FROM auth_logs")) {
                while (rs.next()) {
                    logs.add(Map.of(
                        "id", rs.getInt("id"),
                        "username", rs.getString("username"),
                        "status", rs.getString("status"),
                        "timestamp", rs.getString("timestamp")
                    ));
                }
            }
            ctx.json(logs);
        });
    }

    private static void initDb() throws SQLException {
        try (Connection conn = DriverManager.getConnection(DB_URL);
             Statement st = conn.createStatement()) {
            st.execute("""
                CREATE TABLE IF NOT EXISTS credentials (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    username TEXT UNIQUE NOT NULL,
                    password TEXT NOT NULL
                )
            """);
            st.execute("""
                CREATE TABLE IF NOT EXISTS auth_logs (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    username TEXT NOT NULL,
                    status TEXT NOT NULL,
                    timestamp TEXT NOT NULL
                )
            """);
            st.execute("INSERT OR IGNORE INTO credentials (username, password) VALUES ('admin', '1234')");
        }
    }

    private static boolean validateCredentials(String user, String pass) throws SQLException {
        try (Connection conn = DriverManager.getConnection(DB_URL);
             PreparedStatement ps = conn.prepareStatement("SELECT 1 FROM credentials WHERE username = ? AND password = ?")) {
            ps.setString(1, user);
            ps.setString(2, pass);
            return ps.executeQuery().next();
        }
    }

    private static void logAttempt(String user, String status) throws SQLException {
        try (Connection conn = DriverManager.getConnection(DB_URL);
             PreparedStatement ps = conn.prepareStatement("INSERT INTO auth_logs (username, status, timestamp) VALUES (?, ?, ?)")) {
            ps.setString(1, user);
            ps.setString(2, status);
            ps.setString(3, Instant.now().toString());
            ps.executeUpdate();
        }
    }
}