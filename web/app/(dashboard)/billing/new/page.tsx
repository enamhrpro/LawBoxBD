'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { ArrowLeft, Plus, Trash2 } from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Card, CardHeader, CardBody, CardFooter } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input, Textarea } from '@/components/ui/input';
import { billing as billingApi } from '@/lib/api';
import type { InvoiceItem } from '@/types';

interface LineItem extends InvoiceItem {
  _id: number;
}

let itemId = 0;

export default function NewInvoicePage() {
  const router = useRouter();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const [form, setForm] = useState({
    client_id: '',
    case_id: '',
    description: '',
    due_date: '',
    notes: '',
  });

  const [items, setItems] = useState<LineItem[]>([
    { _id: ++itemId, description: '', quantity: 1, unit_price: 0, total: 0 },
  ]);

  function updateForm(field: keyof typeof form, value: string) {
    setForm((f) => ({ ...f, [field]: value }));
  }

  function updateItem(id: number, field: keyof InvoiceItem, value: string | number) {
    setItems((prev) =>
      prev.map((item) => {
        if (item._id !== id) return item;
        const updated = { ...item, [field]: value };
        updated.total = Number((updated.quantity * updated.unit_price).toFixed(2));
        return updated;
      }),
    );
  }

  function addItem() {
    setItems((prev) => [...prev, { _id: ++itemId, description: '', quantity: 1, unit_price: 0, total: 0 }]);
  }

  function removeItem(id: number) {
    setItems((prev) => prev.filter((i) => i._id !== id));
  }

  const subtotal = items.reduce((acc, i) => acc + i.total, 0);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (items.length === 0) { setError('Add at least one line item.'); return; }
    setError('');
    setLoading(true);
    try {
      await billingApi.create({
        client_id: form.client_id,
        case_id: form.case_id || undefined,
        amount: subtotal,
        due_date: form.due_date || undefined,
        description: form.description,
        notes: form.notes || undefined,
        items: items.map(({ _id, ...i }) => i),
      });
      router.push('/billing');
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to create invoice.');
    } finally {
      setLoading(false);
    }
  }

  return (
    <>
      <Header
        title="New Invoice"
        onMenuClick={() => {}}
        actions={
          <Link href="/billing">
            <Button variant="ghost" size="sm"><ArrowLeft className="h-3.5 w-3.5" />Billing</Button>
          </Link>
        }
      />

      <div className="flex-1 p-4 lg:p-6 max-w-3xl">
        <form onSubmit={handleSubmit} className="space-y-6">
          {/* Client info */}
          <Card>
            <CardHeader>
              <h2 className="text-sm font-semibold text-slate-900">Invoice Details</h2>
            </CardHeader>
            <CardBody className="space-y-4">
              {error && (
                <div className="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">
                  {error}
                </div>
              )}
              <div className="grid sm:grid-cols-2 gap-4">
                <Input
                  label="Client ID *"
                  placeholder="Client UUID"
                  value={form.client_id}
                  onChange={(e) => updateForm('client_id', e.target.value)}
                  required
                />
                <Input
                  label="Case ID"
                  placeholder="Optional — link to a case"
                  value={form.case_id}
                  onChange={(e) => updateForm('case_id', e.target.value)}
                />
              </div>
              <Input
                label="Description *"
                placeholder="e.g. Legal services for Ahmed vs. Govt."
                value={form.description}
                onChange={(e) => updateForm('description', e.target.value)}
                required
              />
              <div className="grid sm:grid-cols-2 gap-4">
                <Input
                  label="Due date"
                  type="date"
                  value={form.due_date}
                  onChange={(e) => updateForm('due_date', e.target.value)}
                />
              </div>
            </CardBody>
          </Card>

          {/* Line items */}
          <Card>
            <CardHeader>
              <div className="flex items-center justify-between">
                <h2 className="text-sm font-semibold text-slate-900">Line Items</h2>
                <Button type="button" variant="outline" size="sm" onClick={addItem}>
                  <Plus className="h-3.5 w-3.5" /> Add item
                </Button>
              </div>
            </CardHeader>
            <CardBody className="p-0">
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead className="border-b border-slate-100 bg-slate-50">
                    <tr>
                      {['Description', 'Qty', 'Unit price (৳)', 'Total (৳)', ''].map((h) => (
                        <th key={h} className="px-4 py-2 text-left text-xs font-semibold text-slate-500 first:pl-6 last:pr-4">
                          {h}
                        </th>
                      ))}
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100">
                    {items.map((item) => (
                      <tr key={item._id}>
                        <td className="px-4 py-2 pl-6">
                          <input
                            type="text"
                            value={item.description}
                            onChange={(e) => updateItem(item._id, 'description', e.target.value)}
                            placeholder="Service description"
                            className="w-full min-w-[160px] rounded border border-slate-200 px-2 py-1 text-sm focus:outline-none focus:ring-1 focus:ring-brand-navy"
                            required
                          />
                        </td>
                        <td className="px-4 py-2 w-16">
                          <input
                            type="number"
                            min="1"
                            value={item.quantity}
                            onChange={(e) => updateItem(item._id, 'quantity', parseFloat(e.target.value) || 1)}
                            className="w-full rounded border border-slate-200 px-2 py-1 text-sm text-center focus:outline-none focus:ring-1 focus:ring-brand-navy"
                          />
                        </td>
                        <td className="px-4 py-2 w-32">
                          <input
                            type="number"
                            min="0"
                            step="0.01"
                            value={item.unit_price || ''}
                            onChange={(e) => updateItem(item._id, 'unit_price', parseFloat(e.target.value) || 0)}
                            placeholder="0"
                            className="w-full rounded border border-slate-200 px-2 py-1 text-sm text-right focus:outline-none focus:ring-1 focus:ring-brand-navy"
                          />
                        </td>
                        <td className="px-4 py-2 w-28 text-right font-medium text-slate-900">
                          {item.total.toLocaleString()}
                        </td>
                        <td className="px-4 py-2 pr-4 w-10">
                          {items.length > 1 && (
                            <button
                              type="button"
                              onClick={() => removeItem(item._id)}
                              className="text-slate-300 hover:text-red-500 transition-colors"
                            >
                              <Trash2 className="h-4 w-4" />
                            </button>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                  <tfoot className="border-t border-slate-200 bg-slate-50">
                    <tr>
                      <td colSpan={3} className="px-4 py-3 pl-6 text-right text-sm font-semibold text-slate-700">
                        Total
                      </td>
                      <td className="px-4 py-3 text-right text-base font-bold text-slate-900">
                        ৳{subtotal.toLocaleString()}
                      </td>
                      <td />
                    </tr>
                  </tfoot>
                </table>
              </div>
            </CardBody>
          </Card>

          {/* Notes + submit */}
          <Card>
            <CardBody>
              <Textarea
                label="Notes"
                placeholder="Payment terms, bank details, or any other notes…"
                value={form.notes}
                onChange={(e) => updateForm('notes', e.target.value)}
              />
            </CardBody>
            <CardFooter>
              <div className="flex justify-end gap-3 w-full">
                <Link href="/billing"><Button variant="secondary">Cancel</Button></Link>
                <Button type="submit" loading={loading}>Create invoice</Button>
              </div>
            </CardFooter>
          </Card>
        </form>
      </div>
    </>
  );
}
