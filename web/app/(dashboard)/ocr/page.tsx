'use client';

import { useState, useRef, useEffect, useCallback } from 'react';
import { ScanText, Upload, FileText, AlertCircle, CheckCircle, Clock, Loader2 } from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Select } from '@/components/ui/select';
import { ocr } from '@/lib/api';
import type { OCRJob, OCRPage, ExtractedClause, ExtractedEntity } from '@/lib/api';

type Tab = 'text' | 'clauses' | 'entities';

function StatusIcon({ status }: { status: string }) {
  if (status === 'completed') return <CheckCircle className="h-4 w-4 text-green-500" />;
  if (status === 'failed') return <AlertCircle className="h-4 w-4 text-red-500" />;
  if (status === 'processing') return <Loader2 className="h-4 w-4 animate-spin text-yellow-500" />;
  return <Clock className="h-4 w-4 text-slate-400" />;
}

function RiskBadge({ level }: { level: string }) {
  const map: Record<string, string> = {
    high: 'bg-red-50 text-red-700',
    medium: 'bg-yellow-50 text-yellow-700',
    low: 'bg-green-50 text-green-700',
  };
  return <span className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium ${map[level] ?? 'bg-slate-100 text-slate-600'}`}>{level}</span>;
}

export default function OCRPage() {
  const [job, setJob] = useState<OCRJob | null>(null);
  const [uploading, setUploading] = useState(false);
  const [uploadError, setUploadError] = useState('');
  const [lang, setLang] = useState('eng+ben');
  const [tab, setTab] = useState<Tab>('text');
  const [pages, setPages] = useState<OCRPage[]>([]);
  const [clauses, setClauses] = useState<ExtractedClause[]>([]);
  const [entities, setEntities] = useState<ExtractedEntity[]>([]);
  const [tabLoading, setTabLoading] = useState(false);
  const fileRef = useRef<HTMLInputElement>(null);
  const pollRef = useRef<ReturnType<typeof setInterval> | null>(null);

  const stopPoll = () => {
    if (pollRef.current) { clearInterval(pollRef.current); pollRef.current = null; }
  };

  const loadTab = useCallback(async (jobId: string, t: Tab) => {
    setTabLoading(true);
    try {
      if (t === 'text') { const r = await ocr.getText(jobId); setPages(r.pages); }
      else if (t === 'clauses') { const r = await ocr.getClauses(jobId); setClauses(r.clauses); }
      else { const r = await ocr.getEntities(jobId); setEntities(r.entities); }
    } catch {
      // ignore
    } finally {
      setTabLoading(false);
    }
  }, []);

  useEffect(() => {
    if (job?.status === 'completed') loadTab(job.id, tab);
  }, [tab, job, loadTab]);

  async function handleUpload(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    if (!file) return;
    stopPoll();
    setUploadError('');
    setUploading(true);
    setJob(null);
    setPages([]); setClauses([]); setEntities([]);
    try {
      const j = await ocr.submitJob(file, lang);
      setJob(j);
      if (j.status !== 'completed' && j.status !== 'failed') {
        pollRef.current = setInterval(async () => {
          try {
            const updated = await ocr.getJob(j.id);
            setJob(updated);
            if (updated.status === 'completed' || updated.status === 'failed') stopPoll();
          } catch { stopPoll(); }
        }, 3000);
      }
    } catch (err) {
      setUploadError(err instanceof Error ? err.message : 'Upload failed');
    } finally {
      setUploading(false);
      if (fileRef.current) fileRef.current.value = '';
    }
  }

  useEffect(() => () => stopPoll(), []);

  const TABS: { id: Tab; label: string }[] = [
    { id: 'text', label: 'Extracted Text' },
    { id: 'clauses', label: 'Clauses' },
    { id: 'entities', label: 'Entities' },
  ];

  return (
    <>
      <Header title="OCR & Document Analysis" />

      <div className="flex-1 p-4 lg:p-6 space-y-4">
        {/* Upload */}
        <Card>
          <div className="p-6">
            <div
              onClick={() => fileRef.current?.click()}
              className="border-2 border-dashed border-slate-200 rounded-xl p-10 text-center cursor-pointer hover:border-brand-navy/40 hover:bg-slate-50 transition-colors"
            >
              <input ref={fileRef} type="file" className="hidden" accept=".pdf,.png,.jpg,.jpeg,.tif,.tiff" onChange={handleUpload} />
              {uploading ? (
                <Loader2 className="mx-auto h-8 w-8 animate-spin text-brand-navy mb-2" />
              ) : (
                <Upload className="mx-auto h-8 w-8 text-slate-400 mb-2" />
              )}
              <p className="text-sm font-medium text-slate-700">{uploading ? 'Uploading...' : 'Drop file here or click to upload'}</p>
              <p className="text-xs text-slate-400 mt-1">PDF, PNG, JPG, TIFF supported</p>
            </div>
            <div className="mt-3 flex items-center gap-3">
              <label className="text-xs font-medium text-slate-700">Language hint:</label>
              <Select value={lang} onChange={(e) => setLang(e.target.value)} className="text-xs">
                <option value="eng+ben">English + Bengali</option>
                <option value="eng">English only</option>
                <option value="ben">Bengali only</option>
              </Select>
            </div>
            {uploadError && <p className="mt-2 text-sm text-red-600">{uploadError}</p>}
          </div>
        </Card>

        {/* Job status */}
        {job && (
          <Card>
            <div className="p-4 flex items-center gap-3">
              <StatusIcon status={job.status} />
              <div className="flex-1 min-w-0">
                <p className="text-sm font-medium text-slate-900 truncate">{job.source_filename}</p>
                <p className="text-xs text-slate-400 capitalize">
                  {job.status}{job.page_count ? ` · ${job.page_count} pages` : ''}
                  {job.confidence_avg != null ? ` · ${(job.confidence_avg * 100).toFixed(1)}% confidence` : ''}
                </p>
              </div>
              {job.status === 'processing' && (
                <p className="text-xs text-slate-400 animate-pulse">Processing...</p>
              )}
            </div>
          </Card>
        )}

        {/* Results tabs */}
        {job?.status === 'completed' && (
          <Card>
            <div className="border-b border-slate-100">
              <div className="flex px-4 gap-1">
                {TABS.map((t) => (
                  <button
                    key={t.id}
                    onClick={() => setTab(t.id)}
                    className={`px-4 py-3 text-sm font-medium border-b-2 transition-colors ${tab === t.id ? 'border-brand-navy text-brand-navy' : 'border-transparent text-slate-500 hover:text-slate-700'}`}
                  >
                    {t.label}
                  </button>
                ))}
              </div>
            </div>

            <div className="p-4">
              {tabLoading ? (
                <div className="flex items-center justify-center py-12">
                  <Loader2 className="h-5 w-5 animate-spin text-brand-navy" />
                </div>
              ) : tab === 'text' ? (
                <div className="space-y-4">
                  {pages.length === 0 ? (
                    <p className="text-sm text-slate-400 text-center py-8">No text extracted.</p>
                  ) : pages.map((p) => (
                    <div key={p.page_number} className="border border-slate-100 rounded-lg p-4">
                      <div className="flex items-center justify-between mb-2">
                        <span className="text-xs font-semibold text-slate-500">Page {p.page_number}</span>
                        <span className="text-xs text-slate-400">{(p.confidence * 100).toFixed(1)}% confidence</span>
                      </div>
                      <p className="text-sm text-slate-700 whitespace-pre-wrap leading-relaxed">{p.raw_text}</p>
                    </div>
                  ))}
                </div>
              ) : tab === 'clauses' ? (
                <div className="space-y-3">
                  {clauses.length === 0 ? (
                    <p className="text-sm text-slate-400 text-center py-8">No clauses extracted.</p>
                  ) : clauses.map((c, i) => (
                    <div key={i} className="border border-slate-100 rounded-lg p-4">
                      <div className="flex items-center gap-2 mb-2">
                        <FileText className="h-3.5 w-3.5 text-slate-400" />
                        <span className="text-xs font-semibold text-slate-700 capitalize">{c.clause_type.replace('_', ' ')}</span>
                        <RiskBadge level={c.risk_level} />
                        {c.page_number && <span className="text-xs text-slate-400 ml-auto">p.{c.page_number}</span>}
                      </div>
                      <p className="text-sm text-slate-600 leading-relaxed">{c.clause_text}</p>
                      {c.risk_notes && <p className="mt-2 text-xs text-slate-400 italic">{c.risk_notes}</p>}
                    </div>
                  ))}
                </div>
              ) : (
                <div className="overflow-x-auto">
                  {entities.length === 0 ? (
                    <p className="text-sm text-slate-400 text-center py-8">No entities extracted.</p>
                  ) : (
                    <table className="w-full text-sm">
                      <thead>
                        <tr className="border-b border-slate-100 bg-slate-50">
                          {['Type', 'Value', 'Normalized', 'Confidence'].map((h) => (
                            <th key={h} className="px-4 py-2 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide">{h}</th>
                          ))}
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-slate-100">
                        {entities.map((en, i) => (
                          <tr key={i} className="hover:bg-slate-50">
                            <td className="px-4 py-2.5 text-slate-600 capitalize text-xs">{en.entity_type.replace('_', ' ')}</td>
                            <td className="px-4 py-2.5 font-medium text-slate-900 text-xs">{en.value}</td>
                            <td className="px-4 py-2.5 text-slate-500 text-xs">{en.normalized ?? '—'}</td>
                            <td className="px-4 py-2.5 text-slate-500 text-xs">
                              {en.confidence != null ? `${(en.confidence * 100).toFixed(0)}%` : '—'}
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              )}
            </div>
          </Card>
        )}

        {job?.status === 'failed' && (
          <div className="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">
            Processing failed: {job.error_msg ?? 'Unknown error'}
          </div>
        )}
      </div>
    </>
  );
}
