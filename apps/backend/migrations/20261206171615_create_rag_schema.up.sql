-- up: create_rag_schema

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'vector') THEN
        CREATE EXTENSION vector;
    END IF;
END $$;

CREATE TYPE rag_source_type     AS ENUM ('text', 'markdown', 'pdf');
CREATE TYPE rag_document_status AS ENUM ('pending', 'processing', 'ready', 'failed');

-- =====================================================================
-- 1. rag_documents: metadata dokumen sumber & status ingestion
-- =====================================================================
CREATE TABLE rag_documents (
    id              UUID                PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id       UUID                REFERENCES courses (id) ON DELETE SET NULL,
    title           TEXT                NOT NULL,
    source_type     rag_source_type     NOT NULL DEFAULT 'text',
    file_name       TEXT,
    mime_type       TEXT,
    content_hash    TEXT                NOT NULL,
    raw_content     TEXT                NOT NULL,
    status          rag_document_status NOT NULL DEFAULT 'pending',
    error_message   TEXT,
    chunk_count     INT                 NOT NULL DEFAULT 0 CHECK (chunk_count >= 0),
    embedding_model TEXT                NOT NULL,
    embedding_dim   INT                 NOT NULL CHECK (embedding_dim > 0),
    metadata        JSONB               NOT NULL DEFAULT '{}'::jsonb,
    created_by      UUID                NOT NULL REFERENCES users (id),
    created_at      TIMESTAMPTZ         NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ         NOT NULL DEFAULT now(),

    CONSTRAINT ck_rag_documents_error_status
        CHECK ((status = 'failed') = (error_message IS NOT NULL))
);

CREATE INDEX idx_rag_documents_course ON rag_documents (course_id);
CREATE INDEX idx_rag_documents_status ON rag_documents (status);
CREATE INDEX idx_rag_documents_hash   ON rag_documents (content_hash);

-- =====================================================================
-- 2. rag_chunks: potongan teks + vector embedding untuk similarity search
-- =====================================================================
CREATE TABLE rag_chunks (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id    UUID        NOT NULL REFERENCES rag_documents (id) ON DELETE CASCADE,
    chunk_index    INT         NOT NULL CHECK (chunk_index >= 0),
    content        TEXT        NOT NULL,
    token_estimate INT         NOT NULL DEFAULT 0 CHECK (token_estimate >= 0),
    char_start     INT         NOT NULL DEFAULT 0 CHECK (char_start >= 0),
    char_end       INT         NOT NULL DEFAULT 0 CHECK (char_end >= char_start),
    metadata       JSONB       NOT NULL DEFAULT '{}'::jsonb,
    embedding      vector(512) NOT NULL,
    search_tsv     tsvector    GENERATED ALWAYS AS (to_tsvector('simple', content)) STORED,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT uq_rag_chunks_doc_index UNIQUE (document_id, chunk_index)
);

CREATE INDEX idx_rag_chunks_document ON rag_chunks (document_id);

CREATE INDEX idx_rag_chunks_embedding_hnsw
    ON rag_chunks USING hnsw (embedding vector_cosine_ops)
    WITH (m = 16, ef_construction = 64);

CREATE INDEX idx_rag_chunks_tsv
    ON rag_chunks USING gin (search_tsv);
