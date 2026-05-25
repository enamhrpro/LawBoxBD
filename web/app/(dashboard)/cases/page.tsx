'use client';

import { useEffect, useState, useCallback } from 'react';
import Link from 'next/link';
import { Plus, Search, Filter, ChevronLeft, ChevronRight } from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { Card } from '@/components/ui/card';
import { CaseStatusBadge, PriorityBadge } from '@/components/ui/badge';
import { cases as casesApi } from '@/lib/api';
import { formatDate } from '@/lib/utils';
import { useAuth } from '@/hooks/use-auth';
import type { Case, CaseStatus, CaseType, Priority } from '@/types';

const PAGE_SIZE = 15;

export default function CasesPage() {
  const { hasRole } = useAuth();
  const canCreate = hasRole('masteradmin', 'admin', 'advocate');

  const [data, setData] = useState<Case[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);

  const [search, setSearch] = useState('');
  const [status, setStatus] = useState<CaseStatus | ''>('');
  const [type, setType] = useState<CaseType | ''>('');
  const [priority, setPriority] = useState<Priority | ''>('');

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await casesApi.list({
        search: search || undefined,
        status: status || undefined,
        type: type || undefined,
        priority: priority || undefined,
        page,
        limit: PAGE_SIZE,
      });
      setData(res.data ?? []);
      setTotal(res.count ?? 0);
    } catch {
      setData([]);
    } finally {
      setLoading(false);
    }
  }, [search, status, type, priority, page]);

  useEffect(() => { load(); }, [load]);

  // Reset to page 1 when filters change
  useEffect(() => { setPage(1); }, [search, status, type, priority]);

  const totalPages = Math.ceil(total / PAGE_SIZE);

  async function deleteCase(id: string) {
    if (!confirm('Delete this case? This action cannot be undone.')) return;
    await casesApi.remove(id);
    load();
  }

  return (
    <>
      <Header
        title="Cases"
        onMenuClick={() => {}}
        actions={
          canCreate ? (
            <Link href="/cases/new">
              <Button size="sm"><Plus className="h-3.5 w-3.5" />New case</Button>
            </Link>
          ) : undefined
        }
      />

      <div className="flex-1 p-4 lg:p-6 space-y-4">
        {/* Filters */}
        <Card>
          <div className="p-4 flex flex-wrap gap-3">
            <div className="flex-1 min-w-[180px]">
              <div className="relative">
                <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-slate-400" />
                <input
                  type="search"
                  placeholder="Search cases…"
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  className="w-full rounded-lg border border-slate-200 bg-white pl-9 pr-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-brand-navy focus:border-transparent"
                />
              </div>
            </div>
            <Select value={status} onChange={(e) => setStatus(e.target.value as CaseStatus | '')}>
              <option value="">All statuses</option>
              <option value="active">Active</option>
              <option value="pending">Pending</option>
              <option value="adjourned">Adjourned</option>
              <option value="closed">Closed</option>
            </Select>
            <Select value={type} onChange={(e) => setType(e.target.value as CaseType | '')}>
              <option value="">All types</option>
              {['Civil', 'Criminal', 'Commercial', 'Family', 'Writ'].map((t) => (
                <option key={t} value={t}>{t}</option>
              ))}
            </Select>
            <Select value={priority} onChange={(e) => setPriority(e.target.value as Priority | '')}>
              <option value="">All priorities</option>
              <option value="high">High</option>
              <option value="medium">Medium</option>
              <option value="low">Low</option>
            </Select>
          </div>
        </Card>

        {/* Table */}
        <Card>
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b border-slate-100 bg-slate-50">
                  {['Case No.', 'Title', 'Type', 'Court', 'Status', 'Priority', 'Next Hearing', ''].map(
                    (h) => (
                      <th
                        key={h}
                        className="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide whitespace-nowrap first:pl-6 last:pr-6"
                      >
                        {h}
                      </th>
                    ),
                  )}
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {loading ? (
                  Array.from({ length: 6 }).map((_, i) => (
                    <tr key={i}>
                      {Array.from({ length: 8 }).map((_, j) => (
                        <td key={j} className="px-4 py-3 first:pl-6 last:pr-6">
                          <div className="h-3 w-full rounded bg-slate-100 animate-pulse" />
                        </td>
                      ))}
                    </tr>
                  ))
                ) : data.length === 0 ? (
                  <tr>
                    <td colSpan={8} className="px-6 py-12 text-center text-slate-400 text-sm">
                      No cases found.{' '}
                      {canCreate && (
                        <Link href="/cases/new" className="text-brand-navy hover:underline">
                          Open your first case →
                        </Link>
                      )}
                    </td>
                  </tr>
                ) : (
                  data.map((c) => (
                    <tr key={c.id} className="hover:bg-slate-50 transition-colors">
                      <td className="px-4 py-3 pl-6 font-mono text-xs text-slate-500 whitespace-nowrap">
                        {c.case_number}
                      </td>
                      <td className="px-4 py-3 max-w-[200px]">
                        <Link
                          href={`/cases/${c.id}`}
                          className="font-medium text-slate-900 hover:text-brand-navy hover:underline truncate block"
                        >
                          {c.title}
                        </Link>
                      </td>
                      <td className="px-4 py-3 text-slate-600 whitespace-nowrap">{c.type}</td>
                      <td className="px-4 py-3 text-slate-600 max-w-[140px] truncate">{c.court}</td>
                      <td className="px-4 py-3 whitespace-nowrap">
                        <CaseStatusBadge status={c.status} />
                      </td>
                      <td className="px-4 py-3 whitespace-nowrap">
                        <PriorityBadge priority={c.priority} />
                      </td>
                      <td className="px-4 py-3 whitespace-nowrap text-slate-500 text-xs">
                        {formatDate(c.next_hearing_date)}
                      </td>
                      <td className="px-4 py-3 pr-6 whitespace-nowrap">
                        <div className="flex gap-2">
                          <Link href={`/cases/${c.id}`}>
                            <Button variant="ghost" size="sm">View</Button>
                          </Link>
                          {hasRole('masteradmin', 'admin') && (
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={() => deleteCase(c.id)}
                              className="text-red-500 hover:text-red-700 hover:bg-red-50"
                            >
                              Delete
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

          {/* Pagination */}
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
