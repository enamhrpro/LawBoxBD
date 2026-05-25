'use client';

import { useEffect, useState, useCallback } from 'react';
import { useRouter } from 'next/navigation';
import {
  RefreshCw, Building2, TrendingUp, AlertTriangle,
  CheckCircle2, XCircle, Activity, Wallet, Clock,
} from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Card, CardHeader, CardBody } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { PlanBadge, ChamberStatusBadge } from '@/components/ui/badge';
import { chambers as chambersApi, billing as billingApi } from '@/lib/api';
import { formatDate } from '@/lib/utils';
import { useAuth } from '@/hooks/use-auth';
import type { Chamber, InvoiceStats, Plan } from '@/types';

interface ServiceHealth {
  name: string;
  ok: boolean;
  ms: number;
}

function fmt(n: number) {
  return '৳' + n.toLocaleString('en-BD', { minimumFractionDigits: 0, maximumFractionDigits: 0 });
}

function StatCard({
  label, value, sub, icon: Icon, color,
}: {
  label: string; value: string | number; sub?: string;
  icon: React.ComponentType<{ className?: string }>; color: string;
}) {
  return (
    <div className="bg-white rounded-xl border border-slate-200 p-5 flex items-start gap-4">
      <div className={`flex h-10 w-10 items-center justify-center rounded-lg flex-shrink-0 ${color}`}>
        <Icon className="h-5 w-5" />
      </div>
      <div className="min-w-0">
        <p className="text-xs font-medium text-slate-500 uppercase tracking-wide">{label}</p>
        <p className="text-2xl font-bold text-slate-900 mt-0.5">{value}</p>
        {sub && <p className="text-xs text-slate-400 mt-0.5">{sub}</p>}
      </div>
    </div>
  );
}

function BarRow({ label, count, total, color }: { label: string; count: number; total: number; color: string }) {
  const pct = total > 0 ? Math.round((count / total) * 100) : 0;
  return (
    <div className="space-y-1">
      <div className="flex justify-between text-xs">
        <span className="text-slate-600 font-medium">{label}</span>
        <span className="text-slate-400">{count} ({pct}%)</span>
      </div>
      <div className="h-2 rounded-full bg-slate-100">
        <div className={`h-2 rounded-full transition-all ${color}`} style={{ width: `${pct}%` }} />
      </div>
    </div>
  );
}

export default function OwnerPage() {
  const { hasRole } = useAuth();
  const router = useRouter();

  const [chambers, setChambers] = useState<Chamber[]>([]);
  const [stats, setStats] = useState<InvoiceStats | null>(null);
  const [health, setHealth] = useState<ServiceHealth[]>([]);
  const [loading, setLoading] = useState(true);
  const [healthLoading, setHealthLoading] = useState(true);
  const [lastRefresh, setLastRefresh] = useState(new Date());

  useEffect(() => {
    if (!hasRole('masteradmin')) { router.replace('/dashboard'); }
  }, [hasRole, router]);

  const loadData = useCallback(async () => {
    setLoading(true);
    try {
      const [chRes, stRes] = await Promise.allSettled([
        chambersApi.list({ limit: 500 }),
        billingApi.stats(),
      ]);
      if (chRes.status === 'fulfilled') setChambers(chRes.value.data ?? []);
      if (stRes.status === 'fulfilled') setStats(stRes.value ?? null);
    } finally {
      setLoading(false);
    }
  }, []);

  const loadHealth = useCallback(async () => {
    setHealthLoading(true);
    try {
      const res = await fetch('/internal/health', { cache: 'no-store' });
      if (res.ok) setHealth(await res.json());
    } finally {
      setHealthLoading(false);
    }
  }, []);

  useEffect(() => { loadData(); loadHealth(); }, [loadData, loadHealth]);

  function refresh() {
    setLastRefresh(new Date());
    loadData();
    loadHealth();
  }

  // ── Derived metrics ──────────────────────────────────────────────────────────
  const total = chambers.length;
  const byStatus = {
    active:    chambers.filter((c) => c.status === 'active').length,
    suspended: chambers.filter((c) => c.status === 'suspended').length,
    expired:   chambers.filter((c) => c.status === 'expired').length,
  };
  const byPlan: Record<Plan, number> = {
    starter:    chambers.filter((c) => c.plan === 'starter').length,
    pro:        chambers.filter((c) => c.plan === 'pro').length,
    enterprise: chambers.filter((c) => c.plan === 'enterprise').length,
  };
  const allHealthy = health.length > 0 && health.every((s) => s.ok);
  const unhealthy  = health.filter((s) => !s.ok).length;
  const collectionRate = stats && stats.total_billed > 0
    ? Math.round((stats.total_paid / stats.total_billed) * 100) : 0;

  const recent = [...chambers].sort(
    (a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime(),
  ).slice(0, 10);

  return (
    <>
      <Header
        title="Platform Overview"
        onMenuClick={() => {}}
        actions={
          <div className="flex items-center gap-3">
            <span className="text-xs text-slate-400 hidden sm:block">
              Refreshed {lastRefresh.toLocaleTimeString()}
            </span>
            <Button size="sm" variant="outline" onClick={refresh}>
              <RefreshCw className="h-3.5 w-3.5" />
              Refresh
            </Button>
          </div>
        }
      />

      <div className="flex-1 p-4 lg:p-6 space-y-6">

        {/* ── Stats Row ──────────────────────────────────────────────────────── */}
        <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
          <StatCard
            label="Total Chambers"
            value={loading ? '…' : total}
            sub={loading ? '' : `${byStatus.active} active · ${byStatus.suspended} suspended`}
            icon={Building2}
            color="bg-blue-50 text-blue-600"
          />
          <StatCard
            label="Services"
            value={healthLoading ? '…' : allHealthy ? 'All OK' : `${unhealthy} down`}
            sub={health.length > 0 ? `${health.filter(s => s.ok).length}/${health.length} healthy` : 'checking…'}
            icon={Activity}
            color={allHealthy ? 'bg-emerald-50 text-emerald-600' : 'bg-red-50 text-red-600'}
          />
          <StatCard
            label="Total Revenue"
            value={stats ? fmt(stats.total_billed) : '…'}
            sub={stats ? `${collectionRate}% collected` : ''}
            icon={TrendingUp}
            color="bg-violet-50 text-violet-600"
          />
          <StatCard
            label="Outstanding"
            value={stats ? fmt(stats.total_due) : '…'}
            sub={stats ? `${stats.overdue_count} overdue · ${stats.pending_count} pending` : ''}
            icon={stats?.total_due === 0 ? Wallet : AlertTriangle}
            color={stats?.total_due === 0 ? 'bg-emerald-50 text-emerald-600' : 'bg-amber-50 text-amber-600'}
          />
        </div>

        {/* ── Middle Section ──────────────────────────────────────────────── */}
        <div className="grid lg:grid-cols-3 gap-6">

          {/* Plan Distribution */}
          <Card>
            <CardHeader>
              <h2 className="text-sm font-semibold text-slate-900">Plan Distribution</h2>
            </CardHeader>
            <CardBody className="space-y-4">
              {loading ? (
                Array.from({ length: 3 }).map((_, i) => (
                  <div key={i} className="space-y-1">
                    <div className="h-3 w-24 rounded bg-slate-100 animate-pulse" />
                    <div className="h-2 rounded-full bg-slate-100 animate-pulse" />
                  </div>
                ))
              ) : (
                <>
                  <BarRow label="Starter"    count={byPlan.starter}    total={total} color="bg-slate-400" />
                  <BarRow label="Pro"         count={byPlan.pro}         total={total} color="bg-blue-500" />
                  <BarRow label="Enterprise"  count={byPlan.enterprise}  total={total} color="bg-violet-500" />
                  <div className="pt-2 border-t border-slate-100">
                    <BarRow label="Active"    count={byStatus.active}    total={total} color="bg-emerald-500" />
                    <div className="mt-3" />
                    <BarRow label="Suspended" count={byStatus.suspended} total={total} color="bg-amber-400" />
                    <div className="mt-3" />
                    <BarRow label="Expired"   count={byStatus.expired}   total={total} color="bg-red-400" />
                  </div>
                </>
              )}
            </CardBody>
          </Card>

          {/* Revenue Breakdown */}
          <Card>
            <CardHeader>
              <h2 className="text-sm font-semibold text-slate-900">Revenue Breakdown</h2>
            </CardHeader>
            <CardBody>
              {!stats ? (
                <div className="space-y-3">
                  {Array.from({ length: 4 }).map((_, i) => (
                    <div key={i} className="h-10 rounded bg-slate-100 animate-pulse" />
                  ))}
                </div>
              ) : (
                <div className="space-y-4">
                  <div className="flex justify-between items-center py-2 border-b border-slate-100">
                    <span className="text-sm text-slate-600">Total Billed</span>
                    <span className="text-sm font-semibold text-slate-900">{fmt(stats.total_billed)}</span>
                  </div>
                  <div className="flex justify-between items-center py-2 border-b border-slate-100">
                    <span className="text-sm text-slate-600">Collected</span>
                    <span className="text-sm font-semibold text-emerald-700">{fmt(stats.total_paid)}</span>
                  </div>
                  <div className="flex justify-between items-center py-2 border-b border-slate-100">
                    <span className="text-sm text-slate-600">Outstanding</span>
                    <span className="text-sm font-semibold text-amber-700">{fmt(stats.total_due)}</span>
                  </div>
                  <div className="flex justify-between items-center py-2 border-b border-slate-100">
                    <span className="text-sm text-slate-600">Overdue invoices</span>
                    <span className={`text-sm font-semibold ${stats.overdue_count > 0 ? 'text-red-600' : 'text-slate-900'}`}>
                      {stats.overdue_count}
                    </span>
                  </div>
                  <div className="flex justify-between items-center py-2">
                    <span className="text-sm text-slate-600">Pending invoices</span>
                    <span className="text-sm font-semibold text-slate-900">{stats.pending_count}</span>
                  </div>
                  {/* Collection rate bar */}
                  <div className="space-y-1 pt-2">
                    <div className="flex justify-between text-xs">
                      <span className="text-slate-500">Collection rate</span>
                      <span className="font-semibold text-slate-700">{collectionRate}%</span>
                    </div>
                    <div className="h-2.5 rounded-full bg-slate-100">
                      <div
                        className={`h-2.5 rounded-full ${collectionRate >= 80 ? 'bg-emerald-500' : collectionRate >= 50 ? 'bg-amber-400' : 'bg-red-400'}`}
                        style={{ width: `${collectionRate}%` }}
                      />
                    </div>
                  </div>
                </div>
              )}
            </CardBody>
          </Card>

          {/* Service Health */}
          <Card>
            <CardHeader>
              <div className="flex items-center justify-between">
                <h2 className="text-sm font-semibold text-slate-900">Service Health</h2>
                {!healthLoading && (
                  <span className={`text-xs font-medium px-2 py-0.5 rounded-full ${allHealthy ? 'bg-emerald-50 text-emerald-700' : 'bg-red-50 text-red-700'}`}>
                    {allHealthy ? 'All systems go' : `${unhealthy} issue${unhealthy > 1 ? 's' : ''}`}
                  </span>
                )}
              </div>
            </CardHeader>
            <CardBody>
              {healthLoading ? (
                <ul className="space-y-3">
                  {Array.from({ length: 7 }).map((_, i) => (
                    <li key={i} className="flex items-center gap-3">
                      <div className="h-2.5 w-2.5 rounded-full bg-slate-100 animate-pulse" />
                      <div className="h-3 flex-1 rounded bg-slate-100 animate-pulse" />
                      <div className="h-3 w-10 rounded bg-slate-100 animate-pulse" />
                    </li>
                  ))}
                </ul>
              ) : (
                <ul className="space-y-3">
                  {health.map((svc) => (
                    <li key={svc.name} className="flex items-center gap-3">
                      {svc.ok
                        ? <CheckCircle2 className="h-4 w-4 text-emerald-500 flex-shrink-0" />
                        : <XCircle     className="h-4 w-4 text-red-500 flex-shrink-0" />
                      }
                      <span className="flex-1 text-sm text-slate-700">{svc.name}</span>
                      <span className="flex items-center gap-1 text-xs text-slate-400 tabular-nums">
                        <Clock className="h-3 w-3" />
                        {svc.ms}ms
                      </span>
                    </li>
                  ))}
                </ul>
              )}
            </CardBody>
          </Card>
        </div>

        {/* ── Recent Chambers Table ──────────────────────────────────────────── */}
        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold text-slate-900 flex items-center gap-2">
              <Building2 className="h-4 w-4 text-slate-400" />
              Recent Chambers ({loading ? '…' : recent.length})
            </h2>
          </CardHeader>
          <CardBody className="p-0">
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-slate-100 bg-slate-50">
                    {['Name', 'Slug', 'Plan', 'Status', 'Admin', 'Paid Until', 'Joined'].map((h) => (
                      <th key={h} className="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide whitespace-nowrap first:pl-6 last:pr-6">
                        {h}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                  {loading ? (
                    Array.from({ length: 5 }).map((_, i) => (
                      <tr key={i}>
                        {Array.from({ length: 7 }).map((_, j) => (
                          <td key={j} className="px-4 py-3 first:pl-6 last:pr-6">
                            <div className="h-3 rounded bg-slate-100 animate-pulse" />
                          </td>
                        ))}
                      </tr>
                    ))
                  ) : recent.length === 0 ? (
                    <tr>
                      <td colSpan={7} className="px-6 py-10 text-center text-sm text-slate-400">
                        No chambers yet.
                      </td>
                    </tr>
                  ) : (
                    recent.map((ch) => (
                      <tr key={ch.id} className="hover:bg-slate-50 transition-colors">
                        <td className="px-4 py-3 pl-6 font-medium text-slate-900">{ch.name}</td>
                        <td className="px-4 py-3 font-mono text-xs text-slate-500">{ch.slug}</td>
                        <td className="px-4 py-3"><PlanBadge plan={ch.plan} /></td>
                        <td className="px-4 py-3"><ChamberStatusBadge status={ch.status} /></td>
                        <td className="px-4 py-3 text-xs text-slate-500 max-w-[180px] truncate">{ch.admin_email}</td>
                        <td className="px-4 py-3 text-xs text-slate-500">{formatDate(ch.paid_until)}</td>
                        <td className="px-4 py-3 pr-6 text-xs text-slate-500">{formatDate(ch.created_at)}</td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </CardBody>
        </Card>

      </div>
    </>
  );
}
