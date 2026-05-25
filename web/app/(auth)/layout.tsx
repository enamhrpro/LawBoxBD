import { Scale } from 'lucide-react';

export default function AuthLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="min-h-screen bg-gradient-to-br from-brand-navy via-slate-800 to-slate-900 flex">
      {/* Left branding panel (hidden on mobile) */}
      <div className="hidden lg:flex flex-col w-[480px] flex-shrink-0 p-12 justify-between">
        <div className="flex items-center gap-3">
          <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-brand-gold/20">
            <Scale className="h-5 w-5 text-brand-gold" />
          </div>
          <span className="text-xl font-bold text-white">LawBox</span>
        </div>

        <div>
          <blockquote className="text-2xl font-semibold text-white leading-snug mb-4">
            "Justice delayed is justice denied."
          </blockquote>
          <p className="text-slate-400 text-sm">
            Streamline your practice. Manage cases, hearings, and clients from one platform built for Bangladesh law firms.
          </p>
          <div className="mt-8 flex gap-4">
            {['3 000+\nCases managed', '200+\nLaw firms', '৳2 Cr+\nBilled monthly'].map((item) => {
              const [num, label] = item.split('\n');
              return (
                <div key={label} className="flex-1 p-4 rounded-xl bg-white/5 border border-white/10">
                  <p className="text-xl font-bold text-brand-gold">{num}</p>
                  <p className="text-xs text-slate-400 mt-0.5">{label}</p>
                </div>
              );
            })}
          </div>
        </div>

        <p className="text-xs text-slate-500">
          © {new Date().getFullYear()} LawBox Bangladesh. All rights reserved.
        </p>
      </div>

      {/* Right form panel */}
      <div className="flex-1 flex items-center justify-center p-6">
        <div className="w-full max-w-[440px]">
          {/* Mobile logo */}
          <div className="flex items-center gap-2 mb-8 lg:hidden">
            <Scale className="h-6 w-6 text-brand-gold" />
            <span className="text-lg font-bold text-white">LawBox</span>
          </div>
          {children}
        </div>
      </div>
    </div>
  );
}
