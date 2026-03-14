# ControlID API Emulator

GoLang API that emulates the Control iD access control device endpoints.

## Features

- SQLite database for user storage (bcrypt encrypted passwords)
- Session-based authentication (expires in 15 minutes)
- Default user: `admin` / `admin`
- Swagger documentation

## Run

```bash
go run main.go
```

Server starts on port `8080`.

## API Documentation

Access Swagger UI at: **http://localhost:8080/swagger/index.html**

## Endpoints

### Login

**POST** `/login.fcgi`

```bash
curl -X POST http://localhost:8080/login.fcgi \
  -H "Content-Type: application/json" \
  -d '{"login":"admin","password":"admin"}'
```

### Create Users

**POST** `/create_objects.fcgi?session=<session_id>`

```bash
curl -X POST "http://localhost:8080/create_objects.fcgi?session=<session_id>" \
  -H "Content-Type: application/json" \
  -d '{
    "object": "users",
    "values": [
      {"name": "John Doe", "registration": "2001", "password": "pass123", "salt": "salt1"}
    ]
  }'
```

### Load Users

**POST** `/load_objects.fcgi?session=<session_id>`

```bash
curl -X POST "http://localhost:8080/load_objects.fcgi?session=<session_id>" \
  -H "Content-Type: application/json" \
  -d '{"object": "users"}'
```

## Generate Swagger Docs

```bash
swag init -g main.go -o docs
```
