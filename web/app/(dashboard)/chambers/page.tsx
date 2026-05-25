'use client';

import { useEffect, useState, useCallback } from 'react';
import { Plus, Users, Building2, Trash2 } from 'lucide-react';
import { Header } from '@/components/layout/header';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { Card, CardHeader, CardBody } from '@/components/ui/card';
import { Modal } from '@/components/ui/modal';
import { RoleBadge, PlanBadge, ChamberStatusBadge } from '@/components/ui/badge';
import { chambers as chambersApi } from '@/lib/api';
import { formatDate } from '@/lib/utils';
import { useAuth } from '@/hooks/use-auth';
import type { Chamber, ChamberUser, CreateChamberRequest, CreateUserRequest, Role, Plan } from '@/types';

export default function ChambersPage() {
  const { user, hasRole } = useAuth();
  const isMasterAdmin = hasRole('masteradmin');

  const [chambers, setChambers] = useState<Chamber[]>([]);
  const [activeChamber, setActiveChamber] = useState<Chamber | null>(null);
  const [users, setUsers] = useState<ChamberUser[]>([]);
  const [loadingChambers, setLoadingChambers] = useState(true);
  const [loadingUsers, setLoadingUsers] = useState(false);

  // ── Chamber creation modal ─────────────────────────────────────────────────
  const [chamberModal, setChamberModal] = useState(false);
  const [chamberLoading, setChamberLoading] = useState(false);
  const [chamberError, setChamberError] = useState('');
  const [chamberForm, setChamberForm] = useState<CreateChamberRequest>({
    name: '', slug: '', plan: 'starter', admin_email: '', phone: '', address: '',
  });

  // ── User creation modal ────────────────────────────────────────────────────
  const [userModal, setUserModal] = useState(false);
  const [userLoading, setUserLoading] = useState(false);
  const [userError, setUserError] = useState('');
  const [userForm, setUserForm] = useState<CreateUserRequest & { confirm_password: string }>({
    name: '', email: '', password: '', confirm_password: '', role: 'clerk',
  });

  const loadChambers = useCallback(async () => {
    setLoadingChambers(true);
    try {
      const res = await chambersApi.list({ limit: 100 });
      const list = res.data ?? [];
      setChambers(list);
      if (list.length > 0 && !activeChamber) {
        setActiveChamber(list[0]);
      }
    } catch {
      setChambers([]);
    } finally {
      setLoadingChambers(false);
    }
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const loadUsers = useCallback(async (chamberId: string) => {
    setLoadingUsers(true);
    try {
      const res = await chambersApi.users.list(chamberId);
      setUsers(res.data ?? []);
    } catch {
      setUsers([]);
    } finally {
      setLoadingUsers(false);
    }
  }, []);

  useEffect(() => { loadChambers(); }, [loadChambers]);

  useEffect(() => {
    if (activeChamber) loadUsers(activeChamber.id);
  }, [activeChamber, loadUsers]);

  // Auto-slug from name
  function handleChamberNameChange(name: string) {
    const slug = name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/(^-|-$)/g, '');
    setChamberForm((f) => ({ ...f, name, slug }));
  }

  async function createChamber(e: React.FormEvent) {
    e.preventDefault();
    setChamberLoading(true);
    setChamberError('');
    try {
      await chambersApi.create(chamberForm);
      setChamberModal(false);
      setChamberForm({ name: '', slug: '', plan: 'starter', admin_email: '', phone: '', address: '' });
      loadChambers();
    } catch (err) {
      setChamberError(err instanceof Error ? err.message : 'Failed to create chamber.');
    } finally {
      setChamberLoading(false);
    }
  }

  async function createUser(e: React.FormEvent) {
    e.preventDefault();
    if (!activeChamber) return;
    if (userForm.password !== userForm.confirm_password) {
      setUserError('Passwords do not match.');
      return;
    }
    setUserLoading(true);
    setUserError('');
    try {
      await chambersApi.users.create(activeChamber.id, {
        name: userForm.name,
        email: userForm.email,
        password: userForm.password,
        role: userForm.role,
      });
      setUserModal(false);
      setUserForm({ name: '', email: '', password: '', confirm_password: '', role: 'clerk' });
      loadUsers(activeChamber.id);
    } catch (err) {
      setUserError(err instanceof Error ? err.message : 'Failed to create user.');
    } finally {
      setUserLoading(false);
    }
  }

  async function toggleUserActive(u: ChamberUser) {
    if (!activeChamber) return;
    await chambersApi.users.update(activeChamber.id, u.id, { is_active: !u.is_active });
    loadUsers(activeChamber.id);
  }

  async function deleteChamber(ch: Chamber, e: React.MouseEvent) {
    e.stopPropagation();
    if (!confirm(`Delete chamber "${ch.name}"? This cannot be undone.`)) return;
    try {
      await chambersApi.remove(ch.id);
      if (activeChamber?.id === ch.id) { setActiveChamber(null); setUsers([]); }
      loadChambers();
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Failed to delete chamber.');
    }
  }

  async function removeUser(u: ChamberUser) {
    if (!activeChamber) return;
    if (!confirm(`Remove ${u.name} from this chamber?`)) return;
    try {
      await chambersApi.users.remove(activeChamber.id, u.id);
      loadUsers(activeChamber.id);
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Failed to remove user.');
    }
  }

  return (
    <>
      <Header
        title="Chambers"
        onMenuClick={() => {}}
        actions={
          isMasterAdmin ? (
            <Button size="sm" onClick={() => { setChamberError(''); setChamberModal(true); }}>
              <Plus className="h-3.5 w-3.5" />
              Add chamber
            </Button>
          ) : hasRole('admin') && activeChamber ? (
            <Button size="sm" onClick={() => { setUserError(''); setUserModal(true); }}>
              <Plus className="h-3.5 w-3.5" />
              Add member
            </Button>
          ) : undefined
        }
      />

      <div className="flex-1 p-4 lg:p-6 space-y-6">

        {/* Chambers list */}
        <Card>
          <CardHeader>
            <div className="flex items-center justify-between">
              <h2 className="text-sm font-semibold text-slate-900 flex items-center gap-2">
                <Building2 className="h-4 w-4 text-slate-400" />
                {isMasterAdmin ? `All Chambers (${loadingChambers ? '…' : chambers.length})` : 'Your Chamber'}
              </h2>
            </div>
          </CardHeader>
          <CardBody className="p-0">
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead className="border-b border-slate-100 bg-slate-50">
                  <tr>
                    {['Name', 'Slug', 'Plan', 'Status', 'Paid until', 'Created', ''].map((h) => (
                      <th key={h} className="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wide whitespace-nowrap first:pl-6 last:pr-6">
                        {h}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                  {loadingChambers ? (
                    Array.from({ length: 3 }).map((_, i) => (
                      <tr key={i}>
                        {Array.from({ length: 6 }).map((_, j) => (
                          <td key={j} className="px-4 py-3 first:pl-6 last:pr-6">
                            <div className="h-3 rounded bg-slate-100 animate-pulse" />
                          </td>
                        ))}
                      </tr>
                    ))
                  ) : chambers.length === 0 ? (
                    <tr>
                      <td colSpan={6} className="px-6 py-8 text-center text-sm text-slate-400">
                        No chambers yet.{isMasterAdmin && ' Click "Add chamber" to create one.'}
                      </td>
                    </tr>
                  ) : (
                    chambers.map((ch) => (
                      <tr
                        key={ch.id}
                        onClick={() => setActiveChamber(ch)}
                        className={`cursor-pointer hover:bg-slate-50 transition-colors ${activeChamber?.id === ch.id ? 'bg-blue-50/50' : ''}`}
                      >
                        <td className="px-4 py-3 pl-6 font-medium text-slate-900">{ch.name}</td>
                        <td className="px-4 py-3 font-mono text-xs text-slate-500">{ch.slug}</td>
                        <td className="px-4 py-3"><PlanBadge plan={ch.plan} /></td>
                        <td className="px-4 py-3"><ChamberStatusBadge status={ch.status} /></td>
                        <td className="px-4 py-3 text-xs text-slate-500">{formatDate(ch.paid_until)}</td>
                        <td className="px-4 py-3 text-xs text-slate-500">{formatDate(ch.created_at)}</td>
                        <td className="px-4 py-3 pr-6">
                          {isMasterAdmin && (
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={(e) => deleteChamber(ch, e)}
                              className="text-red-500 hover:text-red-700 hover:bg-red-50"
                              title="Delete chamber"
                            >
                              <Trash2 className="h-3.5 w-3.5" />
                            </Button>
                          )}
                        </td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </CardBody>
        </Card>

        {/* Team members for selected chamber */}
        {activeChamber && hasRole('masteradmin', 'admin') && (
          <Card>
            <CardHeader>
              <div className="flex items-center justify-between">
                <h2 className="text-sm font-semibold text-slate-900 flex items-center gap-2">
                  <Users className="h-4 w-4 text-slate-400" />
                  Team — {activeChamber.name} ({loadingUsers ? '…' : users.length})
                </h2>
                <Button size="sm" onClick={() => { setUserError(''); setUserModal(true); }}>
                  <Plus className="h-3.5 w-3.5" /> Add member
                </Button>
              </div>
            </CardHeader>
            <CardBody className="p-0">
              <ul className="divide-y divide-slate-100">
                {loadingUsers ? (
                  Array.from({ length: 3 }).map((_, i) => (
                    <li key={i} className="flex items-center gap-3 px-6 py-4">
                      <div className="h-9 w-9 rounded-full bg-slate-100 animate-pulse flex-shrink-0" />
                      <div className="flex-1 space-y-1.5">
                        <div className="h-3 w-32 rounded bg-slate-100 animate-pulse" />
                        <div className="h-2.5 w-48 rounded bg-slate-100 animate-pulse" />
                      </div>
                    </li>
                  ))
                ) : users.length === 0 ? (
                  <li className="px-6 py-8 text-center text-sm text-slate-400">
                    No team members yet. Click "Add member" to invite someone.
                  </li>
                ) : (
                  users.map((u) => (
                    <li key={u.id} className="flex items-center gap-3 px-6 py-4 hover:bg-slate-50">
                      <div className="flex h-9 w-9 items-center justify-center rounded-full bg-brand-navy/10 text-brand-navy text-sm font-semibold flex-shrink-0">
                        {u.name.charAt(0).toUpperCase()}
                      </div>
                      <div className="flex-1 min-w-0">
                        <div className="flex items-center gap-2 flex-wrap">
                          <p className="text-sm font-medium text-slate-900">{u.name}</p>
                          <RoleBadge role={u.role} />
                          {!u.is_active && <span className="text-xs text-slate-400 italic">Inactive</span>}
                        </div>
                        <p className="text-xs text-slate-500">{u.email}</p>
                      </div>
                      <div className="flex items-center gap-2">
                        <span className="text-xs text-slate-400">{formatDate(u.created_at)}</span>
                        {u.id !== user?.id && (
                          <>
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={() => toggleUserActive(u)}
                              className={u.is_active ? 'text-slate-500' : 'text-emerald-600'}
                            >
                              {u.is_active ? 'Deactivate' : 'Activate'}
                            </Button>
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={() => removeUser(u)}
                              className="text-red-500 hover:text-red-700 hover:bg-red-50"
                              title="Remove from chamber"
                            >
                              <Trash2 className="h-3.5 w-3.5" />
                            </Button>
                          </>
                        )}
                      </div>
                    </li>
                  ))
                )}
              </ul>
            </CardBody>
          </Card>
        )}
      </div>

      {/* Add Chamber Modal */}
      <Modal
        open={chamberModal}
        onClose={() => { setChamberModal(false); setChamberError(''); }}
        title="Create New Chamber"
        footer={
          <>
            <Button variant="secondary" onClick={() => setChamberModal(false)}>Cancel</Button>
            <Button form="chamber-form" type="submit" loading={chamberLoading}>Create chamber</Button>
          </>
        }
      >
        <form id="chamber-form" onSubmit={createChamber} className="space-y-4">
          {chamberError && (
            <div className="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">
              {chamberError}
            </div>
          )}
          <Input
            label="Chamber name *"
            value={chamberForm.name}
            onChange={(e) => handleChamberNameChange(e.target.value)}
            placeholder="Nahiyan & Associates"
            required
          />
          <Input
            label="Slug *"
            value={chamberForm.slug}
            onChange={(e) => setChamberForm((f) => ({ ...f, slug: e.target.value }))}
            placeholder="nahiyan-associates"
            required
          />
          <Input
            label="Admin email *"
            type="email"
            value={chamberForm.admin_email}
            onChange={(e) => setChamberForm((f) => ({ ...f, admin_email: e.target.value }))}
            required
          />
          <Select
            label="Plan *"
            value={chamberForm.plan}
            onChange={(e) => setChamberForm((f) => ({ ...f, plan: e.target.value as Plan }))}
          >
            <option value="starter">Starter</option>
            <option value="pro">Pro</option>
            <option value="enterprise">Enterprise</option>
          </Select>
          <Input
            label="Phone"
            value={chamberForm.phone ?? ''}
            onChange={(e) => setChamberForm((f) => ({ ...f, phone: e.target.value }))}
          />
          <Input
            label="Address"
            value={chamberForm.address ?? ''}
            onChange={(e) => setChamberForm((f) => ({ ...f, address: e.target.value }))}
          />
        </form>
      </Modal>

      {/* Add Member Modal */}
      <Modal
        open={userModal}
        onClose={() => { setUserModal(false); setUserError(''); }}
        title={`Add Member — ${activeChamber?.name ?? ''}`}
        footer={
          <>
            <Button variant="secondary" onClick={() => setUserModal(false)}>Cancel</Button>
            <Button form="user-form" type="submit" loading={userLoading}>Add member</Button>
          </>
        }
      >
        <form id="user-form" onSubmit={createUser} className="space-y-4">
          {userError && (
            <div className="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700">
              {userError}
            </div>
          )}
          <Input
            label="Full name *"
            value={userForm.name}
            onChange={(e) => setUserForm((f) => ({ ...f, name: e.target.value }))}
            required
          />
          <Input
            label="Email *"
            type="email"
            value={userForm.email}
            onChange={(e) => setUserForm((f) => ({ ...f, email: e.target.value }))}
            required
          />
          <Select
            label="Role *"
            value={userForm.role}
            onChange={(e) => setUserForm((f) => ({ ...f, role: e.target.value as Role }))}
          >
            <option value="admin">Admin</option>
            <option value="advocate">Advocate</option>
            <option value="clerk">Clerk</option>
            <option value="accountant">Accountant</option>
            <option value="client">Client</option>
          </Select>
          <Input
            label="Password *"
            type="password"
            minLength={8}
            value={userForm.password}
            onChange={(e) => setUserForm((f) => ({ ...f, password: e.target.value }))}
            required
          />
          <Input
            label="Confirm password *"
            type="password"
            value={userForm.confirm_password}
            onChange={(e) => setUserForm((f) => ({ ...f, confirm_password: e.target.value }))}
            required
          />
        </form>
      </Modal>
    </>
  );
}
