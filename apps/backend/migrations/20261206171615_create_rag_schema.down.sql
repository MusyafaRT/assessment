-- down: create_rag_schema

DROP TABLE IF EXISTS rag_chunks;
DROP TABLE IF EXISTS rag_documents;
DROP TYPE IF EXISTS rag_document_status;
DROP TYPE IF EXISTS rag_source_type;
