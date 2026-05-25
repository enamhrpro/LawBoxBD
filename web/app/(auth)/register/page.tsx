'use client';

import { useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { Eye, EyeOff, CheckCircle } from 'lucide-react';
import { useAuth } from '@/hooks/use-auth';
import { auth, chambers as chambersApi } from '@/lib/api';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';

const STEPS = ['Account', 'Details', 'Done'];

export default function RegisterPage() {
  const router = useRouter();
  const { login } = useAuth();

  const [step, setStep] = useState(0);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [showPw, setShowPw] = useState(false);

  const [form, setForm] = useState({
    name: '',
    email: '',
    password: '',
    confirmPassword: '',
    role: 'admin' as const,
    firmName: '',
    phone: '',
  });

  function update(field: keyof typeof form, value: string) {
    setForm((f) => ({ ...f, [field]: value }));
  }

  async function handleStep1(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    if (form.password !== form.confirmPassword) {
      setError('Passwords do not match.');
      return;
    }
    if (form.password.length < 8) {
      setError('Password must be at least 8 characters.');
      return;
    }
    setStep(1);
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      await auth.register({
        name: form.name,
        email: form.email,
        password: form.password,
        role: form.role,
      });
      // Initial login to get a token (chamber_id will be empty at this point)
      await login(form.email, form.password);

      // If a firm name was provided, create the chamber and link it to this user.
      // Then re-login so the new JWT carries the correct chamber_id.
      if (form.firmName.trim()) {
        await chambersApi.setup({
          firm_name: form.firmName.trim(),
          admin_name: form.name,
          email: form.email,
          phone: form.phone || undefined,
        });
        // Re-login to get a fresh JWT that includes the new chamber_id.
        await login(form.email, form.password);
      }

      setStep(2);
      setTimeout(() => router.push('/dashboard'), 1800);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Registration failed.');
      setStep(0);
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="bg-white rounded-2xl shadow-xl p-8">
      {/* Step indicator */}
      <div className="flex items-center gap-2 mb-6">
        {STEPS.map((label, i) => (
          <div key={label} className="flex items-center gap-2 flex-1">
            <div
              className={`flex h-6 w-6 items-center justify-center rounded-full text-xs font-semibold flex-shrink-0 ${
                i < step
                  ? 'bg-emerald-500 text-white'
                  : i === step
                  ? 'bg-brand-navy text-white'
                  : 'bg-slate-100 text-slate-400'
              }`}
            >
              {i < step ? '✓' : i + 1}
            </div>
            <span
              className={`text-xs font-medium hidden sm:block ${
                i === step ? 'text-slate-900' : 'text-slate-400'
              }`}
            >
              {label}
            </span>
            {i < STEPS.length - 1 && (
              <div className={`flex-1 h-px ${i < step ? 'bg-emerald-400' : 'bg-slate-200'}`} />
            )}
          </div>
        ))}
      </div>

      {step === 2 ? (
        <div className="text-center py-6">
          <CheckCircle className="h-12 w-12 text-emerald-500 mx-auto mb-4" />
          <h2 className="text-xl font-bold text-slate-900 mb-2">Welcome to LawBox!</h2>
          <p className="text-sm text-slate-500">Your account is ready. Redirecting to your dashboard…</p>
        </div>
      ) : (
        <>
          <div className="mb-6">
            <h1 className="text-2xl font-bold text-slate-900">
              {step === 0 ? 'Create your account' : 'Your details'}
            </h1>
            <p className="text-sm text-slate-500 mt-1">
              {step === 0 ? 'Set up your LawBox account in minutes.' : 'A few more details to get started.'}
            </p>
          </div>

          {error && (
            <div className="mb-4 rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">
              {error}
            </div>
          )}

          {step === 0 && (
            <form onSubmit={handleStep1} className="space-y-4">
              <Input
                label="Full name"
                placeholder="A.K.M. Rahman"
                value={form.name}
                onChange={(e) => update('name', e.target.value)}
                required
              />
              <Input
                label="Email address"
                type="email"
                placeholder="you@lawfirm.com"
                value={form.email}
                onChange={(e) => update('email', e.target.value)}
                required
              />
              <div className="space-y-1">
                <label className="block text-sm font-medium text-slate-700">Password</label>
                <div className="relative">
                  <input
                    type={showPw ? 'text' : 'password'}
                    value={form.password}
                    onChange={(e) => update('password', e.target.value)}
                    placeholder="Min. 8 characters"
                    required
                    minLength={8}
                    className="block w-full rounded-lg border border-slate-200 bg-white px-3 py-2 pr-10 text-sm text-slate-900 placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-brand-navy focus:border-transparent"
                  />
                  <button type="button" onClick={() => setShowPw((p) => !p)} className="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600" tabIndex={-1}>
                    {showPw ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
                  </button>
                </div>
              </div>
              <Input
                label="Confirm password"
                type={showPw ? 'text' : 'password'}
                placeholder="Re-enter password"
                value={form.confirmPassword}
                onChange={(e) => update('confirmPassword', e.target.value)}
                required
              />
              <Button type="submit" className="w-full" size="lg">Continue</Button>
            </form>
          )}

          {step === 1 && (
            <form onSubmit={handleSubmit} className="space-y-4">
              <Select
                label="Your role"
                value={form.role}
                onChange={(e) => update('role', e.target.value)}
              >
                <option value="admin">Admin (Chamber Head)</option>
                <option value="advocate">Advocate / Lawyer</option>
                <option value="clerk">Clerk / Support</option>
              </Select>
              <Input
                label="Law firm name"
                placeholder="Rahman & Associates"
                value={form.firmName}
                onChange={(e) => update('firmName', e.target.value)}
                hint="Can be updated later in settings"
              />
              <Input
                label="Phone (optional)"
                type="tel"
                placeholder="+880 1700 000000"
                value={form.phone}
                onChange={(e) => update('phone', e.target.value)}
              />
              <div className="flex gap-3 pt-1">
                <Button type="button" variant="secondary" className="flex-1" onClick={() => setStep(0)}>
                  Back
                </Button>
                <Button type="submit" loading={loading} className="flex-1">
                  Create account
                </Button>
              </div>
            </form>
          )}
        </>
      )}

      <p className="mt-6 text-center text-sm text-slate-500">
        Already have an account?{' '}
        <Link href="/login" className="font-medium text-brand-navy hover:underline">
          Sign in
        </Link>
      </p>
    </div>
  );
}
