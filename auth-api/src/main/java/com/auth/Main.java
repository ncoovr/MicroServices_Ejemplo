package com.auth;

import jakarta.annotation.PostConstruct;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import java.io.File;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.sql.*;
import java.time.Instant;
import java.util.*;

@SpringBootApplication
@RestController
public class Main {

    private final String dbEngine = System.getenv().getOrDefault("DB_ENGINE", "sqlite").toLowerCase();
    private final String dbPath = System.getenv().getOrDefault("DB_PATH", "/data/auth.db");
    private final String dbHost = System.getenv().getOrDefault("DB_HOST", "localhost");
    private final String dbPort = System.getenv().getOrDefault("DB_PORT", "5432");
    private final String dbUser = System.getenv().getOrDefault("DB_USER", "postgres");
    private final String dbPassword = System.getenv().getOrDefault("DB_PASSWORD", "");
    private final String dbName = System.getenv().getOrDefault("DB_NAME", "auth_db");

    public static void main(String[] args) {
        SpringApplication.run(Main.class, args);
    }

    private Connection getConnection() throws SQLException {
        if ("postgres".equals(dbEngine)) {
            String url = "jdbc:postgresql://" + dbHost + ":" + dbPort + "/" + dbName + "?sslmode=require";
            return DriverManager.getConnection(url, dbUser, dbPassword);
        }
        File dbFile = new File(dbPath);
        if (dbFile.getParentFile() != null) {
            dbFile.getParentFile().mkdirs();
        }
        return DriverManager.getConnection("jdbc:sqlite:" + dbPath);
    }

    @PostConstruct
    public void initDb() {
        String idCol = "postgres".equals(dbEngine)
                ? "SERIAL PRIMARY KEY"
                : "INTEGER PRIMARY KEY AUTOINCREMENT";

        try (Connection conn = getConnection(); Statement st = conn.createStatement()) {
            st.execute("CREATE TABLE IF NOT EXISTS credentials (" +
                    "id " + idCol + "," +
                    "username TEXT UNIQUE NOT NULL," +
                    "password_hash TEXT NOT NULL," +
                    "created_at TEXT NOT NULL)");

            st.execute("CREATE TABLE IF NOT EXISTS auth_logs (" +
                    "id " + idCol + "," +
                    "username TEXT NOT NULL," +
                    "action TEXT NOT NULL," +
                    "status TEXT NOT NULL," +
                    "timestamp TEXT NOT NULL)");
        } catch (SQLException e) {
            throw new RuntimeException("Error initializing DB", e);
        }
    }

    private String hashPassword(String password) {
        try {
            MessageDigest md = MessageDigest.getInstance("SHA-256");
            byte[] hash = md.digest(password.getBytes(StandardCharsets.UTF_8));
            StringBuilder sb = new StringBuilder();
            for (byte b : hash) {
                sb.append(String.format("%02x", b));
            }
            return sb.toString();
        } catch (Exception e) {
            throw new RuntimeException("Hashing error", e);
        }
    }

    private void saveLog(String username, String action, String status) {
        String sql = "INSERT INTO auth_logs (username, action, status, timestamp) VALUES (?, ?, ?, ?)";
        try (Connection conn = getConnection(); PreparedStatement ps = conn.prepareStatement(sql)) {
            ps.setString(1, username);
            ps.setString(2, action);
            ps.setString(3, status);
            ps.setString(4, Instant.now().toString());
            ps.executeUpdate();
        } catch (SQLException ignored) {
        }
    }

    @GetMapping("/health")
    public Map<String, Object> health() {
        return Map.of(
                "status", "ok",
                "service", "auth-api",
                "db_engine", dbEngine,
                "database", "postgres".equals(dbEngine) ? dbName : dbPath
        );
    }

    @PostMapping("/register")
    public ResponseEntity<?> register(@RequestBody Map<String, String> body) {
        String username = body.get("username");
        String password = body.get("password");

        if (username == null || username.isBlank() || password == null || password.isBlank()) {
            return ResponseEntity.badRequest().body(Map.of("error", "username and password are required"));
        }

        String sql = "INSERT INTO credentials (username, password_hash, created_at) VALUES (?, ?, ?)";
        try (Connection conn = getConnection(); PreparedStatement ps = conn.prepareStatement(sql)) {
            ps.setString(1, username);
            ps.setString(2, hashPassword(password));
            ps.setString(3, Instant.now().toString());
            ps.executeUpdate();
            saveLog(username, "REGISTER", "SUCCESS");
            return ResponseEntity.status(HttpStatus.CREATED).body(Map.of(
                    "message", "User registered",
                    "username", username
            ));
        } catch (SQLException e) {
            saveLog(username, "REGISTER", "FAILED_DUPLICATE");
            return ResponseEntity.status(HttpStatus.CONFLICT).body(Map.of("error", "Username already exists"));
        }
    }

    @PostMapping("/login")
    public ResponseEntity<?> login(@RequestBody Map<String, String> body) {
        String username = body.get("username");
        String password = body.get("password");

        if (username == null || password == null) {
            return ResponseEntity.badRequest().body(Map.of("error", "username and password are required"));
        }

        String sql = "SELECT password_hash FROM credentials WHERE username = ?";
        try (Connection conn = getConnection(); PreparedStatement ps = conn.prepareStatement(sql)) {
            ps.setString(1, username);
            ResultSet rs = ps.executeQuery();
            if (rs.next() && rs.getString("password_hash").equals(hashPassword(password))) {
                saveLog(username, "LOGIN", "SUCCESS");
                return ResponseEntity.ok(Map.of(
                        "message", "Login successful",
                        "username", username,
                        "token", UUID.randomUUID().toString()
                ));
            }
            saveLog(username, "LOGIN", "INVALID_CREDENTIALS");
            return ResponseEntity.status(HttpStatus.UNAUTHORIZED).body(Map.of("error", "Invalid credentials"));
        } catch (SQLException e) {
            return ResponseEntity.status(HttpStatus.INTERNAL_SERVER_ERROR).body(Map.of("error", "Database error"));
        }
    }

    @GetMapping("/logs")
    public ResponseEntity<?> logs() {
        var result = new ArrayList();
        String sql = "SELECT id, username, action, status, timestamp FROM auth_logs ORDER BY id DESC";
        try (Connection conn = getConnection();
             Statement st = conn.createStatement();
             ResultSet rs = st.executeQuery(sql)) {
            while (rs.next()) {
                result.add(Map.of(
                        "id", rs.getInt("id"),
                        "username", rs.getString("username"),
                        "action", rs.getString("action"),
                        "status", rs.getString("status"),
                        "timestamp", rs.getString("timestamp")
                ));
            }
            return ResponseEntity.ok(result);
        } catch (SQLException e) {
            return ResponseEntity.status(HttpStatus.INTERNAL_SERVER_ERROR).build();
        }
    }
}