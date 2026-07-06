# FAQ RAG Pipeline

This is an FAQ-specific Retrieval-Augmented Generation (RAG) pipeline implementation. It embeds a structured knowledge base of Question-Answer pairs, stores them in PostgreSQL using `pgvector`, retrieves context based on query similarity (accelerated by an HNSW index), reranks results using keyword overlap, and generates natural-sounding answers via local Ollama inference.

---

## ⚙️ How It Works

1. **Ingestion (`ingestion/`)**: On startup, the service parses the embedded `faq.json` file. Each QA pair is structured into a text block, embedded using Ollama's `nomic-embed-text` model, and stored as a vector in PostgreSQL.
2. **Database & Indexing (`internal/database/`)**: Creates the `knowledge_base` table with a vector column (768 dimensions) and constructs an **HNSW (Hierarchical Navigable Small World)** index for rapid cosine distance queries.
3. **Retrieval & Reranking (`retrieval/`)**: 
   - Translates the user's query into an embedding.
   - Performs a cosine similarity search (`<=>`) in the database to fetch the top 10 matches.
   - Reranks those matches using a keyword overlap scoring algorithm.
   - Selects the top 3 results as the context.
4. **Generation (`internal/llm/`)**: Sends the context along with the user's question to a local Ollama instance running `llama3.1` to generate a final answer constraint-grounded to the database facts.

---

## 📁 Project Structure

* **`main.go`**: Entrypoint initializing the database connection, table/index creation, document ingestion, and router initialization.
* **`docker-compose.yml`**: Spins up a local PostgreSQL instance prepackaged with the `pgvector` extension.
* **`ingestion/`**: Loads `faq.json` data, generates vectors, and inserts them into PostgreSQL.
* **`internal/database/`**: Initializes PostgreSQL and manages schema migration / index creation.
* **`internal/llm/`**: Connects to the local Ollama API for embeddings (`nomic-embed-text`) and text completion (`llama3.1`).
* **`retrieval/`**: Hosts the web router endpoint (`/llm/ask`), the keyword reranker, and prompt template injection.
* **`templates/`**: Holds HTML UI files served by Gin.

---

## 🚀 Setup & Execution

### 1. Launch PostgreSQL with pgvector
From this directory, spin up the database container:
```bash
docker compose up -d
```

### 2. Configure Ollama
Make sure Ollama is installed and running locally, then pull the necessary models:
```bash
# Pull text embedding model
ollama pull nomic-embed-text

# Pull LLM generation model
ollama pull llama3.1
```

### 3. Set Environment Variables
Set the environment variables to configure database connectivity and model endpoint:

```bash
export DATABASE_URL="postgres://postgres:secret@localhost:5432/ragdb?sslmode=disable"
export OLLAMA_URL="http://localhost:11434"
export PORT="8080"
```

### 4. Run the Pipeline
Execute the Go application:
```bash
go run main.go
```

The console will output the startup status, ingest the QA database, and listen on the configured port.

### 5. Access Frontend
Open your browser and navigate to:
```text
http://localhost:8080/llm/ask
```
Use the UI to query the system with questions matching or resembling the FAQ dataset.
