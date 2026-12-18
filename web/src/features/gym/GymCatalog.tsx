'use client';

import { useCallback, useEffect, useState } from 'react';
import {
  BadgePercent,
  Building2,
  CalendarDays,
  Clock,
  Dumbbell,
  Edit3,
  IndianRupee,
  Mail,
  MapPin,
  Phone,
  Plus,
  Power,
  Salad,
  Tag,
  Trash2,
  UserCog,
  UserPlus,
  Users,
} from 'lucide-react';
import { useToast } from '@/components/Toast';
import { Avatar, Badge, Button, Card, EmptyState, ErrorState, Field, Input, Modal, PageHeader, PageLoader, Select, StatCard, Textarea } from '@/components/ui';
import { api } from '@/lib/api';
import { cx, formatDate, goalLabel, inr, statusTone, titleCase, todayISO } from '@/lib/format';

/* ==================== Trainers ==================== */

export function GymTrainers({ slug }: { slug: string }) {
  const { toast } = useToast();
  const [list, setList] = useState<any[]>([]);
  const [branches, setBranches] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [edit, setEdit] = useState<any>(null);
  const [modalOpen, setModalOpen] = useState(false);

  const load = useCallback(() => {
    setLoading(true);
    setError('');
    api('/gym/trainers', { tenant: slug })
      .then((r) => setList(r.trainers || []))
      .catch((e) => setError(e.message || 'Could not load trainers.'))
      .finally(() => setLoading(false));
  }, [slug]);

  useEffect(() => {
    load();
    api('/gym/branches', { tenant: slug }).then((r) => setBranches(r.branches || [])).catch(() => {});
  }, [load, slug]);

  const deactivate = async (t: any) => {
    if (!window.confirm(`Deactivate ${t.full_name}? They will no longer be able to log in to the workspace.`)) return;
    try {
      await api(`/gym/trainers/${t.id}`, { method: 'DELETE', tenant: slug });
      toast(`${t.full_name} deactivated.`);
      load();
    } catch (e: any) {
      toast(e.message || 'Could not deactivate trainer.', 'error');
    }
  };

  const reactivate = async (t: any) => {
    try {
      await api(`/gym/trainers/${t.id}`, { method: 'PATCH', tenant: slug, body: { full_name: t.full_name, phone: t.phone || '', kind: t.kind, branch_id: t.branch_id || '', specialization: t.specialization || '', bio: t.bio || '', experience_years: Number(t.experience_years || 0), certification: t.certification || '', hourly_rate: Number(t.hourly_rate || 0), status: 'active' } });
      toast(`${t.full_name} reactivated.`);
      load();
    } catch (e: any) {
      toast(e.message || 'Could not reactivate trainer.', 'error');
    }
  };

  if (loading && list.length === 0) return <PageLoader label="Loading trainers…" />;
  if (error && list.length === 0) return <ErrorState message={error} onRetry={load} />;

  const coaches = list.filter((t) => t.kind !== 'nutritionist');
  const nutritionists = list.filter((t) => t.kind === 'nutritionist');

  return (
    <div>
      <PageHeader title="Trainers & nutritionists" subtitle="Your coaching team. Add trainers, assign them clients and manage their profiles."
        actions={<Button variant="gym" onClick={() => { setEdit(null); setModalOpen(true); }} icon={<UserPlus size={16} />}>Add trainer</Button>} />

      <div className="grid gap-4 sm:grid-cols-3">
        <StatCard label="Trainers" value={coaches.length} hint="Coaching clients" icon={<Dumbbell size={19} />} tone="navy" />
        <StatCard label="Nutritionists" value={nutritionists.length} hint="Diet & nutrition support" icon={<Salad size={19} />} tone="green" />
        <StatCard label="Active clients assigned" value={list.reduce((a, t) => a + Number(t.client_count || 0), 0)} hint="Across all coaches" icon={<Users size={19} />} tone="blue" />
      </div>

      {list.length === 0 ? (
        <EmptyState className="mt-5" icon={<Dumbbell size={20} />} title="No trainers yet" text="Add your first trainer or nutritionist to start assigning clients." action={<Button variant="gym" onClick={() => { setEdit(null); setModalOpen(true); }}>Add trainer</Button>} />
      ) : (
        <div className="mt-5 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {list.map((t) => (
            <div key={t.id} className="card flex flex-col p-5">
              <div className="flex items-start justify-between gap-3">
                <div className="flex min-w-0 items-center gap-3">
                  <Avatar name={t.full_name} size={44} />
                  <div className="min-w-0">
                    <p className="truncate text-[15px] font-extrabold text-slate-900">{t.full_name}</p>
                    <p className="truncate text-[12px] text-slate-500">{t.specialization || (t.kind === 'nutritionist' ? 'Nutritionist' : 'Fitness trainer')}</p>
                  </div>
                </div>
                <Badge tone={statusTone(t.status) as any}>{titleCase(t.status || 'active')}</Badge>
              </div>
              <div className="mt-4 flex flex-wrap gap-1.5">
                <Badge tone={t.kind === 'nutritionist' ? 'green' : 'blue'}>{t.kind === 'nutritionist' ? 'Nutritionist' : 'Trainer'}</Badge>
                {t.branch_name && <Badge tone="slate">{t.branch_name}</Badge>}
                {Number(t.experience_years || 0) > 0 && <Badge tone="purple">{t.experience_years} yrs exp</Badge>}
              </div>
              <p className="mt-3 line-clamp-2 min-h-[36px] text-[12.5px] leading-relaxed text-slate-500">{t.bio || 'No bio added yet.'}</p>
              <div className="mt-4 grid grid-cols-2 gap-2 rounded-xl bg-slate-50 px-3.5 py-2.5 text-[12px]">
                <div><p className="text-slate-400">Clients</p><p className="font-bold text-slate-900">{t.client_count ?? 0}</p></div>
                <div><p className="text-slate-400">Hourly rate</p><p className="font-bold text-slate-900">{Number(t.hourly_rate || 0) > 0 ? inr(t.hourly_rate) : '—'}</p></div>
              </div>
              <div className="mt-4 flex items-center justify-between gap-2 border-t border-slate-100 pt-3.5">
                <div className="min-w-0 text-[11.5px] text-slate-400"><p className="truncate">{t.email}</p>{t.phone && <p>{t.phone}</p>}</div>
                <div className="flex shrink-0 gap-1.5">
                  <Button variant="outline" size="sm" onClick={() => { setEdit(t); setModalOpen(true); }} icon={<Edit3 size={13} />}>Edit</Button>
                  {t.status === 'inactive' || t.status === 'suspended' ? (
                    <Button variant="outline" size="sm" onClick={() => reactivate(t)} icon={<Power size={13} />}>Activate</Button>
                  ) : (
                    <Button variant="danger" size="sm" onClick={() => deactivate(t)} icon={<Power size={13} />}>Deactivate</Button>
                  )}
                </div>
              </div>
            </div>
          ))}
        </div>
      )}

      {modalOpen && <TrainerModal slug={slug} trainer={edit} branches={branches} onClose={() => setModalOpen(false)} onSaved={(msg) => { toast(msg); setModalOpen(false); load(); }} />}
    </div>
  );
}

function TrainerModal({ slug, trainer, branches, onClose, onSaved }: { slug: string; trainer: any; branches: any[]; onClose: () => void; onSaved: (msg: string) => void }) {
  const [f, setF] = useState<any>({
    full_name: trainer?.full_name || '', email: trainer?.email || '', phone: trainer?.phone || '', password: '', kind: trainer?.kind || 'trainer',
    branch_id: trainer?.branch_id || '', specialization: trainer?.specialization || '', bio: trainer?.bio || '', experience_years: trainer?.experience_years ?? 0,
    certification: trainer?.certification || '', hourly_rate: trainer?.hourly_rate ?? 0, status: trainer?.status || 'active',
  });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const set = (k: string, v: any) => setF((c: any) => ({ ...c, [k]: v }));
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      const body: any = { ...f, experience_years: Number(f.experience_years || 0), hourly_rate: Number(f.hourly_rate || 0), branch_id: f.branch_id || undefined, password: f.password || undefined };
      if (trainer) {
        await api(`/gym/trainers/${trainer.id}`, { method: 'PATCH', tenant: slug, body });
        onSaved('Trainer updated.');
      } else {
        const r = await api('/gym/trainers', { method: 'POST', tenant: slug, body });
        onSaved(r.temp_password ? `Trainer added. Temporary password: ${r.temp_password}` : 'Trainer added.');
      }
    } catch (err: any) { setError(err.message || 'Could not save trainer.'); } finally { setBusy(false); }
  };
  return (
    <Modal open onClose={onClose} title={trainer ? 'Edit trainer' : 'Add a trainer'} subtitle={trainer ? `Update ${trainer.full_name}'s profile.` : 'Create a login for your new coach or nutritionist.'} size="lg"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="trainer-form" loading={busy}>{trainer ? 'Save changes' : 'Add trainer'}</Button></>}>
      <form id="trainer-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Full name" required><Input value={f.full_name} onChange={(e) => set('full_name', e.target.value)} required /></Field>
          <Field label="Role" required>
            <Select value={f.kind} onChange={(e) => set('kind', e.target.value)}><option value="trainer">Trainer</option><option value="nutritionist">Nutritionist</option></Select>
          </Field>
          <Field label="Email" required><Input type="email" value={f.email} onChange={(e) => set('email', e.target.value)} required disabled={!!trainer} /></Field>
          <Field label="Phone"><Input value={f.phone} onChange={(e) => set('phone', e.target.value)} /></Field>
          {!trainer && <Field label="Temporary password" hint="Leave blank to auto-generate."><Input value={f.password} onChange={(e) => set('password', e.target.value)} placeholder="Optional" /></Field>}
          <Field label="Branch">
            <Select value={f.branch_id} onChange={(e) => set('branch_id', e.target.value)}><option value="">All branches</option>{branches.map((b) => <option key={b.id} value={b.id}>{b.name}</option>)}</Select>
          </Field>
          <Field label="Specialization"><Input value={f.specialization} onChange={(e) => set('specialization', e.target.value)} placeholder="e.g. Strength training, Yoga" /></Field>
          <Field label="Certification"><Input value={f.certification} onChange={(e) => set('certification', e.target.value)} placeholder="e.g. ACE Certified" /></Field>
          <Field label="Experience (years)"><Input type="number" min={0} value={f.experience_years} onChange={(e) => set('experience_years', e.target.value)} /></Field>
          <Field label="Hourly rate (₹)"><Input type="number" min={0} value={f.hourly_rate} onChange={(e) => set('hourly_rate', e.target.value)} /></Field>
          <Field label="Status">
            <Select value={f.status} onChange={(e) => set('status', e.target.value)}><option value="active">Active</option><option value="inactive">Inactive</option></Select>
          </Field>
          <Field label="Short bio" className="sm:col-span-2"><Textarea value={f.bio} onChange={(e) => set('bio', e.target.value)} rows={3} placeholder="Tell members about this coach's approach." /></Field>
        </div>
      </form>
    </Modal>
  );
}

/* ==================== Staff ==================== */

const STAFF_ROLES = [
  { value: 'gym_admin', label: 'Gym Admin' },
  { value: 'branch_manager', label: 'Branch Manager' },
  { value: 'trainer', label: 'Trainer' },
  { value: 'nutritionist', label: 'Nutritionist' },
];

export function GymStaff({ slug }: { slug: string }) {
  const { toast } = useToast();
  const [list, setList] = useState<any[]>([]);
  const [branches, setBranches] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [open, setOpen] = useState(false);
  const [busyId, setBusyId] = useState('');

  const load = useCallback(() => {
    setLoading(true); setError('');
    api('/gym/staff', { tenant: slug }).then((r) => setList(r.staff || [])).catch((e) => setError(e.message || 'Could not load team.')).finally(() => setLoading(false));
  }, [slug]);

  useEffect(() => {
    load();
    api('/gym/branches', { tenant: slug }).then((r) => setBranches(r.branches || [])).catch(() => {});
  }, [load, slug]);

  const toggle = async (s: any) => {
    const next = s.status === 'active' ? 'suspended' : 'active';
    if (!window.confirm(next === 'suspended' ? `Suspend ${s.full_name}? They will lose access to the workspace.` : `Reactivate ${s.full_name}?`)) return;
    setBusyId(s.user_id);
    try {
      await api(`/gym/staff/${s.user_id}/status`, { method: 'PATCH', tenant: slug, body: { status: next } });
      toast(`${s.full_name} ${next === 'active' ? 'reactivated' : 'suspended'}.`);
      load();
    } catch (e: any) { toast(e.message || 'Could not update staff status.', 'error'); } finally { setBusyId(''); }
  };

  return (
    <div>
      <PageHeader title="Team" subtitle="Staff accounts that can access your gym workspace. Roles decide what each person can see and do."
        actions={<Button variant="gym" onClick={() => setOpen(true)} icon={<UserPlus size={16} />}>Add team member</Button>} />
      <Card padded={false}>
        {loading ? <PageLoader label="Loading team…" /> : error ? <ErrorState message={error} onRetry={load} /> : list.length === 0 ? (
          <EmptyState className="m-5" icon={<UserCog size={20} />} title="No staff yet" text="Add managers or front-desk staff to help run the gym." />
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[720px] text-left text-[13px]">
              <thead className="border-b border-slate-100 bg-slate-50/60 text-[11px] uppercase tracking-wide text-slate-400">
                <tr><th className="px-5 py-3 font-semibold">Team member</th><th className="px-3 py-3 font-semibold">Role</th><th className="px-3 py-3 font-semibold">Branch</th><th className="px-3 py-3 font-semibold">Joined</th><th className="px-3 py-3 font-semibold">Status</th><th className="px-5 py-3 text-right font-semibold">Actions</th></tr>
              </thead>
              <tbody className="divide-y divide-slate-50">
                {list.map((s) => (
                  <tr key={s.user_id}>
                    <td className="px-5 py-3.5">
                      <div className="flex items-center gap-3"><Avatar name={s.full_name} size={34} /><div><p className="font-bold text-slate-900">{s.full_name}</p><p className="text-[11.5px] text-slate-500">{s.email}{s.phone ? ` · ${s.phone}` : ''}</p></div></div>
                    </td>
                    <td className="px-3 py-3.5"><Badge tone={s.role_code === 'gym_owner' ? 'navy' : s.role_code === 'gym_admin' ? 'blue' : s.role_code === 'branch_manager' ? 'purple' : 'slate'}>{s.role_name || titleCase(s.role_code)}</Badge></td>
                    <td className="px-3 py-3.5 text-slate-600">{s.branch_name || 'All branches'}</td>
                    <td className="px-3 py-3.5 text-slate-500">{s.joined_at ? formatDate(s.joined_at) : '—'}</td>
                    <td className="px-3 py-3.5"><Badge tone={statusTone(s.status) as any} dot>{titleCase(s.status)}</Badge></td>
                    <td className="px-5 py-3.5 text-right">
                      {s.role_code === 'gym_owner' ? <span className="text-[12px] text-slate-400">Owner</span> : (
                        <Button variant={s.status === 'active' ? 'danger' : 'outline'} size="sm" loading={busyId === s.user_id} onClick={() => toggle(s)} icon={<Power size={13} />}>{s.status === 'active' ? 'Suspend' : 'Reactivate'}</Button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>
      {open && <StaffModal slug={slug} branches={branches} onClose={() => setOpen(false)} onSaved={(msg) => { toast(msg); setOpen(false); load(); }} />}
    </div>
  );
}

function StaffModal({ slug, branches, onClose, onSaved }: { slug: string; branches: any[]; onClose: () => void; onSaved: (msg: string) => void }) {
  const [f, setF] = useState<any>({ full_name: '', email: '', phone: '', password: '', role_code: 'gym_admin', branch_id: '' });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const set = (k: string, v: any) => setF((c: any) => ({ ...c, [k]: v }));
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      const r = await api('/gym/staff', { method: 'POST', tenant: slug, body: { ...f, password: f.password || undefined, branch_id: f.branch_id || undefined } });
      onSaved(r.temp_password ? `Team member added. Temporary password: ${r.temp_password}` : 'Team member added.');
    } catch (err: any) { setError(err.message || 'Could not add team member.'); } finally { setBusy(false); }
  };
  return (
    <Modal open onClose={onClose} title="Add team member" subtitle="They will get access to your gym workspace based on their role." size="md"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="staff-form" loading={busy}>Add team member</Button></>}>
      <form id="staff-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Full name" required><Input value={f.full_name} onChange={(e) => set('full_name', e.target.value)} required /></Field>
          <Field label="Email" required><Input type="email" value={f.email} onChange={(e) => set('email', e.target.value)} required /></Field>
          <Field label="Phone"><Input value={f.phone} onChange={(e) => set('phone', e.target.value)} /></Field>
          <Field label="Temporary password" hint="Leave blank to auto-generate."><Input value={f.password} onChange={(e) => set('password', e.target.value)} placeholder="Optional" /></Field>
          <Field label="Role" required><Select value={f.role_code} onChange={(e) => set('role_code', e.target.value)}>{STAFF_ROLES.map((r) => <option key={r.value} value={r.value}>{r.label}</option>)}</Select></Field>
          <Field label="Branch"><Select value={f.branch_id} onChange={(e) => set('branch_id', e.target.value)}><option value="">All branches</option>{branches.map((b) => <option key={b.id} value={b.id}>{b.name}</option>)}</Select></Field>
        </div>
      </form>
    </Modal>
  );
}

/* ==================== Branches ==================== */

export function GymBranches({ slug }: { slug: string }) {
  const { toast } = useToast();
  const [list, setList] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [edit, setEdit] = useState<any>(null);
  const [open, setOpen] = useState(false);

  const load = useCallback(() => {
    setLoading(true); setError('');
    api('/gym/branches', { tenant: slug }).then((r) => setList(r.branches || [])).catch((e) => setError(e.message || 'Could not load branches.')).finally(() => setLoading(false));
  }, [slug]);

  useEffect(() => { load(); }, [load]);

  const remove = async (b: any) => {
    if (!window.confirm(`Delete branch "${b.name}"? Branches with members or trainers cannot be deleted.`)) return;
    try { await api(`/gym/branches/${b.id}`, { method: 'DELETE', tenant: slug }); toast('Branch deleted.'); load(); } catch (e: any) { toast(e.message || 'Could not delete branch.', 'error'); }
  };

  if (loading && list.length === 0) return <PageLoader label="Loading branches…" />;
  if (error && list.length === 0) return <ErrorState message={error} onRetry={load} />;

  return (
    <div>
      <PageHeader title="Branches" subtitle="Manage your gym locations, opening hours and contact details."
        actions={<Button variant="gym" onClick={() => { setEdit(null); setOpen(true); }} icon={<Plus size={16} />}>Add branch</Button>} />
      {list.length === 0 ? <EmptyState icon={<Building2 size={20} />} title="No branches yet" text="Add your first location to start accepting members." /> : (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {list.map((b) => (
            <div key={b.id} className="card flex flex-col p-5">
              <div className="flex items-start justify-between gap-3">
                <div className="flex items-center gap-3">
                  <span className="flex h-11 w-11 items-center justify-center rounded-2xl bg-[var(--gym-primary-soft)] text-slate-900"><Building2 size={20} /></span>
                  <div><p className="text-[15px] font-extrabold text-slate-900">{b.name}</p><p className="font-mono text-[11px] text-slate-400">{b.code}</p></div>
                </div>
                <Badge tone={b.is_active ? 'green' : 'slate'} dot>{b.is_active ? 'Active' : 'Inactive'}</Badge>
              </div>
              <div className="mt-4 space-y-2 text-[12.5px] text-slate-600">
                <p className="flex items-start gap-2"><MapPin size={14} className="mt-0.5 shrink-0 text-slate-400" /> {[b.address, b.city, b.state, b.pincode].filter(Boolean).join(', ') || 'Address not set'}</p>
                <p className="flex items-center gap-2"><Clock size={14} className="text-slate-400" /> {b.opening_time || '05:00'} – {b.closing_time || '22:00'}</p>
                {b.phone && <p className="flex items-center gap-2"><Phone size={14} className="text-slate-400" /> {b.phone}</p>}
                {b.email && <p className="flex items-center gap-2"><Mail size={14} className="text-slate-400" /> {b.email}</p>}
              </div>
              <div className="mt-4 grid grid-cols-3 gap-2 rounded-xl bg-slate-50 px-3 py-2.5 text-center text-[11.5px]">
                <div><p className="text-slate-400">Members</p><p className="font-bold text-slate-900">{b.member_count ?? 0}</p></div>
                <div><p className="text-slate-400">Trainers</p><p className="font-bold text-slate-900">{b.trainer_count ?? 0}</p></div>
                <div><p className="text-slate-400">Capacity</p><p className="font-bold text-slate-900">{b.capacity ?? '—'}</p></div>
              </div>
              <div className="mt-4 flex justify-end gap-2 border-t border-slate-100 pt-3.5">
                <Button variant="outline" size="sm" onClick={() => { setEdit(b); setOpen(true); }} icon={<Edit3 size={13} />}>Edit</Button>
                <Button variant="danger" size="sm" onClick={() => remove(b)} icon={<Trash2 size={13} />}>Delete</Button>
              </div>
            </div>
          ))}
        </div>
      )}
      {open && <BranchModal slug={slug} branch={edit} onClose={() => setOpen(false)} onSaved={(msg) => { toast(msg); setOpen(false); load(); }} />}
    </div>
  );
}

function BranchModal({ slug, branch, onClose, onSaved }: { slug: string; branch: any; onClose: () => void; onSaved: (msg: string) => void }) {
  const [f, setF] = useState<any>({
    name: branch?.name || '', code: branch?.code || '', address: branch?.address || '', city: branch?.city || '', state: branch?.state || '', pincode: branch?.pincode || '',
    phone: branch?.phone || '', email: branch?.email || '', opening_time: branch?.opening_time || '05:00', closing_time: branch?.closing_time || '22:00', capacity: branch?.capacity ?? 100, is_active: branch?.is_active ?? true,
  });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const set = (k: string, v: any) => setF((c: any) => ({ ...c, [k]: v }));
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      const body = { ...f, capacity: Number(f.capacity || 0), code: f.code || undefined };
      if (branch) await api(`/gym/branches/${branch.id}`, { method: 'PATCH', tenant: slug, body });
      else await api('/gym/branches', { method: 'POST', tenant: slug, body });
      onSaved(branch ? 'Branch updated.' : 'Branch added.');
    } catch (err: any) { setError(err.message || 'Could not save branch.'); } finally { setBusy(false); }
  };
  return (
    <Modal open onClose={onClose} title={branch ? 'Edit branch' : 'Add a branch'} subtitle="Location details shown to members and used for attendance." size="lg"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="branch-form" loading={busy}>{branch ? 'Save changes' : 'Add branch'}</Button></>}>
      <form id="branch-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Branch name" required><Input value={f.name} onChange={(e) => set('name', e.target.value)} required placeholder="e.g. Power Gym — Indiranagar" /></Field>
          <Field label="Branch code" hint="Short unique code, auto-generated if blank."><Input value={f.code} onChange={(e) => set('code', e.target.value.toUpperCase())} placeholder="e.g. IND" /></Field>
          <Field label="Address" className="sm:col-span-2"><Input value={f.address} onChange={(e) => set('address', e.target.value)} placeholder="Street address" /></Field>
          <Field label="City"><Input value={f.city} onChange={(e) => set('city', e.target.value)} /></Field>
          <Field label="State"><Input value={f.state} onChange={(e) => set('state', e.target.value)} /></Field>
          <Field label="Pincode"><Input value={f.pincode} onChange={(e) => set('pincode', e.target.value)} /></Field>
          <Field label="Phone"><Input value={f.phone} onChange={(e) => set('phone', e.target.value)} /></Field>
          <Field label="Email"><Input type="email" value={f.email} onChange={(e) => set('email', e.target.value)} /></Field>
          <div className="grid grid-cols-2 gap-3"><Field label="Opens at"><Input type="time" value={f.opening_time} onChange={(e) => set('opening_time', e.target.value)} /></Field><Field label="Closes at"><Input type="time" value={f.closing_time} onChange={(e) => set('closing_time', e.target.value)} /></Field></div>
          <Field label="Capacity"><Input type="number" min={0} value={f.capacity} onChange={(e) => set('capacity', e.target.value)} /></Field>
          <Field label="Status"><Select value={f.is_active ? 'active' : 'inactive'} onChange={(e) => set('is_active', e.target.value === 'active')}><option value="active">Active</option><option value="inactive">Inactive</option></Select></Field>
        </div>
      </form>
    </Modal>
  );
}

/* ==================== Membership plans & offers ==================== */

export function GymPlans({ slug }: { slug: string }) {
  const { toast } = useToast();
  const [tab, setTab] = useState<'plans' | 'offers'>('plans');
  const [plans, setPlans] = useState<any[]>([]);
  const [offers, setOffers] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [planModal, setPlanModal] = useState<{ open: boolean; plan: any }>({ open: false, plan: null });
  const [offerModal, setOfferModal] = useState<{ open: boolean; offer: any }>({ open: false, offer: null });

  const load = useCallback(() => {
    setLoading(true); setError('');
    Promise.all([api('/gym/membership-plans', { tenant: slug }), api('/gym/offers', { tenant: slug }).catch(() => ({ offers: [] }))])
      .then(([p, o]) => { setPlans(p.plans || []); setOffers(o.offers || []); })
      .catch((e) => setError(e.message || 'Could not load plans.'))
      .finally(() => setLoading(false));
  }, [slug]);

  useEffect(() => { load(); }, [load]);

  const removePlan = async (p: any) => {
    if (!window.confirm(`Delete the "${p.name}" plan? Plans with memberships cannot be deleted — deactivate them instead.`)) return;
    try { await api(`/gym/membership-plans/${p.id}`, { method: 'DELETE', tenant: slug }); toast('Plan deleted.'); load(); } catch (e: any) { toast(e.message || 'Could not delete plan.', 'error'); }
  };

  const toggleOffer = async (o: any) => {
    try { await api(`/gym/offers/${o.id}`, { method: 'PATCH', tenant: slug, body: { is_active: !o.is_active } }); toast(`Offer ${!o.is_active ? 'activated' : 'deactivated'}.`); load(); } catch (e: any) { toast(e.message || 'Could not update offer.', 'error'); }
  };

  const removeOffer = async (o: any) => {
    if (!window.confirm(`Delete offer "${o.code}"?`)) return;
    try { await api(`/gym/offers/${o.id}`, { method: 'DELETE', tenant: slug }); toast('Offer deleted.'); load(); } catch (e: any) { toast(e.message || 'Could not delete offer.', 'error'); }
  };

  return (
    <div>
      <PageHeader title="Plans & offers" subtitle="Set up memberships, pricing and discount codes for your gym website and front desk."
        actions={tab === 'plans'
          ? <Button variant="gym" onClick={() => setPlanModal({ open: true, plan: null })} icon={<Plus size={16} />}>New plan</Button>
          : <Button variant="gym" onClick={() => setOfferModal({ open: true, offer: null })} icon={<Plus size={16} />}>New offer</Button>} />

      <div className="mb-5 inline-flex rounded-xl border border-slate-200 bg-white p-1">
        <button type="button" onClick={() => setTab('plans')} className={cx('rounded-lg px-4 py-2 text-[13px] font-semibold transition', tab === 'plans' ? 'bg-[#0B1220] text-white' : 'text-slate-500 hover:text-slate-900')}>Membership plans ({plans.length})</button>
        <button type="button" onClick={() => setTab('offers')} className={cx('rounded-lg px-4 py-2 text-[13px] font-semibold transition', tab === 'offers' ? 'bg-[#0B1220] text-white' : 'text-slate-500 hover:text-slate-900')}>Offers ({offers.length})</button>
      </div>

      {loading && plans.length === 0 ? <PageLoader label="Loading plans…" /> : error && plans.length === 0 ? <ErrorState message={error} onRetry={load} /> : tab === 'plans' ? (
        plans.length === 0 ? <EmptyState icon={<IndianRupee size={20} />} title="No membership plans yet" text="Create your first plan so members can join online." action={<Button variant="gym" onClick={() => setPlanModal({ open: true, plan: null })}>New plan</Button>} /> : (
          <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
            {plans.map((p) => (
              <div key={p.id} className={cx('card flex flex-col p-5', !p.is_active && 'opacity-70')}>
                <div className="flex items-start justify-between gap-2">
                  <div><h3 className="text-[16px] font-extrabold text-slate-900">{p.name}</h3><p className="mt-0.5 text-[12px] text-slate-500">{p.duration_months === 1 ? 'Monthly' : p.duration_months === 12 ? 'Annual' : `${p.duration_months} months`} membership</p></div>
                  <Badge tone={p.is_active ? 'green' : 'slate'} dot>{p.is_active ? 'Active' : 'Inactive'}</Badge>
                </div>
                <div className="mt-4 flex items-end gap-1"><span className="font-display text-[30px] font-extrabold leading-none text-slate-900">{inr(p.price)}</span><span className="pb-0.5 text-[12px] text-slate-500">/ {p.duration_months === 1 ? 'month' : p.duration_months === 12 ? 'year' : `${p.duration_months} mo`}</span></div>
                {p.joining_fee > 0 && <p className="mt-1 text-[12px] text-slate-500">+ joining fee {inr(p.joining_fee)}</p>}
                {p.pt_sessions > 0 && <p className="mt-1 text-[12px] font-semibold text-emerald-600">{p.pt_sessions} PT sessions included</p>}
                <p className="mt-3 min-h-[36px] text-[12.5px] leading-relaxed text-slate-500">{p.description || 'No description.'}</p>
                {(p.features || []).length > 0 && (
                  <ul className="mt-3 space-y-1.5 text-[12px] text-slate-600">{p.features.slice(0, 4).map((f: string, i: number) => <li key={i} className="flex items-start gap-2"><span className="mt-1 h-1 w-1 shrink-0 rounded-full bg-slate-400" />{f}</li>)}</ul>
                )}
                <div className="mt-4 flex items-center justify-between border-t border-slate-100 pt-3.5 text-[12px] text-slate-500">
                  <span><strong className="font-bold text-slate-900">{p.active_memberships ?? 0}</strong> active memberships</span>
                  <div className="flex gap-1.5">
                    <Button variant="outline" size="sm" onClick={() => setPlanModal({ open: true, plan: p })} icon={<Edit3 size={13} />}>Edit</Button>
                    <Button variant="danger" size="sm" onClick={() => removePlan(p)} icon={<Trash2 size={13} />} />
                  </div>
                </div>
              </div>
            ))}
          </div>
        )
      ) : offers.length === 0 ? (
        <EmptyState icon={<Tag size={20} />} title="No offers yet" text="Create a discount code to attract new members." action={<Button variant="gym" onClick={() => setOfferModal({ open: true, offer: null })}>New offer</Button>} />
      ) : (
        <Card padded={false}>
          <div className="overflow-x-auto">
            <table className="w-full min-w-[760px] text-left text-[13px]">
              <thead className="border-b border-slate-100 bg-slate-50/60 text-[11px] uppercase tracking-wide text-slate-400">
                <tr><th className="px-5 py-3 font-semibold">Offer</th><th className="px-3 py-3 font-semibold">Discount</th><th className="px-3 py-3 font-semibold">Valid</th><th className="px-3 py-3 font-semibold">Used</th><th className="px-3 py-3 font-semibold">Status</th><th className="px-5 py-3 text-right font-semibold">Actions</th></tr>
              </thead>
              <tbody className="divide-y divide-slate-50">
                {offers.map((o) => (
                  <tr key={o.id}>
                    <td className="px-5 py-3.5"><p className="font-mono text-[12.5px] font-extrabold text-slate-900">{o.code}</p><p className="text-[12px] text-slate-500">{o.name}</p></td>
                    <td className="px-3 py-3.5 font-bold text-slate-800">{o.discount_type === 'percent' ? `${Number(o.discount_value)}% off` : `${inr(o.discount_value)} off`}</td>
                    <td className="px-3 py-3.5 text-slate-500">{formatDate(o.valid_from)} → {o.valid_until ? formatDate(o.valid_until) : 'No expiry'}</td>
                    <td className="px-3 py-3.5 text-slate-600">{o.used_count ?? 0}{o.max_uses ? ` / ${o.max_uses}` : ''}</td>
                    <td className="px-3 py-3.5"><Badge tone={o.is_active ? 'green' : 'slate'} dot>{o.is_active ? 'Active' : 'Inactive'}</Badge></td>
                    <td className="px-5 py-3.5">
                      <div className="flex justify-end gap-1.5">
                        <Button variant="outline" size="sm" onClick={() => setOfferModal({ open: true, offer: o })} icon={<Edit3 size={13} />}>Edit</Button>
                        <Button variant="outline" size="sm" onClick={() => toggleOffer(o)} icon={<Power size={13} />}>{o.is_active ? 'Disable' : 'Enable'}</Button>
                        <Button variant="danger" size="sm" onClick={() => removeOffer(o)} icon={<Trash2 size={13} />} />
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </Card>
      )}

      {planModal.open && <PlanModal slug={slug} plan={planModal.plan} onClose={() => setPlanModal({ open: false, plan: null })} onSaved={(msg) => { toast(msg); setPlanModal({ open: false, plan: null }); load(); }} />}
      {offerModal.open && <OfferModal slug={slug} offer={offerModal.offer} onClose={() => setOfferModal({ open: false, offer: null })} onSaved={(msg) => { toast(msg); setOfferModal({ open: false, offer: null }); load(); }} />}
    </div>
  );
}

function PlanModal({ slug, plan, onClose, onSaved }: { slug: string; plan: any; onClose: () => void; onSaved: (msg: string) => void }) {
  const [f, setF] = useState<any>({
    name: plan?.name || '', description: plan?.description || '', duration_months: plan?.duration_months ?? 1, price: plan?.price ?? 0, joining_fee: plan?.joining_fee ?? 0,
    pt_sessions: plan?.pt_sessions ?? 0, features: (plan?.features || []).join('\n'), is_active: plan?.is_active ?? true, sort_order: plan?.sort_order ?? 0,
  });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const set = (k: string, v: any) => setF((c: any) => ({ ...c, [k]: v }));
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      const body = {
        ...f, duration_months: Number(f.duration_months || 1), price: Number(f.price || 0), joining_fee: Number(f.joining_fee || 0), pt_sessions: Number(f.pt_sessions || 0),
        sort_order: Number(f.sort_order || 0), features: String(f.features || '').split('\n').map((x: string) => x.trim()).filter(Boolean),
      };
      if (plan) await api(`/gym/membership-plans/${plan.id}`, { method: 'PATCH', tenant: slug, body });
      else await api('/gym/membership-plans', { method: 'POST', tenant: slug, body });
      onSaved(plan ? 'Plan updated.' : 'Plan created.');
    } catch (err: any) { setError(err.message || 'Could not save plan.'); } finally { setBusy(false); }
  };
  return (
    <Modal open onClose={onClose} title={plan ? 'Edit membership plan' : 'New membership plan'} subtitle="Pricing and inclusions shown on your public gym site." size="md"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="plan-form" loading={busy}>{plan ? 'Save changes' : 'Create plan'}</Button></>}>
      <form id="plan-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Plan name" required className="sm:col-span-2"><Input value={f.name} onChange={(e) => set('name', e.target.value)} required placeholder="e.g. Monthly Membership" /></Field>
          <Field label="Description" className="sm:col-span-2"><Input value={f.description} onChange={(e) => set('description', e.target.value)} placeholder="One-line summary for members" /></Field>
          <Field label="Duration (months)" required><Input type="number" min={1} max={60} value={f.duration_months} onChange={(e) => set('duration_months', e.target.value)} required /></Field>
          <Field label="Price (₹)" required><Input type="number" min={0} step="1" value={f.price} onChange={(e) => set('price', e.target.value)} required /></Field>
          <Field label="Joining fee (₹)"><Input type="number" min={0} value={f.joining_fee} onChange={(e) => set('joining_fee', e.target.value)} /></Field>
          <Field label="Personal training sessions"><Input type="number" min={0} value={f.pt_sessions} onChange={(e) => set('pt_sessions', e.target.value)} /></Field>
          <Field label="Included features" hint="One feature per line." className="sm:col-span-2"><Textarea value={f.features} onChange={(e) => set('features', e.target.value)} rows={5} placeholder={'Full gym access\nGroup classes\nLocker & shower access'} /></Field>
          <Field label="Sort order" hint="Lower numbers appear first."><Input type="number" value={f.sort_order} onChange={(e) => set('sort_order', e.target.value)} /></Field>
          <Field label="Status"><Select value={f.is_active ? 'active' : 'inactive'} onChange={(e) => set('is_active', e.target.value === 'active')}><option value="active">Active — visible to members</option><option value="inactive">Inactive — hidden</option></Select></Field>
        </div>
      </form>
    </Modal>
  );
}

function OfferModal({ slug, offer, onClose, onSaved }: { slug: string; offer: any; onClose: () => void; onSaved: (msg: string) => void }) {
  const [f, setF] = useState<any>({
    code: offer?.code || '', name: offer?.name || '', discount_type: offer?.discount_type || 'percent', discount_value: offer?.discount_value ?? 10,
    valid_from: offer?.valid_from ? String(offer.valid_from).slice(0, 10) : todayISO(), valid_until: offer?.valid_until ? String(offer.valid_until).slice(0, 10) : '', max_uses: offer?.max_uses ?? '', is_active: offer?.is_active ?? true,
  });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const set = (k: string, v: any) => setF((c: any) => ({ ...c, [k]: v }));
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      const body: any = {
        code: String(f.code).toUpperCase().trim(), name: f.name, discount_type: f.discount_type, discount_value: Number(f.discount_value || 0),
        valid_from: f.valid_from, valid_until: f.valid_until || '', max_uses: f.max_uses === '' || f.max_uses === null ? null : Number(f.max_uses), is_active: f.is_active,
      };
      if (offer) await api(`/gym/offers/${offer.id}`, { method: 'PATCH', tenant: slug, body });
      else await api('/gym/offers', { method: 'POST', tenant: slug, body });
      onSaved(offer ? 'Offer updated.' : 'Offer created.');
    } catch (err: any) { setError(err.message || 'Could not save offer.'); } finally { setBusy(false); }
  };
  return (
    <Modal open onClose={onClose} title={offer ? 'Edit offer' : 'New offer'} subtitle="A discount code members can apply when joining online." size="md"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="offer-form" loading={busy}>{offer ? 'Save changes' : 'Create offer'}</Button></>}>
      <form id="offer-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Offer code" required><Input value={f.code} onChange={(e) => set('code', e.target.value.toUpperCase())} required placeholder="e.g. NEWYEAR25" /></Field>
          <Field label="Offer name" required><Input value={f.name} onChange={(e) => set('name', e.target.value)} required placeholder="e.g. New Year Special" /></Field>
          <Field label="Discount type"><Select value={f.discount_type} onChange={(e) => set('discount_type', e.target.value)}><option value="percent">Percentage (%)</option><option value="fixed">Fixed amount (₹)</option></Select></Field>
          <Field label={f.discount_type === 'percent' ? 'Discount (%)' : 'Discount (₹)'} required><Input type="number" min={0} step="0.01" value={f.discount_value} onChange={(e) => set('discount_value', e.target.value)} required /></Field>
          <Field label="Valid from" required><Input type="date" value={f.valid_from} onChange={(e) => set('valid_from', e.target.value)} required /></Field>
          <Field label="Valid until" hint="Leave blank for no expiry."><Input type="date" value={f.valid_until} onChange={(e) => set('valid_until', e.target.value)} /></Field>
          <Field label="Maximum uses" hint="Leave blank for unlimited."><Input type="number" min={1} value={f.max_uses} onChange={(e) => set('max_uses', e.target.value)} placeholder="Unlimited" /></Field>
          <Field label="Status"><Select value={f.is_active ? 'active' : 'inactive'} onChange={(e) => set('is_active', e.target.value === 'active')}><option value="active">Active</option><option value="inactive">Inactive</option></Select></Field>
        </div>
      </form>
    </Modal>
  );
}

void BadgePercent; void CalendarDays;
