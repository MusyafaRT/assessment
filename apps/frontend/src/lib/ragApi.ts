import { ContentType } from '../api/api';
import { api } from './api';

export type RagDocumentStatus = 'pending' | 'processing' | 'ready' | 'failed';
export type RagSourceType = 'text' | 'markdown' | 'pdf';

export interface RagDocument {
  id: string;
  course_id: string | null;
  title: string;
  source_type: RagSourceType;
  file_name: string | null;
  mime_type: string | null;
  content_hash: string;
  status: RagDocumentStatus;
  error_message: string | null;
  chunk_count: number;
  embedding_model: string;
  embedding_dim: number;
  created_at: string;
  updated_at: string;
}

export interface RagUploadResponse {
  documents: RagDocument[];
  failed: { file_name: string; error: string }[];
  total: number;
  succeeded: number;
}

export interface RagSearchResult {
  chunk_id: string;
  document_id: string;
  document_title: string;
  course_id: string | null;
  chunk_index: number;
  content: string;
  similarity: number;
}

async function call<T>(
  path: string,
  method: string,
  opts: { query?: object; body?: unknown; form?: boolean } = {}
): Promise<T> {
  const res = await api.request<T>({
    path,
    method,
    secure: true,
    query: opts.query,
    body: opts.body,
    type: opts.form ? ContentType.FormData : ContentType.Json,
    format: 'json',
  });
  return res.data;
}

export async function listRagDocuments(
  courseId: string
): Promise<RagDocument[]> {
  const data = await call<RagDocument[] | null>('/rag/documents', 'GET', {
    query: { course_id: courseId },
  });
  return data ?? [];
}

export function uploadRagDocuments(
  courseId: string,
  files: File[]
): Promise<RagUploadResponse> {
  const form = new FormData();
  form.append('course_id', courseId);
  for (const f of files) form.append('files', f);
  return call<RagUploadResponse>('/rag/documents', 'POST', {
    body: form,
    form: true,
  });
}

export function createRagTextDocument(input: {
  courseId: string;
  title: string;
  content: string;
}): Promise<RagDocument> {
  return call<RagDocument>('/rag/documents/text', 'POST', {
    body: {
      course_id: input.courseId,
      title: input.title,
      source_type: 'text',
      content: input.content,
    },
  });
}

export function reindexRagDocument(id: string): Promise<RagDocument> {
  return call<RagDocument>(`/rag/documents/${id}/reindex`, 'POST');
}

export async function deleteRagDocument(id: string): Promise<void> {
  await call<void>(`/rag/documents/${id}`, 'DELETE');
}

export async function searchRag(input: {
  courseId: string;
  query: string;
  topK?: number;
}): Promise<RagSearchResult[]> {
  const data = await call<{ results: RagSearchResult[] | null }>(
    '/rag/search',
    'POST',
    {
      body: {
        query: input.query,
        top_k: input.topK ?? 5,
        course_id: input.courseId,
      },
    }
  );
  return data.results ?? [];
}
