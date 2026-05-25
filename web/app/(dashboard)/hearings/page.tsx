'use client';

import { useEffect, useState, useCallback } from 'react';
import { Calendar, ChevronLeft, ChevronRight, Search } from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Button } from '@/components/ui/button';
import { Select } from '@/components/ui/select';
import { Card } from '@/components/ui/card';
import { HearingStatusBadge } from '@/components/ui/badge';
import { hearings as hearingsApi } from '@/lib/api';
import { formatDateTime } from '@/lib/utils';
import type { Hearing, HearingStatus } from '@/types';

const PAGE_SIZE = 15;

export default function HearingsPage() {
  const [data, setData] = useState<Hearing[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [status, setStatus] = useState<HearingStatus | ''>('');
  const [upcoming, setUpcoming] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await hearingsApi.list({
        status: status || undefined,
        upcoming: upcoming || undefined,
        page,
        limit: PAGE_SIZE,
      });
      setData(res.data);
      setTotal(res.count);
    } catch {
      setData([]);
    } finally {
      setLoading(false);
    }
  }, [status, upcoming, page]);

  useEffect(() => { load(); }, [load]);
  useEffect(() => { setPage(1); }, [status, upcoming]);

  const totalPages = Math.ceil(total / PAGE_SIZE);

  return (
    <>
      <Header title="Hearings" onMenuClick={() => {}} />

      <div className="flex-1 p-4 lg:p-6 space-y-4">
        {/* Filters */}
        <Card>
          <div className="p-4 flex flex-wrap gap-3 items-center">
            <Select value={status} onChange={(e) => setStatus(e.target.value as HearingStatus | '')}>
              <option value="">All statuses</option>
              <option value="scheduled">Scheduled</option>
              <option value="completed">Completed</option>
              <option value="adjourned">Adjourned</option>
              <option value="cancelled">Cancelled</option>
            </Select>
            <label className="flex items-center gap-2 text-sm text-slate-600 cursor-pointer select-none">
              <input
                type="checkbox"
                checked={upcoming}
                onChange={(e) => setUpcoming(e.target.checked)}
                className="rounded border-slate-300"
              />
              Upcoming only
            </label>
          </div>
        </Card>

        {/* Table */}
        <Card>
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b border-slate-100 bg-slate-50">
                  {['Title', 'Scheduled', 'Court / Room', 'Type', 'Status', 'Notes'].map((h) => (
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
                  Array.from({ length: 6 }).map((_, i) => (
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
                      <Calendar className="mx-auto h-8 w-8 text-slate-300 mb-3" />
                      <p className="text-slate-400 text-sm">No hearings found.</p>
                      <p className="text-slate-400 text-xs mt-1">
                        Hearings are scheduled from within a case.
                      </p>
                    </td>
                  </tr>
                ) : (
                  data.map((h) => (
                    <tr key={h.id} className="hover:bg-slate-50 transition-colors">
                      <td className="px-4 py-3 pl-6 font-medium text-slate-900 max-w-[200px] truncate">
                        {h.title}
                      </td>
                      <td className="px-4 py-3 whitespace-nowrap text-slate-600 text-xs">
                        {formatDateTime(h.scheduled_at)}
                      </td>
                      <td className="px-4 py-3 text-slate-600 max-w-[160px] truncate">
                        {h.court}
                        {h.room && <span className="text-slate-400"> · {h.room}</span>}
                      </td>
                      <td className="px-4 py-3 text-slate-600 whitespace-nowrap">{h.type}</td>
                      <td className="px-4 py-3 whitespace-nowrap">
                        <HearingStatusBadge status={h.status} />
                      </td>
                      <td className="px-4 py-3 pr-6 text-slate-500 max-w-[200px] truncate text-xs">
                        {h.notes ?? '—'}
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
