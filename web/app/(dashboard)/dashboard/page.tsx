'use client';

import { useEffect, useState, useCallback } from 'react';
import Link from 'next/link';
import {
  Briefcase, Calendar, Receipt, TrendingUp,
  Plus, ArrowRight,
} from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Card, CardHeader, CardBody, StatCard } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { CaseStatusBadge } from '@/components/ui/badge';
import { useAuth } from '@/hooks/use-auth';
import { useSidebar } from '@/lib/sidebar-context';
import { fetchDashboard } from '@/lib/api';
import { formatCurrency, formatDateTime } from '@/lib/utils';
import type { DashboardData } from '@/types';

export default function DashboardPage() {
  const { user, hasRole } = useAuth();
  const { open: openSidebar } = useSidebar();
  const [data, setData] = useState<DashboardData | null>(null);
  const [loading, setLoading] = useState(true);

  const canCreateCase = hasRole('masteradmin', 'admin', 'advocate');
  const canAccessBilling = hasRole('masteradmin', 'admin', 'advocate', 'accountant');

  const load = useCallback(async () => {
    try {
      const d = await fetchDashboard();
      setData(d);
    } catch {
      // silently fail — stats show zeros
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { load(); }, [load]);

  const stats = data?.stats;

  return (
    <>
      <Header
        title={`Good ${greeting()}, ${user?.name?.split(' ')[0] ?? 'there'} 👋`}
        onMenuClick={openSidebar}
        actions={
          canCreateCase ? (
            <Link href="/cases/new">
              <Button size="sm">
                <Plus className="h-3.5 w-3.5" />
                New case
              </Button>
            </Link>
          ) : undefined
        }
      />

      <div className="flex-1 p-4 lg:p-6 space-y-6">
        {/* Stat cards */}
        <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
          <StatCard
            label="Total cases"
            value={loading ? '—' : (stats?.total_cases ?? 0)}
            icon={<Briefcase className="h-5 w-5" />}
            color="blue"
          />
          <StatCard
            label="Active cases"
            value={loading ? '—' : (stats?.active_cases ?? 0)}
            icon={<TrendingUp className="h-5 w-5" />}
            color="green"
          />
          <StatCard
            label="Hearings today"
            value={loading ? '—' : (stats?.today_hearings ?? 0)}
            icon={<Calendar className="h-5 w-5" />}
            color="purple"
          />
          <StatCard
            label="Outstanding"
            value={loading ? '—' : formatCurrency(stats?.total_due ?? 0)}
            sub={`of ${formatCurrency(stats?.total_billed ?? 0)} billed`}
            icon={<Receipt className="h-5 w-5" />}
            color="amber"
          />
        </div>

        <div className="grid lg:grid-cols-2 gap-6">
          {/* Upcoming hearings */}
          <Card>
            <CardHeader>
              <div className="flex items-center justify-between">
                <h2 className="text-sm font-semibold text-slate-900">Upcoming Hearings</h2>
                <Link href="/hearings" className="text-xs text-brand-navy hover:underline flex items-center gap-1">
                  View all <ArrowRight className="h-3 w-3" />
                </Link>
              </div>
            </CardHeader>
            <CardBody className="p-0">
              {loading ? (
                <SkeletonList rows={4} />
              ) : (data?.upcoming_hearings ?? []).length === 0 ? (
                <Empty label="No upcoming hearings" />
              ) : (
                <ul className="divide-y divide-slate-100">
                  {data!.upcoming_hearings.map((h) => (
                    <li key={h.id} className="flex items-start gap-3 px-6 py-3">
                      <div className="flex-shrink-0 w-10 text-center mt-0.5">
                        <p className="text-xs text-slate-400 leading-none">
                          {new Date(h.scheduled_at).toLocaleDateString('en-BD', { month: 'short' })}
                        </p>
                        <p className="text-lg font-bold text-slate-900 leading-tight">
                          {new Date(h.scheduled_at).getDate()}
                        </p>
                      </div>
                      <div className="flex-1 min-w-0">
                        <p className="text-sm font-medium text-slate-900 truncate">{h.title}</p>
                        <p className="text-xs text-slate-500 truncate">
                          {h.court} · {formatDateTime(h.scheduled_at)}
                        </p>
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </CardBody>
          </Card>

          {/* Recent cases */}
          <Card>
            <CardHeader>
              <div className="flex items-center justify-between">
                <h2 className="text-sm font-semibold text-slate-900">Recent Cases</h2>
                <Link href="/cases" className="text-xs text-brand-navy hover:underline flex items-center gap-1">
                  View all <ArrowRight className="h-3 w-3" />
                </Link>
              </div>
            </CardHeader>
            <CardBody className="p-0">
              {loading ? (
                <SkeletonList rows={4} />
              ) : (data?.recent_cases ?? []).length === 0 ? (
                <Empty label="No cases yet">
                  {canCreateCase && (
                    <Link href="/cases/new">
                      <Button size="sm" className="mt-2">
                        <Plus className="h-3.5 w-3.5" /> Open a case
                      </Button>
                    </Link>
                  )}
                </Empty>
              ) : (
                <ul className="divide-y divide-slate-100">
                  {data!.recent_cases.map((c) => (
                    <li key={c.id}>
                      <Link
                        href={`/cases/${c.id}`}
                        className="flex items-center gap-3 px-6 py-3 hover:bg-slate-50 transition-colors"
                      >
                        <div className="flex-1 min-w-0">
                          <p className="text-sm font-medium text-slate-900 truncate">{c.title}</p>
                          <p className="text-xs text-slate-500">{c.case_number} · {c.court}</p>
                        </div>
                        <CaseStatusBadge status={c.status} />
                      </Link>
                    </li>
                  ))}
                </ul>
              )}
            </CardBody>
          </Card>
        </div>

        {/* Quick actions */}
        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold text-slate-900">Quick Actions</h2>
          </CardHeader>
          <CardBody>
            <div className="flex flex-wrap gap-3">
              {canCreateCase && (
                <Link href="/cases/new">
                  <Button variant="outline" size="sm">
                    <Briefcase className="h-3.5 w-3.5" /> New case
                  </Button>
                </Link>
              )}
              {canAccessBilling && (
                <Link href="/billing/new">
                  <Button variant="outline" size="sm">
                    <Receipt className="h-3.5 w-3.5" /> Create invoice
                  </Button>
                </Link>
              )}
              {canAccessBilling && (
                <Link href="/billing">
                  <Button variant="outline" size="sm">
                    <TrendingUp className="h-3.5 w-3.5" /> View billing
                  </Button>
                </Link>
              )}
              <Link href="/cases">
                <Button variant="outline" size="sm">
                  <Briefcase className="h-3.5 w-3.5" /> View cases
                </Button>
              </Link>
              <Link href="/hearings">
                <Button variant="outline" size="sm">
                  <Calendar className="h-3.5 w-3.5" /> View hearings
                </Button>
              </Link>
            </div>
          </CardBody>
        </Card>
      </div>
    </>
  );
}

// ── Helpers ───────────────────────────────────────────────────────────────────

function greeting() {
  const h = new Date().getHours();
  if (h < 12) return 'morning';
  if (h < 17) return 'afternoon';
  return 'evening';
}

function SkeletonList({ rows }: { rows: number }) {
  return (
    <ul className="divide-y divide-slate-100">
      {Array.from({ length: rows }).map((_, i) => (
        <li key={i} className="flex items-center gap-3 px-6 py-3">
          <div className="h-8 w-8 rounded bg-slate-100 animate-pulse flex-shrink-0" />
          <div className="flex-1 space-y-1.5">
            <div className="h-3 w-3/4 rounded bg-slate-100 animate-pulse" />
            <div className="h-2.5 w-1/2 rounded bg-slate-100 animate-pulse" />
          </div>
        </li>
      ))}
    </ul>
  );
}

function Empty({ label, children }: { label: string; children?: React.ReactNode }) {
  return (
    <div className="flex flex-col items-center justify-center py-10 text-slate-400 text-sm">
      <p>{label}</p>
      {children}
    </div>
  );
}
