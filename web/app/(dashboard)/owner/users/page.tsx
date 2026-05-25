'use client';

import { useEffect, useState, useCallback, useMemo } from 'react';
import { useRouter } from 'next/navigation';
import {
  Mail, MessageSquare, TrendingUp, UserX, UserCheck,
  Trash2, Search, RefreshCw, Shield, ChevronDown,
} from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Card, CardBody } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { Modal } from '@/components/ui/modal';
import { RoleBadge, PlanBadge } from '@/components/ui/badge';
import { chambers as chambersApi, subscriptions as subsApi } from '@/lib/api';
import { formatDate } from '@/lib/utils';
import { useAuth } from '@/hooks/use-auth';
import type {
  Chamber, ChamberUser, Subscription, Plan,
  BillingCycle,
} from '@/types';

// ── Pricing lookup ───────────────────────────────────────────────────────────
const PLAN_PRICE: Record<Plan, { monthly: number; yearly: number }> = {
  starter:    { monthly: 999,  yearly: 9_990  },
  pro:        { monthly: 2499, yearly: 24_990 },
  enterprise: { monthly: 5999, yearly: 59_990 },
};

function fmt(n: number) {
  return '৳' + n.toLocaleString('en-BD', { maximumFractionDigits: 0 });
}

function daysUntil(dateStr: string): number {
  return Math.ceil((new Date(dateStr).getTime() - Date.now()) / 86_400_000);
}

function DaysChip({ days }: { days: number }) {
  if (days <= 0)  return <span className="text-xs font-medium text-red-600 bg-red-50 px-2 py-0.5 rounded-full">Expired</span>;
  if (days <= 7)  return <span className="text-xs font-medium text-amber-700 bg-amber-50 px-2 py-0.5 rounded-full">{days}d left</span>;
  if (days <= 30) return <span className="text-xs font-medium text-yellow-700 bg-yellow-50 px-2 py-0.5 rounded-full">{days}d left</span>;
  return <span className="text-xs font-medium text-emerald-700 bg-emerald-50 px-2 py-0.5 rounded-full">{days}d left</span>;
}

// ── Enriched row type ────────────────────────────────────────────────────────
interface UserRow {
  user: ChamberUser;
  chamber: Chamber;
  sub: Subscription | null;
}

// ── Upgrade modal ────────────────────────────────────────────────────────────
interface UpgradeModalProps {
  row: UserRow;
  onClose: () => void;
  onDone: () => void;
}

function UpgradeModal({ row, onClose, onDone }: UpgradeModalProps) {
  const [plan, setPlan] = useState<Plan>(row.chamber.plan);
  const [cycle, setCycle] = useState<BillingCycle>(row.sub?.billing_cycle ?? 'monthly');
  const [months, setMonths] = useState(1);
  const [method, setMethod] = useState<'cash' | 'bkash' | 'bank_transfer'>('cash');
  const [reference, setReference] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const price = cycle === 'yearly'
    ? PLAN_PRICE[plan].yearly
    : PLAN_PRICE[plan].monthly * months;

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(''); setLoading(true);
    try {
      if (row.sub && row.sub.status === 'active') {
        await subsApi.renew(row.sub.id, { months, method, reference: reference || undefined });
      } else {
        await subsApi.create({
          chamber_id: row.chamber.id,
          plan,
          billing_cycle: cycle,
          auto_renew: false,
          method,
          reference: reference || undefined,
        });
      }
      // also update chamber plan if changed
      if (plan !== row.chamber.plan) {
        await chambersApi.update(row.chamber.id, { plan });
      }
      onDone();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to update subscription.');
    } finally {
      setLoading(false);
    }
  }

  const hasSub = row.sub && row.sub.status === 'active';

  return (
    <Modal
      open
      onClose={onClose}
      title={hasSub ? `Renew — ${row.chamber.name}` : `Create Subscription — ${row.chamber.name}`}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>Cancel</Button>
          <Button form="upgrade-form" type="submit" loading={loading}>
            {hasSub ? 'Renew' : 'Create'} · {fmt(price)}
          </Button>
        </>
      }
    >
      <form id="upgrade-form" onSubmit={handleSubmit} className="space-y-4">
        {error && <div className="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">{error}</div>}
        {!hasSub && (
          <>
            <Select label="Plan" value={plan} onChange={(e) => setPlan(e.target.value as Plan)}>
              <option value="starter">Starter — ৳999/mo</option>
              <option value="pro">Pro — ৳2,499/mo</option>
              <option value="enterprise">Enterprise — ৳5,999/mo</option>
            </Select>
            <Select label="Billing Cycle" value={cycle} onChange={(e) => setCycle(e.target.value as BillingCycle)}>
              <option value="monthly">Monthly</option>
              <option value="yearly">Yearly (save ~17%)</option>
            </Select>
          </>
        )}
        {(hasSub || cycle === 'monthly') && (
          <div>
            <label className="block text-xs font-medium text-slate-700 mb-1">Months</label>
            <input
              type="number" min={1} max={12} value={months}
              onChange={(e) => setMonths(Number(e.target.value))}
              className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-brand-navy/20"
            />
          </div>
        )}
        <Select label="Payment Method" value={method} onChange={(e) => setMethod(e.target.value as typeof method)}>
          <option value="cash">Cash</option>
          <option value="bkash">bKash</option>
          <option value="bank_transfer">Bank Transfer</option>
        </Select>
        <Input
          label="Reference / TRX ID"
          value={reference}
          onChange={(e) => setReference(e.target.value)}
          placeholder="Optional"
        />
        <div className="rounded-lg bg-slate-50 border border-slate-200 px-4 py-3 text-sm text-slate-700">
          <p className="font-semibold">Total: {fmt(price)}</p>
          <p className="text-xs text-slate-400 mt-0.5">
            {hasSub ? `Extending by ${months} month${months > 1 ? 's' : ''}` : `${plan} · ${cycle}`}
          </p>
        </div>
      </form>
    </Modal>
  );
}

// ── Message modal ────────────────────────────────────────────────────────────
function MessageModal({ user, onClose }: { user: ChamberUser; onClose: () => void }) {
  const [subject, setSubject] = useState('');
  const [body, setBody] = useState('');

  function send() {
    const params = new URLSearchParams({ subject, body });
    window.open(`mailto:${user.email}?${params.toString()}`, '_blank');
    onClose();
  }

  return (
    <Modal
      open
      onClose={onClose}
      title={`Message — ${user.name}`}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>Cancel</Button>
          <Button onClick={send}>Open Email Client</Button>
        </>
      }
    >
      <div className="space-y-4">
        <div className="flex items-center gap-2 px-3 py-2 rounded-lg bg-slate-50 border border-slate-200 text-sm">
          <Mail className="h-3.5 w-3.5 text-slate-400" />
          <span className="text-slate-600">{user.email}</span>
        </div>
        <Input
          label="Subject"
          value={subject}
          onChange={(e) => setSubject(e.target.value)}
          placeholder="Subject line…"
        />
        <div>
          <label className="block text-xs font-medium text-slate-700 mb-1">Message</label>
          <textarea
            rows={5}
            value={body}
            onChange={(e) => setBody(e.target.value)}
            placeholder="Type your message…"
            className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-brand-navy/20 resize-none"
          />
        </div>
      </div>
    </Modal>
  );
}

// ── Main page ────────────────────────────────────────────────────────────────
export default function OwnerUsersPage() {
  const { hasRole } = useAuth();
  const router = useRouter();

  const [rows, setRows]       = useState<UserRow[]>([]);
  const [loading, setLoading] = useState(true);

  // filters
  const [search, setSearch]         = useState('');
  const [filterChamber, setFChamber] = useState('');
  const [filterRole, setFRole]       = useState('');
  const [filterPlan, setFPlan]       = useState('');
  const [filterStatus, setFStatus]   = useState('');

  // modals
  const [upgradeRow, setUpgradeRow]   = useState<UserRow | null>(null);
  const [msgUser, setMsgUser]         = useState<ChamberUser | null>(null);

  useEffect(() => {
    if (!hasRole('masteradmin')) router.replace('/dashboard');
  }, [hasRole, router]);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [chRes, subRes] = await Promise.all([
        chambersApi.list({ limit: 500 }),
        subsApi.list({ limit: 500 }),
      ]);
      const chamberList: Chamber[] = chRes.data ?? [];
      const subList: Subscription[] = subRes.data ?? [];
      const subByChamber = Object.fromEntries(subList.map((s) => [s.chamber_id, s]));

      const userResults = await Promise.allSettled(
        chamberList.map((ch) => chambersApi.users.list(ch.id))
      );

      const built: UserRow[] = [];
      chamberList.forEach((ch, i) => {
        const res = userResults[i];
        const users = res.status === 'fulfilled' ? (res.value.data ?? []) : [];
        users.forEach((u) => built.push({ user: u, chamber: ch, sub: subByChamber[ch.id] ?? null }));
      });
      setRows(built);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { load(); }, [load]);

  async function toggleActive(row: UserRow) {
    await chambersApi.users.update(row.chamber.id, row.user.id, { is_active: !row.user.is_active });
    load();
  }

  async function deleteUser(row: UserRow) {
    if (!confirm(`Remove ${row.user.name} from ${row.chamber.name}? This cannot be undone.`)) return;
    await chambersApi.users.remove(row.chamber.id, row.user.id);
    load();
  }

  // ── Distinct filter options ──────────────────────────────────────────────
  const chambers = useMemo(() => {
    const map = new Map<string, Chamber>();
    rows.forEach((r) => { if (!map.has(r.chamber.id)) map.set(r.chamber.id, r.chamber); });
    return Array.from(map.values());
  }, [rows]);

  const filtered = useMemo(() => rows.filter((r) => {
    if (search && !r.user.name.toLowerCase().includes(search.toLowerCase()) &&
        !r.user.email.toLowerCase().includes(search.toLowerCase())) return false;
    if (filterChamber && r.chamber.id !== filterChamber) return false;
    if (filterRole && r.user.role !== filterRole) return false;
    if (filterPlan && r.chamber.plan !== filterPlan) return false;
    if (filterStatus && r.sub?.status !== filterStatus) return false;
    return true;
  }), [rows, search, filterChamber, filterRole, filterPlan, filterStatus]);

  const totalUsers    = rows.length;
  const activeUsers   = rows.filter((r) => r.user.is_active).length;
  const activeSubs    = rows.filter((r) => r.sub?.status === 'active').length;
  const expiringSoon  = rows.filter((r) => r.sub && daysUntil(r.sub.expires_at) <= 14 && daysUntil(r.sub.expires_at) > 0).length;

  return (
    <>
      <Header
        title="All Users"
        onMenuClick={() => {}}
        actions={
          <Button size="sm" variant="outline" onClick={load}>
            <RefreshCw className="h-3.5 w-3.5" /> Refresh
          </Button>
        }
      />

      <div className="flex-1 p-4 lg:p-6 space-y-5">

        {/* ── Summary chips ──────────────────────────────────────────────── */}
        <div className="flex flex-wrap gap-3">
          {[
            { label: 'Total Users',    value: loading ? '…' : totalUsers,   color: 'bg-slate-100 text-slate-700' },
            { label: 'Active',         value: loading ? '…' : activeUsers,  color: 'bg-emerald-50 text-emerald-700' },
            { label: 'Active Subs',    value: loading ? '…' : activeSubs,   color: 'bg-blue-50 text-blue-700' },
            { label: 'Expiring ≤14d',  value: loading ? '…' : expiringSoon, color: 'bg-amber-50 text-amber-700' },
          ].map(({ label, value, color }) => (
            <div key={label} className={`flex items-center gap-2 rounded-full px-3 py-1.5 text-sm font-medium ${color}`}>
              <Shield className="h-3.5 w-3.5" />
              {label}: <strong>{value}</strong>
            </div>
          ))}
        </div>

        {/* ── Filters ────────────────────────────────────────────────────── */}
        <Card>
          <CardBody className="p-4">
            <div className="flex flex-wrap gap-3">
              <div className="relative flex-1 min-w-[180px]">
                <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-3.5 w-3.5 text-slate-400" />
                <input
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  placeholder="Search name or email…"
                  className="w-full pl-9 pr-3 py-2 text-sm rounded-lg border border-slate-300 focus:outline-none focus:ring-2 focus:ring-brand-navy/20"
                />
              </div>
              <Select value={filterChamber} onChange={(e) => setFChamber(e.target.value)}>
                <option value="">All chambers</option>
                {chambers.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
              </Select>
              <Select value={filterRole} onChange={(e) => setFRole(e.target.value)}>
                <option value="">All roles</option>
                {['admin','advocate','clerk','accountant','client'].map((r) => (
                  <option key={r} value={r}>{r}</option>
                ))}
              </Select>
              <Select value={filterPlan} onChange={(e) => setFPlan(e.target.value)}>
                <option value="">All plans</option>
                <option value="starter">Starter</option>
                <option value="pro">Pro</option>
                <option value="enterprise">Enterprise</option>
              </Select>
              <Select value={filterStatus} onChange={(e) => setFStatus(e.target.value)}>
                <option value="">All sub status</option>
                <option value="active">Active</option>
                <option value="expired">Expired</option>
                <option value="suspended">Suspended</option>
                <option value="cancelled">Cancelled</option>
              </Select>
            </div>
          </CardBody>
        </Card>

        {/* ── Table ──────────────────────────────────────────────────────── */}
        <Card>
          <CardBody className="p-0">
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-slate-100 bg-slate-50">
                    {['User','Role','Chamber','Plan','Sub Status','Monthly Fee','Started','Expires','Days Left','Actions'].map((h) => (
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
                        {Array.from({ length: 10 }).map((_, j) => (
                          <td key={j} className="px-4 py-3 first:pl-6 last:pr-6">
                            <div className="h-3 rounded bg-slate-100 animate-pulse" />
                          </td>
                        ))}
                      </tr>
                    ))
                  ) : filtered.length === 0 ? (
                    <tr>
                      <td colSpan={10} className="px-6 py-12 text-center text-sm text-slate-400">
                        No users match the current filters.
                      </td>
                    </tr>
                  ) : (
                    filtered.map((row) => {
                      const { user: u, chamber: ch, sub } = row;
                      const days = sub ? daysUntil(sub.expires_at) : null;
                      const monthlyFee = sub
                        ? (sub.billing_cycle === 'yearly'
                          ? Math.round(sub.amount / 12)
                          : sub.amount)
                        : PLAN_PRICE[ch.plan].monthly;

                      return (
                        <tr key={`${ch.id}-${u.id}`} className={`hover:bg-slate-50 transition-colors ${!u.is_active ? 'opacity-60' : ''}`}>
                          {/* User */}
                          <td className="px-4 py-3 pl-6">
                            <div className="flex items-center gap-2.5">
                              <div className="flex h-8 w-8 items-center justify-center rounded-full bg-brand-navy/10 text-brand-navy text-xs font-semibold flex-shrink-0">
                                {u.name.charAt(0).toUpperCase()}
                              </div>
                              <div className="min-w-0">
                                <p className="font-medium text-slate-900 truncate max-w-[140px]">{u.name}</p>
                                <p className="text-xs text-slate-400 truncate max-w-[140px]">{u.email}</p>
                              </div>
                            </div>
                          </td>
                          {/* Role */}
                          <td className="px-4 py-3"><RoleBadge role={u.role} /></td>
                          {/* Chamber */}
                          <td className="px-4 py-3 text-xs text-slate-600 max-w-[130px] truncate">{ch.name}</td>
                          {/* Plan */}
                          <td className="px-4 py-3"><PlanBadge plan={ch.plan} /></td>
                          {/* Sub status */}
                          <td className="px-4 py-3">
                            {sub ? (
                              <span className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ${
                                sub.status === 'active'    ? 'bg-emerald-50 text-emerald-700' :
                                sub.status === 'expired'   ? 'bg-red-50 text-red-700' :
                                sub.status === 'suspended' ? 'bg-amber-50 text-amber-700' :
                                'bg-slate-100 text-slate-500'
                              }`}>{sub.status}</span>
                            ) : (
                              <span className="text-xs text-slate-400 italic">None</span>
                            )}
                          </td>
                          {/* Monthly fee */}
                          <td className="px-4 py-3 text-xs font-medium text-slate-700 tabular-nums">
                            {fmt(monthlyFee)}/mo
                          </td>
                          {/* Started */}
                          <td className="px-4 py-3 text-xs text-slate-500 whitespace-nowrap">
                            {sub ? formatDate(sub.started_at) : '—'}
                          </td>
                          {/* Expires */}
                          <td className="px-4 py-3 text-xs text-slate-500 whitespace-nowrap">
                            {sub ? formatDate(sub.expires_at) : '—'}
                          </td>
                          {/* Days left */}
                          <td className="px-4 py-3">
                            {days !== null ? <DaysChip days={days} /> : <span className="text-xs text-slate-400">—</span>}
                          </td>
                          {/* Actions */}
                          <td className="px-4 py-3 pr-6">
                            <div className="flex items-center gap-1">
                              {/* Email */}
                              <a href={`mailto:${u.email}`} target="_blank" rel="noreferrer" title="Send email">
                                <Button variant="ghost" size="sm">
                                  <Mail className="h-3.5 w-3.5" />
                                </Button>
                              </a>
                              {/* Message */}
                              <Button variant="ghost" size="sm" title="Compose message" onClick={() => setMsgUser(u)}>
                                <MessageSquare className="h-3.5 w-3.5" />
                              </Button>
                              {/* Upgrade / Renew */}
                              <Button
                                variant="ghost" size="sm" title="Upgrade / Renew subscription"
                                className="text-violet-600 hover:text-violet-800 hover:bg-violet-50"
                                onClick={() => setUpgradeRow(row)}
                              >
                                <TrendingUp className="h-3.5 w-3.5" />
                              </Button>
                              {/* Activate / Deactivate */}
                              <Button
                                variant="ghost" size="sm"
                                title={u.is_active ? 'Deactivate user' : 'Activate user'}
                                className={u.is_active ? 'text-slate-500 hover:text-amber-600 hover:bg-amber-50' : 'text-emerald-600 hover:bg-emerald-50'}
                                onClick={() => toggleActive(row)}
                              >
                                {u.is_active ? <UserX className="h-3.5 w-3.5" /> : <UserCheck className="h-3.5 w-3.5" />}
                              </Button>
                              {/* Delete */}
                              <Button
                                variant="ghost" size="sm" title="Remove user"
                                className="text-red-500 hover:text-red-700 hover:bg-red-50"
                                onClick={() => deleteUser(row)}
                              >
                                <Trash2 className="h-3.5 w-3.5" />
                              </Button>
                            </div>
                          </td>
                        </tr>
                      );
                    })
                  )}
                </tbody>
              </table>
            </div>
          </CardBody>
        </Card>

      </div>

      {upgradeRow && (
        <UpgradeModal
          row={upgradeRow}
          onClose={() => setUpgradeRow(null)}
          onDone={() => { setUpgradeRow(null); load(); }}
        />
      )}
      {msgUser && (
        <MessageModal user={msgUser} onClose={() => setMsgUser(null)} />
      )}
    </>
  );
}
