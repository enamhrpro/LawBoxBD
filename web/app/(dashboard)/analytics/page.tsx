'use client';

import { useEffect, useState, useCallback } from 'react';
import { BarChart3, Briefcase, DollarSign, Bot, Users, ClipboardList, TrendingUp, TrendingDown } from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Card } from '@/components/ui/card';
import { Select } from '@/components/ui/select';
import { analytics } from '@/lib/api';
import type { AnalyticsDashboard, CaseAnalytics, RevenueAnalytics, AITokenAnalytics } from '@/lib/api';

function KPICard({
  icon: Icon,
  label,
  value,
  sub,
  color = 'text-brand-navy',
}: {
  icon: React.ComponentType<{ className?: string }>;
  label: string;
  value: string | number;
  sub?: string;
  color?: string;
}) {
  return (
    <Card>
      <div className="p-5">
        <div className="flex items-center gap-3 mb-3">
          <div className={`flex h-9 w-9 items-center justify-center rounded-lg bg-slate-100 ${color}`}>
            <Icon className="h-4 w-4" />
          </div>
          <p className="text-sm font-medium text-slate-600">{label}</p>
        </div>
        <p className="text-2xl font-bold text-slate-900">{value}</p>
        {sub && <p className="text-xs text-slate-400 mt-1">{sub}</p>}
      </div>
    </Card>
  );
}

function formatCurrency(n: number) {
  if (n >= 1_000_000) return `৳${(n / 1_000_000).toFixed(1)}M`;
  if (n >= 1_000) return `৳${(n / 1_000).toFixed(1)}K`;
  return `৳${n}`;
}

function formatTokens(n: number) {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(2)}M`;
  if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`;
  return String(n);
}

function BarRow({ label, value, max, colorClass }: { label: string; value: number; max: number; colorClass: string }) {
  const pct = max > 0 ? (value / max) * 100 : 0;
  return (
    <div className="flex items-center gap-3">
      <span className="text-xs text-slate-600 w-24 truncate flex-shrink-0">{label}</span>
      <div className="flex-1 h-2 rounded-full bg-slate-100 overflow-hidden">
        <div className={`h-full rounded-full ${colorClass}`} style={{ width: `${pct}%` }} />
      </div>
      <span className="text-xs font-semibold text-slate-700 w-12 text-right">{value}</span>
    </div>
  );
}

export default function AnalyticsPage() {
  const [range, setRange] = useState('30');
  const [dashboard, setDashboard] = useState<AnalyticsDashboard | null>(null);
  const [caseData, setCaseData] = useState<CaseAnalytics | null>(null);
  const [revData, setRevData] = useState<RevenueAnalytics | null>(null);
  const [tokenData, setTokenData] = useState<AITokenAnalytics[]>([]);
  const [loading, setLoading] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    const dateFrom = new Date(Date.now() - parseInt(range) * 86400000).toISOString().split('T')[0];
    const dateTo = new Date().toISOString().split('T')[0];
    try {
      const [d, c, r, t] = await Promise.allSettled([
        analytics.dashboard({ date_from: dateFrom, date_to: dateTo }),
        analytics.cases({ date_from: dateFrom, date_to: dateTo }),
        analytics.revenue({ date_from: dateFrom, date_to: dateTo }),
        analytics.aiTokens({ date_from: dateFrom, date_to: dateTo }),
      ]);
      if (d.status === 'fulfilled') setDashboard(d.value);
      if (c.status === 'fulfilled') setCaseData(c.value);
      if (r.status === 'fulfilled') setRevData(r.value);
      if (t.status === 'fulfilled') setTokenData(t.value);
    } catch {
      // ignore partial failures
    } finally {
      setLoading(false);
    }
  }, [range]);

  useEffect(() => { load(); }, [load]);

  const maxCaseType = caseData?.by_type ? Math.max(...Object.values(caseData.by_type)) : 1;
  const maxTokens = tokenData.length > 0 ? Math.max(...tokenData.map((t) => t.total_tokens)) : 1;

  const collectionRate = revData?.collection_rate != null
    ? `${(revData.collection_rate * 100).toFixed(1)}% collection rate`
    : undefined;

  return (
    <>
      <Header
        title="Analytics"
        actions={
          <Select value={range} onChange={(e) => setRange(e.target.value)}>
            <option value="7">Last 7 days</option>
            <option value="30">Last 30 days</option>
            <option value="90">Last 90 days</option>
          </Select>
        }
      />

      <div className="flex-1 p-4 lg:p-6 space-y-6">
        {loading && !dashboard ? (
          <div className="grid grid-cols-2 lg:grid-cols-3 gap-4">
            {Array.from({ length: 6 }).map((_, i) => (
              <div key={i} className="h-28 rounded-xl bg-slate-100 animate-pulse" />
            ))}
          </div>
        ) : (
          <>
            {/* KPI Cards */}
            <div className="grid grid-cols-2 lg:grid-cols-3 gap-4">
              <KPICard icon={Briefcase} label="Total Cases" value={dashboard?.total_cases ?? '—'} sub={`${dashboard?.active_cases ?? 0} active`} color="text-blue-600" />
              <KPICard icon={DollarSign} label="Total Revenue" value={revData ? formatCurrency(revData.total_invoiced) : '—'} sub={collectionRate} color="text-green-600" />
              <KPICard icon={Bot} label="AI Tokens Used" value={dashboard ? formatTokens(dashboard.ai_tokens_used) : '—'} sub={`${tokenData.length} models`} color="text-purple-600" />
              <KPICard icon={Users} label="Active Users" value={dashboard?.active_users ?? '—'} color="text-orange-600" />
              <KPICard icon={ClipboardList} label="Pending Tasks" value={dashboard?.pending_tasks ?? '—'} color="text-yellow-600" />
              <KPICard icon={BarChart3} label="Overdue Invoices" value={revData ? formatCurrency(revData.total_overdue) : '—'} sub="to collect" color="text-red-600" />
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
              {/* Case breakdown */}
              <Card>
                <div className="p-5">
                  <h2 className="font-semibold text-slate-800 mb-4 flex items-center gap-2">
                    <Briefcase className="h-4 w-4 text-blue-600" /> Cases by Type
                  </h2>
                  {caseData?.by_type && Object.keys(caseData.by_type).length > 0 ? (
                    <div className="space-y-3">
                      {Object.entries(caseData.by_type).map(([type, count]) => (
                        <BarRow key={type} label={type} value={count} max={maxCaseType} colorClass="bg-blue-500" />
                      ))}
                    </div>
                  ) : (
                    <p className="text-sm text-slate-400 text-center py-6">No case data for this period.</p>
                  )}
                  {caseData && (
                    <div className="mt-4 pt-4 border-t border-slate-100 grid grid-cols-3 gap-2 text-center">
                      <div>
                        <p className="text-lg font-bold text-slate-900">{caseData.total_cases}</p>
                        <p className="text-xs text-slate-400">Total</p>
                      </div>
                      <div>
                        <p className="text-lg font-bold text-blue-600">{caseData.active_cases}</p>
                        <p className="text-xs text-slate-400">Active</p>
                      </div>
                      <div>
                        <p className="text-lg font-bold text-green-600">{caseData.closed_cases}</p>
                        <p className="text-xs text-slate-400">Closed</p>
                      </div>
                    </div>
                  )}
                </div>
              </Card>

              {/* Revenue breakdown */}
              <Card>
                <div className="p-5">
                  <h2 className="font-semibold text-slate-800 mb-4 flex items-center gap-2">
                    <DollarSign className="h-4 w-4 text-green-600" /> Revenue Summary
                  </h2>
                  {revData ? (
                    <div className="space-y-4">
                      <div className="space-y-3">
                        <BarRow label="Invoiced" value={revData.total_invoiced} max={revData.total_invoiced} colorClass="bg-blue-400" />
                        <BarRow label="Paid" value={revData.total_paid} max={revData.total_invoiced} colorClass="bg-green-500" />
                        <BarRow label="Overdue" value={revData.total_overdue} max={revData.total_invoiced} colorClass="bg-red-400" />
                      </div>
                      <div className="mt-4 pt-4 border-t border-slate-100 grid grid-cols-3 gap-2 text-center">
                        <div>
                          <p className="text-sm font-bold text-slate-900">{formatCurrency(revData.total_invoiced)}</p>
                          <p className="text-xs text-slate-400">Invoiced</p>
                        </div>
                        <div>
                          <p className="text-sm font-bold text-green-600">{formatCurrency(revData.total_paid)}</p>
                          <p className="text-xs text-slate-400">Paid</p>
                        </div>
                        <div>
                          <p className="text-sm font-bold text-red-600">{formatCurrency(revData.total_overdue)}</p>
                          <p className="text-xs text-slate-400">Overdue</p>
                        </div>
                      </div>
                    </div>
                  ) : (
                    <p className="text-sm text-slate-400 text-center py-6">No revenue data for this period.</p>
                  )}
                </div>
              </Card>

              {/* AI Token usage */}
              <Card className="lg:col-span-2">
                <div className="p-5">
                  <h2 className="font-semibold text-slate-800 mb-4 flex items-center gap-2">
                    <Bot className="h-4 w-4 text-purple-600" /> AI Token Usage by Model
                  </h2>
                  {tokenData.length > 0 ? (
                    <div className="overflow-x-auto">
                      <table className="w-full text-sm">
                        <thead>
                          <tr className="border-b border-slate-100 bg-slate-50">
                            {['Model', 'Requests', 'Prompt Tokens', 'Completion', 'Total', 'Est. Cost'].map((h) => (
                              <th key={h} className="px-4 py-2.5 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide first:pl-0">{h}</th>
                            ))}
                          </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-100">
                          {tokenData.map((t) => (
                            <tr key={t.model} className="hover:bg-slate-50">
                              <td className="px-4 py-2.5 pl-0 font-medium text-slate-900 text-xs">{t.model}</td>
                              <td className="px-4 py-2.5 text-slate-600 text-xs">{t.request_count.toLocaleString()}</td>
                              <td className="px-4 py-2.5 text-slate-600 text-xs">{formatTokens(t.prompt_tokens)}</td>
                              <td className="px-4 py-2.5 text-slate-600 text-xs">{formatTokens(t.completion_tokens)}</td>
                              <td className="px-4 py-2.5 font-semibold text-slate-900 text-xs">{formatTokens(t.total_tokens)}</td>
                              <td className="px-4 py-2.5 text-slate-600 text-xs">
                                {t.estimated_cost_usd != null ? `$${t.estimated_cost_usd.toFixed(4)}` : '—'}
                              </td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                      <div className="mt-3 pt-3 border-t border-slate-100 space-y-2">
                        {tokenData.map((t) => (
                          <BarRow
                            key={t.model}
                            label={t.model.split('-').slice(0, 2).join('-')}
                            value={t.total_tokens}
                            max={maxTokens}
                            colorClass="bg-purple-400"
                          />
                        ))}
                      </div>
                    </div>
                  ) : (
                    <p className="text-sm text-slate-400 text-center py-6">No AI token data for this period.</p>
                  )}
                </div>
              </Card>
            </div>
          </>
        )}
      </div>
    </>
  );
}
