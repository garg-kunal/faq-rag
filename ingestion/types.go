package ingestion


type IngestionInterface interface{
	LoadDocuments() error
}