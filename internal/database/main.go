package database

import (
	"database/sql"
	"log"
	"os"
)

type DatabaseServiceInterface interface {
	CreateTable() error
	CreateHnswIndex() error
}

type DatabaseService struct {
	DB *sql.DB
}

var _ DatabaseServiceInterface = new(DatabaseService)

func InitDatabaseService() *DatabaseService {
	connStr := os.Getenv("DATABASE_URL")

	var err error
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	return &DatabaseService{
		DB: db,
	}

}

func (ds *DatabaseService) CreateTable() error {
	_, err := ds.DB.Exec(`CREATE EXTENSION IF NOT EXISTS vector;`)
	if err != nil {
		log.Fatalf("Failed to create vector extension: %v", err)
	}

	// Create table
	_, err = ds.DB.Exec(`
		CREATE TABLE IF NOT EXISTS knowledge_base (
			id SERIAL PRIMARY KEY,
			content TEXT NOT NULL,
			embedding vector(768) 
		);
	`)

	return err

}

func (ds *DatabaseService) CreateHnswIndex() error {
	// Build the HNSW Index for scalable vector searches
	_, err := ds.DB.Exec(`
		CREATE INDEX IF NOT EXISTS hnsw_idx 
		ON knowledge_base 
		USING hnsw (embedding vector_cosine_ops);
	`)

	return err
}
