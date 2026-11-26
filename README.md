# Arquitectura de Microservicios con APIs Multilenguaje, SQLite y Docker

Arquitectura compuesta por 4 microservicios independientes, cada uno con su propia base de datos SQLite y volumen persistente, orquestados mediante Docker Compose.

## Servicios y Puertos

| Servicio | Lenguaje | Puerto | Base de Datos |
| :--- | :--- | :---: | :--- |
| **Users API** | Python (FastAPI) | `8000` | `users.db` |
| **Auth API** | Java (Javalin) | `8001` | `auth.db` |
| **Orders API** | Go (`net/http`) | `8002` | `orders.db` |
| **Products API** | JavaScript (Express) | `8003` | `products.db` |

## Ejecución

1. Construir y levantar todos los servicios:
   ```bash
   docker compose up --build -d
Verificar estado y logs:

Bash
docker compose ps
docker compose logs
Detener servicios manteniendo los volúmenes de datos:

Bash
docker compose down
Endpoints Principales
Users API (:8000): POST /users, GET /users, GET /users/{id}, PUT /users/{id}, DELETE /users/{id}

Auth API (:8001): GET /status, POST /login (usuario por defecto: admin / 1234), GET /sessions

Orders API (:8002): POST /orders, GET /orders, GET /orders/{id}, PUT /orders/{id}, DELETE /orders/{id}

Products API (:8003): POST /products, GET /products, GET /products/{id}, PUT /products/{id}, DELETE /products/{id}