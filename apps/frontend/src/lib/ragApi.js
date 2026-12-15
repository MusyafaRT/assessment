import { ContentType } from '../api/api';
import { api } from './api';
async function call(path, method, opts = {}) {
    const res = await api.request({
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
export async function listRagDocuments(courseId) {
    const data = await call('/rag/documents', 'GET', {
        query: { course_id: courseId },
    });
    return data ?? [];
}
export function uploadRagDocuments(courseId, files) {
    const form = new FormData();
    form.append('course_id', courseId);
    for (const f of files)
        form.append('files', f);
    return call('/rag/documents', 'POST', {
        body: form,
        form: true,
    });
}
export function createRagTextDocument(input) {
    return call('/rag/documents/text', 'POST', {
        body: {
            course_id: input.courseId,
            title: input.title,
            source_type: 'text',
            content: input.content,
        },
    });
}
export function reindexRagDocument(id) {
    return call(`/rag/documents/${id}/reindex`, 'POST');
}
export async function deleteRagDocument(id) {
    await call(`/rag/documents/${id}`, 'DELETE');
}
export async function searchRag(input) {
    const data = await call('/rag/search', 'POST', {
        body: {
            query: input.query,
            top_k: input.topK ?? 5,
            course_id: input.courseId,
        },
    });
    return data.results ?? [];
}
