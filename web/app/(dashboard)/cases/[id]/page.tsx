'use client';

import { useEffect, useState, useCallback } from 'react';
import { useParams, useRouter } from 'next/navigation';
import Link from 'next/link';
import { ArrowLeft, Plus, Calendar, Pencil, Trash2 } from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Card, CardHeader, CardBody } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input, Textarea } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { Modal } from '@/components/ui/modal';
import { CaseStatusBadge, PriorityBadge, HearingStatusBadge } from '@/components/ui/badge';
import { cases as casesApi, hearings as hearingsApi } from '@/lib/api';
import { formatDate, formatDateTime } from '@/lib/utils';
import { useAuth } from '@/hooks/use-auth';
import type { CaseDetail, CreateHearingRequest, HearingType } from '@/types';

export default function CaseDetailPage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const { hasRole } = useAuth();

  const [caseData, setCaseData] = useState<CaseDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [hearingModal, setHearingModal] = useState(false);
  const [hearingLoading, setHearingLoading] = useState(false);
  const [hearingError, setHearingError] = useState('');

  const [hearingForm, setHearingForm] = useState<CreateHearingRequest>({
    title: '',
    scheduled_at: '',
    court: '',
    type: 'Mention' as HearingType,
    room: '',
    purpose: '',
    notes: '',
  });

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await casesApi.get(id);
      setCaseData(res);
    } catch {
      router.push('/cases');
    } finally {
      setLoading(false);
    }
  }, [id, router]);

  useEffect(() => { load(); }, [load]);

  async function submitHearing(e: React.FormEvent) {
    e.preventDefault();
    setHearingError('');
    setHearingLoading(true);
    try {
      const sat = hearingForm.scheduled_at;
      const scheduledISO = sat ? (sat.length === 16 ? sat + ':00Z' : sat + 'Z') : sat;
      await hearingsApi.create(id, {
        ...hearingForm,
        scheduled_at: scheduledISO,
        room: hearingForm.room || undefined,
        purpose: hearingForm.purpose || undefined,
        notes: hearingForm.notes || undefined,
      });
      setHearingModal(false);
      setHearingForm({ title: '', scheduled_at: '', court: '', type: 'Mention', room: '', purpose: '', notes: '' });
      load();
    } catch (err: unknown) {
      setHearingError(err instanceof Error ? err.message : 'Failed to schedule hearing.');
    } finally {
      setHearingLoading(false);
    }
  }

  async function deleteCase() {
    if (!confirm('Delete this case permanently?')) return;
    await casesApi.remove(id);
    router.push('/cases');
  }

  const c = caseData;

  return (
    <>
      <Header
        title={loading ? 'Loading…' : (c?.title ?? 'Case')}
        onMenuClick={() => {}}
        actions={
          <Link href="/cases">
            <Button variant="ghost" size="sm"><ArrowLeft className="h-3.5 w-3.5" />Cases</Button>
          </Link>
        }
      />

      {loading ? (
        <div className="flex-1 p-6 space-y-4">
          {[1, 2, 3].map((i) => (
            <div key={i} className="h-32 rounded-xl bg-slate-100 animate-pulse" />
          ))}
        </div>
      ) : !c ? null : (
        <div className="flex-1 p-4 lg:p-6 space-y-6 max-w-5xl">
          {/* Case header card */}
          <Card>
            <CardBody>
              <div className="flex flex-wrap items-start gap-4">
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2 flex-wrap mb-2">
                    <span className="font-mono text-xs text-slate-500 bg-slate-100 px-2 py-0.5 rounded">
                      {c.case_number}
                    </span>
                    <CaseStatusBadge status={c.status} />
                    <PriorityBadge priority={c.priority} />
                  </div>
                  <h2 className="text-xl font-bold text-slate-900">{c.title}</h2>
                  <p className="text-sm text-slate-500 mt-1">{c.type} · {c.court}</p>
                  {c.description && (
                    <p className="text-sm text-slate-600 mt-3 leading-relaxed">{c.description}</p>
                  )}
                </div>
                {hasRole('masteradmin', 'admin') && (
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={deleteCase}
                    className="text-red-500 hover:text-red-700 hover:bg-red-50"
                  >
                    <Trash2 className="h-4 w-4" />
                  </Button>
                )}
              </div>

              <div className="mt-5 grid grid-cols-2 sm:grid-cols-4 gap-4 pt-4 border-t border-slate-100">
                {[
                  { label: 'Filed', value: formatDate(c.filed_date) },
                  { label: 'Next hearing', value: formatDate(c.next_hearing_date) },
                  { label: 'Judge', value: c.judge || '—' },
                  { label: 'Created', value: formatDate(c.created_at) },
                ].map(({ label, value }) => (
                  <div key={label}>
                    <p className="text-xs text-slate-500 mb-0.5">{label}</p>
                    <p className="text-sm font-medium text-slate-900">{value}</p>
                  </div>
                ))}
              </div>
            </CardBody>
          </Card>

          {/* Hearings */}
          <Card>
            <CardHeader>
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-semibold text-slate-900 flex items-center gap-2">
                  <Calendar className="h-4 w-4 text-slate-400" />
                  Hearings ({c.hearings?.length ?? 0})
                </h3>
                {hasRole('masteradmin', 'admin', 'advocate', 'clerk') && (
                  <Button size="sm" onClick={() => setHearingModal(true)}>
                    <Plus className="h-3.5 w-3.5" /> Schedule
                  </Button>
                )}
              </div>
            </CardHeader>
            <CardBody className="p-0">
              {(c.hearings ?? []).length === 0 ? (
                <p className="px-6 py-8 text-center text-sm text-slate-400">No hearings yet.</p>
              ) : (
                <ul className="divide-y divide-slate-100">
                  {c.hearings.map((h) => (
                    <li key={h.id} className="flex items-start gap-4 px-6 py-4">
                      <div className="flex-shrink-0 text-center w-10">
                        <p className="text-xs text-slate-400">
                          {new Date(h.scheduled_at).toLocaleDateString('en-BD', { month: 'short' })}
                        </p>
                        <p className="text-lg font-bold text-slate-900">
                          {new Date(h.scheduled_at).getDate()}
                        </p>
                      </div>
                      <div className="flex-1 min-w-0">
                        <div className="flex items-center gap-2 flex-wrap">
                          <p className="text-sm font-medium text-slate-900">{h.title}</p>
                          <HearingStatusBadge status={h.status} />
                        </div>
                        <p className="text-xs text-slate-500 mt-0.5">
                          {h.court}{h.room ? `, Room ${h.room}` : ''} · {formatDateTime(h.scheduled_at)}
                        </p>
                        <p className="text-xs text-slate-400 mt-0.5">{h.type}</p>
                        {h.notes && <p className="text-xs text-slate-600 mt-1 italic">{h.notes}</p>}
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </CardBody>
          </Card>
        </div>
      )}

      {/* Schedule hearing modal */}
      <Modal
        open={hearingModal}
        onClose={() => { setHearingModal(false); setHearingError(''); }}
        title="Schedule Hearing"
        size="lg"
        footer={
          <>
            <Button variant="secondary" onClick={() => setHearingModal(false)}>Cancel</Button>
            <Button form="hearing-form" type="submit" loading={hearingLoading}>Schedule</Button>
          </>
        }
      >
        <form id="hearing-form" onSubmit={submitHearing} className="space-y-4">
          {hearingError && (
            <div className="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">
              {hearingError}
            </div>
          )}
          <Input
            label="Title *"
            placeholder="e.g. Bail application hearing"
            value={hearingForm.title}
            onChange={(e) => setHearingForm((f) => ({ ...f, title: e.target.value }))}
            required
          />
          <div className="grid sm:grid-cols-2 gap-4">
            <Input
              label="Date & time *"
              type="datetime-local"
              value={hearingForm.scheduled_at}
              onChange={(e) => setHearingForm((f) => ({ ...f, scheduled_at: e.target.value }))}
              required
            />
            <Select
              label="Hearing type *"
              value={hearingForm.type}
              onChange={(e) => setHearingForm((f) => ({ ...f, type: e.target.value as HearingType }))}
            >
              {['Mention', 'Trial', 'Arguments', 'Judgment', 'Bail', 'Injunction', 'Other'].map((t) => (
                <option key={t} value={t}>{t}</option>
              ))}
            </Select>
          </div>
          <div className="grid sm:grid-cols-2 gap-4">
            <Input
              label="Court *"
              value={hearingForm.court}
              onChange={(e) => setHearingForm((f) => ({ ...f, court: e.target.value }))}
              placeholder="High Court, Dhaka"
              required
            />
            <Input
              label="Room"
              value={hearingForm.room}
              onChange={(e) => setHearingForm((f) => ({ ...f, room: e.target.value }))}
              placeholder="Courtroom 3"
            />
          </div>
          <Textarea
            label="Notes"
            value={hearingForm.notes}
            onChange={(e) => setHearingForm((f) => ({ ...f, notes: e.target.value }))}
            placeholder="Any notes for this hearing…"
            rows={2}
          />
        </form>
      </Modal>
    </>
  );
}
