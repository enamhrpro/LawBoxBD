import { cn } from '@/lib/utils';
import type { CaseStatus, HearingStatus, InvoiceStatus, Priority, Plan, ChamberStatus } from '@/types';

type BadgeVariant =
  | 'default'
  | 'success'
  | 'warning'
  | 'danger'
  | 'info'
  | 'purple'
  | 'gold';

const variants: Record<BadgeVariant, string> = {
  default:  'bg-slate-100 text-slate-600',
  success:  'bg-emerald-50 text-emerald-700 ring-1 ring-emerald-200',
  warning:  'bg-amber-50  text-amber-700  ring-1 ring-amber-200',
  danger:   'bg-red-50    text-red-700    ring-1 ring-red-200',
  info:     'bg-blue-50   text-blue-700   ring-1 ring-blue-200',
  purple:   'bg-purple-50 text-purple-700 ring-1 ring-purple-200',
  gold:     'bg-amber-50  text-amber-800  ring-1 ring-amber-300',
};

interface BadgeProps {
  children: React.ReactNode;
  variant?: BadgeVariant;
  className?: string;
}

export function Badge({ children, variant = 'default', className }: BadgeProps) {
  return (
    <span
      className={cn(
        'inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium',
        variants[variant],
        className,
      )}
    >
      {children}
    </span>
  );
}

// ── Semantic badge helpers ────────────────────────────────────────────────────

export function CaseStatusBadge({ status }: { status: CaseStatus }) {
  const map: Record<CaseStatus, { label: string; variant: BadgeVariant }> = {
    active:    { label: 'Active',    variant: 'success' },
    pending:   { label: 'Pending',   variant: 'warning' },
    closed:    { label: 'Closed',    variant: 'default' },
    adjourned: { label: 'Adjourned', variant: 'info' },
  };
  const { label, variant } = map[status] ?? { label: status, variant: 'default' };
  return <Badge variant={variant}>{label}</Badge>;
}

export function PriorityBadge({ priority }: { priority: Priority }) {
  const map: Record<Priority, { label: string; variant: BadgeVariant }> = {
    low:    { label: 'Low',    variant: 'default' },
    medium: { label: 'Medium', variant: 'warning' },
    high:   { label: 'High',   variant: 'danger' },
  };
  const { label, variant } = map[priority] ?? { label: priority, variant: 'default' };
  return <Badge variant={variant}>{label}</Badge>;
}

export function InvoiceStatusBadge({ status }: { status: InvoiceStatus }) {
  const map: Record<InvoiceStatus, { label: string; variant: BadgeVariant }> = {
    unpaid:    { label: 'Unpaid',     variant: 'warning' },
    partial:   { label: 'Partial',    variant: 'info' },
    paid:      { label: 'Paid',       variant: 'success' },
    overdue:   { label: 'Overdue',    variant: 'danger' },
    cancelled: { label: 'Cancelled',  variant: 'default' },
  };
  const { label, variant } = map[status] ?? { label: status, variant: 'default' };
  return <Badge variant={variant}>{label}</Badge>;
}

export function HearingStatusBadge({ status }: { status: HearingStatus }) {
  const map: Record<HearingStatus, { label: string; variant: BadgeVariant }> = {
    scheduled:  { label: 'Scheduled',  variant: 'info' },
    completed:  { label: 'Completed',  variant: 'success' },
    adjourned:  { label: 'Adjourned',  variant: 'warning' },
    cancelled:  { label: 'Cancelled',  variant: 'default' },
  };
  const { label, variant } = map[status] ?? { label: status, variant: 'default' };
  return <Badge variant={variant}>{label}</Badge>;
}

export function PlanBadge({ plan }: { plan: Plan }) {
  const map: Record<Plan, { label: string; variant: BadgeVariant }> = {
    starter:    { label: 'Starter',    variant: 'default' },
    pro:        { label: 'Pro',        variant: 'info' },
    enterprise: { label: 'Enterprise', variant: 'gold' },
  };
  const { label, variant } = map[plan] ?? { label: plan, variant: 'default' };
  return <Badge variant={variant}>{label}</Badge>;
}

export function ChamberStatusBadge({ status }: { status: ChamberStatus }) {
  const map: Record<ChamberStatus, { label: string; variant: BadgeVariant }> = {
    active:    { label: 'Active',    variant: 'success' },
    suspended: { label: 'Suspended', variant: 'danger' },
    expired:   { label: 'Expired',   variant: 'default' },
  };
  const { label, variant } = map[status] ?? { label: status, variant: 'default' };
  return <Badge variant={variant}>{label}</Badge>;
}

export function RoleBadge({ role }: { role: string }) {
  const map: Record<string, BadgeVariant> = {
    masteradmin: 'purple',
    admin:       'info',
    advocate:    'success',
    clerk:       'warning',
    client:      'default',
    accountant:  'warning',
  };
  return <Badge variant={map[role] ?? 'default'}>{role}</Badge>;
}
