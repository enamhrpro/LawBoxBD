'use client';

import { useState, useEffect, useCallback } from 'react';
import {
  Users, Briefcase, Bot, FileText, Receipt,
  BarChart2, Zap, Headphones, Save, CheckCircle, Info,
} from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Card, CardHeader, CardBody } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { plans as plansApi } from '@/lib/api';
import type { PlanFeature, UpdatePlanFeatureRequest, Plan } from '@/types';

// ── Config ────────────────────────────────────────────────────────────────────

const PLAN_META: Record<Plan, { label: string; color: string; desc: string }> = {
  starter:    { label: 'Starter',    color: 'border-slate-300 bg-slate-50',          desc: 'For small practices' },
  pro:        { label: 'Pro',        color: 'border-brand-navy bg-brand-navy/5',      desc: 'For growing chambers' },
  enterprise: { label: 'Enterprise', color: 'border-amber-400 bg-amber-50',           desc: 'Unlimited everything' },
};

interface FeatureDef {
  key: keyof UpdatePlanFeatureRequest;
  label: string;
  icon: React.ComponentType<{ className?: string }>;
  type: 'number' | 'toggle';
  hint?: string;
}

const FEATURES: FeatureDef[] = [
  { key: 'max_users',            label: 'Max team members',       icon: Users,      type: 'number', hint: '-1 = unlimited' },
  { key: 'max_cases',            label: 'Max active cases',       icon: Briefcase,  type: 'number', hint: '-1 = unlimited' },
  { key: 'ai_messages_per_month',label: 'AI messages / month',    icon: Bot,        type: 'number', hint: '-1 = unlimited' },
  { key: 'documents_per_month',  label: 'Documents / month',      icon: FileText,   type: 'number', hint: '-1 = unlimited' },
  { key: 'ai_enabled',           label: 'AI assistant',           icon: Bot,        type: 'toggle' },
  { key: 'billing_enabled',      label: 'Billing module',         icon: Receipt,    type: 'toggle' },
  { key: 'documents_enabled',    label: 'Document management',    icon: FileText,   type: 'toggle' },
  { key: 'advanced_reports',     label: 'Advanced reports',       icon: BarChart2,  type: 'toggle' },
  { key: 'api_access',           label: 'API access',             icon: Zap,        type: 'toggle' },
  { key: 'priority_support',     label: 'Priority support',       icon: Headphones, type: 'toggle' },
];

// ── Toggle switch ─────────────────────────────────────────────────────────────

function Toggle({ checked, onChange }: { checked: boolean; onChange: (v: boolean) => void }) {
  return (
    <button
      type="button"
      onClick={() => onChange(!checked)}
      className={`relative inline-flex h-6 w-10 items-center rounded-full transition-colors focus:outline-none ${
        checked ? 'bg-brand-navy' : 'bg-slate-200'
      }`}
    >
      <span
        className={`inline-block h-4 w-4 transform rounded-full bg-white shadow transition-transform ${
          checked ? 'translate-x-5' : 'translate-x-1'
        }`}
      />
    </button>
  );
}

// ── Plan card ─────────────────────────────────────────────────────────────────

function PlanCard({
  feature,
  onSave,
}: {
  feature: PlanFeature;
  onSave: (plan: string, req: UpdatePlanFeatureRequest) => Promise<void>;
}) {
  const meta = PLAN_META[feature.plan as Plan] ?? PLAN_META.starter;
  const [draft, setDraft] = useState<PlanFeature>({ ...feature });
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState(false);
  const [dirty, setDirty] = useState(false);

  function setNum(key: keyof UpdatePlanFeatureRequest, raw: string) {
    const n = parseInt(raw, 10);
    if (isNaN(n)) return;
    setDraft((d) => ({ ...d, [key]: n }));
    setDirty(true);
  }

  function setBool(key: keyof UpdatePlanFeatureRequest, val: boolean) {
    setDraft((d) => ({ ...d, [key]: val }));
    setDirty(true);
  }

  async function handleSave() {
    setSaving(true);
    const req: UpdatePlanFeatureRequest = {
      max_users: draft.max_users,
      max_cases: draft.max_cases,
      ai_messages_per_month: draft.ai_messages_per_month,
      documents_per_month: draft.documents_per_month,
      ai_enabled: draft.ai_enabled,
      billing_enabled: draft.billing_enabled,
      documents_enabled: draft.documents_enabled,
      advanced_reports: draft.advanced_reports,
      api_access: draft.api_access,
      priority_support: draft.priority_support,
    };
    try {
      await onSave(feature.plan, req);
      setSaved(true);
      setDirty(false);
      setTimeout(() => setSaved(false), 2000);
    } finally {
      setSaving(false);
    }
  }

  return (
    <Card className={`border-2 ${meta.color}`}>
      <CardHeader>
        <div className="flex items-start justify-between">
          <div>
            <h3 className="font-semibold text-slate-900">{meta.label}</h3>
            <p className="text-xs text-slate-500 mt-0.5">{meta.desc}</p>
          </div>
          <Button
            size="sm"
            disabled={!dirty || saving}
            onClick={handleSave}
            className="gap-1.5"
          >
            {saved ? (
              <><CheckCircle className="h-3.5 w-3.5" /> Saved</>
            ) : (
              <><Save className="h-3.5 w-3.5" /> {saving ? 'Saving…' : 'Save'}</>
            )}
          </Button>
        </div>
      </CardHeader>
      <CardBody className="p-0">
        <ul className="divide-y divide-slate-100">
          {FEATURES.map(({ key, label, icon: Icon, type, hint }) => (
            <li key={key} className="flex items-center justify-between px-6 py-3">
              <span className="flex items-center gap-2 text-sm text-slate-700">
                <Icon className="h-4 w-4 text-slate-400 flex-shrink-0" />
                <span>{label}</span>
                {hint && (
                  <span className="hidden lg:inline text-xs text-slate-400">({hint})</span>
                )}
              </span>
              {type === 'toggle' ? (
                <Toggle
                  checked={draft[key as keyof PlanFeature] as boolean}
                  onChange={(v) => setBool(key, v)}
                />
              ) : (
                <input
                  type="number"
                  min={-1}
                  value={draft[key as keyof PlanFeature] as number}
                  onChange={(e) => setNum(key, e.target.value)}
                  className="w-24 rounded-lg border border-slate-200 px-3 py-1.5 text-sm text-right focus:border-brand-navy focus:outline-none focus:ring-1 focus:ring-brand-navy"
                />
              )}
            </li>
          ))}
        </ul>
      </CardBody>
    </Card>
  );
}

// ── Page ──────────────────────────────────────────────────────────────────────

export default function PlansPage() {
  const [features, setFeatures] = useState<PlanFeature[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const load = useCallback(async () => {
    try {
      const data = await plansApi.list();
      setFeatures(data ?? []);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { load(); }, [load]);

  async function handleSave(plan: string, req: UpdatePlanFeatureRequest) {
    const updated = await plansApi.update(plan, req);
    setFeatures((prev) => prev.map((f) => (f.plan === plan ? updated : f)));
  }

  return (
    <>
      <Header title="Subscription Plans" />

      <div className="flex-1 p-4 lg:p-6 space-y-6">

        {/* Info banner */}
        <div className="flex items-start gap-3 rounded-xl bg-blue-50 border border-blue-200 px-4 py-3 text-sm text-blue-700">
          <Info className="h-4 w-4 mt-0.5 flex-shrink-0" />
          <p>
            Changes here update the feature limits for ALL chambers on that plan immediately.
            Existing chambers are not downgraded — limits apply on their next renewal or when they hit a limit.
          </p>
        </div>

        {loading && (
          <div className="grid lg:grid-cols-3 gap-6">
            {[1, 2, 3].map((i) => (
              <div key={i} className="h-96 rounded-xl border bg-slate-50 animate-pulse" />
            ))}
          </div>
        )}

        {error && (
          <div className="rounded-xl bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">
            {error}
          </div>
        )}

        {!loading && !error && (
          <div className="grid lg:grid-cols-3 gap-6">
            {features.map((f) => (
              <PlanCard key={f.plan} feature={f} onSave={handleSave} />
            ))}
          </div>
        )}
      </div>
    </>
  );
}
