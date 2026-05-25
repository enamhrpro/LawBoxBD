'use client';

import { Menu, Bell } from 'lucide-react';
import { useAuth } from '@/hooks/use-auth';
import { useSidebar } from '@/lib/sidebar-context';
import { initials } from '@/lib/utils';

interface HeaderProps {
  title: string;
  onMenuClick?: () => void;
  actions?: React.ReactNode;
}

export function Header({ title, onMenuClick, actions }: HeaderProps) {
  const { user } = useAuth();
  const { open } = useSidebar();
  const handleMenuClick = onMenuClick ?? open;

  return (
    <header className="sticky top-0 z-30 flex h-16 items-center gap-4 bg-white border-b border-slate-100 px-4 lg:px-6">
      {/* Mobile menu toggle */}
      <button
        onClick={handleMenuClick}
        className="p-2 rounded-lg text-slate-500 hover:bg-slate-100 transition-colors lg:hidden"
        aria-label="Open menu"
      >
        <Menu className="h-5 w-5" />
      </button>

      <h1 className="text-lg font-semibold text-slate-900 flex-1">{title}</h1>

      <div className="flex items-center gap-2">
        {actions}

        <button className="relative p-2 rounded-lg text-slate-500 hover:bg-slate-100 transition-colors">
          <Bell className="h-5 w-5" />
        </button>

        <div className="flex h-8 w-8 items-center justify-center rounded-full bg-brand-navy text-white text-xs font-semibold">
          {user ? initials(user.name) : '?'}
        </div>
      </div>
    </header>
  );
}
