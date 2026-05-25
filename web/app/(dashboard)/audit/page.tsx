'use client';

import { useEffect, useState, useCallback } from 'react';
import { ShieldCheck, AlertTriangle, ChevronLeft, ChevronRight, CheckCircle, XCircle } from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Card } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { audit } from '@/lib/api';
import type { AuditEntry, SecurityEvent } from '@/lib/api';
import { formatDate } from '@/lib/utils';

const PAGE_SIZE = 20;

type MainTab = 'log' | 'security';

function StatusBadge({ status, code }: { status: string; code?: number }) {
  const ok = status === 'success' || (code != null && code < 400);
  return (
    <span className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium ${ok ? 'bg-green-50 text-green-700' : 'bg-red-50 text-red-700'}`}>
      {ok ? <CheckCircle className="h-3 w-3" /> : <XCircle className="h-3 w-3" />}
      {status}{code ? ` (${code})` : ''}
    </span>
  );
}

function SeverityBadge({ severity }: { severity: string }) {
  const map: Record<string, string> = {
    critical: 'bg-red-100 text-red-800',
    high: 'bg-orange-50 text-orange-700',
    medium: 'bg-yellow-50 text-yellow-700',
    low: 'bg-slate-100 text-slate-600',
  };
  return <span className={`inline-flex rounded-full px-2 py-0.5 text-xs font-semibold capitalize ${map[severity] ?? 'bg-slate-100 text-slate-600'}`}>{severity}</span>;
}

export default function AuditPage() {
  const [tab, setTab] = useState<MainTab>('log');

  // Log state
  const [entries, setEntries] = useState<AuditEntry[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(false);
  const [action, setAction] = useState('');
  const [service, setService] = useState('');
  const [statusFilter, setStatusFilter] = useState('');

  // Security state
  const [secEvents, setSecEvents] = useState<SecurityEvent[]>([]);
  const [secLoading, setSecLoading] = useState(false);
  const [severityFilter, setSeverityFilter] = useState('');

  const loadLog = useCallback(async () => {
    setLoading(true);
    try {
      const res = await audit.query({
        action: action || undefined,
        service: service || undefined,
        status: statusFilter || undefined,
        page,
        page_size: PAGE_SIZE,
      });
      setEntries(res.entries);
      setTotal(res.total);
    } catch {
      setEntries([]);
    } finally {
      setLoading(false);
    }
  }, [action, service, statusFilter, page]);

  const loadSecurity = useCallback(async () => {
    setSecLoading(true);
    try {
      const res = await audit.securityEvents({ severity: severityFilter || undefined });
      setSecEvents(res.events);
    } catch {
      setSecEvents([]);
    } finally {
      setSecLoading(false);
    }
  }, [severityFilter]);

  useEffect(() => { if (tab === 'log') loadLog(); }, [tab, loadLog]);
  useEffect(() => { if (tab === 'security') loadSecurity(); }, [tab, loadSecurity]);
  useEffect(() => { setPage(1); }, [action, service, statusFilter]);

  const totalPages = Math.ceil(total / PAGE_SIZE);

  return (
    <>
      <Header title="Audit Log" />

      <div className="flex-1 p-4 lg:p-6 space-y-4">
        {/* Tabs */}
        <div className="flex gap-1 rounded-lg border border-slate-200 p-0.5 w-fit">
          {([['log', 'Audit Log'], ['security', 'Security Events']] as [MainTab, string][]).map(([id, label]) => (
            <button
              key={id}
              onClick={() => setTab(id)}
              className={`px-4 py-1.5 rounded text-sm font-medium transition-colors ${tab === id ? 'bg-brand-navy text-white' : 'text-slate-500 hover:text-slate-700'}`}
            >
              {label}
            </button>
          ))}
        </div>

        {tab === 'log' ? (
          <>
            {/* Filters */}
            <Card>
              <div className="p-4 flex flex-wrap gap-3">
                <Input
                  placeholder="Filter by action..."
                  value={action}
                  onChange={(e) => setAction(e.target.value)}
                  className="max-w-[180px]"
                />
                <Input
                  placeholder="Filter by service..."
                  value={service}
                  onChange={(e) => setService(e.target.value)}
                  className="max-w-[180px]"
                />
                <Select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)}>
                  <option value="">All statuses</option>
                  <option value="success">Success</option>
                  <option value="failure">Failure</option>
                </Select>
              </div>
            </Card>

            <Card>
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b border-slate-100 bg-slate-50">
                      {['Time', 'Actor', 'Action', 'Resource', 'Service', 'Method', 'Status'].map((h) => (
                        <th key={h} className="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide whitespace-nowrap first:pl-6">
                          {h}
                        </th>
                      ))}
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100">
                    {loading ? (
                      Array.from({ length: 8 }).map((_, i) => (
                        <tr key={i}>
                          {Array.from({ length: 7 }).map((_, j) => (
                            <td key={j} className="px-4 py-3 first:pl-6">
                              <div className="h-3 rounded bg-slate-100 animate-pulse" />
                            </td>
                          ))}
                        </tr>
                      ))
                    ) : entries.length === 0 ? (
                      <tr>
                        <td colSpan={7} className="px-6 py-16 text-center">
                          <ShieldCheck className="mx-auto h-8 w-8 text-slate-300 mb-3" />
                          <p className="text-slate-400 text-sm">No audit entries found.</p>
                        </td>
                      </tr>
                    ) : (
                      entries.map((entry) => (
                        <tr key={entry.id} className="hover:bg-slate-50 transition-colors">
                          <td className="px-4 py-2.5 pl-6 text-xs text-slate-500 whitespace-nowrap">{formatDate(entry.created_at)}</td>
                          <td className="px-4 py-2.5 text-xs">
                            <p className="font-medium text-slate-900 truncate max-w-[120px]">{entry.actor_email ?? entry.actor_id ?? '—'}</p>
                            {entry.actor_role && <p className="text-slate-400 capitalize">{entry.actor_role}</p>}
                          </td>
                          <td className="px-4 py-2.5 text-xs font-mono text-slate-700">{entry.action}</td>
                          <td className="px-4 py-2.5 text-xs text-slate-500">
                            {entry.resource_type && <p className="capitalize">{entry.resource_type}</p>}
                            {entry.resource_id && <p className="text-slate-400 truncate max-w-[100px]">{entry.resource_id}</p>}
                          </td>
                          <td className="px-4 py-2.5 text-xs text-slate-500">{entry.service}</td>
                          <td className="px-4 py-2.5 text-xs font-mono text-slate-500">{entry.method ?? '—'}</td>
                          <td className="px-4 py-2.5">
                            <StatusBadge status={entry.status} code={entry.status_code} />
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
                    <button
                      onClick={() => setPage((p) => p - 1)}
                      disabled={page === 1}
                      className="p-1.5 rounded border border-slate-200 text-slate-500 hover:bg-slate-50 disabled:opacity-40 disabled:cursor-not-allowed"
                    >
                      <ChevronLeft className="h-4 w-4" />
                    </button>
                    <button
                      onClick={() => setPage((p) => p + 1)}
                      disabled={page >= totalPages}
                      className="p-1.5 rounded border border-slate-200 text-slate-500 hover:bg-slate-50 disabled:opacity-40 disabled:cursor-not-allowed"
                    >
                      <ChevronRight className="h-4 w-4" />
                    </button>
                  </div>
                </div>
              )}
            </Card>
          </>
        ) : (
          <>
            {/* Security events */}
            <Card>
              <div className="p-4 flex gap-3">
                <Select value={severityFilter} onChange={(e) => setSeverityFilter(e.target.value)}>
                  <option value="">All severities</option>
                  <option value="critical">Critical</option>
                  <option value="high">High</option>
                  <option value="medium">Medium</option>
                  <option value="low">Low</option>
                </Select>
              </div>
            </Card>

            {secLoading ? (
              <Card>
                <div className="p-6 space-y-3">
                  {Array.from({ length: 4 }).map((_, i) => (
                    <div key={i} className="h-16 rounded-lg bg-slate-100 animate-pulse" />
                  ))}
                </div>
              </Card>
            ) : secEvents.length === 0 ? (
              <Card>
                <div className="py-16 text-center">
                  <ShieldCheck className="mx-auto h-8 w-8 text-slate-300 mb-3" />
                  <p className="text-slate-400 text-sm">No security events.</p>
                </div>
              </Card>
            ) : (
              <div className="space-y-2">
                {secEvents.map((ev) => (
                  <Card key={ev.id}>
                    <div className="p-4 flex items-start gap-3">
                      <AlertTriangle className={`h-4 w-4 flex-shrink-0 mt-0.5 ${ev.severity === 'critical' ? 'text-red-600' : ev.severity === 'high' ? 'text-orange-500' : 'text-yellow-500'}`} />
                      <div className="flex-1 min-w-0">
                        <div className="flex items-center gap-2 flex-wrap mb-1">
                          <p className="text-sm font-medium text-slate-900 capitalize">{ev.event_class.replace('_', ' ')}</p>
                          <SeverityBadge severity={ev.severity} />
                          {ev.is_resolved && (
                            <span className="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs bg-green-50 text-green-700">
                              <CheckCircle className="h-3 w-3" /> Resolved
                            </span>
                          )}
                        </div>
                        <p className="text-xs text-slate-600 leading-relaxed">{ev.description}</p>
                        <div className="flex gap-3 mt-1 text-xs text-slate-400">
                          {ev.actor_id && <span>Actor: {ev.actor_id}</span>}
                          <span>{formatDate(ev.created_at)}</span>
                        </div>
                      </div>
                    </div>
                  </Card>
                ))}
              </div>
            )}
          </>
        )}
      </div>
    </>
  );
}
