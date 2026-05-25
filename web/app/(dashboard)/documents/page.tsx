'use client';

import { useEffect, useState, useCallback, useRef } from 'react';
import { FileText, Upload, Download, Trash2, ChevronLeft, ChevronRight } from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Button } from '@/components/ui/button';
import { Select } from '@/components/ui/select';
import { Card } from '@/components/ui/card';
import { documents as docsApi, chambers as chambersApi } from '@/lib/api';
import { formatDate } from '@/lib/utils';
import { useAuth } from '@/hooks/use-auth';
import type { Document, DocumentSource, Chamber } from '@/types';

const PAGE_SIZE = 15;

function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function SourceBadge({ source }: { source: DocumentSource }) {
  return (
    <span
      className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ${
        source === 'generated' ? 'bg-purple-50 text-purple-700' : 'bg-blue-50 text-blue-700'
      }`}
    >
      {source}
    </span>
  );
}

export default function DocumentsPage() {
  const { hasRole } = useAuth();
  const canUpload = hasRole('masteradmin', 'admin', 'advocate', 'clerk');
  const canDelete = hasRole('masteradmin', 'admin');

  const [chambers, setChambers] = useState<Chamber[]>([]);
  const [chamberId, setChamberId] = useState('');
  const [data, setData] = useState<Document[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(false);
  const [chambersLoading, setChambersLoading] = useState(true);
  const [source, setSource] = useState<DocumentSource | ''>('');
  const [uploading, setUploading] = useState(false);
  const [uploadError, setUploadError] = useState('');
  const fileRef = useRef<HTMLInputElement>(null);

  // Load available chambers on mount
  useEffect(() => {
    chambersApi.list({ limit: 100 })
      .then((res) => {
        setChambers(res.data);
        if (res.data.length > 0) setChamberId(res.data[0].id);
      })
      .catch(() => setChambers([]))
      .finally(() => setChambersLoading(false));
  }, []);

  const load = useCallback(async () => {
    if (!chamberId) return;
    setLoading(true);
    try {
      const res = await docsApi.list(chamberId, { source: source || undefined, page, limit: PAGE_SIZE });
      setData(res.data);
      setTotal(res.count);
    } catch {
      setData([]);
    } finally {
      setLoading(false);
    }
  }, [chamberId, source, page]);

  useEffect(() => { load(); }, [load]);
  useEffect(() => { setPage(1); }, [source, chamberId]);

  const totalPages = Math.ceil(total / PAGE_SIZE);

  async function handleUpload(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    if (!file || !chamberId) return;
    setUploadError('');
    setUploading(true);
    try {
      await docsApi.upload(chamberId, file, file.name);
      load();
    } catch (err) {
      setUploadError(err instanceof Error ? err.message : 'Upload failed');
    } finally {
      setUploading(false);
      if (fileRef.current) fileRef.current.value = '';
    }
  }

  async function handleDelete(id: string, name: string) {
    if (!confirm(`Delete "${name}"? This cannot be undone.`)) return;
    await docsApi.remove(chamberId, id);
    load();
  }

  if (chambersLoading) {
    return (
      <>
        <Header title="Documents" onMenuClick={() => {}} />
        <div className="flex-1 flex items-center justify-center">
          <div className="h-6 w-6 rounded-full border-2 border-brand-navy border-t-transparent animate-spin" />
        </div>
      </>
    );
  }

  if (chambers.length === 0) {
    return (
      <>
        <Header title="Documents" onMenuClick={() => {}} />
        <div className="flex-1 flex items-center justify-center p-8">
          <div className="text-center">
            <FileText className="mx-auto h-10 w-10 text-slate-300 mb-3" />
            <p className="text-slate-500 font-medium">No chamber found</p>
            <p className="text-slate-400 text-sm mt-1">
              Create a chamber first to manage documents.
            </p>
          </div>
        </div>
      </>
    );
  }

  return (
    <>
      <Header
        title="Documents"
        onMenuClick={() => {}}
        actions={
          canUpload && chamberId ? (
            <>
              <input
                ref={fileRef}
                type="file"
                className="hidden"
                onChange={handleUpload}
                accept=".pdf,.doc,.docx,.txt,.png,.jpg,.jpeg"
              />
              <Button size="sm" onClick={() => fileRef.current?.click()} loading={uploading}>
                <Upload className="h-3.5 w-3.5" />
                Upload
              </Button>
            </>
          ) : undefined
        }
      />

      <div className="flex-1 p-4 lg:p-6 space-y-4">
        {uploadError && (
          <div className="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">
            {uploadError}
          </div>
        )}

        {/* Filters */}
        <Card>
          <div className="p-4 flex flex-wrap gap-3">
            {chambers.length > 1 && (
              <Select value={chamberId} onChange={(e) => setChamberId(e.target.value)}>
                {chambers.map((c) => (
                  <option key={c.id} value={c.id}>{c.name}</option>
                ))}
              </Select>
            )}
            <Select value={source} onChange={(e) => setSource(e.target.value as DocumentSource | '')}>
              <option value="">All sources</option>
              <option value="uploaded">Uploaded</option>
              <option value="generated">Generated</option>
            </Select>
          </div>
        </Card>

        {/* Table */}
        <Card>
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b border-slate-100 bg-slate-50">
                  {['Name', 'Source', 'Type', 'Size', 'Created', ''].map((h) => (
                    <th
                      key={h}
                      className="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide whitespace-nowrap first:pl-6 last:pr-6"
                    >
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {loading ? (
                  Array.from({ length: 5 }).map((_, i) => (
                    <tr key={i}>
                      {Array.from({ length: 6 }).map((_, j) => (
                        <td key={j} className="px-4 py-3 first:pl-6 last:pr-6">
                          <div className="h-3 w-full rounded bg-slate-100 animate-pulse" />
                        </td>
                      ))}
                    </tr>
                  ))
                ) : data.length === 0 ? (
                  <tr>
                    <td colSpan={6} className="px-6 py-16 text-center">
                      <FileText className="mx-auto h-8 w-8 text-slate-300 mb-3" />
                      <p className="text-slate-400 text-sm">No documents yet.</p>
                      {canUpload && (
                        <p className="text-slate-400 text-xs mt-1">
                          Click <strong>Upload</strong> to add your first document.
                        </p>
                      )}
                    </td>
                  </tr>
                ) : (
                  data.map((doc) => (
                    <tr key={doc.id} className="hover:bg-slate-50 transition-colors">
                      <td className="px-4 py-3 pl-6 font-medium text-slate-900 max-w-[240px] truncate">
                        {doc.name}
                      </td>
                      <td className="px-4 py-3">
                        <SourceBadge source={doc.source} />
                      </td>
                      <td className="px-4 py-3 text-slate-500 text-xs whitespace-nowrap">
                        {doc.mime_type}
                      </td>
                      <td className="px-4 py-3 text-slate-500 whitespace-nowrap text-xs">
                        {formatBytes(doc.size_bytes)}
                      </td>
                      <td className="px-4 py-3 text-slate-500 whitespace-nowrap text-xs">
                        {formatDate(doc.created_at)}
                      </td>
                      <td className="px-4 py-3 pr-6 whitespace-nowrap">
                        <div className="flex gap-1">
                          <Button
                            variant="ghost"
                            size="sm"
                            title="Download"
                            onClick={() => docsApi.download(chamberId, doc.id, doc.name).catch(() => {})}
                          >
                            <Download className="h-3.5 w-3.5" />
                          </Button>
                          {canDelete && (
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={() => handleDelete(doc.id, doc.name)}
                              className="text-red-500 hover:text-red-700 hover:bg-red-50"
                              title="Delete"
                            >
                              <Trash2 className="h-3.5 w-3.5" />
                            </Button>
                          )}
                        </div>
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>

          {totalPages > 1 && (
            <div className="flex items-center justify-between px-6 py-4 border-t border-slate-100">
              <p className="text-xs text-slate-500">
                Showing {(page - 1) * PAGE_SIZE + 1}–{Math.min(page * PAGE_SIZE, total)} of {total}
              </p>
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
    </>
  );
}
