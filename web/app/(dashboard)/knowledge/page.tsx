'use client';

import { useEffect, useState, useCallback, useRef } from 'react';
import {
  BookOpen, Plus, RefreshCw, CheckCircle, Clock, AlertCircle,
  ChevronLeft, ChevronRight, X, Upload, FileText, File,
} from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Select } from '@/components/ui/select';
import { Input } from '@/components/ui/input';
import { knowledge } from '@/lib/api';
import type { KnowledgeDocument } from '@/lib/api';
import { formatDate } from '@/lib/utils';

const PAGE_SIZE = 15;

const ACCEPTED = '.pdf,.doc,.docx,.txt,.md';
const MAX_MB = 64;

type ModalTab = 'upload' | 'text';

interface TextForm {
  title: string; document_type: string; language: string;
  law_name: string; section_no: string; summary: string;
}

const BLANK_TEXT: TextForm = {
  title: '', document_type: 'statute', language: 'en',
  law_name: '', section_no: '', summary: '',
};

function StatusBadge({ status, isIndexed }: { status: string; isIndexed: boolean }) {
  if (isIndexed) return (
    <span className="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium bg-green-50 text-green-700">
      <CheckCircle className="h-3 w-3" /> Indexed
    </span>
  );
  if (status === 'processing') return (
    <span className="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium bg-blue-50 text-blue-700">
      <span className="h-2.5 w-2.5 rounded-full border-2 border-blue-500 border-t-transparent animate-spin" />
      Extracting & Indexing…
    </span>
  );
  if (status === 'error' || status === 'failed') return (
    <span className="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium bg-red-50 text-red-700">
      <AlertCircle className="h-3 w-3" /> Failed
    </span>
  );
  return (
    <span className="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium bg-slate-100 text-slate-600">
      <Clock className="h-3 w-3" /> Pending
    </span>
  );
}

function FileIcon({ name }: { name: string }) {
  const ext = name.split('.').pop()?.toLowerCase();
  const color = ext === 'pdf' ? 'text-red-500' : ext === 'txt' || ext === 'md' ? 'text-slate-500' : 'text-blue-500';
  return <File className={`h-8 w-8 ${color}`} />;
}

export default function KnowledgePage() {
  const [docs, setDocs] = useState<KnowledgeDocument[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(false);
  const [docType, setDocType] = useState('');
  const [language, setLanguage] = useState('');
  const [q, setQ] = useState('');

  // Modal state
  const [showModal, setShowModal] = useState(false);
  const [modalTab, setModalTab] = useState<ModalTab>('upload');
  const [submitting, setSubmitting] = useState(false);
  const [formError, setFormError] = useState('');

  // Upload tab state
  const [file, setFile] = useState<File | null>(null);
  const [dragOver, setDragOver] = useState(false);
  const fileRef = useRef<HTMLInputElement>(null);
  const [uploadMeta, setUploadMeta] = useState<Omit<TextForm, 'summary'> & { summary: string }>({ ...BLANK_TEXT });

  // Text tab state
  const [textForm, setTextForm] = useState<TextForm>({ ...BLANK_TEXT });

  // Index button + polling state
  const [indexingId, setIndexingId] = useState<string | null>(null);
  const pollTimerRef = useRef<ReturnType<typeof setInterval> | null>(null);

  // Poll the document list until all processing docs become indexed
  function startPolling() {
    if (pollTimerRef.current) return;
    pollTimerRef.current = setInterval(() => {
      load();
    }, 4000);
  }
  function stopPolling() {
    if (pollTimerRef.current) { clearInterval(pollTimerRef.current); pollTimerRef.current = null; }
  }

  // Stop polling when no docs are still processing
  useEffect(() => {
    const anyProcessing = docs.some((d) => !d.is_indexed && d.status === 'processing');
    if (anyProcessing) { startPolling(); }
    else { stopPolling(); }
  }, [docs]);

  useEffect(() => () => stopPolling(), []);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await knowledge.list({
        document_type: docType || undefined,
        language: language || undefined,
        q: q || undefined,
        page,
        page_size: PAGE_SIZE,
      });
      setDocs(res.documents ?? []);
      setTotal(res.total ?? 0);
    } catch {
      setDocs([]);
    } finally {
      setLoading(false);
    }
  }, [docType, language, q, page]);

  useEffect(() => { load(); }, [load]);
  useEffect(() => { setPage(1); }, [docType, language, q]);

  function closeModal() {
    setShowModal(false);
    setFormError('');
    setFile(null);
    setUploadMeta({ ...BLANK_TEXT });
    setTextForm({ ...BLANK_TEXT });
  }

  function pickFile(picked: File) {
    if (picked.size > MAX_MB * 1024 * 1024) {
      setFormError(`File too large. Max ${MAX_MB} MB.`);
      return;
    }
    setFormError('');
    setFile(picked);
    // Auto-fill title from filename (strip extension)
    const title = picked.name.replace(/\.[^.]+$/, '').replace(/[-_]/g, ' ');
    setUploadMeta((prev) => ({ ...prev, title }));
  }

  function handleFileDrop(e: React.DragEvent) {
    e.preventDefault();
    setDragOver(false);
    const picked = e.dataTransfer.files[0];
    if (picked) pickFile(picked);
  }

  function handleFileInput(e: React.ChangeEvent<HTMLInputElement>) {
    const picked = e.target.files?.[0];
    if (picked) pickFile(picked);
    if (fileRef.current) fileRef.current.value = '';
  }

  async function handleUploadSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!file) { setFormError('Please select a file.'); return; }
    if (!uploadMeta.title.trim()) { setFormError('Title is required.'); return; }
    setFormError('');
    setSubmitting(true);
    try {
      await knowledge.upload(file, uploadMeta);
      closeModal();
      await load();
      startPolling(); // auto-poll until indexing completes
    } catch (err) {
      setFormError(err instanceof Error ? err.message : 'Upload failed');
    } finally {
      setSubmitting(false);
    }
  }

  async function handleTextSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!textForm.title.trim()) { setFormError('Title is required.'); return; }
    if (!textForm.summary.trim()) { setFormError('Document text / summary is required.'); return; }
    setFormError('');
    setSubmitting(true);
    try {
      const doc = await knowledge.create({
        title: textForm.title,
        document_type: textForm.document_type,
        language: textForm.language,
        law_name: textForm.law_name || undefined,
        section_no: textForm.section_no || undefined,
        summary: textForm.summary,
      });
      // Auto-queue indexing
      await knowledge.submitJob({ document_id: doc.id, source_type: 'txt', source_path: doc.id }).catch(() => {});
      closeModal();
      await load();
      startPolling();
    } catch (err) {
      setFormError(err instanceof Error ? err.message : 'Failed to create document');
    } finally {
      setSubmitting(false);
    }
  }

  async function handleIndex(docId: string) {
    setIndexingId(docId);
    try {
      await knowledge.submitJob({ document_id: docId, source_type: 'db', source_path: docId });
      load();
    } catch {
      // ignore
    } finally {
      setIndexingId(null);
    }
  }

  const totalPages = Math.ceil(total / PAGE_SIZE);

  const MetaFields = ({ val, set }: { val: typeof uploadMeta; set: (v: typeof uploadMeta) => void }) => (
    <>
      <div>
        <label className="block text-xs font-medium text-slate-700 mb-1">Title *</label>
        <Input value={val.title} onChange={(e) => set({ ...val, title: e.target.value })} placeholder="Document title" />
      </div>
      <div className="grid grid-cols-2 gap-3">
        <div>
          <label className="block text-xs font-medium text-slate-700 mb-1">Type</label>
          <Select value={val.document_type} onChange={(e) => set({ ...val, document_type: e.target.value })}>
            <option value="statute">Statute</option>
            <option value="case_law">Case Law</option>
            <option value="act">Act</option>
            <option value="judgment">Judgment</option>
            <option value="regulation">Regulation</option>
            <option value="circular">Circular</option>
            <option value="treaty">Treaty</option>
            <option value="ordinance">Ordinance</option>
          </Select>
        </div>
        <div>
          <label className="block text-xs font-medium text-slate-700 mb-1">Language</label>
          <Select value={val.language} onChange={(e) => set({ ...val, language: e.target.value })}>
            <option value="en">English</option>
            <option value="bn">Bengali</option>
          </Select>
        </div>
      </div>
      <div className="grid grid-cols-2 gap-3">
        <div>
          <label className="block text-xs font-medium text-slate-700 mb-1">Law Name</label>
          <Input value={val.law_name} onChange={(e) => set({ ...val, law_name: e.target.value })} placeholder="e.g. Contract Act" />
        </div>
        <div>
          <label className="block text-xs font-medium text-slate-700 mb-1">Section No.</label>
          <Input value={val.section_no} onChange={(e) => set({ ...val, section_no: e.target.value })} placeholder="e.g. 10" />
        </div>
      </div>
    </>
  );

  return (
    <>
      <Header
        title="Knowledge Base"
        actions={
          <Button size="sm" onClick={() => setShowModal(true)}>
            <Plus className="h-3.5 w-3.5" /> Add Document
          </Button>
        }
      />

      <div className="flex-1 p-4 lg:p-6 space-y-4">
        {/* Filters */}
        <Card>
          <div className="p-4 flex flex-wrap gap-3">
            <Input
              placeholder="Search title, law..."
              value={q}
              onChange={(e) => setQ(e.target.value)}
              className="max-w-xs"
            />
            <Select value={docType} onChange={(e) => setDocType(e.target.value)}>
              <option value="">All types</option>
              <option value="statute">Statute</option>
              <option value="case_law">Case Law</option>
              <option value="act">Act</option>
              <option value="judgment">Judgment</option>
              <option value="regulation">Regulation</option>
              <option value="circular">Circular</option>
              <option value="treaty">Treaty</option>
              <option value="ordinance">Ordinance</option>
            </Select>
            <Select value={language} onChange={(e) => setLanguage(e.target.value)}>
              <option value="">All languages</option>
              <option value="en">English</option>
              <option value="bn">Bengali</option>
            </Select>
          </div>
        </Card>

        {/* Table */}
        <Card>
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b border-slate-100 bg-slate-50">
                  {['Title', 'Type', 'Law / Section', 'Language', 'Chunks', 'Status', ''].map((h) => (
                    <th key={h} className="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide whitespace-nowrap first:pl-6 last:pr-6">
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {loading ? (
                  Array.from({ length: 6 }).map((_, i) => (
                    <tr key={i}>
                      {Array.from({ length: 7 }).map((_, j) => (
                        <td key={j} className="px-4 py-3 first:pl-6 last:pr-6">
                          <div className="h-3 rounded bg-slate-100 animate-pulse" />
                        </td>
                      ))}
                    </tr>
                  ))
                ) : docs.length === 0 ? (
                  <tr>
                    <td colSpan={7} className="px-6 py-16 text-center">
                      <BookOpen className="mx-auto h-8 w-8 text-slate-300 mb-3" />
                      <p className="text-slate-400 text-sm">No documents yet. Click <strong>Add Document</strong> to get started.</p>
                    </td>
                  </tr>
                ) : (
                  docs.map((doc) => (
                    <tr key={doc.id} className="hover:bg-slate-50 transition-colors">
                      <td className="px-4 py-3 pl-6">
                        <div className="flex items-center gap-2">
                          <FileText className="h-3.5 w-3.5 text-slate-400 flex-shrink-0" />
                          <span className="font-medium text-slate-900 max-w-[180px] truncate">{doc.title}</span>
                        </div>
                        {doc.source_filename && (
                          <p className="text-xs text-slate-400 mt-0.5 ml-5 truncate max-w-[180px]">{doc.source_filename}</p>
                        )}
                      </td>
                      <td className="px-4 py-3 text-slate-500 capitalize text-xs">{doc.document_type.replace('_', ' ')}</td>
                      <td className="px-4 py-3 text-slate-500 text-xs max-w-[160px] truncate">
                        {doc.law_name}{doc.section_no ? ` § ${doc.section_no}` : ''}
                      </td>
                      <td className="px-4 py-3 text-slate-500 text-xs uppercase">{doc.language}</td>
                      <td className="px-4 py-3 text-slate-500 text-xs">{doc.chunk_count}</td>
                      <td className="px-4 py-3">
                        <StatusBadge status={doc.status} isIndexed={doc.is_indexed} />
                      </td>
                      <td className="px-4 py-3 pr-6 whitespace-nowrap">
                        {!doc.is_indexed && (
                          <Button
                            variant="ghost" size="sm"
                            onClick={() => handleIndex(doc.id)}
                            loading={indexingId === doc.id}
                            title="Trigger indexing"
                          >
                            <RefreshCw className="h-3.5 w-3.5" />
                          </Button>
                        )}
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>

          {totalPages > 1 && (
            <div className="flex items-center justify-between px-6 py-4 border-t border-slate-100">
              <p className="text-xs text-slate-500">Showing {(page - 1) * PAGE_SIZE + 1}–{Math.min(page * PAGE_SIZE, total)} of {total}</p>
              <div className="flex gap-1">
                <Button variant="outline" size="sm" onClick={() => setPage((p) => p - 1)} disabled={page === 1}>
                  <ChevronLeft className="h-4 w-4" />
                </Button>
                <Button variant="outline" size="sm" onClick={() => setPage((p) => p + 1)} disabled={page >= totalPages}>
                  <ChevronRight className="h-4 w-4" />
                </Button>
              </div>
            </div>
          )}
        </Card>
      </div>

      {/* Add Document Modal */}
      {showModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50">
          <div className="bg-white rounded-xl shadow-xl w-full max-w-lg max-h-[90vh] flex flex-col">
            {/* Header */}
            <div className="flex items-center justify-between px-6 py-4 border-b border-slate-100 flex-shrink-0">
              <h2 className="font-semibold text-slate-900">Add Legal Document</h2>
              <button onClick={closeModal} className="p-1 rounded text-slate-400 hover:text-slate-600">
                <X className="h-5 w-5" />
              </button>
            </div>

            {/* Tabs */}
            <div className="flex border-b border-slate-100 flex-shrink-0">
              <button
                onClick={() => { setModalTab('upload'); setFormError(''); }}
                className={`flex-1 flex items-center justify-center gap-2 py-3 text-sm font-medium border-b-2 transition-colors ${modalTab === 'upload' ? 'border-brand-navy text-brand-navy' : 'border-transparent text-slate-500 hover:text-slate-700'}`}
              >
                <Upload className="h-4 w-4" /> Upload File
              </button>
              <button
                onClick={() => { setModalTab('text'); setFormError(''); }}
                className={`flex-1 flex items-center justify-center gap-2 py-3 text-sm font-medium border-b-2 transition-colors ${modalTab === 'text' ? 'border-brand-navy text-brand-navy' : 'border-transparent text-slate-500 hover:text-slate-700'}`}
              >
                <FileText className="h-4 w-4" /> Enter Text
              </button>
            </div>

            {/* Scrollable body */}
            <div className="overflow-y-auto flex-1">
              {formError && (
                <p className="mx-6 mt-4 text-sm text-red-600 bg-red-50 rounded px-3 py-2">{formError}</p>
              )}

              {modalTab === 'upload' ? (
                <form id="upload-form" onSubmit={handleUploadSubmit} className="p-6 space-y-4">
                  {/* Drop zone */}
                  <div
                    onDragOver={(e) => { e.preventDefault(); setDragOver(true); }}
                    onDragLeave={() => setDragOver(false)}
                    onDrop={handleFileDrop}
                    onClick={() => fileRef.current?.click()}
                    className={`border-2 border-dashed rounded-xl p-6 text-center cursor-pointer transition-colors ${dragOver ? 'border-brand-navy bg-brand-navy/5' : 'border-slate-200 hover:border-brand-navy/50 hover:bg-slate-50'}`}
                  >
                    <input
                      ref={fileRef}
                      type="file"
                      className="hidden"
                      accept={ACCEPTED}
                      onChange={handleFileInput}
                    />
                    {file ? (
                      <div className="flex flex-col items-center gap-2">
                        <FileIcon name={file.name} />
                        <p className="text-sm font-medium text-slate-800">{file.name}</p>
                        <p className="text-xs text-slate-400">{(file.size / 1024 / 1024).toFixed(2)} MB</p>
                        <button
                          type="button"
                          onClick={(e) => { e.stopPropagation(); setFile(null); setUploadMeta({ ...BLANK_TEXT }); }}
                          className="text-xs text-red-500 hover:underline mt-1"
                        >
                          Remove
                        </button>
                      </div>
                    ) : (
                      <>
                        <Upload className="mx-auto h-8 w-8 text-slate-400 mb-2" />
                        <p className="text-sm font-medium text-slate-700">Drop file here or click to browse</p>
                        <p className="text-xs text-slate-400 mt-1">PDF, DOC, DOCX, TXT, MD &mdash; max {MAX_MB} MB</p>
                      </>
                    )}
                  </div>

                  <MetaFields val={uploadMeta} set={setUploadMeta} />

                  <div>
                    <label className="block text-xs font-medium text-slate-700 mb-1">Summary / Notes</label>
                    <textarea
                      value={uploadMeta.summary}
                      onChange={(e) => setUploadMeta({ ...uploadMeta, summary: e.target.value })}
                      rows={2}
                      className="w-full rounded-lg border border-slate-200 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-brand-navy/20"
                      placeholder="Optional notes about this document..."
                    />
                  </div>
                </form>
              ) : (
                <form id="text-form" onSubmit={handleTextSubmit} className="p-6 space-y-4">
                  <MetaFields val={textForm} set={(v) => setTextForm(v as TextForm)} />
                  <div>
                    <label className="block text-xs font-medium text-slate-700 mb-1">Document Text *</label>
                    <textarea
                      value={textForm.summary}
                      onChange={(e) => setTextForm({ ...textForm, summary: e.target.value })}
                      rows={6}
                      className="w-full rounded-lg border border-slate-200 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-brand-navy/20"
                      placeholder="Paste the full text of the legal document here. This text will be chunked and indexed for search."
                    />
                  </div>
                </form>
              )}
            </div>

            {/* Footer */}
            <div className="flex justify-end gap-2 px-6 py-4 border-t border-slate-100 flex-shrink-0">
              <Button type="button" variant="outline" onClick={closeModal}>Cancel</Button>
              <Button
                type="submit"
                form={modalTab === 'upload' ? 'upload-form' : 'text-form'}
                loading={submitting}
              >
                {modalTab === 'upload' ? 'Upload & Index' : 'Create & Index'}
              </Button>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
