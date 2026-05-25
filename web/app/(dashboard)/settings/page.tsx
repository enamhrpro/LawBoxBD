'use client';

import { useState, useEffect } from 'react';
import Link from 'next/link';
import {
  CheckCircle, X, Users, Briefcase, Bot, FileText,
  Receipt, BarChart2, Zap, Headphones, ExternalLink,
  RefreshCw, Sparkles,
} from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Card, CardHeader, CardBody, CardFooter } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { PlanBadge } from '@/components/ui/badge';
import { Modal } from '@/components/ui/modal';
import { useAuth } from '@/hooks/use-auth';
import { subscriptions, plans } from '@/lib/api';
import { formatCurrency, formatDate } from '@/lib/utils';
import type { Subscription, PlanFeature, Plan, BillingCycle, PaymentMethod } from '@/types';

// ── Helpers ───────────────────────────────────────────────────────────────────

function daysUntil(dateStr: string): number {
  return Math.max(0, Math.ceil((new Date(dateStr).getTime() - Date.now()) / 86_400_000));
}

function limitLabel(n: number): string {
  return n === -1 ? 'Unlimited' : n.toLocaleString();
}

const PLAN_COLOR: Record<string, string> = {
  starter:    'from-slate-500 to-slate-600',
  pro:        'from-brand-navy to-brand-navyLight',
  enterprise: 'from-amber-500 to-yellow-400',
};

const PLAN_PRICES: Record<Plan, { monthly: number; yearly: number }> = {
  starter:    { monthly: 999,  yearly: 9990 },
  pro:        { monthly: 2499, yearly: 24990 },
  enterprise: { monthly: 5999, yearly: 59990 },
};

const PLAN_LABELS: Record<Plan, string> = {
  starter:    'Starter',
  pro:        'Pro',
  enterprise: 'Enterprise',
};

// ── Feature rows definition ───────────────────────────────────────────────────

function featureRows(f: PlanFeature) {
  return [
    { icon: Users,     label: 'Team members',        value: limitLabel(f.max_users) },
    { icon: Briefcase, label: 'Active cases',         value: limitLabel(f.max_cases) },
    { icon: Bot,       label: 'AI messages / month',  value: limitLabel(f.ai_messages_per_month) },
    { icon: FileText,  label: 'Documents / month',    value: limitLabel(f.documents_per_month) },
    { icon: Bot,       label: 'AI assistant',         value: f.ai_enabled },
    { icon: Receipt,   label: 'Billing module',       value: f.billing_enabled },
    { icon: FileText,  label: 'Document management',  value: f.documents_enabled },
    { icon: BarChart2, label: 'Advanced reports',     value: f.advanced_reports },
    { icon: Zap,       label: 'API access',           value: f.api_access },
    { icon: Headphones,label: 'Priority support',     value: f.priority_support },
  ];
}

// ── Main page ─────────────────────────────────────────────────────────────────

export default function SettingsPage() {
  const { user, hasRole } = useAuth();
  const isMasterAdmin = hasRole('masteradmin');
  const isAdmin = hasRole('masteradmin', 'admin');

  const [subscription, setSubscription] = useState<Subscription | null>(null);
  const [planFeature, setPlanFeature] = useState<PlanFeature | null>(null);
  const [subLoading, setSubLoading] = useState(true);

  const [profileForm, setProfileForm] = useState({ name: user?.name ?? '', email: user?.email ?? '' });
  const [profileSaved, setProfileSaved] = useState(false);

  const [pwForm, setPwForm] = useState({ current: '', next: '', confirm: '' });
  const [pwError, setPwError] = useState('');
  const [pwSaved, setPwSaved] = useState(false);

  // ── Renew modal ──────────────────────────────────────────────────────────────
  const [renewModal, setRenewModal] = useState(false);
  const [renewLoading, setRenewLoading] = useState(false);
  const [renewError, setRenewError] = useState('');
  const [renewForm, setRenewForm] = useState<{ months: number; method: PaymentMethod; reference: string }>({
    months: 1, method: 'cash', reference: '',
  });

  // ── Change / Activate plan modal ─────────────────────────────────────────────
  const [planModal, setPlanModal] = useState(false);
  const [planLoading, setPlanLoading] = useState(false);
  const [planError, setPlanError] = useState('');
  const [planForm, setPlanForm] = useState<{
    plan: Plan; billing_cycle: BillingCycle; method: PaymentMethod; reference: string; auto_renew: boolean;
  }>({ plan: 'starter', billing_cycle: 'monthly', method: 'cash', reference: '', auto_renew: false });

  useEffect(() => {
    setProfileForm({ name: user?.name ?? '', email: user?.email ?? '' });
  }, [user]);

  async function loadSubscription() {
    try {
      const sub = await subscriptions.current();
      setSubscription(sub);
      const pf = await plans.get(sub.plan);
      setPlanFeature(pf);
    } catch {
      setSubscription(null);
      setPlanFeature(null);
    } finally {
      setSubLoading(false);
    }
  }

  useEffect(() => { loadSubscription(); }, []); // eslint-disable-line react-hooks/exhaustive-deps

  function saveProfile(e: React.FormEvent) {
    e.preventDefault();
    setProfileSaved(true);
    setTimeout(() => setProfileSaved(false), 2500);
  }

  function changePassword(e: React.FormEvent) {
    e.preventDefault();
    setPwError('');
    if (pwForm.next !== pwForm.confirm) { setPwError('New passwords do not match.'); return; }
    if (pwForm.next.length < 8) { setPwError('New password must be at least 8 characters.'); return; }
    setPwSaved(true);
    setPwForm({ current: '', next: '', confirm: '' });
    setTimeout(() => setPwSaved(false), 2500);
  }

  async function submitRenew(e: React.FormEvent) {
    e.preventDefault();
    if (!subscription) return;
    setRenewLoading(true);
    setRenewError('');
    try {
      await subscriptions.renew(subscription.id, {
        months: renewForm.months,
        method: renewForm.method,
        reference: renewForm.reference || undefined,
      });
      setRenewModal(false);
      setSubLoading(true);
      await loadSubscription();
    } catch (err: unknown) {
      setRenewError(err instanceof Error ? err.message : 'Failed to renew subscription.');
    } finally {
      setRenewLoading(false);
    }
  }

  async function submitPlan(e: React.FormEvent) {
    e.preventDefault();
    if (!user?.chamber_id) return;
    setPlanLoading(true);
    setPlanError('');
    try {
      // Cancel existing active subscription before creating new one
      if (subscription && subscription.status === 'active') {
        await subscriptions.cancel(subscription.id);
      }
      await subscriptions.create({
        chamber_id: user.chamber_id,
        plan: planForm.plan,
        billing_cycle: planForm.billing_cycle,
        auto_renew: planForm.auto_renew,
        method: planForm.method,
        reference: planForm.reference || undefined,
      });
      setPlanModal(false);
      setSubLoading(true);
      await loadSubscription();
    } catch (err: unknown) {
      setPlanError(err instanceof Error ? err.message : 'Failed to activate plan.');
    } finally {
      setPlanLoading(false);
    }
  }

  const days = subscription ? daysUntil(subscription.expires_at) : 0;
  const totalDays = subscription
    ? Math.max(1, Math.ceil((new Date(subscription.expires_at).getTime() - new Date(subscription.started_at).getTime()) / 86_400_000))
    : 1;
  const pct = Math.min(100, Math.round((days / totalDays) * 100));

  // Price preview for renew modal
  const renewPrice = (() => {
    if (!subscription) return 0;
    const p = PLAN_PRICES[subscription.plan];
    if (!p) return 0;
    const unitPrice = subscription.billing_cycle === 'yearly' ? p.yearly / 12 : p.monthly;
    return Math.round(unitPrice * renewForm.months);
  })();

  // Price preview for plan modal
  const planPrice = (() => {
    const p = PLAN_PRICES[planForm.plan];
    if (!p) return 0;
    return planForm.billing_cycle === 'yearly' ? p.yearly : p.monthly;
  })();

  const hasActiveSub = subscription && subscription.status === 'active';

  return (
    <>
      <Header title="Settings" />

      <div className="flex-1 p-4 lg:p-6 max-w-2xl space-y-6">

        {/* ── Subscription overview ── */}
        <Card>
          <CardHeader>
            <div className="flex items-center justify-between">
              <h2 className="text-sm font-semibold text-slate-900">Subscription</h2>
              {isMasterAdmin && (
                <Link href="/owner/plans">
                  <Button variant="ghost" size="sm" className="gap-1 text-xs">
                    <ExternalLink className="h-3 w-3" /> Manage plans
                  </Button>
                </Link>
              )}
            </div>
          </CardHeader>
          <CardBody>
            {subLoading ? (
              <div className="space-y-3">
                {[40, 60, 80].map((w) => (
                  <div key={w} className={`h-3 w-${w} rounded bg-slate-100 animate-pulse`} />
                ))}
              </div>
            ) : !subscription ? (
              <div className="space-y-4">
                <p className="text-sm text-slate-500">No active subscription found for this chamber.</p>
                {isAdmin && !isMasterAdmin && (
                  <Button size="sm" onClick={() => { setPlanError(''); setPlanModal(true); }}>
                    <Sparkles className="h-3.5 w-3.5" />
                    Activate a plan
                  </Button>
                )}
              </div>
            ) : (
              <div className="space-y-5">
                {/* Plan header */}
                <div className={`rounded-xl bg-gradient-to-r ${PLAN_COLOR[subscription.plan] ?? PLAN_COLOR.starter} p-4 text-white`}>
                  <div className="flex items-center justify-between mb-3">
                    <div>
                      <p className="text-xs opacity-80 uppercase tracking-wider">Current plan</p>
                      <p className="text-xl font-bold capitalize mt-0.5">{subscription.plan}</p>
                    </div>
                    <PlanBadge plan={subscription.plan} />
                  </div>
                  {/* Days remaining bar */}
                  <div>
                    <div className="flex justify-between text-xs opacity-80 mb-1">
                      <span>{days} days remaining</span>
                      <span>Expires {formatDate(subscription.expires_at)}</span>
                    </div>
                    <div className="h-1.5 rounded-full bg-white/20">
                      <div
                        className="h-1.5 rounded-full bg-white transition-all"
                        style={{ width: `${pct}%` }}
                      />
                    </div>
                  </div>
                </div>

                {/* Meta row */}
                <div className="grid grid-cols-3 gap-3 text-center">
                  {[
                    { label: 'Started',    value: formatDate(subscription.started_at) },
                    { label: 'Billing',    value: subscription.billing_cycle },
                    { label: 'Auto-renew', value: subscription.auto_renew ? 'On' : 'Off' },
                  ].map(({ label, value }) => (
                    <div key={label} className="rounded-lg bg-slate-50 px-3 py-2">
                      <p className="text-xs text-slate-500">{label}</p>
                      <p className="text-sm font-medium text-slate-900 capitalize mt-0.5">{value}</p>
                    </div>
                  ))}
                </div>

                {days <= 7 && (
                  <div className="flex items-center gap-2 rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">
                    <X className="h-4 w-4 flex-shrink-0" />
                    Your subscription expires in {days} day{days !== 1 ? 's' : ''}. Renew now to avoid interruption.
                  </div>
                )}

                {/* Action buttons */}
                {isAdmin && !isMasterAdmin && (
                  <div className="flex gap-2 flex-wrap pt-1 border-t border-slate-100">
                    {hasActiveSub && (
                      <Button
                        size="sm"
                        onClick={() => { setRenewError(''); setRenewModal(true); }}
                      >
                        <RefreshCw className="h-3.5 w-3.5" />
                        Renew subscription
                      </Button>
                    )}
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => { setPlanError(''); setPlanForm((f) => ({ ...f, plan: subscription.plan })); setPlanModal(true); }}
                    >
                      <Sparkles className="h-3.5 w-3.5" />
                      Change plan
                    </Button>
                  </div>
                )}
              </div>
            )}
          </CardBody>
        </Card>

        {/* ── Plan features ── */}
        {planFeature && (
          <Card>
            <CardHeader>
              <h2 className="text-sm font-semibold text-slate-900">
                What&apos;s included in your plan
              </h2>
            </CardHeader>
            <CardBody className="p-0">
              <ul className="divide-y divide-slate-100">
                {featureRows(planFeature).map(({ icon: Icon, label, value }) => (
                  <li key={label} className="flex items-center justify-between px-6 py-3">
                    <span className="flex items-center gap-2 text-sm text-slate-700">
                      <Icon className="h-4 w-4 text-slate-400 flex-shrink-0" />
                      {label}
                    </span>
                    <span className="text-sm font-medium">
                      {typeof value === 'boolean' ? (
                        value
                          ? <CheckCircle className="h-4 w-4 text-emerald-500" />
                          : <X className="h-4 w-4 text-slate-300" />
                      ) : (
                        <span className="text-slate-900">{value}</span>
                      )}
                    </span>
                  </li>
                ))}
              </ul>
            </CardBody>
          </Card>
        )}

        {/* ── Profile ── */}
        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold text-slate-900">Profile</h2>
            <p className="text-xs text-slate-500 mt-0.5">Update your display name and contact info</p>
          </CardHeader>
          <form onSubmit={saveProfile}>
            <CardBody className="space-y-4">
              <div className="flex items-center gap-4">
                <div className="flex h-14 w-14 items-center justify-center rounded-full bg-brand-navy text-white text-xl font-bold">
                  {(user?.name ?? 'U').charAt(0).toUpperCase()}
                </div>
                <div>
                  <p className="text-sm font-medium text-slate-900">{user?.name}</p>
                  <p className="text-xs text-slate-500 capitalize">{user?.role}</p>
                </div>
              </div>
              <Input
                label="Display name"
                value={profileForm.name}
                onChange={(e) => setProfileForm((f) => ({ ...f, name: e.target.value }))}
              />
              <Input
                label="Email"
                type="email"
                value={profileForm.email}
                onChange={(e) => setProfileForm((f) => ({ ...f, email: e.target.value }))}
              />
            </CardBody>
            <CardFooter>
              <div className="flex items-center gap-3 w-full justify-end">
                {profileSaved && (
                  <span className="flex items-center gap-1 text-xs text-emerald-600">
                    <CheckCircle className="h-3.5 w-3.5" /> Saved
                  </span>
                )}
                <Button type="submit">Save profile</Button>
              </div>
            </CardFooter>
          </form>
        </Card>

        {/* ── Password ── */}
        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold text-slate-900">Change Password</h2>
          </CardHeader>
          <form onSubmit={changePassword}>
            <CardBody className="space-y-4">
              {pwError && (
                <div className="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">
                  {pwError}
                </div>
              )}
              <Input label="Current password" type="password" value={pwForm.current}
                onChange={(e) => setPwForm((f) => ({ ...f, current: e.target.value }))} required />
              <Input label="New password" type="password" minLength={8} value={pwForm.next}
                onChange={(e) => setPwForm((f) => ({ ...f, next: e.target.value }))}
                hint="Minimum 8 characters" required />
              <Input label="Confirm new password" type="password" value={pwForm.confirm}
                onChange={(e) => setPwForm((f) => ({ ...f, confirm: e.target.value }))} required />
            </CardBody>
            <CardFooter>
              <div className="flex items-center gap-3 w-full justify-end">
                {pwSaved && (
                  <span className="flex items-center gap-1 text-xs text-emerald-600">
                    <CheckCircle className="h-3.5 w-3.5" /> Password updated
                  </span>
                )}
                <Button type="submit">Update password</Button>
              </div>
            </CardFooter>
          </form>
        </Card>

        {/* ── Account info ── */}
        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold text-slate-900">Account</h2>
          </CardHeader>
          <CardBody>
            <dl className="space-y-3 text-sm">
              {[
                { label: 'User ID',    value: user?.id },
                { label: 'Role',       value: <span className="capitalize">{user?.role}</span> },
                { label: 'Chamber ID', value: user?.chamber_id || '—' },
              ].map(({ label, value }) => (
                <div key={label} className="flex justify-between">
                  <dt className="text-slate-500">{label}</dt>
                  <dd className="font-mono text-xs text-slate-700 max-w-[220px] truncate text-right">{value}</dd>
                </div>
              ))}
            </dl>
          </CardBody>
        </Card>

      </div>

      {/* ── Renew subscription modal ── */}
      <Modal
        open={renewModal}
        onClose={() => setRenewModal(false)}
        title="Renew Subscription"
        size="sm"
        footer={
          <>
            <Button variant="secondary" onClick={() => setRenewModal(false)}>Cancel</Button>
            <Button form="renew-form" type="submit" loading={renewLoading}>Renew</Button>
          </>
        }
      >
        <form id="renew-form" onSubmit={submitRenew} className="space-y-4">
          {renewError && (
            <div className="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">
              {renewError}
            </div>
          )}

          {subscription && (
            <div className="rounded-lg bg-slate-50 px-4 py-3 text-sm">
              <p className="text-slate-500">Current plan</p>
              <p className="font-semibold text-slate-900 capitalize mt-0.5">
                {subscription.plan} — expires {formatDate(subscription.expires_at)}
              </p>
            </div>
          )}

          <Select
            label="Extend by *"
            value={String(renewForm.months)}
            onChange={(e) => setRenewForm((f) => ({ ...f, months: Number(e.target.value) }))}
          >
            {[1, 2, 3, 6, 12].map((m) => (
              <option key={m} value={m}>{m} month{m > 1 ? 's' : ''}</option>
            ))}
          </Select>

          <Select
            label="Payment method *"
            value={renewForm.method}
            onChange={(e) => setRenewForm((f) => ({ ...f, method: e.target.value as PaymentMethod }))}
          >
            {(['cash', 'bkash', 'bank_transfer', 'card'] as const).map((m) => (
              <option key={m} value={m}>{m.replace('_', ' ')}</option>
            ))}
          </Select>

          <Input
            label="Reference / transaction ID"
            value={renewForm.reference}
            onChange={(e) => setRenewForm((f) => ({ ...f, reference: e.target.value }))}
            placeholder="Optional"
          />

          {renewPrice > 0 && (
            <div className="rounded-lg bg-brand-navy/5 border border-brand-navy/10 px-4 py-3 flex items-center justify-between">
              <span className="text-sm text-slate-600">Amount due</span>
              <span className="text-lg font-bold text-brand-navy">{formatCurrency(renewPrice)}</span>
            </div>
          )}
        </form>
      </Modal>

      {/* ── Change / Activate plan modal ── */}
      <Modal
        open={planModal}
        onClose={() => setPlanModal(false)}
        title={hasActiveSub ? 'Change Plan' : 'Activate Plan'}
        size="sm"
        footer={
          <>
            <Button variant="secondary" onClick={() => setPlanModal(false)}>Cancel</Button>
            <Button form="plan-form" type="submit" loading={planLoading}>
              {hasActiveSub ? 'Switch plan' : 'Activate'}
            </Button>
          </>
        }
      >
        <form id="plan-form" onSubmit={submitPlan} className="space-y-4">
          {planError && (
            <div className="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">
              {planError}
            </div>
          )}

          {hasActiveSub && (
            <div className="rounded-lg bg-amber-50 border border-amber-200 px-4 py-3 text-sm text-amber-700">
              Switching plans will cancel your current <span className="font-semibold capitalize">{subscription?.plan}</span> subscription immediately and start the new one.
            </div>
          )}

          {/* Plan selector cards */}
          <div className="space-y-2">
            <p className="text-xs font-medium text-slate-500 uppercase tracking-wide">Select plan</p>
            {(['starter', 'pro', 'enterprise'] as const).map((p) => {
              const price = PLAN_PRICES[p];
              const selected = planForm.plan === p;
              return (
                <button
                  key={p}
                  type="button"
                  onClick={() => setPlanForm((f) => ({ ...f, plan: p }))}
                  className={`w-full text-left rounded-lg border px-4 py-3 transition-colors ${
                    selected
                      ? 'border-brand-navy bg-brand-navy/5 ring-1 ring-brand-navy'
                      : 'border-slate-200 hover:border-slate-300 bg-white'
                  }`}
                >
                  <div className="flex items-center justify-between">
                    <span className="font-semibold text-slate-900">{PLAN_LABELS[p]}</span>
                    <span className="text-sm text-slate-600">
                      {formatCurrency(price.monthly)}<span className="text-xs text-slate-400">/mo</span>
                    </span>
                  </div>
                  {planForm.billing_cycle === 'yearly' && (
                    <p className="text-xs text-emerald-600 mt-0.5">
                      {formatCurrency(price.yearly)}/yr — save {formatCurrency(price.monthly * 12 - price.yearly)}
                    </p>
                  )}
                </button>
              );
            })}
          </div>

          <Select
            label="Billing cycle *"
            value={planForm.billing_cycle}
            onChange={(e) => setPlanForm((f) => ({ ...f, billing_cycle: e.target.value as BillingCycle }))}
          >
            <option value="monthly">Monthly</option>
            <option value="yearly">Yearly (save ~17%)</option>
          </Select>

          <Select
            label="Payment method *"
            value={planForm.method}
            onChange={(e) => setPlanForm((f) => ({ ...f, method: e.target.value as PaymentMethod }))}
          >
            {(['cash', 'bkash', 'bank_transfer', 'card'] as const).map((m) => (
              <option key={m} value={m}>{m.replace('_', ' ')}</option>
            ))}
          </Select>

          <Input
            label="Reference / transaction ID"
            value={planForm.reference}
            onChange={(e) => setPlanForm((f) => ({ ...f, reference: e.target.value }))}
            placeholder="Optional"
          />

          <div className="rounded-lg bg-brand-navy/5 border border-brand-navy/10 px-4 py-3 flex items-center justify-between">
            <span className="text-sm text-slate-600">
              {planForm.billing_cycle === 'yearly' ? 'Annual charge' : 'Monthly charge'}
            </span>
            <span className="text-lg font-bold text-brand-navy">{formatCurrency(planPrice)}</span>
          </div>
        </form>
      </Modal>
    </>
  );
}
