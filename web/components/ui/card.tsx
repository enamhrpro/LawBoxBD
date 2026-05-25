import { cn } from '@/lib/utils';

interface CardProps {
  className?: string;
  children: React.ReactNode;
  onClick?: () => void;
}

export function Card({ className, children, onClick }: CardProps) {
  return (
    <div
      onClick={onClick}
      className={cn(
        'bg-white rounded-xl border border-slate-100 shadow-card',
        onClick && 'cursor-pointer hover:shadow-card-hover transition-shadow',
        className,
      )}
    >
      {children}
    </div>
  );
}

export function CardHeader({ className, children }: { className?: string; children: React.ReactNode }) {
  return (
    <div className={cn('px-6 py-4 border-b border-slate-100', className)}>
      {children}
    </div>
  );
}

export function CardBody({ className, children }: { className?: string; children: React.ReactNode }) {
  return <div className={cn('px-6 py-4', className)}>{children}</div>;
}

export function CardFooter({ className, children }: { className?: string; children: React.ReactNode }) {
  return (
    <div className={cn('px-6 py-4 border-t border-slate-100', className)}>
      {children}
    </div>
  );
}

interface StatCardProps {
  label: string;
  value: string | number;
  sub?: string;
  icon?: React.ReactNode;
  trend?: { value: string; up: boolean };
  color?: 'blue' | 'green' | 'amber' | 'red' | 'purple';
}

const colorMap = {
  blue:   { bg: 'bg-blue-50',   text: 'text-blue-700',   icon: 'text-blue-500'  },
  green:  { bg: 'bg-emerald-50',text: 'text-emerald-700',icon: 'text-emerald-500'},
  amber:  { bg: 'bg-amber-50',  text: 'text-amber-700',  icon: 'text-amber-500' },
  red:    { bg: 'bg-red-50',    text: 'text-red-700',    icon: 'text-red-500'   },
  purple: { bg: 'bg-purple-50', text: 'text-purple-700', icon: 'text-purple-500'},
};

export function StatCard({ label, value, sub, icon, trend, color = 'blue' }: StatCardProps) {
  const c = colorMap[color];
  return (
    <Card>
      <CardBody className="flex items-start justify-between">
        <div>
          <p className="text-sm font-medium text-slate-500 mb-1">{label}</p>
          <p className="text-2xl font-bold text-slate-900">{value}</p>
          {sub && <p className="text-xs text-slate-500 mt-1">{sub}</p>}
          {trend && (
            <p className={cn('text-xs font-medium mt-1', trend.up ? 'text-emerald-600' : 'text-red-500')}>
              {trend.up ? '↑' : '↓'} {trend.value}
            </p>
          )}
        </div>
        {icon && (
          <div className={cn('p-2.5 rounded-lg', c.bg)}>
            <span className={cn('block h-5 w-5', c.icon)}>{icon}</span>
          </div>
        )}
      </CardBody>
    </Card>
  );
}
