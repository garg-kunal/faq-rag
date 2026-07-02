export DATABASE_URL=postgres://postgres:secret@localhost:5432/ragdb?sslmode=disable
export OLLAMA_URL=http://localhost:11434
export PORT=8080

go run main.go