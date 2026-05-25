'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { ArrowLeft } from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Card, CardHeader, CardBody, CardFooter } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input, Textarea } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { cases as casesApi } from '@/lib/api';
import type { CaseType, Priority } from '@/types';

export default function NewCasePage() {
  const router = useRouter();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const [form, setForm] = useState({
    title: '',
    type: '' as CaseType | '',
    client_id: '',
    court: '',
    judge: '',
    priority: 'medium' as Priority,
    filed_date: '',
    next_hearing_date: '',
    description: '',
  });

  function update(field: keyof typeof form, value: string) {
    setForm((f) => ({ ...f, [field]: value }));
  }

  // Convert browser date/datetime-local values to RFC3339 for the Go backend.
  function toISO(s: string): string | undefined {
    if (!s) return undefined;
    if (s.includes('T')) return s.length === 16 ? s + ':00Z' : s + 'Z';
    return s + 'T00:00:00Z';
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!form.type) { setError('Please select a case type.'); return; }
    setError('');
    setLoading(true);
    try {
      const res = await casesApi.create({
        title: form.title,
        type: form.type as CaseType,
        client_id: form.client_id,
        court: form.court,
        judge: form.judge || undefined,
        priority: form.priority,
        filed_date: toISO(form.filed_date),
        next_hearing_date: toISO(form.next_hearing_date),
        description: form.description || undefined,
      });
      router.push(`/cases/${res.id}`);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to create case.');
    } finally {
      setLoading(false);
    }
  }

  return (
    <>
      <Header
        title="New Case"
        onMenuClick={() => {}}
        actions={
          <Link href="/cases">
            <Button variant="ghost" size="sm"><ArrowLeft className="h-3.5 w-3.5" />Back</Button>
          </Link>
        }
      />

      <div className="flex-1 p-4 lg:p-6 max-w-3xl">
        <form onSubmit={handleSubmit}>
          <Card>
            <CardHeader>
              <h2 className="text-sm font-semibold text-slate-900">Case Information</h2>
              <p className="text-xs text-slate-500 mt-0.5">Fill in the details of the new case</p>
            </CardHeader>
            <CardBody className="space-y-5">
              {error && (
                <div className="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">
                  {error}
                </div>
              )}

              <Input
                label="Case title *"
                placeholder="e.g. Ahmed vs. Government of Bangladesh"
                value={form.title}
                onChange={(e) => update('title', e.target.value)}
                required
              />

              <div className="grid sm:grid-cols-2 gap-4">
                <Select
                  label="Case type *"
                  value={form.type}
                  onChange={(e) => update('type', e.target.value)}
                  placeholder="Select type"
                  required
                >
                  {['Civil', 'Criminal', 'Commercial', 'Family', 'Writ'].map((t) => (
                    <option key={t} value={t}>{t}</option>
                  ))}
                </Select>
                <Select
                  label="Priority"
                  value={form.priority}
                  onChange={(e) => update('priority', e.target.value)}
                >
                  <option value="low">Low</option>
                  <option value="medium">Medium</option>
                  <option value="high">High</option>
                </Select>
              </div>

              <Input
                label="Client ID"
                placeholder="Client UUID or reference"
                value={form.client_id}
                onChange={(e) => update('client_id', e.target.value)}
                hint="Enter the client's system ID (client lookup coming soon)"
              />

              <div className="grid sm:grid-cols-2 gap-4">
                <Input
                  label="Court *"
                  placeholder="e.g. High Court Division, Dhaka"
                  value={form.court}
                  onChange={(e) => update('court', e.target.value)}
                  required
                />
                <Input
                  label="Judge"
                  placeholder="Honourable Justice…"
                  value={form.judge}
                  onChange={(e) => update('judge', e.target.value)}
                />
              </div>

              <div className="grid sm:grid-cols-2 gap-4">
                <Input
                  label="Filed date"
                  type="date"
                  value={form.filed_date}
                  onChange={(e) => update('filed_date', e.target.value)}
                />
                <Input
                  label="Next hearing"
                  type="datetime-local"
                  value={form.next_hearing_date}
                  onChange={(e) => update('next_hearing_date', e.target.value)}
                />
              </div>

              <Textarea
                label="Description"
                placeholder="Brief summary of the case…"
                value={form.description}
                onChange={(e) => update('description', e.target.value)}
                rows={4}
              />
            </CardBody>
            <CardFooter>
              <div className="flex justify-end gap-3 w-full">
                <Link href="/cases">
                  <Button variant="secondary">Cancel</Button>
                </Link>
                <Button type="submit" loading={loading}>
                  Create case
                </Button>
              </div>
            </CardFooter>
          </Card>
        </form>
      </div>
    </>
  );
}
