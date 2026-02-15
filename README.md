# Travel Planner API

Production-ready REST API for managing trips with authentication and statistics.

Live deployment:
- API: https://travel-planner-api.fly.dev
- Swagger UI: https://travel-planner-swagger.fly.dev

---

## Features

- User registration and login
- Token-based authentication
- Trip CRUD
- Business rule validation (no overlapping trips)
- Trip statistics (total days)
- Persistent SQLite storage
- Public Swagger/OpenAPI documentation

---

## Tech Stack

- Go (net/http, standard library)
- SQLite (persistent volume)
- Docker
- Fly.io
- Swagger / OpenAPI

---

## API Overview

### Auth
- `POST /register`
- `POST /login`

### Trips (auth required)
- `GET /trips`
- `POST /trips`
- `PUT /trips/{id}`
- `DELETE /trips/{id}`
- `GET /trips/stats`
