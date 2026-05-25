'use client';

import { useState } from 'react';
import { Search, Bookmark, BookmarkCheck, Filter, Loader2, Scale, FileText } from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { legalSearch } from '@/lib/api';
import type { RAGChunk, SavedSearch } from '@/lib/api';

function ScoreBadge({ score }: { score: number }) {
  const pct = Math.round(score * 100);
  const color = pct >= 80 ? 'bg-green-50 text-green-700' : pct >= 60 ? 'bg-yellow-50 text-yellow-700' : 'bg-slate-100 text-slate-600';
  return <span className={`inline-flex rounded-full px-2 py-0.5 text-xs font-semibold ${color}`}>{pct}%</span>;
}

export default function LegalSearchPage() {
  const [query, setQuery] = useState('');
  const [mode, setMode] = useState<'hybrid' | 'semantic'>('hybrid');
  const [language, setLanguage] = useState('');
  const [docType, setDocType] = useState('');
  const [topK, setTopK] = useState('10');
  const [results, setResults] = useState<RAGChunk[]>([]);
  const [searchInfo, setSearchInfo] = useState<{ total: number; latency_ms: number; model: string } | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [saved, setSaved] = useState<SavedSearch[]>([]);
  const [savingId, setSavingId] = useState<string | null>(null);
  const [showSaved, setShowSaved] = useState(false);

  async function handleSearch(e?: React.FormEvent) {
    e?.preventDefault();
    if (!query.trim()) return;
    setLoading(true);
    setError('');
    try {
      const res = await legalSearch.semantic({
        query,
        language: language || undefined,
        top_k: parseInt(topK, 10),
        filters: docType ? { document_type: docType } : undefined,
      });
      setResults(res.chunks);
      setSearchInfo({ total: res.total_found, latency_ms: res.latency_ms, model: res.model_used });
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Search failed');
      setResults([]);
    } finally {
      setLoading(false);
    }
  }

  async function handleSave() {
    if (!query.trim()) return;
    setSavingId('saving');
    try {
      const s = await legalSearch.saveSearch({ name: query.slice(0, 60), query_text: query, query_type: mode });
      setSaved((prev) => [s, ...prev]);
    } catch {
      // ignore
    } finally {
      setSavingId(null);
    }
  }

  async function loadSaved() {
    setShowSaved(true);
    try {
      const res = await legalSearch.savedSearches();
      setSaved(res.saved_searches);
    } catch {
      setSaved([]);
    }
  }

  return (
    <>
      <Header title="Legal Search" />

      <div className="flex-1 p-4 lg:p-6 space-y-4">
        {/* Search bar */}
        <Card>
          <form onSubmit={handleSearch} className="p-4 space-y-3">
            <div className="flex gap-2">
              <div className="flex-1 relative">
                <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-slate-400" />
                <input
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder="Search Bangladesh legal corpus — statutes, case law, regulations..."
                  className="w-full pl-9 pr-4 py-2.5 rounded-lg border border-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-brand-navy/20"
                />
              </div>
              <Button type="submit" loading={loading}>Search</Button>
              <Button type="button" variant="outline" onClick={handleSave} loading={savingId === 'saving'} title="Save search">
                <Bookmark className="h-4 w-4" />
              </Button>
              <Button type="button" variant="ghost" onClick={loadSaved} title="Saved searches">
                <BookmarkCheck className="h-4 w-4" />
              </Button>
            </div>

            {/* Filters */}
            <div className="flex flex-wrap gap-2 items-center">
              <Filter className="h-3.5 w-3.5 text-slate-400" />
              <div className="flex gap-1 rounded-lg border border-slate-200 p-0.5">
                {(['hybrid', 'semantic'] as const).map((m) => (
                  <button
                    key={m}
                    type="button"
                    onClick={() => setMode(m)}
                    className={`px-3 py-1 rounded text-xs font-medium transition-colors ${mode === m ? 'bg-brand-navy text-white' : 'text-slate-500 hover:text-slate-700'}`}
                  >
                    {m === 'hybrid' ? 'Hybrid (BM25 + Semantic)' : 'Semantic only'}
                  </button>
                ))}
              </div>
              <Select value={docType} onChange={(e) => setDocType(e.target.value)} className="text-xs">
                <option value="">All types</option>
                <option value="statute">Statute</option>
                <option value="case_law">Case Law</option>
                <option value="regulation">Regulation</option>
              </Select>
              <Select value={language} onChange={(e) => setLanguage(e.target.value)} className="text-xs">
                <option value="">All languages</option>
                <option value="en">English</option>
                <option value="bn">Bengali</option>
              </Select>
              <Select value={topK} onChange={(e) => setTopK(e.target.value)} className="text-xs">
                <option value="5">Top 5</option>
                <option value="10">Top 10</option>
                <option value="20">Top 20</option>
              </Select>
            </div>
          </form>
        </Card>

        {/* Saved searches panel */}
        {showSaved && saved.length > 0 && (
          <Card>
            <div className="p-4">
              <div className="flex items-center justify-between mb-3">
                <h3 className="text-sm font-semibold text-slate-700">Saved Searches</h3>
                <button onClick={() => setShowSaved(false)} className="text-xs text-slate-400 hover:text-slate-600">Hide</button>
              </div>
              <div className="space-y-1">
                {saved.map((s) => (
                  <button
                    key={s.id}
                    onClick={() => { setQuery(s.query_text); setShowSaved(false); }}
                    className="w-full text-left px-3 py-2 rounded text-sm text-slate-600 hover:bg-slate-50 flex items-center justify-between"
                  >
                    <span className="truncate">{s.name}</span>
                    <span className="text-xs text-slate-400 ml-2 flex-shrink-0">{s.query_type}</span>
                  </button>
                ))}
              </div>
            </div>
          </Card>
        )}

        {/* Error */}
        {error && (
          <div className="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">{error}</div>
        )}

        {/* Results */}
        {searchInfo && (
          <p className="text-xs text-slate-400">
            {searchInfo.total} results &middot; {searchInfo.latency_ms}ms &middot; model: {searchInfo.model}
          </p>
        )}

        {loading ? (
          <div className="flex items-center justify-center py-16">
            <Loader2 className="h-6 w-6 animate-spin text-brand-navy" />
          </div>
        ) : results.length > 0 ? (
          <div className="space-y-3">
            {results.map((chunk) => (
              <Card key={chunk.chunk_id}>
                <div className="p-4">
                  <div className="flex items-start gap-3">
                    <Scale className="h-4 w-4 text-brand-navy flex-shrink-0 mt-0.5" />
                    <div className="flex-1 min-w-0">
                      <div className="flex items-center gap-2 mb-1">
                        <p className="font-medium text-slate-900 text-sm truncate">{chunk.metadata.document_title}</p>
                        <ScoreBadge score={chunk.score} />
                        <span className="text-xs text-slate-400">#{chunk.rank}</span>
                      </div>
                      {(chunk.metadata.law_name || chunk.metadata.section_no) && (
                        <p className="text-xs text-slate-500 mb-2">
                          {chunk.metadata.law_name}{chunk.metadata.section_no ? ` § ${chunk.metadata.section_no}` : ''}
                          {chunk.metadata.court ? ` · ${chunk.metadata.court}` : ''}
                          {chunk.metadata.issue_date ? ` · ${chunk.metadata.issue_date}` : ''}
                        </p>
                      )}
                      <p className="text-sm text-slate-600 leading-relaxed line-clamp-4">{chunk.content}</p>
                      <div className="flex gap-2 mt-2">
                        <span className="inline-flex rounded-full px-2 py-0.5 text-xs bg-slate-100 text-slate-500 uppercase">{chunk.metadata.language}</span>
                        {chunk.metadata.jurisdiction && (
                          <span className="inline-flex rounded-full px-2 py-0.5 text-xs bg-blue-50 text-blue-600">{chunk.metadata.jurisdiction}</span>
                        )}
                      </div>
                    </div>
                  </div>
                </div>
              </Card>
            ))}
          </div>
        ) : !loading && query && searchInfo !== null ? (
          <Card>
            <div className="py-16 text-center">
              <FileText className="mx-auto h-8 w-8 text-slate-300 mb-3" />
              <p className="text-slate-400 text-sm">No results found for your query.</p>
            </div>
          </Card>
        ) : null}
      </div>
    </>
  );
}
