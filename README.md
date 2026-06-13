# Go URL Shortener 🚀

A high-performance URL shortener built using Golang and Gin framework.

## Features
- Shortens long URLs into unique short codes
- Fast redirection system
- In-memory storage (map-based)
- RESTful API design
- Lightweight and scalable

## Tech Stack
- Go (Golang)
- Gin Web Framework
- REST API
- In-memory HashMap storage

## How to Run

```bash
go run main.go

Open:
http://localhost:8080

API Endpoints
POST /shorten → create short URL
GET /:code → redirect to original URL

Example :
Input:
https://google.com

Output:
http://localhost:8080/abc123

Future Improvements:
Database integration (PostgreSQL / Redis)
Click analytics
QR code generation
Authentication system
