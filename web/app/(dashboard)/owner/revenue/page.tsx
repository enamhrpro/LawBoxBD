'use client';

import { useEffect, useState, useCallback } from 'react';
import { useRouter } from 'next/navigation';
import {
  Plus, Trash2, Pencil, TrendingUp, TrendingDown,
  Wallet, ArrowDownLeft, ArrowUpRight, RefreshCw, X,
} from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Card, CardHeader, CardBody } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { Modal } from '@/components/ui/modal';
import { platform as platformApi, billing as billingApi } from '@/lib/api';
import { formatDate } from '@/lib/utils';
import { useAuth } from '@/hooks/use-auth';
import type { PlatformEntry, PlatformSummary, StatementLine, EntryType, InvoiceStats } from '@/types';

// ── Helpers ──────────────────────────────────────────────────────────────────
function fmt(n: number) {
  return '৳' + Math.abs(n).toLocaleString('en-BD', { maximumFractionDigits: 0 });
}

const ENTRY_COLORS: Record<EntryType, string> = {
  income:     'bg-emerald-50 text-emerald-700 border-emerald-200',
  expense:    'bg-red-50 text-red-700 border-red-200',
  deposit:    'bg-blue-50 text-blue-700 border-blue-200',
  receivable: 'bg-violet-50 text-violet-700 border-violet-200',
  payable:    'bg-amber-50 text-amber-700 border-amber-200',
};

const ENTRY_ICONS: Record<EntryType, React.ComponentType<{ className?: string }>> = {
  income:     TrendingUp,
  expense:    TrendingDown,
  deposit:    Wallet,
  receivable: ArrowDownLeft,
  payable:    ArrowUpRight,
};

const CATEGORIES: Record<EntryType, string[]> = {
  income:     ['Subscription Fee', 'Consultation Fee', 'Service Fee', 'License Fee', 'Other Income'],
  expense:    ['Server/Hosting', 'Salaries', 'Software License', 'Marketing', 'Office Rent', 'Utilities', 'Other Expense'],
  deposit:    ['Bank Deposit', 'Cash Deposit', 'Investment', 'Loan Received'],
  receivable: ['Unpaid Invoice', 'Advance Payment', 'Due from Client'],
  payable:    ['Vendor Payment', 'Tax', 'Loan Repayment', 'Salary Payable'],
};

// ── Entry Form Modal ─────────────────────────────────────────────────────────
interface EntryModalProps {
  entry?: PlatformEntry | null;
  onClose: () => void;
  onSaved: () => void;
}

function EntryModal({ entry, onClose, onSaved }: EntryModalProps) {
  const [type, setType]         = useState<EntryType>(entry?.type ?? 'income');
  const [category, setCategory] = useState(entry?.category ?? '');
  const [amount, setAmount]     = useState(entry ? String(entry.amount) : '');
  const [description, setDesc]  = useState(entry?.description ?? '');
  const [reference, setRef]     = useState(entry?.reference ?? '');
  const [entryDate, setDate]    = useState(entry?.entry_date?.slice(0, 10) ?? new Date().toISOString().slice(0, 10));
  const [loading, setLoading]   = useState(false);
  const [error, setError]       = useState('');

  const cats = CATEGORIES[type];

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!category || !amount || !entryDate) { setError('Please fill all required fields.'); return; }
    const amt = parseFloat(amount);
    if (isNaN(amt) || amt <= 0) { setError('Amount must be a positive number.'); return; }
    setError(''); setLoading(true);
    try {
      const body = { type, category, amount: amt, description, reference, entry_date: entryDate };
      if (entry) {
        await platformApi.update(entry.id, body);
      } else {
        await platformApi.create(body as never);
      }
      onSaved();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save entry.');
    } finally {
      setLoading(false);
    }
  }

  return (
    <Modal
      open
      onClose={onClose}
      title={entry ? 'Edit Entry' : 'New Entry'}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>Cancel</Button>
          <Button form="entry-form" type="submit" loading={loading}>
            {entry ? 'Update' : 'Save'} entry
          </Button>
        </>
      }
    >
      <form id="entry-form" onSubmit={handleSubmit} className="space-y-4">
        {error && <div className="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">{error}</div>}
        <Select label="Type *" value={type} onChange={(e) => { setType(e.target.value as EntryType); setCategory(''); }}>
          <option value="income">Income</option>
          <option value="expense">Expense</option>
          <option value="deposit">Deposit</option>
          <option value="receivable">Receivable</option>
          <option value="payable">Payable</option>
        </Select>
        <Select label="Category *" value={category} onChange={(e) => setCategory(e.target.value)}>
          <option value="">Select category…</option>
          {cats.map((c) => <option key={c} value={c}>{c}</option>)}
          <option value="__custom">Custom…</option>
        </Select>
        {category === '__custom' && (
          <Input label="Custom category *" value="" placeholder="Type category name" onChange={(e) => setCategory(e.target.value)} />
        )}
        <div className="grid grid-cols-2 gap-3">
          <Input label="Amount (৳) *" type="number" min="0.01" step="0.01" value={amount} onChange={(e) => setAmount(e.target.value)} required />
          <Input label="Date *" type="date" value={entryDate} onChange={(e) => setDate(e.target.value)} required />
        </div>
        <Input label="Description" value={description} onChange={(e) => setDesc(e.target.value)} placeholder="Optional details…" />
        <Input label="Reference / Receipt no." value={reference} onChange={(e) => setRef(e.target.value)} placeholder="e.g. TRX-0001" />
      </form>
    </Modal>
  );
}

// ── Tab type ─────────────────────────────────────────────────────────────────
type Tab = 'overview' | 'statement' | 'entries';

// ── Main Page ────────────────────────────────────────────────────────────────
export default function RevenuePage() {
  const { hasRole } = useAuth();
  const router = useRouter();

  const [tab, setTab]               = useState<Tab>('overview');
  const [summary, setSummary]       = useState<PlatformSummary | null>(null);
  const [invoiceStats, setInvoiceStats] = useState<InvoiceStats | null>(null);
  const [entries, setEntries]       = useState<PlatformEntry[]>([]);
  const [entryTotal, setEntryTotal] = useState(0);
  const [statement, setStatement]   = useState<StatementLine[]>([]);
  const [loading, setLoading]       = useState(true);

  // Filters
  const [dateFrom, setDateFrom] = useState('');
  const [dateTo, setDateTo]     = useState('');
  const [filterType, setFType]  = useState('');
  const [groupBy, setGroupBy]   = useState('monthly');
  const [page, setPage]         = useState(1);
  const PAGE = 20;

  // Modals
  const [showModal, setShowModal]   = useState(false);
  const [editEntry, setEditEntry]   = useState<PlatformEntry | null>(null);

  useEffect(() => {
    if (!hasRole('masteradmin')) router.replace('/dashboard');
  }, [hasRole, router]);

  const loadSummary = useCallback(async () => {
    const [s, inv] = await Promise.allSettled([
      platformApi.summary({ date_from: dateFrom || undefined, date_to: dateTo || undefined }),
      billingApi.stats(),
    ]);
    if (s.status === 'fulfilled') setSummary(s.value);
    if (inv.status === 'fulfilled') setInvoiceStats(inv.value ?? null);
  }, [dateFrom, dateTo]);

  const loadEntries = useCallback(async () => {
    const res = await platformApi.list({
      type: filterType || undefined,
      date_from: dateFrom || undefined,
      date_to: dateTo || undefined,
      page, limit: PAGE,
    });
    setEntries(res.data ?? []);
    setEntryTotal(res.count ?? 0);
  }, [filterType, dateFrom, dateTo, page]);

  const loadStatement = useCallback(async () => {
    const res = await platformApi.statement({
      date_from: dateFrom || undefined,
      date_to: dateTo || undefined,
      group_by: groupBy,
    });
    setStatement(res.data ?? []);
  }, [dateFrom, dateTo, groupBy]);

  const loadAll = useCallback(async () => {
    setLoading(true);
    await Promise.allSettled([loadSummary(), loadEntries(), loadStatement()]);
    setLoading(false);
  }, [loadSummary, loadEntries, loadStatement]);

  useEffect(() => { loadAll(); }, [loadAll]);

  async function deleteEntry(id: string) {
    if (!confirm('Delete this entry? This cannot be undone.')) return;
    await platformApi.remove(id);
    loadAll();
  }

  // ── Derived totals for overview ──────────────────────────────────────────
  const totalRevenue  = (summary?.total_income ?? 0) + (summary?.total_deposit ?? 0) + (invoiceStats?.total_paid ?? 0);
  const totalExpenses = (summary?.total_expense ?? 0) + (summary?.total_payable ?? 0);
  const netProfit     = totalRevenue - totalExpenses;
  const totalPages    = Math.ceil(entryTotal / PAGE);

  const TABS: { id: Tab; label: string }[] = [
    { id: 'overview',  label: 'Overview' },
    { id: 'statement', label: 'Income Statement' },
    { id: 'entries',   label: 'All Entries' },
  ];

  return (
    <>
      <Header
        title="Revenue & Financials"
        onMenuClick={() => {}}
        actions={
          <div className="flex gap-2">
            <Button size="sm" variant="outline" onClick={loadAll}>
              <RefreshCw className="h-3.5 w-3.5" />
            </Button>
            <Button size="sm" onClick={() => { setEditEntry(null); setShowModal(true); }}>
              <Plus className="h-3.5 w-3.5" /> Add Entry
            </Button>
          </div>
        }
      />

      <div className="flex-1 p-4 lg:p-6 space-y-5">

        {/* ── Global Date Filter ──────────────────────────────────────────── */}
        <Card>
          <CardBody className="p-4">
            <div className="flex flex-wrap items-end gap-3">
              <Input label="From" type="date" value={dateFrom} onChange={(e) => setDateFrom(e.target.value)} />
              <Input label="To"   type="date" value={dateTo}   onChange={(e) => setDateTo(e.target.value)} />
              {(dateFrom || dateTo) && (
                <Button variant="ghost" size="sm" onClick={() => { setDateFrom(''); setDateTo(''); }}>
                  <X className="h-3.5 w-3.5" /> Clear
                </Button>
              )}
              <span className="text-xs text-slate-400 ml-auto">{dateFrom || 'All time'}{dateTo ? ` → ${dateTo}` : ''}</span>
            </div>
          </CardBody>
        </Card>

        {/* ── Tabs ────────────────────────────────────────────────────────── */}
        <div className="flex gap-1 border-b border-slate-200">
          {TABS.map((t) => (
            <button
              key={t.id}
              onClick={() => setTab(t.id)}
              className={`px-4 py-2.5 text-sm font-medium border-b-2 transition-colors -mb-px ${
                tab === t.id
                  ? 'border-brand-navy text-brand-navy'
                  : 'border-transparent text-slate-500 hover:text-slate-700'
              }`}
            >
              {t.label}
            </button>
          ))}
        </div>

        {/* ══════════════════════════════════════════════════════════════════ */}
        {/* TAB: Overview                                                     */}
        {/* ══════════════════════════════════════════════════════════════════ */}
        {tab === 'overview' && (
          <div className="space-y-5">
            {/* ── Big 3 ─────────────────────────────────────────────────── */}
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
              {[
                { label: 'Total Revenue',  value: totalRevenue,  color: 'bg-emerald-500', textColor: 'text-emerald-700' },
                { label: 'Total Expenses', value: totalExpenses, color: 'bg-red-500',     textColor: 'text-red-700' },
                { label: 'Net Profit',     value: netProfit,     color: netProfit >= 0 ? 'bg-blue-500' : 'bg-orange-500', textColor: netProfit >= 0 ? 'text-blue-700' : 'text-orange-700' },
              ].map(({ label, value, color, textColor }) => (
                <div key={label} className="bg-white rounded-xl border border-slate-200 p-5">
                  <div className={`h-1.5 rounded-full ${color} mb-4`} />
                  <p className="text-xs font-medium text-slate-500 uppercase tracking-wide">{label}</p>
                  <p className={`text-3xl font-bold mt-1 ${textColor}`}>{fmt(value)}</p>
                </div>
              ))}
            </div>

            {/* ── 5 Category Breakdown ──────────────────────────────────── */}
            <div className="grid grid-cols-2 lg:grid-cols-5 gap-3">
              {(['income', 'expense', 'deposit', 'receivable', 'payable'] as EntryType[]).map((type) => {
                const Icon = ENTRY_ICONS[type];
                const key = `total_${type}` as keyof PlatformSummary;
                const val = summary ? (summary[key] as number) ?? 0 : 0;
                return (
                  <div key={type} className={`rounded-xl border px-4 py-3 ${ENTRY_COLORS[type]}`}>
                    <div className="flex items-center gap-2 mb-1">
                      <Icon className="h-3.5 w-3.5" />
                      <span className="text-xs font-semibold uppercase tracking-wide capitalize">{type}</span>
                    </div>
                    <p className="text-xl font-bold">{loading ? '…' : fmt(val)}</p>
                  </div>
                );
              })}
            </div>

            {/* ── Billing Stats from Invoice Service ────────────────────── */}
            <Card>
              <CardHeader>
                <h2 className="text-sm font-semibold text-slate-900">Invoice Billing (Chamber Revenue)</h2>
              </CardHeader>
              <CardBody>
                <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
                  {[
                    { label: 'Total Billed',   value: invoiceStats?.total_billed ?? 0, cls: 'text-slate-900' },
                    { label: 'Collected',      value: invoiceStats?.total_paid   ?? 0, cls: 'text-emerald-700' },
                    { label: 'Outstanding',    value: invoiceStats?.total_due    ?? 0, cls: 'text-amber-700' },
                    { label: 'Overdue',        value: invoiceStats?.overdue_count ?? 0, cls: 'text-red-700', suffix: ' inv.' },
                  ].map(({ label, value, cls, suffix }) => (
                    <div key={label} className="text-center py-3 border border-slate-100 rounded-lg">
                      <p className="text-xs text-slate-500 mb-1">{label}</p>
                      <p className={`text-xl font-bold ${cls}`}>
                        {suffix ? value + suffix : fmt(value)}
                      </p>
                    </div>
                  ))}
                </div>
                {invoiceStats && invoiceStats.total_billed > 0 && (
                  <div className="mt-4 space-y-1">
                    <div className="flex justify-between text-xs text-slate-500">
                      <span>Collection rate</span>
                      <span>{Math.round((invoiceStats.total_paid / invoiceStats.total_billed) * 100)}%</span>
                    </div>
                    <div className="h-2 rounded-full bg-slate-100">
                      <div
                        className="h-2 rounded-full bg-emerald-500"
                        style={{ width: `${Math.round((invoiceStats.total_paid / invoiceStats.total_billed) * 100)}%` }}
                      />
                    </div>
                  </div>
                )}
              </CardBody>
            </Card>
          </div>
        )}

        {/* ══════════════════════════════════════════════════════════════════ */}
        {/* TAB: Income Statement                                             */}
        {/* ══════════════════════════════════════════════════════════════════ */}
        {tab === 'statement' && (
          <div className="space-y-4">
            <div className="flex gap-3">
              <Select value={groupBy} onChange={(e) => setGroupBy(e.target.value)}>
                <option value="monthly">Monthly</option>
                <option value="quarterly">Quarterly</option>
                <option value="yearly">Yearly</option>
              </Select>
            </div>
            <Card>
              <CardBody className="p-0">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead>
                      <tr className="border-b border-slate-100 bg-slate-50">
                        {['Period', 'Income', 'Deposit', 'Total In', 'Expense', 'Net Profit', 'Margin'].map((h) => (
                          <th key={h} className="px-5 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide whitespace-nowrap first:pl-6 last:pr-6">
                            {h}
                          </th>
                        ))}
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                      {loading ? (
                        Array.from({ length: 6 }).map((_, i) => (
                          <tr key={i}>
                            {Array.from({ length: 7 }).map((_, j) => (
                              <td key={j} className="px-5 py-3 first:pl-6">
                                <div className="h-3 rounded bg-slate-100 animate-pulse" />
                              </td>
                            ))}
                          </tr>
                        ))
                      ) : statement.length === 0 ? (
                        <tr>
                          <td colSpan={7} className="px-6 py-12 text-center text-sm text-slate-400">
                            No data yet. Add entries to generate the income statement.
                          </td>
                        </tr>
                      ) : (
                        <>
                          {statement.map((line) => {
                            const totalIn = line.income + line.deposit;
                            const margin  = totalIn > 0 ? Math.round((line.net_income / totalIn) * 100) : 0;
                            return (
                              <tr key={line.period} className="hover:bg-slate-50">
                                <td className="px-5 py-3 pl-6 font-semibold text-slate-900">{line.period}</td>
                                <td className="px-5 py-3 text-emerald-700 tabular-nums">{fmt(line.income)}</td>
                                <td className="px-5 py-3 text-blue-700 tabular-nums">{fmt(line.deposit)}</td>
                                <td className="px-5 py-3 font-medium text-slate-900 tabular-nums">{fmt(totalIn)}</td>
                                <td className="px-5 py-3 text-red-600 tabular-nums">{fmt(line.expense)}</td>
                                <td className={`px-5 py-3 font-bold tabular-nums ${line.net_income >= 0 ? 'text-emerald-700' : 'text-red-600'}`}>
                                  {line.net_income < 0 ? '(' : ''}{fmt(line.net_income)}{line.net_income < 0 ? ')' : ''}
                                </td>
                                <td className="px-5 py-3 pr-6">
                                  <span className={`text-xs font-medium px-2 py-0.5 rounded-full ${margin >= 0 ? 'bg-emerald-50 text-emerald-700' : 'bg-red-50 text-red-700'}`}>
                                    {margin}%
                                  </span>
                                </td>
                              </tr>
                            );
                          })}
                          {/* Totals row */}
                          {statement.length > 1 && (() => {
                            const totInc = statement.reduce((s, l) => s + l.income, 0);
                            const totDep = statement.reduce((s, l) => s + l.deposit, 0);
                            const totExp = statement.reduce((s, l) => s + l.expense, 0);
                            const totNet = statement.reduce((s, l) => s + l.net_income, 0);
                            const totIn  = totInc + totDep;
                            const margin = totIn > 0 ? Math.round((totNet / totIn) * 100) : 0;
                            return (
                              <tr className="bg-slate-50 border-t-2 border-slate-300 font-bold">
                                <td className="px-5 py-3 pl-6 text-slate-900">Total</td>
                                <td className="px-5 py-3 text-emerald-700 tabular-nums">{fmt(totInc)}</td>
                                <td className="px-5 py-3 text-blue-700 tabular-nums">{fmt(totDep)}</td>
                                <td className="px-5 py-3 text-slate-900 tabular-nums">{fmt(totIn)}</td>
                                <td className="px-5 py-3 text-red-600 tabular-nums">{fmt(totExp)}</td>
                                <td className={`px-5 py-3 tabular-nums ${totNet >= 0 ? 'text-emerald-700' : 'text-red-600'}`}>
                                  {totNet < 0 ? '(' : ''}{fmt(totNet)}{totNet < 0 ? ')' : ''}
                                </td>
                                <td className="px-5 py-3 pr-6">
                                  <span className={`text-xs font-medium px-2 py-0.5 rounded-full ${margin >= 0 ? 'bg-emerald-50 text-emerald-700' : 'bg-red-50 text-red-700'}`}>
                                    {margin}%
                                  </span>
                                </td>
                              </tr>
                            );
                          })()}
                        </>
                      )}
                    </tbody>
                  </table>
                </div>
              </CardBody>
            </Card>
          </div>
        )}

        {/* ══════════════════════════════════════════════════════════════════ */}
        {/* TAB: All Entries                                                  */}
        {/* ══════════════════════════════════════════════════════════════════ */}
        {tab === 'entries' && (
          <div className="space-y-4">
            <div className="flex gap-3">
              <Select value={filterType} onChange={(e) => setFType(e.target.value)}>
                <option value="">All types</option>
                <option value="income">Income</option>
                <option value="expense">Expense</option>
                <option value="deposit">Deposit</option>
                <option value="receivable">Receivable</option>
                <option value="payable">Payable</option>
              </Select>
            </div>
            <Card>
              <CardBody className="p-0">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead>
                      <tr className="border-b border-slate-100 bg-slate-50">
                        {['Date', 'Type', 'Category', 'Description', 'Reference', 'Amount', ''].map((h) => (
                          <th key={h} className="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide whitespace-nowrap first:pl-6 last:pr-6">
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
                          <td colSpan={7} className="px-6 py-12 text-center text-sm text-slate-400">
                            No entries yet. Click <strong>Add Entry</strong> to record your first transaction.
                          </td>
                        </tr>
                      ) : (
                        entries.map((e) => (
                          <tr key={e.id} className="hover:bg-slate-50 transition-colors">
                            <td className="px-4 py-3 pl-6 text-xs text-slate-500 whitespace-nowrap">{formatDate(e.entry_date)}</td>
                            <td className="px-4 py-3">
                              <span className={`inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs font-medium capitalize ${ENTRY_COLORS[e.type]}`}>
                                {e.type}
                              </span>
                            </td>
                            <td className="px-4 py-3 text-slate-700 font-medium">{e.category}</td>
                            <td className="px-4 py-3 text-xs text-slate-500 max-w-[200px] truncate">{e.description || '—'}</td>
                            <td className="px-4 py-3 font-mono text-xs text-slate-400">{e.reference || '—'}</td>
                            <td className={`px-4 py-3 font-semibold tabular-nums whitespace-nowrap ${
                              e.type === 'expense' || e.type === 'payable' ? 'text-red-600' : 'text-emerald-700'
                            }`}>
                              {e.type === 'expense' || e.type === 'payable' ? '- ' : '+ '}{fmt(e.amount)}
                            </td>
                            <td className="px-4 py-3 pr-6">
                              <div className="flex gap-1">
                                <Button variant="ghost" size="sm" onClick={() => { setEditEntry(e); setShowModal(true); }}>
                                  <Pencil className="h-3.5 w-3.5" />
                                </Button>
                                <Button
                                  variant="ghost" size="sm"
                                  className="text-red-500 hover:text-red-700 hover:bg-red-50"
                                  onClick={() => deleteEntry(e.id)}
                                >
                                  <Trash2 className="h-3.5 w-3.5" />
                                </Button>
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
                      Showing {(page - 1) * PAGE + 1}–{Math.min(page * PAGE, entryTotal)} of {entryTotal}
                    </p>
                    <div className="flex gap-1">
                      <Button variant="outline" size="sm" onClick={() => setPage((p) => p - 1)} disabled={page === 1}>←</Button>
                      <Button variant="outline" size="sm" onClick={() => setPage((p) => p + 1)} disabled={page >= totalPages}>→</Button>
                    </div>
                  </div>
                )}
              </CardBody>
            </Card>
          </div>
        )}
      </div>

      {showModal && (
        <EntryModal
          entry={editEntry}
          onClose={() => { setShowModal(false); setEditEntry(null); }}
          onSaved={() => { setShowModal(false); setEditEntry(null); loadAll(); }}
        />
      )}
    </>
  );
}
