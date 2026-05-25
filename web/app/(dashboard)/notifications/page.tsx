'use client';

import { useEffect, useState } from 'react';
import { Bell, CheckCheck, Info, AlertTriangle, AlertCircle, CheckCircle } from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Card } from '@/components/ui/card';
import { formatDate } from '@/lib/utils';

// Notification type — will come from notification-service once deployed
interface Notification {
  id: string;
  title: string;
  body: string;
  channel: string;
  status: 'sent' | 'pending' | 'failed';
  priority: 'low' | 'normal' | 'high' | 'urgent';
  is_read?: boolean;
  created_at: string;
}

function PriorityIcon({ priority }: { priority: string }) {
  if (priority === 'urgent') return <AlertCircle className="h-4 w-4 text-red-500 flex-shrink-0" />;
  if (priority === 'high') return <AlertTriangle className="h-4 w-4 text-orange-500 flex-shrink-0" />;
  if (priority === 'normal') return <Info className="h-4 w-4 text-blue-500 flex-shrink-0" />;
  return <CheckCircle className="h-4 w-4 text-slate-400 flex-shrink-0" />;
}

function StatusBadge({ status }: { status: string }) {
  const map: Record<string, string> = {
    sent: 'bg-green-50 text-green-700',
    pending: 'bg-yellow-50 text-yellow-700',
    failed: 'bg-red-50 text-red-700',
  };
  return <span className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium ${map[status] ?? 'bg-slate-100 text-slate-600'}`}>{status}</span>;
}

// Placeholder data until notification-service is integrated
const PLACEHOLDER: Notification[] = [
  { id: '1', title: 'Hearing Reminder', body: 'You have a hearing tomorrow at 10:00 AM in Dhaka Court Room 5.', channel: 'in_app', status: 'sent', priority: 'high', is_read: false, created_at: new Date(Date.now() - 3600000).toISOString() },
  { id: '2', title: 'Invoice Overdue', body: 'Invoice #INV-2024-042 for client Rahman & Associates is 5 days overdue.', channel: 'in_app', status: 'sent', priority: 'urgent', is_read: false, created_at: new Date(Date.now() - 7200000).toISOString() },
  { id: '3', title: 'Document Indexed', body: 'The Bangladesh Contract Act 1872 has been successfully indexed into the knowledge base.', channel: 'in_app', status: 'sent', priority: 'normal', is_read: true, created_at: new Date(Date.now() - 86400000).toISOString() },
  { id: '4', title: 'New Team Member', body: 'Advocate Karim Hossain has been added to your chamber.', channel: 'in_app', status: 'sent', priority: 'low', is_read: true, created_at: new Date(Date.now() - 172800000).toISOString() },
  { id: '5', title: 'Case Status Updated', body: 'Case #BD-2024-0091 has been marked as adjourned. Next hearing TBD.', channel: 'in_app', status: 'sent', priority: 'normal', is_read: true, created_at: new Date(Date.now() - 259200000).toISOString() },
  { id: '6', title: 'Task Overdue', body: 'Task "Review contract clause 7.3" was due yesterday and is still in progress.', channel: 'in_app', status: 'sent', priority: 'high', is_read: false, created_at: new Date(Date.now() - 3600000 * 36).toISOString() },
];

export default function NotificationsPage() {
  const [notifications, setNotifications] = useState<Notification[]>([]);
  const [filter, setFilter] = useState<'all' | 'unread'>('all');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    // Simulate load — replace with actual API call when notification-service is connected
    const timer = setTimeout(() => {
      setNotifications(PLACEHOLDER);
      setLoading(false);
    }, 400);
    return () => clearTimeout(timer);
  }, []);

  function markRead(id: string) {
    setNotifications((prev) => prev.map((n) => n.id === id ? { ...n, is_read: true } : n));
  }

  function markAllRead() {
    setNotifications((prev) => prev.map((n) => ({ ...n, is_read: true })));
  }

  const displayed = filter === 'unread' ? notifications.filter((n) => !n.is_read) : notifications;
  const unreadCount = notifications.filter((n) => !n.is_read).length;

  return (
    <>
      <Header
        title="Notifications"
        actions={
          unreadCount > 0 ? (
            <button
              onClick={markAllRead}
              className="flex items-center gap-1.5 text-xs font-medium text-brand-navy hover:underline"
            >
              <CheckCheck className="h-3.5 w-3.5" /> Mark all read
            </button>
          ) : undefined
        }
      />

      <div className="flex-1 p-4 lg:p-6 space-y-4">
        {/* Filter tabs */}
        <div className="flex gap-1 rounded-lg border border-slate-200 p-0.5 w-fit">
          {(['all', 'unread'] as const).map((f) => (
            <button
              key={f}
              onClick={() => setFilter(f)}
              className={`px-4 py-1.5 rounded text-sm font-medium transition-colors capitalize ${filter === f ? 'bg-brand-navy text-white' : 'text-slate-500 hover:text-slate-700'}`}
            >
              {f === 'all' ? 'All' : `Unread${unreadCount > 0 ? ` (${unreadCount})` : ''}`}
            </button>
          ))}
        </div>

        {loading ? (
          <Card>
            <div className="p-6 space-y-3">
              {Array.from({ length: 4 }).map((_, i) => (
                <div key={i} className="h-16 rounded-lg bg-slate-100 animate-pulse" />
              ))}
            </div>
          </Card>
        ) : displayed.length === 0 ? (
          <Card>
            <div className="py-16 text-center">
              <Bell className="mx-auto h-8 w-8 text-slate-300 mb-3" />
              <p className="text-slate-400 text-sm">{filter === 'unread' ? 'No unread notifications.' : 'No notifications yet.'}</p>
            </div>
          </Card>
        ) : (
          <div className="space-y-2">
            {displayed.map((n) => (
              <div
                key={n.id}
                onClick={() => markRead(n.id)}
                className={`flex items-start gap-3 p-4 rounded-xl border cursor-pointer transition-colors ${n.is_read ? 'bg-white border-slate-100 hover:bg-slate-50' : 'bg-blue-50/50 border-blue-100 hover:bg-blue-50'}`}
              >
                <PriorityIcon priority={n.priority} />
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2 mb-0.5">
                    <p className={`text-sm font-medium ${n.is_read ? 'text-slate-700' : 'text-slate-900'}`}>{n.title}</p>
                    <StatusBadge status={n.status} />
                    {!n.is_read && (
                      <span className="h-2 w-2 rounded-full bg-blue-500 flex-shrink-0" />
                    )}
                  </div>
                  <p className="text-xs text-slate-500 leading-relaxed">{n.body}</p>
                  <p className="text-xs text-slate-400 mt-1">{formatDate(n.created_at)}</p>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </>
  );
}
