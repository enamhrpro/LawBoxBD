'use client';

import { useEffect, useState, useCallback } from 'react';
import { GitBranch, Plus, CheckCircle, Clock, AlertCircle, XCircle, ChevronRight, Trash2, X } from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { workflows } from '@/lib/api';
import type { WorkflowInstance, Task, CreateTaskRequest } from '@/lib/api';
import { formatDate } from '@/lib/utils';

type MainTab = 'instances' | 'tasks';

function StatusBadge({ status }: { status: string }) {
  const map: Record<string, string> = {
    completed: 'bg-green-50 text-green-700',
    active: 'bg-blue-50 text-blue-700',
    pending: 'bg-yellow-50 text-yellow-700',
    failed: 'bg-red-50 text-red-700',
    cancelled: 'bg-slate-100 text-slate-500',
    done: 'bg-green-50 text-green-700',
    in_progress: 'bg-blue-50 text-blue-700',
  };
  return (
    <span className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium capitalize ${map[status] ?? 'bg-slate-100 text-slate-600'}`}>
      {status.replace('_', ' ')}
    </span>
  );
}

function PriorityBadge({ priority }: { priority: string }) {
  const map: Record<string, string> = {
    high: 'text-red-600',
    medium: 'text-yellow-600',
    low: 'text-slate-400',
  };
  return <span className={`text-xs font-semibold uppercase ${map[priority] ?? 'text-slate-400'}`}>{priority}</span>;
}

function StatusIcon({ status }: { status: string }) {
  if (status === 'completed' || status === 'done') return <CheckCircle className="h-4 w-4 text-green-500" />;
  if (status === 'failed') return <AlertCircle className="h-4 w-4 text-red-500" />;
  if (status === 'cancelled') return <XCircle className="h-4 w-4 text-slate-400" />;
  if (status === 'active' || status === 'in_progress') return <ChevronRight className="h-4 w-4 text-blue-500" />;
  return <Clock className="h-4 w-4 text-yellow-500" />;
}

const BLANK_TASK: CreateTaskRequest = { title: '', description: '', priority: 'medium', due_date: '' };

export default function WorkflowsPage() {
  const [tab, setTab] = useState<MainTab>('tasks');
  const [instances, setInstances] = useState<WorkflowInstance[]>([]);
  const [tasks, setTasks] = useState<Task[]>([]);
  const [loading, setLoading] = useState(false);
  const [statusFilter, setStatusFilter] = useState('');
  const [showModal, setShowModal] = useState(false);
  const [form, setForm] = useState<CreateTaskRequest>(BLANK_TASK);
  const [submitting, setSubmitting] = useState(false);
  const [formError, setFormError] = useState('');

  const load = useCallback(async () => {
    setLoading(true);
    try {
      if (tab === 'tasks') {
        const res = await workflows.listTasks({ status: statusFilter || undefined });
        setTasks(res.tasks);
      } else {
        const res = await workflows.listInstances({ status: statusFilter || undefined });
        setInstances(res.instances);
      }
    } catch {
      setTasks([]); setInstances([]);
    } finally {
      setLoading(false);
    }
  }, [tab, statusFilter]);

  useEffect(() => { load(); }, [load]);

  async function handleCreateTask(e: React.FormEvent) {
    e.preventDefault();
    if (!form.title.trim()) { setFormError('Title is required'); return; }
    setFormError('');
    setSubmitting(true);
    try {
      await workflows.createTask(form);
      setShowModal(false);
      setForm(BLANK_TASK);
      load();
    } catch (err) {
      setFormError(err instanceof Error ? err.message : 'Failed to create task');
    } finally {
      setSubmitting(false);
    }
  }

  async function handleDeleteTask(id: string, title: string) {
    if (!confirm(`Delete task "${title}"?`)) return;
    await workflows.deleteTask(id);
    load();
  }

  async function handleStatusChange(id: string, status: string) {
    await workflows.updateTask(id, { status });
    load();
  }

  const isOverdue = (dueDate?: string) => dueDate && new Date(dueDate) < new Date();

  return (
    <>
      <Header
        title="Workflows & Tasks"
        actions={
          tab === 'tasks' && (
            <Button size="sm" onClick={() => setShowModal(true)}>
              <Plus className="h-3.5 w-3.5" /> New Task
            </Button>
          )
        }
      />

      <div className="flex-1 p-4 lg:p-6 space-y-4">
        {/* Tab bar + filter */}
        <Card>
          <div className="p-4 flex flex-wrap gap-3 items-center">
            <div className="flex rounded-lg border border-slate-200 p-0.5 gap-0.5">
              {(['tasks', 'instances'] as MainTab[]).map((t) => (
                <button
                  key={t}
                  onClick={() => { setTab(t); setStatusFilter(''); }}
                  className={`px-4 py-1.5 rounded text-sm font-medium transition-colors capitalize ${tab === t ? 'bg-brand-navy text-white' : 'text-slate-500 hover:text-slate-700'}`}
                >
                  {t === 'instances' ? 'Workflow Instances' : 'Tasks'}
                </button>
              ))}
            </div>
            <Select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)}>
              <option value="">All statuses</option>
              {tab === 'tasks' ? (
                <>
                  <option value="pending">Pending</option>
                  <option value="in_progress">In Progress</option>
                  <option value="done">Done</option>
                </>
              ) : (
                <>
                  <option value="pending">Pending</option>
                  <option value="active">Active</option>
                  <option value="completed">Completed</option>
                  <option value="failed">Failed</option>
                </>
              )}
            </Select>
          </div>
        </Card>

        {/* Content */}
        {loading ? (
          <Card>
            <div className="p-6 space-y-3">
              {Array.from({ length: 4 }).map((_, i) => (
                <div key={i} className="h-14 rounded-lg bg-slate-100 animate-pulse" />
              ))}
            </div>
          </Card>
        ) : tab === 'tasks' ? (
          tasks.length === 0 ? (
            <Card>
              <div className="py-16 text-center">
                <GitBranch className="mx-auto h-8 w-8 text-slate-300 mb-3" />
                <p className="text-slate-400 text-sm">No tasks yet.</p>
              </div>
            </Card>
          ) : (
            <div className="space-y-2">
              {tasks.map((task) => (
                <Card key={task.id}>
                  <div className="p-4 flex items-start gap-3">
                    <StatusIcon status={task.status} />
                    <div className="flex-1 min-w-0">
                      <div className="flex items-center gap-2 flex-wrap">
                        <p className="font-medium text-slate-900 text-sm">{task.title}</p>
                        <StatusBadge status={task.status} />
                        <PriorityBadge priority={task.priority} />
                        {isOverdue(task.due_date) && task.status !== 'done' && (
                          <span className="text-xs text-red-600 font-medium">OVERDUE</span>
                        )}
                      </div>
                      {task.description && (
                        <p className="text-xs text-slate-500 mt-0.5 truncate">{task.description}</p>
                      )}
                      <div className="flex gap-3 mt-1 text-xs text-slate-400">
                        {task.due_date && <span>Due {formatDate(task.due_date)}</span>}
                        {task.assigned_to && <span>Assigned: {task.assigned_to}</span>}
                        <span>Created {formatDate(task.created_at)}</span>
                      </div>
                    </div>
                    <div className="flex gap-1 flex-shrink-0">
                      {task.status === 'pending' && (
                        <Button variant="ghost" size="sm" onClick={() => handleStatusChange(task.id, 'in_progress')} title="Start">
                          <ChevronRight className="h-3.5 w-3.5" />
                        </Button>
                      )}
                      {task.status === 'in_progress' && (
                        <Button variant="ghost" size="sm" onClick={() => handleStatusChange(task.id, 'done')} title="Complete">
                          <CheckCircle className="h-3.5 w-3.5" />
                        </Button>
                      )}
                      <Button
                        variant="ghost" size="sm"
                        onClick={() => handleDeleteTask(task.id, task.title)}
                        className="text-red-400 hover:text-red-600 hover:bg-red-50"
                        title="Delete"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </Button>
                    </div>
                  </div>
                </Card>
              ))}
            </div>
          )
        ) : (
          instances.length === 0 ? (
            <Card>
              <div className="py-16 text-center">
                <GitBranch className="mx-auto h-8 w-8 text-slate-300 mb-3" />
                <p className="text-slate-400 text-sm">No workflow instances.</p>
              </div>
            </Card>
          ) : (
            <Card>
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b border-slate-100 bg-slate-50">
                      {['Entity', 'Progress', 'Status', 'Due Date', 'Created'].map((h) => (
                        <th key={h} className="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide first:pl-6">
                          {h}
                        </th>
                      ))}
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100">
                    {instances.map((inst) => (
                      <tr key={inst.id} className="hover:bg-slate-50">
                        <td className="px-4 py-3 pl-6">
                          <p className="font-medium text-slate-900 text-xs capitalize">{inst.entity_type}</p>
                          <p className="text-xs text-slate-400 truncate max-w-[120px]">{inst.entity_id}</p>
                        </td>
                        <td className="px-4 py-3">
                          <div className="flex items-center gap-2">
                            <div className="w-20 h-1.5 rounded-full bg-slate-100 overflow-hidden">
                              <div
                                className="h-full bg-brand-navy rounded-full"
                                style={{ width: `${(inst.current_step / inst.total_steps) * 100}%` }}
                              />
                            </div>
                            <span className="text-xs text-slate-500">{inst.current_step}/{inst.total_steps}</span>
                          </div>
                        </td>
                        <td className="px-4 py-3"><StatusBadge status={inst.status} /></td>
                        <td className="px-4 py-3 text-xs text-slate-500">{inst.due_date ? formatDate(inst.due_date) : '—'}</td>
                        <td className="px-4 py-3 text-xs text-slate-500">{formatDate(inst.created_at)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </Card>
          )
        )}
      </div>

      {/* New Task Modal */}
      {showModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50">
          <div className="bg-white rounded-xl shadow-xl w-full max-w-md">
            <div className="flex items-center justify-between px-6 py-4 border-b border-slate-100">
              <h2 className="font-semibold text-slate-900">New Task</h2>
              <button onClick={() => { setShowModal(false); setFormError(''); }} className="p-1 rounded text-slate-400 hover:text-slate-600">
                <X className="h-5 w-5" />
              </button>
            </div>
            <form onSubmit={handleCreateTask} className="p-6 space-y-4">
              {formError && <p className="text-sm text-red-600 bg-red-50 rounded px-3 py-2">{formError}</p>}
              <div>
                <label className="block text-xs font-medium text-slate-700 mb-1">Title *</label>
                <Input value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} placeholder="Task title" />
              </div>
              <div>
                <label className="block text-xs font-medium text-slate-700 mb-1">Description</label>
                <textarea
                  value={form.description ?? ''}
                  onChange={(e) => setForm({ ...form, description: e.target.value })}
                  rows={2}
                  className="w-full rounded-lg border border-slate-200 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-brand-navy/20"
                  placeholder="Optional details..."
                />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs font-medium text-slate-700 mb-1">Priority</label>
                  <Select value={form.priority ?? 'medium'} onChange={(e) => setForm({ ...form, priority: e.target.value })}>
                    <option value="low">Low</option>
                    <option value="medium">Medium</option>
                    <option value="high">High</option>
                  </Select>
                </div>
                <div>
                  <label className="block text-xs font-medium text-slate-700 mb-1">Due Date</label>
                  <Input type="date" value={form.due_date ?? ''} onChange={(e) => setForm({ ...form, due_date: e.target.value })} />
                </div>
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <Button type="button" variant="outline" onClick={() => { setShowModal(false); setFormError(''); }}>Cancel</Button>
                <Button type="submit" loading={submitting}>Create Task</Button>
              </div>
            </form>
          </div>
        </div>
      )}
    </>
  );
}
