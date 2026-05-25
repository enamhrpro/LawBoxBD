'use client';

import { useEffect, useState, useCallback } from 'react';
import Link from 'next/link';
import { Plus, ChevronLeft, ChevronRight, CreditCard } from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Button } from '@/components/ui/button';
import { Select } from '@/components/ui/select';
import { Input } from '@/components/ui/input';
import { Card, StatCard } from '@/components/ui/card';
import { InvoiceStatusBadge } from '@/components/ui/badge';
import { Modal } from '@/components/ui/modal';
import { billing as billingApi } from '@/lib/api';
import { formatCurrency, formatDate } from '@/lib/utils';
import { useAuth } from '@/hooks/use-auth';
import type { Invoice, InvoiceStatus, InvoiceStats, RecordPaymentRequest, PaymentMethod } from '@/types';

const PAGE_SIZE = 15;

export default function BillingPage() {
  const { hasRole } = useAuth();
  const canCreate = hasRole('masteradmin', 'admin', 'advocate');

  const [invoices, setInvoices] = useState<Invoice[]>([]);
  const [stats, setStats] = useState<InvoiceStats | null>(null);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [statusFilter, setStatusFilter] = useState<InvoiceStatus | ''>('');

  const [payModal, setPayModal] = useState(false);
  const [payInvoice, setPayInvoice] = useState<Invoice | null>(null);
  const [payLoading, setPayLoading] = useState(false);
  const [payError, setPayError] = useState('');
  const [payForm, setPayForm] = useState<RecordPaymentRequest>({
    amount: 0,
    method: 'cash',
    reference: '',
    notes: '',
  });

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [listRes, statsRes] = await Promise.allSettled([
        billingApi.list({ status: statusFilter || undefined, page, limit: PAGE_SIZE }),
        billingApi.stats(),
      ]);
      if (listRes.status === 'fulfilled') {
        setInvoices(listRes.value.data);
        setTotal(listRes.value.count);
      }
      if (statsRes.status === 'fulfilled') {
        setStats(statsRes.value);
      }
    } finally {
      setLoading(false);
    }
  }, [statusFilter, page]);

  useEffect(() => { load(); }, [load]);
  useEffect(() => { setPage(1); }, [statusFilter]);

  function openPayModal(inv: Invoice) {
    setPayInvoice(inv);
    setPayForm({ amount: inv.balance, method: 'cash', reference: '', notes: '' });
    setPayError('');
    setPayModal(true);
  }

  async function submitPayment(e: React.FormEvent) {
    e.preventDefault();
    if (!payInvoice) return;
    setPayLoading(true);
    setPayError('');
    try {
      await billingApi.recordPayment(payInvoice.id, {
        ...payForm,
        reference: payForm.reference || undefined,
        notes: payForm.notes || undefined,
      });
      setPayModal(false);
      load();
    } catch (err: unknown) {
      setPayError(err instanceof Error ? err.message : 'Payment recording failed.');
    } finally {
      setPayLoading(false);
    }
  }

  const totalPages = Math.ceil(total / PAGE_SIZE);

  return (
    <>
      <Header
        title="Billing"
        onMenuClick={() => {}}
        actions={
          canCreate ? (
            <Link href="/billing/new">
              <Button size="sm"><Plus className="h-3.5 w-3.5" />New invoice</Button>
            </Link>
          ) : undefined
        }
      />

      <div className="flex-1 p-4 lg:p-6 space-y-6">
        {/* Stats */}
        <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
          <StatCard
            label="Total billed"
            value={loading ? '—' : formatCurrency(stats?.total_billed ?? 0)}
            color="blue"
          />
          <StatCard
            label="Collected"
            value={loading ? '—' : formatCurrency(stats?.total_paid ?? 0)}
            color="green"
          />
          <StatCard
            label="Outstanding"
            value={loading ? '—' : formatCurrency(stats?.total_due ?? 0)}
            color="amber"
          />
          <StatCard
            label="Overdue"
            value={loading ? '—' : (stats?.overdue_count ?? 0)}
            sub="invoices"
            color="red"
          />
        </div>

        {/* Filters + table */}
        <Card>
          <div className="px-4 py-3 border-b border-slate-100 flex flex-wrap gap-3 items-center">
            <Select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value as InvoiceStatus | '')}
              className="w-40"
            >
              <option value="">All statuses</option>
              {(['unpaid', 'partial', 'paid', 'overdue', 'cancelled'] as const).map((s) => (
                <option key={s} value={s}>{s.charAt(0).toUpperCase() + s.slice(1)}</option>
              ))}
            </Select>
            <span className="text-xs text-slate-400 ml-auto">{total} invoice{total !== 1 ? 's' : ''}</span>
          </div>

          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b border-slate-100 bg-slate-50">
                  {['Invoice #', 'Description', 'Amount', 'Paid', 'Balance', 'Status', 'Due date', ''].map(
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
                  Array.from({ length: 5 }).map((_, i) => (
                    <tr key={i}>
                      {Array.from({ length: 8 }).map((_, j) => (
                        <td key={j} className="px-4 py-3 first:pl-6 last:pr-6">
                          <div className="h-3 w-full rounded bg-slate-100 animate-pulse" />
                        </td>
                      ))}
                    </tr>
                  ))
                ) : invoices.length === 0 ? (
                  <tr>
                    <td colSpan={8} className="px-6 py-12 text-center text-slate-400 text-sm">
                      No invoices found.{' '}
                      {canCreate && (
                        <Link href="/billing/new" className="text-brand-navy hover:underline">
                          Create your first invoice →
                        </Link>
                      )}
                    </td>
                  </tr>
                ) : (
                  invoices.map((inv) => (
                    <tr key={inv.id} className="hover:bg-slate-50 transition-colors">
                      <td className="px-4 py-3 pl-6 font-mono text-xs text-slate-500 whitespace-nowrap">
                        {inv.invoice_number}
                      </td>
                      <td className="px-4 py-3 max-w-[180px] truncate text-slate-700">
                        {inv.description || '—'}
                      </td>
                      <td className="px-4 py-3 font-medium text-slate-900 whitespace-nowrap">
                        {formatCurrency(inv.amount)}
                      </td>
                      <td className="px-4 py-3 text-emerald-700 whitespace-nowrap">
                        {formatCurrency(inv.paid)}
                      </td>
                      <td className="px-4 py-3 font-medium whitespace-nowrap"
                        style={{ color: inv.balance > 0 ? '#b45309' : '#059669' }}>
                        {formatCurrency(inv.balance)}
                      </td>
                      <td className="px-4 py-3 whitespace-nowrap">
                        <InvoiceStatusBadge status={inv.status} />
                      </td>
                      <td className="px-4 py-3 text-slate-500 text-xs whitespace-nowrap">
                        {formatDate(inv.due_date)}
                      </td>
                      <td className="px-4 py-3 pr-6 whitespace-nowrap">
                        {canCreate && inv.status !== 'paid' && inv.status !== 'cancelled' && (
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => openPayModal(inv)}
                          >
                            <CreditCard className="h-3.5 w-3.5" />
                            Pay
                          </Button>
                        )}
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

      {/* Record payment modal */}
      <Modal
        open={payModal}
        onClose={() => setPayModal(false)}
        title={`Record Payment — ${payInvoice?.invoice_number}`}
        size="sm"
        footer={
          <>
            <Button variant="secondary" onClick={() => setPayModal(false)}>Cancel</Button>
            <Button form="pay-form" type="submit" loading={payLoading}>Record</Button>
          </>
        }
      >
        <form id="pay-form" onSubmit={submitPayment} className="space-y-4">
          {payError && (
            <div className="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">
              {payError}
            </div>
          )}
          <div className="rounded-lg bg-slate-50 px-4 py-3 text-sm">
            <p className="text-slate-500">Outstanding balance</p>
            <p className="text-xl font-bold text-slate-900 mt-0.5">
              {formatCurrency(payInvoice?.balance ?? 0)}
            </p>
          </div>
          <Input
            label="Amount *"
            type="number"
            min="1"
            step="0.01"
            value={payForm.amount || ''}
            onChange={(e) => setPayForm((f) => ({ ...f, amount: parseFloat(e.target.value) || 0 }))}
            required
          />
          <Select
            label="Payment method *"
            value={payForm.method}
            onChange={(e) => setPayForm((f) => ({ ...f, method: e.target.value as PaymentMethod }))}
          >
            {(['cash', 'bkash', 'bank_transfer', 'stripe', 'card'] as const).map((m) => (
              <option key={m} value={m}>{m.replace('_', ' ')}</option>
            ))}
          </Select>
          <Input
            label="Reference / transaction ID"
            value={payForm.reference}
            onChange={(e) => setPayForm((f) => ({ ...f, reference: e.target.value }))}
            placeholder="Optional"
          />
        </form>
      </Modal>
    </>
  );
}
