'use client';

import { useState, useEffect } from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import {
  LayoutDashboard, Briefcase, Receipt, Building2,
  Settings, LogOut, Scale, Users, FileText,
  Calendar, Bot, X, Activity, UsersRound, TrendingUp, CreditCard,
  BookOpen, Search, ScanText, GitBranch, BarChart3, ShieldCheck, Bell,
  ChevronLeft, ChevronRight, ChevronDown,
} from 'lucide-react';
import { cn, initials } from '@/lib/utils';
import { useAuth } from '@/hooks/use-auth';
import type { Role } from '@/types';

interface NavItem {
  label: string;
  href: string;
  icon: React.ComponentType<{ className?: string }>;
  roles: Role[];
  section?: string;
}

const ALL_ROLES: Role[] = ['masteradmin', 'admin', 'advocate', 'clerk', 'client', 'accountant'];
const LEGAL_ROLES: Role[] = ['masteradmin', 'admin', 'advocate'];
const ADMIN_ROLES: Role[] = ['masteradmin', 'admin'];

const NAV_ITEMS: NavItem[] = [
  { label: 'Platform',      href: '/owner',            icon: Activity,        roles: ['masteradmin'], section: 'Super Admin' },
  { label: 'All Users',     href: '/owner/users',      icon: UsersRound,      roles: ['masteradmin'] },
  { label: 'Revenue',       href: '/owner/revenue',    icon: TrendingUp,      roles: ['masteradmin'] },
  { label: 'Plans',         href: '/owner/plans',      icon: CreditCard,      roles: ['masteradmin'] },

  { label: 'Dashboard',     href: '/dashboard',        icon: LayoutDashboard, roles: ALL_ROLES,       section: 'Core' },
  { label: 'Cases',         href: '/cases',            icon: Briefcase,       roles: ALL_ROLES },
  { label: 'Hearings',      href: '/hearings',         icon: Calendar,        roles: ['masteradmin', 'admin', 'advocate', 'clerk', 'accountant'] },
  { label: 'Billing',       href: '/billing',          icon: Receipt,         roles: ['masteradmin', 'admin', 'advocate', 'client', 'accountant'] },
  { label: 'Documents',     href: '/documents',        icon: FileText,        roles: ALL_ROLES },

  { label: 'AI Assistant',  href: '/ai',               icon: Bot,             roles: LEGAL_ROLES,     section: 'AI & Research' },
  { label: 'Legal Search',  href: '/legal-search',     icon: Search,          roles: LEGAL_ROLES },
  { label: 'Knowledge Base',href: '/knowledge',        icon: BookOpen,        roles: LEGAL_ROLES },
  { label: 'OCR & Analysis',href: '/ocr',              icon: ScanText,        roles: LEGAL_ROLES },

  { label: 'Workflows',     href: '/workflows',        icon: GitBranch,       roles: ADMIN_ROLES,     section: 'Operations' },
  { label: 'Notifications', href: '/notifications',    icon: Bell,            roles: ALL_ROLES },

  { label: 'Analytics',     href: '/analytics',        icon: BarChart3,       roles: ADMIN_ROLES,     section: 'Insights' },
  { label: 'Audit Log',     href: '/audit',            icon: ShieldCheck,     roles: ADMIN_ROLES },

  { label: 'Team',          href: '/chambers',         icon: Users,           roles: ADMIN_ROLES,     section: 'Team & Settings' },
  { label: 'Chambers',      href: '/chambers',         icon: Building2,       roles: ['masteradmin'] },
  { label: 'Settings',      href: '/settings',         icon: Settings,        roles: ALL_ROLES },
];

interface SidebarProps {
  mobileOpen?: boolean;
  onClose?: () => void;
}

function NavLink({
  item,
  active,
  collapsed,
  onClick,
}: {
  item: NavItem;
  active: boolean;
  collapsed: boolean;
  onClick?: () => void;
}) {
  return (
    <div className="relative group/navitem">
      <Link
        href={item.href}
        onClick={onClick}
        className={cn(
          'flex items-center gap-3 rounded-lg text-sm font-medium transition-colors',
          collapsed ? 'justify-center px-0 py-2.5 w-10 mx-auto' : 'px-3 py-2.5',
          active
            ? 'bg-white/10 text-white border-l-2 border-brand-gold'
            : 'text-slate-400 hover:bg-white/5 hover:text-white',
          active && collapsed && 'border-l-0 bg-white/10',
        )}
      >
        <item.icon className="h-4 w-4 flex-shrink-0" />
        {!collapsed && item.label}
      </Link>

      {/* Tooltip shown when collapsed */}
      {collapsed && (
        <div className="absolute left-full top-1/2 -translate-y-1/2 ml-3 z-50 pointer-events-none opacity-0 group-hover/navitem:opacity-100 transition-opacity duration-150">
          <div className="bg-slate-800 text-white text-xs font-medium rounded-lg px-3 py-1.5 whitespace-nowrap shadow-lg border border-slate-700">
            {item.label}
            {/* Arrow */}
            <span className="absolute right-full top-1/2 -translate-y-1/2 border-4 border-transparent border-r-slate-800" />
          </div>
        </div>
      )}
    </div>
  );
}

export function Sidebar({ mobileOpen, onClose }: SidebarProps) {
  const pathname = usePathname();
  const { user, logout } = useAuth();
  const [collapsed, setCollapsed] = useState(false);
  const [hiddenSections, setHiddenSections] = useState<Set<string>>(new Set());

  // Persist collapse state and hidden sections
  useEffect(() => {
    const saved = localStorage.getItem('lb_sidebar_collapsed');
    if (saved === 'true') setCollapsed(true);
    const savedSections = localStorage.getItem('lb_sidebar_hidden_sections');
    if (savedSections) {
      try { setHiddenSections(new Set(JSON.parse(savedSections))); } catch { /* ignore */ }
    }
  }, []);

  function toggleCollapse() {
    setCollapsed((v) => {
      const next = !v;
      localStorage.setItem('lb_sidebar_collapsed', String(next));
      return next;
    });
  }

  function toggleSection(section: string) {
    setHiddenSections((prev) => {
      const next = new Set(prev);
      if (next.has(section)) next.delete(section);
      else next.add(section);
      localStorage.setItem('lb_sidebar_hidden_sections', JSON.stringify(Array.from(next)));
      return next;
    });
  }

  // Deduplicate nav items and filter by role
  const seen = new Set<string>();
  const navItems = NAV_ITEMS.filter((item) => {
    if (!user || !item.roles.includes(user.role)) return false;
    if (seen.has(item.href)) return false;
    seen.add(item.href);
    return true;
  });

  // Group items into sections preserving order
  type SectionGroup = { name: string; items: NavItem[] };
  const sections: SectionGroup[] = [];
  let currentSection: SectionGroup | null = null;
  for (const item of navItems) {
    if (item.section) {
      currentSection = { name: item.section, items: [] };
      sections.push(currentSection);
    }
    currentSection?.items.push(item);
  }

  const sidebarContent = (isCollapsed: boolean, forMobile = false) => (
    <div className="flex flex-col h-full">
      {/* Logo */}
      <div className={cn(
        'flex items-center border-b border-slate-800',
        isCollapsed ? 'justify-center px-0 py-5' : 'gap-3 px-5 py-5',
      )}>
        <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-brand-gold/20 flex-shrink-0">
          <Scale className="h-5 w-5 text-brand-gold" />
        </div>
        {!isCollapsed && (
          <span className="font-bold text-lg text-white tracking-tight">LawBox</span>
        )}
        {/* Mobile close */}
        {forMobile && onClose && (
          <button onClick={onClose} className="ml-auto p-1 rounded text-slate-400 hover:text-white">
            <X className="h-5 w-5" />
          </button>
        )}
      </div>

      {/* Navigation */}
      <nav className={cn('flex-1 overflow-y-auto py-4', isCollapsed ? 'px-1 space-y-1' : 'px-3 space-y-0.5')}>
        {sections.map((section) => {
          const isSectionHidden = hiddenSections.has(section.name);
          return (
            <div key={section.name}>
              {/* Section header */}
              {!isCollapsed ? (
                <button
                  onClick={() => toggleSection(section.name)}
                  className="mt-4 mb-1 w-full flex items-center justify-between px-3 group"
                >
                  <span className="text-[10px] font-semibold uppercase tracking-widest text-slate-500 group-hover:text-slate-400 transition-colors">
                    {section.name}
                  </span>
                  <ChevronDown className={cn(
                    'h-3 w-3 text-slate-600 group-hover:text-slate-400 transition-all duration-200',
                    isSectionHidden && '-rotate-90',
                  )} />
                </button>
              ) : (
                <div className="my-2 mx-2 border-t border-slate-700/60" />
              )}

              {/* Section items */}
              {!isSectionHidden && section.items.map((item) => {
                const active = pathname === item.href || pathname.startsWith(item.href + '/');
                return (
                  <NavLink
                    key={item.href + item.label}
                    item={item}
                    active={active}
                    collapsed={isCollapsed}
                    onClick={forMobile ? onClose : undefined}
                  />
                );
              })}
            </div>
          );
        })}
      </nav>

      {/* User profile */}
      <div className={cn('py-4 border-t border-slate-800', isCollapsed ? 'px-1' : 'px-3')}>
        {!isCollapsed && (
          <div className="flex items-center gap-3 px-3 py-2 mb-1">
            <div className="flex h-8 w-8 items-center justify-center rounded-full bg-brand-navyLight text-white text-xs font-semibold flex-shrink-0">
              {user ? initials(user.name) : '?'}
            </div>
            <div className="flex-1 min-w-0">
              <p className="text-sm font-medium text-white truncate">{user?.name}</p>
              <p className="text-xs text-slate-400 truncate capitalize">{user?.role}</p>
            </div>
          </div>
        )}
        {/* Avatar icon when collapsed */}
        {isCollapsed && (
          <div className="flex justify-center mb-1">
            <div className="relative group/avatar">
              <div className="flex h-8 w-8 items-center justify-center rounded-full bg-brand-navyLight text-white text-xs font-semibold">
                {user ? initials(user.name) : '?'}
              </div>
              <div className="absolute left-full top-1/2 -translate-y-1/2 ml-3 z-50 pointer-events-none opacity-0 group-hover/avatar:opacity-100 transition-opacity">
                <div className="bg-slate-800 text-white text-xs rounded-lg px-3 py-1.5 whitespace-nowrap shadow-lg border border-slate-700">
                  <p className="font-medium">{user?.name}</p>
                  <p className="text-slate-400 capitalize">{user?.role}</p>
                  <span className="absolute right-full top-1/2 -translate-y-1/2 border-4 border-transparent border-r-slate-800" />
                </div>
              </div>
            </div>
          </div>
        )}
        <div className="relative group/logout">
          <button
            onClick={logout}
            className={cn(
              'flex items-center rounded-lg text-sm text-slate-400 hover:bg-white/5 hover:text-red-400 transition-colors',
              isCollapsed ? 'justify-center w-10 mx-auto py-2' : 'w-full gap-3 px-3 py-2',
            )}
          >
            <LogOut className="h-4 w-4 flex-shrink-0" />
            {!isCollapsed && 'Sign out'}
          </button>
          {isCollapsed && (
            <div className="absolute left-full top-1/2 -translate-y-1/2 ml-3 z-50 pointer-events-none opacity-0 group-hover/logout:opacity-100 transition-opacity">
              <div className="bg-slate-800 text-white text-xs rounded-lg px-3 py-1.5 whitespace-nowrap shadow-lg border border-slate-700">
                Sign out
                <span className="absolute right-full top-1/2 -translate-y-1/2 border-4 border-transparent border-r-slate-800" />
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );

  return (
    <>
      {/* Desktop sidebar */}
      <aside
        className={cn(
          'hidden lg:flex flex-col flex-shrink-0 bg-slate-900 min-h-screen relative transition-all duration-300',
          collapsed ? 'w-16' : 'w-64',
        )}
      >
        {sidebarContent(collapsed)}

        {/* Collapse toggle button */}
        <button
          onClick={toggleCollapse}
          className="absolute -right-3 top-[72px] z-10 flex h-6 w-6 items-center justify-center rounded-full bg-slate-700 border border-slate-600 text-slate-300 hover:bg-slate-600 hover:text-white transition-colors shadow-md"
          title={collapsed ? 'Expand menu' : 'Collapse menu'}
        >
          {collapsed ? <ChevronRight className="h-3 w-3" /> : <ChevronLeft className="h-3 w-3" />}
        </button>
      </aside>

      {/* Mobile overlay — always expanded */}
      {mobileOpen && (
        <div className="fixed inset-0 z-40 lg:hidden">
          <div className="absolute inset-0 bg-black/50" onClick={onClose} />
          <aside className="absolute left-0 top-0 bottom-0 w-64 bg-slate-900 flex flex-col z-50">
            {sidebarContent(false, true)}
          </aside>
        </div>
      )}
    </>
  );
}
