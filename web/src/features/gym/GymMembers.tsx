'use client';

import { useCallback, useEffect, useMemo, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import {
  Activity,
  ArrowLeft,
  CalendarCheck,
  CalendarPlus,
  CheckCircle2,
  ClipboardList,
  CreditCard,
  Dumbbell,
  Edit3,
  IndianRupee,
  Plus,
  Ruler,
  Salad,
  Search,
  Snowflake,
  Trash2,
  UserCheck,
  UserPlus,
  Users,
  XCircle,
} from 'lucide-react';
import { useToast } from '@/components/Toast';
import { Avatar, Badge, Button, Card, EmptyState, ErrorState, Field, Input, Modal, PageHeader, PageLoader, Progress, Select, StatCard, Textarea } from '@/components/ui';
import { api } from '@/lib/api';
import { cx, formatDate, formatDateTime, goalLabel, inr, statusTone, titleCase, todayISO } from '@/lib/format';

/* ==================== Member list ==================== */

export default function GymMembers({ slug, memberId }: { slug: string; memberId?: string }) {
  if (memberId) return <MemberDetail slug={slug} memberId={memberId} />;
  return <MemberList slug={slug} />;
}

function MemberList({ slug }: { slug: string }) {
  const router = useRouter();
  const { toast } = useToast();
  const [members, setMembers] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [q, setQ] = useState('');
  const [status, setStatus] = useState('all');
  const [addOpen, setAddOpen] = useState(false);

  const load = useCallback(() => {
    setLoading(true);
    setError('');
    api('/gym/members', { tenant: slug })
      .then((r) => {
        setMembers(r.members || []);
        setTotal(r.total ?? (r.members || []).length);
      })
      .catch((e) => setError(e.message || 'Could not load members.'))
      .finally(() => setLoading(false));
  }, [slug]);

  useEffect(() => {
    load();
    if (typeof window !== 'undefined' && new URLSearchParams(window.location.search).get('add') === '1') {
      setAddOpen(true);
      window.history.replaceState({}, '', window.location.pathname);
    }
  }, [load]);

  const filtered = useMemo(() => {
    const term = q.trim().toLowerCase();
    return members.filter((m) => {
      if (status !== 'all') {
        if (status === 'active' && m.membership_status !== 'active') return false;
        if (status === 'inactive' && m.membership_status === 'active') return false;
        if (status === 'pending' && m.membership_status !== 'pending') return false;
        if (status === 'frozen' && m.membership_status !== 'frozen') return false;
        if (status === 'expired' && m.membership_status !== 'expired') return false;
        if (status === 'cancelled' && m.membership_status !== 'cancelled') return false;
      }
      if (!term) return true;
      return `${m.full_name} ${m.email} ${m.phone || ''} ${m.plan_name || ''} ${m.trainer_name || ''}`.toLowerCase().includes(term);
    });
  }, [members, q, status]);

  const counts = useMemo(() => {
    const c: Record<string, number> = { active: 0, pending: 0, frozen: 0, expired: 0, cancelled: 0 };
    members.forEach((m) => {
      if (m.membership_status && c[m.membership_status] !== undefined) c[m.membership_status]++;
    });
    return c;
  }, [members]);

  return (
    <div>
      <PageHeader
        title="Members"
        subtitle={`${total} ${total === 1 ? 'person' : 'people'} in your gym community.`}
        actions={<button onClick={() => setAddOpen(true)} className="btn btn-gym"><UserPlus size={16} /> Add member</button>}
      />

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Total members" value={total} hint="All time" icon={<Users size={19} />} tone="navy" />
        <StatCard label="Active" value={counts.active} hint="Paid & current memberships" icon={<CheckCircle2 size={19} />} tone="green" />
        <StatCard label="Pending payment" value={counts.pending} hint="Awaiting first payment" icon={<CreditCard size={19} />} tone="amber" />
        <StatCard label="Frozen / expired" value={counts.frozen + counts.expired + counts.cancelled} hint="Need attention or renewal" icon={<Snowflake size={19} />} tone="blue" />
      </div>

      <Card className="mt-5" padded={false}>
        <div className="flex flex-col gap-3 border-b border-slate-100 p-4 sm:flex-row sm:items-center sm:justify-between sm:px-5">
          <div className="relative w-full sm:max-w-xs">
            <Search size={16} className="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
            <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Search name, email, phone…" className="input pl-10" />
          </div>
          <div className="flex flex-wrap gap-1.5">
            {[
              { k: 'all', l: `All (${members.length})` },
              { k: 'active', l: `Active (${counts.active})` },
              { k: 'pending', l: `Pending (${counts.pending})` },
              { k: 'frozen', l: `Frozen (${counts.frozen})` },
            ].map((f) => (
              <button key={f.k} type="button" onClick={() => setStatus(f.k)} className={cx('rounded-lg px-3 py-1.5 text-[12px] font-semibold transition', status === f.k ? 'bg-[#0B1220] text-white' : 'bg-slate-100 text-slate-600 hover:bg-slate-200')}>{f.l}</button>
            ))}
          </div>
        </div>

        {loading ? (
          <PageLoader label="Loading members…" />
        ) : error ? (
          <ErrorState message={error} onRetry={load} />
        ) : filtered.length === 0 ? (
          <EmptyState className="m-5" icon={<Users size={20} />} title={members.length === 0 ? 'No members yet' : 'No members match your filters'} text={members.length === 0 ? 'Add your first member to get started.' : 'Try a different search or filter.'} action={<button onClick={() => setAddOpen(true)} className="btn btn-gym"><UserPlus size={15} /> Add member</button>} />
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[820px] text-left text-[13px]">
              <thead className="border-b border-slate-100 bg-slate-50/60 text-[11px] uppercase tracking-wide text-slate-400">
                <tr>
                  <th className="px-5 py-3 font-semibold">Member</th>
                  <th className="px-3 py-3 font-semibold">Plan</th>
                  <th className="px-3 py-3 font-semibold">Coach</th>
                  <th className="px-3 py-3 font-semibold">Membership</th>
                  <th className="px-3 py-3 font-semibold">Expires</th>
                  <th className="px-3 py-3 font-semibold">Last check-in</th>
                  <th className="px-5 py-3 text-right font-semibold">Progress</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-50">
                {filtered.map((m) => (
                  <tr key={m.id} className="cursor-pointer transition hover:bg-slate-50/70" onClick={() => router.push(`/gym/${slug}/dashboard/members/${m.id}`)}>
                    <td className="px-5 py-3.5">
                      <div className="flex items-center gap-3">
                        <Avatar name={m.full_name} size={36} />
                        <div className="min-w-0">
                          <p className="truncate font-bold text-slate-900">{m.full_name}</p>
                          <p className="truncate text-[11.5px] text-slate-500">{m.email}{m.phone ? ` · ${m.phone}` : ''}</p>
                        </div>
                      </div>
                    </td>
                    <td className="px-3 py-3.5"><p className="font-medium text-slate-700">{m.plan_name || '—'}</p></td>
                    <td className="px-3 py-3.5 text-slate-600">{m.trainer_name || <span className="text-slate-400">Unassigned</span>}</td>
                    <td className="px-3 py-3.5"><Badge tone={statusTone(m.membership_status) as any}>{titleCase(m.membership_status || 'none')}</Badge></td>
                    <td className="px-3 py-3.5 text-slate-500">{m.expiry_date ? formatDate(m.expiry_date) : '—'}</td>
                    <td className="px-3 py-3.5 text-slate-500">{m.last_checkin ? formatDate(m.last_checkin) : 'Never'}</td>
                    <td className="px-5 py-3.5">
                      <div className="ml-auto flex w-28 items-center gap-2">
                        <Progress value={Number(m.progress || 0)} className="flex-1" />
                        <span className="w-9 text-right text-[11.5px] font-bold text-slate-700">{Math.round(Number(m.progress || 0))}%</span>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      <AddMemberModal open={addOpen} onClose={() => setAddOpen(false)} slug={slug} onCreated={(r: any) => { setAddOpen(false); toast(r.linked_existing ? 'Existing account linked as a member.' : 'Member added successfully.'); router.push(`/gym/${slug}/dashboard/members/${r.member_id}`); }} />
    </div>
  );
}

/* ==================== Add member modal ==================== */

function AddMemberModal({ open, onClose, slug, onCreated }: { open: boolean; onClose: () => void; slug: string; onCreated: (r: any) => void }) {
  const [trainers, setTrainers] = useState<any[]>([]);
  const [branches, setBranches] = useState<any[]>([]);
  const [plans, setPlans] = useState<any[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const blank = {
    full_name: '', email: '', phone: '', password: '', date_of_birth: '1995-01-01', gender: 'male', height_cm: '170', weight_kg: '70',
    goal: 'general_fitness', activity_level: 'moderate', medical_conditions: '', emergency_contact_name: '', emergency_contact_phone: '',
    address: '', city: '', branch_id: '', trainer_id: '', nutritionist_id: '', plan_id: '', start_date: todayISO(), offer_code: '',
    record_payment: true, payment_method: 'cash', health_consent: true, notes: '',
  };
  const [f, setF] = useState<any>(blank);

  useEffect(() => {
    if (!open) return;
    setError('');
    setF({ ...blank, start_date: todayISO() });
    Promise.all([
      api('/gym/trainers', { tenant: slug }).catch(() => ({ trainers: [] })),
      api('/gym/branches', { tenant: slug }).catch(() => ({ branches: [] })),
      api('/gym/membership-plans', { tenant: slug }).catch(() => ({ plans: [] })),
    ]).then(([t, b, p]) => {
      setTrainers(t.trainers || []);
      setBranches(b.branches || []);
      const activePlans = (p.plans || []).filter((x: any) => x.is_active !== false);
      setPlans(activePlans);
      setF((cur: any) => ({ ...cur, plan_id: cur.plan_id || activePlans[0]?.id || '', branch_id: cur.branch_id || b.branches?.[0]?.id || '' }));
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, slug]);

  const set = (k: string, v: any) => setF((cur: any) => ({ ...cur, [k]: v }));
  const coaches = trainers.filter((t) => t.kind !== 'nutritionist');
  const nutritionists = trainers.filter((t) => t.kind === 'nutritionist');
  const plan = plans.find((p) => p.id === f.plan_id);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError('');
    try {
      const res = await api('/gym/members', {
        method: 'POST',
        tenant: slug,
        body: {
          ...f,
          height_cm: Number(f.height_cm), weight_kg: Number(f.weight_kg),
          trainer_id: f.trainer_id || undefined,
          nutritionist_id: f.nutritionist_id || undefined,
          branch_id: f.branch_id || undefined,
          password: f.password || undefined,
        },
      });
      onCreated(res);
    } catch (err: any) {
      setError(err.message || 'Could not add member.');
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal open={open} onClose={onClose} title="Add a new member" subtitle="Create their account, choose a plan and optionally collect the first payment." size="lg"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="add-member-form" loading={busy} icon={<UserPlus size={15} />}>Add member</Button></>}>
      <form id="add-member-form" onSubmit={submit} className="space-y-5">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] font-medium text-red-700">{error}</p>}
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Full name" required><Input value={f.full_name} onChange={(e) => set('full_name', e.target.value)} required placeholder="Member's full name" /></Field>
          <Field label="Email" required><Input type="email" value={f.email} onChange={(e) => set('email', e.target.value)} required placeholder="member@example.com" /></Field>
          <Field label="Phone" required><Input value={f.phone} onChange={(e) => set('phone', e.target.value)} placeholder="+91 98xxx xxxxx" /></Field>
          <Field label="Password" hint="Leave blank to auto-generate a temporary password."><Input value={f.password} onChange={(e) => set('password', e.target.value)} placeholder="Optional" /></Field>
          <Field label="Date of birth"><Input type="date" value={f.date_of_birth} onChange={(e) => set('date_of_birth', e.target.value)} /></Field>
          <Field label="Gender"><Select value={f.gender} onChange={(e) => set('gender', e.target.value)}><option value="male">Male</option><option value="female">Female</option><option value="other">Other</option><option value="prefer_not_to_say">Prefer not to say</option></Select></Field>
          <div className="grid grid-cols-2 gap-4">
            <Field label="Height (cm)"><Input type="number" value={f.height_cm} onChange={(e) => set('height_cm', e.target.value)} /></Field>
            <Field label="Weight (kg)"><Input type="number" step="0.1" value={f.weight_kg} onChange={(e) => set('weight_kg', e.target.value)} /></Field>
          </div>
          <div className="grid grid-cols-2 gap-4">
            <Field label="Goal"><Select value={f.goal} onChange={(e) => set('goal', e.target.value)}><option value="fat_loss">Lose fat</option><option value="muscle_gain">Build muscle</option><option value="strength">Strength</option><option value="endurance">Endurance</option><option value="general_fitness">General fitness</option><option value="weight_loss">Lose weight</option></Select></Field>
            <Field label="Activity level"><Select value={f.activity_level} onChange={(e) => set('activity_level', e.target.value)}><option value="light">Light</option><option value="moderate">Moderate</option><option value="active">Active</option><option value="very_active">Very active</option></Select></Field>
          </div>
        </div>

        <div className="rounded-2xl border border-slate-200 bg-slate-50/60 p-4">
          <p className="mb-3 text-[12px] font-bold uppercase tracking-wide text-slate-500">Membership</p>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Membership plan" required>
              <Select value={f.plan_id} onChange={(e) => set('plan_id', e.target.value)} required>
                {plans.length === 0 && <option value="">No active plans</option>}
                {plans.map((p) => <option key={p.id} value={p.id}>{p.name} · {inr(p.price)} · {p.duration_months} mo</option>)}
              </Select>
            </Field>
            <Field label="Start date"><Input type="date" value={f.start_date} onChange={(e) => set('start_date', e.target.value)} /></Field>
            <Field label="Branch">
              <Select value={f.branch_id} onChange={(e) => set('branch_id', e.target.value)}>
                {branches.map((b) => <option key={b.id} value={b.id}>{b.name}</option>)}
              </Select>
            </Field>
            <Field label="Offer code (optional)"><Input value={f.offer_code} onChange={(e) => set('offer_code', e.target.value.toUpperCase())} placeholder="e.g. WELCOME10" /></Field>
            <Field label="Trainer">
              <Select value={f.trainer_id} onChange={(e) => set('trainer_id', e.target.value)}>
                <option value="">Assign later</option>
                {coaches.map((t) => <option key={t.id} value={t.id}>{t.full_name}</option>)}
              </Select>
            </Field>
            <Field label="Nutritionist">
              <Select value={f.nutritionist_id} onChange={(e) => set('nutritionist_id', e.target.value)}>
                <option value="">Assign later</option>
                {nutritionists.map((t) => <option key={t.id} value={t.id}>{t.full_name}</option>)}
              </Select>
            </Field>
          </div>
          <label className="mt-4 flex items-start gap-3 rounded-xl border border-slate-200 bg-white p-3.5 text-[13px]">
            <input type="checkbox" checked={f.record_payment} onChange={(e) => set('record_payment', e.target.checked)} className="mt-0.5 h-4 w-4 accent-slate-900" />
            <span>
              <span className="block font-semibold text-slate-800">First payment received now {plan ? `· ${inr(plan.price)}` : ''}</span>
              <span className="block text-[12px] text-slate-500">Activates the membership immediately. Uncheck to leave the invoice pending for online payment.</span>
            </span>
          </label>
          {f.record_payment && (
            <div className="mt-3 max-w-xs">
              <Field label="Payment method">
                <Select value={f.payment_method} onChange={(e) => set('payment_method', e.target.value)}>
                  <option value="cash">Cash</option><option value="upi">UPI</option><option value="card">Card</option><option value="netbanking">Netbanking</option>
                </Select>
              </Field>
            </div>
          )}
        </div>

        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Emergency contact name"><Input value={f.emergency_contact_name} onChange={(e) => set('emergency_contact_name', e.target.value)} /></Field>
          <Field label="Emergency contact phone"><Input value={f.emergency_contact_phone} onChange={(e) => set('emergency_contact_phone', e.target.value)} /></Field>
          <Field label="Medical conditions / injuries" className="sm:col-span-2"><Textarea value={f.medical_conditions} onChange={(e) => set('medical_conditions', e.target.value)} rows={2} placeholder="Optional health notes" /></Field>
          <Field label="Internal notes" className="sm:col-span-2"><Textarea value={f.notes} onChange={(e) => set('notes', e.target.value)} rows={2} placeholder="Only visible to gym staff" /></Field>
        </div>
        <label className="flex items-start gap-2.5 text-[12px] leading-relaxed text-slate-500">
          <input type="checkbox" checked={f.health_consent} onChange={(e) => set('health_consent', e.target.checked)} className="mt-0.5 h-4 w-4 accent-slate-900" />
          The member has consented to health data processing (recorded in their profile). You can update this after signup.
        </label>
      </form>
    </Modal>
  );
}

/* ==================== Member detail ==================== */

const TABS = [
  { k: 'overview', l: 'Overview' },
  { k: 'training', l: 'Training' },
  { k: 'nutrition', l: 'Nutrition' },
  { k: 'billing', l: 'Memberships & billing' },
  { k: 'attendance', l: 'Attendance' },
] as const;

function MemberDetail({ slug, memberId }: { slug: string; memberId: string }) {
  const router = useRouter();
  const { toast } = useToast();
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [tab, setTab] = useState<(typeof TABS)[number]['k']>('overview');
  const [busy, setBusy] = useState('');
  const [modal, setModal] = useState<'' | 'measure' | 'membership' | 'edit' | 'freeze' | 'assignW' | 'assignD' | 'coach'>('');
  const [workouts, setWorkouts] = useState<any[]>([]);
  const [diets, setDiets] = useState<any[]>([]);
  const [trainers, setTrainers] = useState<any[]>([]);
  const [plans, setPlans] = useState<any[]>([]);

  const load = useCallback(() => {
    setLoading(true);
    setError('');
    api(`/gym/members/${memberId}`, { tenant: slug })
      .then(setData)
      .catch((e) => setError(e.message || 'Could not load this member.'))
      .finally(() => setLoading(false));
  }, [slug, memberId]);

  useEffect(() => {
    load();
  }, [load]);

  useEffect(() => {
    api('/gym/workout-plans', { tenant: slug }).then((r) => setWorkouts(r.plans || [])).catch(() => {});
    api('/gym/diet-plans', { tenant: slug }).then((r) => setDiets(r.plans || [])).catch(() => {});
    api('/gym/trainers', { tenant: slug }).then((r) => setTrainers(r.trainers || [])).catch(() => {});
    api('/gym/membership-plans', { tenant: slug }).then((r) => setPlans((r.plans || []).filter((p: any) => p.is_active !== false))).catch(() => {});
  }, [slug]);

  const act = async (label: string, fn: () => Promise<any>, okMsg: string) => {
    setBusy(label);
    try {
      await fn();
      toast(okMsg);
      setModal('');
      await load();
    } catch (e: any) {
      toast(e.message || 'Action failed.', 'error');
    } finally {
      setBusy('');
    }
  };

  if (loading && !data) return <PageLoader label="Loading member profile…" />;
  if (error && !data) return <div><Link href={`/gym/${slug}/dashboard/members`} className="btn-outline btn-sm mb-4"><ArrowLeft size={14} /> Back to members</Link><ErrorState message={error} onRetry={load} /></div>;
  if (!data) return null;

  const m = data.member || {};
  const ms = data.memberships || [];
  const activeMs = ms.find((x: any) => x.status === 'active') || ms.find((x: any) => x.status === 'frozen') || ms[0];
  const latestM = (data.measurements || [])[0];
  const prevM = (data.measurements || [])[1];
  const weightChange = latestM && prevM ? Number(latestM.weight_kg) - Number(prevM.weight_kg) : null;
  const coaches = trainers.filter((t) => t.kind !== 'nutritionist');
  const nutritionists = trainers.filter((t) => t.kind === 'nutritionist');

  return (
    <div>
      <Link href={`/gym/${slug}/dashboard/members`} className="mb-4 inline-flex items-center gap-1.5 text-[13px] font-semibold text-slate-500 hover:text-slate-900"><ArrowLeft size={15} /> All members</Link>

      <div className="card overflow-hidden">
        <div className="h-2 w-full bg-[var(--gym-primary)]" />
        <div className="flex flex-col gap-5 p-5 sm:p-6 lg:flex-row lg:items-center lg:justify-between">
          <div className="flex items-start gap-4">
            <Avatar name={m.full_name} size={64} />
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-2">
                <h1 className="font-display text-[24px] font-extrabold tracking-tight text-slate-900 sm:text-[28px]">{m.full_name}</h1>
                <Badge tone={statusTone(m.membership_status) as any} dot>{titleCase(m.membership_status || 'no membership')}</Badge>
                {m.health_consent ? <Badge tone="green">Health consent ✓</Badge> : <Badge tone="amber">No health consent</Badge>}
              </div>
              <p className="mt-1.5 text-[13px] text-slate-500">{m.email}{m.phone ? ` · ${m.phone}` : ''}</p>
              <div className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-[12.5px] text-slate-600">
                <span>Goal: <strong className="font-semibold text-slate-800">{goalLabel(m.goal)}</strong></span>
                {m.plan_name && <span>Plan: <strong className="font-semibold text-slate-800">{m.plan_name}</strong></span>}
                {m.expiry_date && <span>Expires: <strong className="font-semibold text-slate-800">{formatDate(m.expiry_date)}</strong></span>}
              </div>
            </div>
          </div>
          <div className="flex flex-wrap gap-2">
            <Button variant="gym" loading={busy === 'checkin'} disabled={!!busy} onClick={() => act('checkin', () => api(`/gym/members/${memberId}/checkin`, { method: 'POST', tenant: slug, body: {} }), `${m.full_name.split(' ')[0]} checked in.`)} icon={<CalendarCheck size={15} />}>Check in</Button>
            <Button variant="outline" onClick={() => setModal('measure')} icon={<Ruler size={15} />}>Measurement</Button>
            <Button variant="outline" onClick={() => setModal('edit')} icon={<Edit3 size={15} />}>Edit</Button>
            <Button variant="outline" onClick={() => setModal('membership')} icon={<CalendarPlus size={15} />}>Membership</Button>
          </div>
        </div>
        <div className="flex gap-1 overflow-x-auto border-t border-slate-100 px-3 sm:px-5">
          {TABS.map((t) => (
            <button key={t.k} type="button" onClick={() => setTab(t.k)} className={cx('whitespace-nowrap border-b-2 px-3.5 py-3 text-[13px] font-semibold transition', tab === t.k ? 'border-[var(--gym-primary)] text-slate-900' : 'border-transparent text-slate-500 hover:text-slate-800')}>{t.l}</button>
          ))}
        </div>
      </div>

      <div className="mt-5">
        {tab === 'overview' && (
          <div className="grid gap-5 xl:grid-cols-3">
            <div className="space-y-5 xl:col-span-2">
              <div className="grid gap-4 sm:grid-cols-3">
                <StatCard label="Current weight" value={latestM ? `${latestM.weight_kg} kg` : '—'} hint={weightChange !== null ? `${weightChange > 0 ? '+' : ''}${weightChange.toFixed(1)} kg since last check` : 'No previous reading'} icon={<Activity size={19} />} tone="navy" />
                <StatCard label="Membership progress" value={`${Math.round(Number(m.progress || 0))}%`} hint={m.joining_date ? `Joined ${formatDate(m.joining_date)}` : ''} icon={<CheckCircle2 size={19} />} tone="green" />
                <StatCard label="Check-ins" value={(data.attendance || []).length} hint={m.last_checkin ? `Last: ${formatDate(m.last_checkin)}` : 'No check-ins yet'} icon={<CalendarCheck size={19} />} tone="blue" />
              </div>

              <Card title="Profile details">
                <div className="grid gap-x-6 gap-y-4 sm:grid-cols-2 lg:grid-cols-3">
                  {[
                    ['Date of birth', m.date_of_birth ? `${formatDate(m.date_of_birth)}` : '—'],
                    ['Gender', m.gender ? titleCase(m.gender) : '—'],
                    ['Height', m.height_cm ? `${m.height_cm} cm` : '—'],
                    ['Activity level', titleCase(m.activity_level || '—')],
                    ['Branch', m.branch_name || '—'],
                    ['Trainer', m.trainer_name || 'Unassigned'],
                    ['Nutritionist', m.nutritionist_name || 'Unassigned'],
                    ['Emergency contact', m.emergency_contact_name ? `${m.emergency_contact_name} · ${m.emergency_contact_phone || ''}` : '—'],
                    ['City', m.city || '—'],
                  ].map(([k, v]) => (
                    <div key={k as string}><p className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">{k}</p><p className="mt-1 text-[13.5px] font-medium text-slate-800">{v}</p></div>
                  ))}
                </div>
                {(m.medical_conditions || m.injuries) && (
                  <div className="mt-5 rounded-2xl border border-amber-100 bg-amber-50/70 p-4 text-[13px] text-amber-900">
                    <p className="font-bold">Medical notes</p>
                    {m.medical_conditions && <p className="mt-1 whitespace-pre-wrap">{m.medical_conditions}</p>}
                    {m.injuries && <p className="mt-1 whitespace-pre-wrap"><strong>Injuries:</strong> {m.injuries}</p>}
                  </div>
                )}
                {m.notes && <div className="mt-4 rounded-2xl bg-slate-50 p-4 text-[13px] text-slate-600"><p className="font-bold text-slate-800">Internal notes</p><p className="mt-1 whitespace-pre-wrap">{m.notes}</p></div>}
              </Card>

              <Card title="Goals" subtitle="Member's personal targets" padded={false}>
                {(data.goals || []).length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<CheckCircle2 size={19} />} title="No goals set" text="Goals added by the member appear here." /> : (
                  <div className="divide-y divide-slate-50">
                    {(data.goals || []).map((g: any) => {
                      const pct = Number(g.target_value) > 0 ? Math.min(100, (Number(g.current_value || 0) / Number(g.target_value)) * 100) : 0;
                      return (
                        <div key={g.id} className="px-5 py-4">
                          <div className="flex flex-wrap items-center justify-between gap-2">
                            <div><p className="text-[13.5px] font-bold text-slate-800">{g.title}</p><p className="text-[11.5px] text-slate-400">{g.target_date ? `Target date ${formatDate(g.target_date)}` : 'No deadline'} · {titleCase(g.status)}</p></div>
                            <span className="text-[12.5px] font-bold text-slate-700">{g.current_value ?? 0} / {g.target_value ?? '—'} {g.unit || ''}</span>
                          </div>
                          <Progress value={pct} className="mt-2" />
                        </div>
                      );
                    })}
                  </div>
                )}
              </Card>
            </div>

            <div className="space-y-5">
              <Card title="Assigned coaches" action={<Button variant="ghost" size="sm" onClick={() => setModal('coach')} icon={<Edit3 size={13} />}>Change</Button>}>
                <div className="space-y-4">
                  <div className="flex items-center gap-3">
                    <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[var(--gym-primary-soft)]"><Dumbbell size={18} /></span>
                    <div><p className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Trainer</p><p className="text-[13.5px] font-bold text-slate-800">{m.trainer_name || 'Unassigned'}</p></div>
                  </div>
                  <div className="flex items-center gap-3">
                    <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-emerald-50 text-emerald-700"><Salad size={18} /></span>
                    <div><p className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Nutritionist</p><p className="text-[13.5px] font-bold text-slate-800">{m.nutritionist_name || 'Unassigned'}</p></div>
                  </div>
                </div>
              </Card>

              <Card title="Latest measurement" subtitle={latestM ? formatDate(latestM.recorded_at) : ''}>
                {!latestM ? <EmptyState className="border-0 bg-transparent" icon={<Ruler size={19} />} title="No measurements yet" text="Record the first measurement to start tracking progress." action={<Button variant="outline" size="sm" onClick={() => setModal('measure')}>Record measurement</Button>} /> : (
                  <div className="space-y-3">
                    {[
                      ['Weight', latestM.weight_kg, 'kg', prevM?.weight_kg],
                      ['Body fat', latestM.body_fat_pct, '%', prevM?.body_fat_pct],
                      ['Muscle mass', latestM.muscle_mass_kg, 'kg', prevM?.muscle_mass_kg],
                      ['Waist', latestM.waist_cm, 'cm', prevM?.waist_cm],
                      ['Chest', latestM.chest_cm, 'cm', prevM?.chest_cm],
                      ['BMI', latestM.bmi, '', prevM?.bmi],
                    ].filter(([, v]) => v !== null && v !== undefined && v !== '').map(([label, v, unit, prev]) => {
                      const diff = prev !== null && prev !== undefined ? Number(v) - Number(prev) : null;
                      return (
                        <div key={label as string} className="flex items-center justify-between text-[13px]">
                          <span className="text-slate-500">{label}</span>
                          <span className="font-bold text-slate-900">{Number(v).toFixed(Number(v) % 1 === 0 ? 0 : 1)}{unit ? ` ${unit}` : ''}
                            {diff !== null && diff !== 0 && <span className={cx('ml-2 text-[11px] font-semibold', diff < 0 ? 'text-emerald-600' : 'text-amber-600')}>{diff > 0 ? '+' : ''}{diff.toFixed(1)}</span>}
                          </span>
                        </div>
                      );
                    })}
                    <Button variant="outline" size="sm" onClick={() => setModal('measure')} icon={<Plus size={14} />} className="mt-2 w-full">Add measurement</Button>
                  </div>
                )}
              </Card>

              <Card title="Recent assessments" subtitle="Fitness test results" padded={false}>
                {(data.assessments || []).length === 0 ? <p className="p-5 text-[13px] text-slate-400">No assessments recorded.</p> : (
                  <ul className="divide-y divide-slate-50">
                    {(data.assessments || []).slice(0, 3).map((a: any) => (
                      <li key={a.id} className="flex items-center justify-between px-5 py-3 text-[12.5px]">
                        <div><p className="font-semibold text-slate-800">Score {a.score ?? '—'} / 100</p><p className="text-[11.5px] text-slate-400">{formatDate(a.assessed_at)} · {a.pushups ?? 0} push-ups · {a.squats ?? 0} squats · plank {a.plank_seconds ?? 0}s</p></div>
                      </li>
                    ))}
                  </ul>
                )}
              </Card>
            </div>
          </div>
        )}

        {tab === 'training' && (
          <div className="grid gap-5 xl:grid-cols-2">
            <Card title="Assigned workout plans" subtitle="Plans this member follows" action={<Button variant="primary" size="sm" onClick={() => setModal('assignW')} icon={<Plus size={14} />}>Assign plan</Button>}>
              {(data.workout_plans || []).length === 0 ? <EmptyState className="border-0 bg-transparent" icon={<ClipboardList size={20} />} title="No workout plan assigned" text="Assign a plan so your member knows exactly what to train." /> : (
                <div className="space-y-3">
                  {(data.workout_plans || []).map((p: any) => (
                    <div key={p.assignment_id || p.plan_id} className="flex items-center justify-between gap-3 rounded-2xl border border-slate-200 p-4">
                      <div><p className="text-[13.5px] font-bold text-slate-900">{p.name}</p><p className="mt-0.5 text-[12px] text-slate-500">{goalLabel(p.goal)} · {p.difficulty ? titleCase(p.difficulty) : ''} · {p.days_per_week || '—'} days/week · {p.weeks || '—'} weeks</p><p className="mt-1 text-[11.5px] text-slate-400">Assigned {formatDate(p.assigned_at)} · {titleCase(p.status)}</p></div>
                      <Button variant="danger" size="sm" loading={busy === `unw-${p.plan_id}`} onClick={() => act(`unw-${p.plan_id}`, () => api(`/gym/members/${memberId}/workout-plans/${p.plan_id}/unassign`, { method: 'POST', tenant: slug, body: {} }), 'Workout plan unassigned.')}>Unassign</Button>
                    </div>
                  ))}
                </div>
              )}
            </Card>
            <Card title="Recent workout logs" subtitle="Completed sessions" padded={false}>
              {(data.workout_logs || []).length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<Dumbbell size={20} />} title="No workouts logged yet" text="Completed workouts from the member app will show here." /> : (
                <ul className="divide-y divide-slate-50">
                  {(data.workout_logs || []).slice(0, 10).map((l: any) => (
                    <li key={l.id} className="flex items-center justify-between gap-3 px-5 py-3">
                      <div><p className="text-[13px] font-semibold text-slate-800">{l.workout_name || 'Workout'}</p><p className="text-[11.5px] text-slate-400">{formatDateTime(l.completed_at || l.created_at)} · {l.duration_mins || 0} min · {l.calories_burned || 0} kcal</p></div>
                      {l.trainer_feedback && <Badge tone="green">Feedback given</Badge>}
                    </li>
                  ))}
                </ul>
              )}
            </Card>
          </div>
        )}

        {tab === 'nutrition' && (
          <div className="grid gap-5 xl:grid-cols-2">
            <Card title="Assigned diet plans" action={<Button variant="primary" size="sm" onClick={() => setModal('assignD')} icon={<Plus size={14} />}>Assign plan</Button>}>
              {(data.diet_plans || []).length === 0 ? <EmptyState className="border-0 bg-transparent" icon={<Salad size={20} />} title="No diet plan assigned" text="Assign a nutrition plan tailored to your member's goal." /> : (
                <div className="space-y-3">
                  {(data.diet_plans || []).map((p: any) => (
                    <div key={p.assignment_id || p.plan_id} className="flex items-center justify-between gap-3 rounded-2xl border border-slate-200 p-4">
                      <div><p className="text-[13.5px] font-bold text-slate-900">{p.name}</p><p className="mt-0.5 text-[12px] text-slate-500">{goalLabel(p.goal)} · {p.target_calories} kcal · {p.target_protein_g}g protein</p><p className="mt-1 text-[11.5px] text-slate-400">Assigned {formatDate(p.assigned_at)} · {titleCase(p.status)}</p></div>
                      <Button variant="danger" size="sm" loading={busy === `und-${p.plan_id}`} onClick={() => act(`und-${p.plan_id}`, () => api(`/gym/members/${memberId}/diet-plans/${p.plan_id}/unassign`, { method: 'POST', tenant: slug, body: {} }), 'Diet plan unassigned.')}>Unassign</Button>
                    </div>
                  ))}
                </div>
              )}
            </Card>
            <Card title="Recent nutrition logs" subtitle="Meals logged by the member" padded={false}>
              {(data.nutrition_logs || []).length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<Salad size={20} />} title="No meals logged yet" text="Meals logged from the member app will show here." /> : (
                <ul className="divide-y divide-slate-50">
                  {(data.nutrition_logs || []).slice(0, 12).map((l: any) => (
                    <li key={l.id} className="flex items-center justify-between gap-3 px-5 py-3">
                      <div><p className="text-[13px] font-semibold text-slate-800">{l.food_name}</p><p className="text-[11.5px] text-slate-400">{formatDate(l.log_date)} · {titleCase(l.meal_type)}</p></div>
                      <span className="text-[12.5px] font-bold text-slate-700">{l.calories} kcal</span>
                    </li>
                  ))}
                </ul>
              )}
            </Card>
          </div>
        )}

        {tab === 'billing' && (
          <div className="grid gap-5 xl:grid-cols-2">
            <Card title="Membership history" subtitle="All memberships for this member" action={<Button variant="primary" size="sm" onClick={() => setModal('membership')} icon={<Plus size={14} />}>Add membership</Button>} padded={false}>
              {ms.length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<CreditCard size={20} />} title="No memberships yet" text="Add a membership plan for this member." /> : (
                <div className="divide-y divide-slate-50">
                  {ms.map((x: any) => (
                    <div key={x.id} className="px-5 py-4">
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        <p className="text-[13.5px] font-bold text-slate-900">{x.plan_name}</p>
                        <Badge tone={statusTone(x.status) as any}>{titleCase(x.status)}</Badge>
                      </div>
                      <p className="mt-1 text-[12px] text-slate-500">{formatDate(x.start_date)} → {formatDate(x.end_date)} · {inr(x.total)} ({inr(x.amount_paid)} paid)</p>
                      {x.status === 'frozen' && <p className="mt-1 text-[12px] font-medium text-blue-600">Frozen {formatDate(x.freeze_start)} – {formatDate(x.freeze_end)}</p>}
                      {(x.status === 'active' || x.status === 'pending') && (
                        <div className="mt-2.5 flex flex-wrap gap-2">
                          {x.status === 'active' && <Button variant="outline" size="sm" onClick={() => setModal('freeze')} icon={<Snowflake size={13} />}>Freeze</Button>}
                          <Button variant="danger" size="sm" loading={busy === `cancel-${x.id}`} onClick={() => { if (window.confirm('Cancel this membership? This cannot be undone.')) act(`cancel-${x.id}`, () => api(`/gym/members/${memberId}/memberships/${x.id}/cancel`, { method: 'POST', tenant: slug, body: {} }), 'Membership cancelled.'); }} icon={<XCircle size={13} />}>Cancel</Button>
                        </div>
                      )}
                    </div>
                  ))}
                </div>
              )}
            </Card>
            <Card title="Invoices" subtitle="Billing history" padded={false}>
              {(data.invoices || []).length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<IndianRupee size={20} />} title="No invoices yet" text="Invoices will appear when memberships are created." /> : (
                <ul className="divide-y divide-slate-50">
                  {(data.invoices || []).map((inv: any) => (
                    <li key={inv.id} className="flex items-center justify-between gap-3 px-5 py-3.5">
                      <div className="min-w-0">
                        <p className="truncate text-[13px] font-semibold text-slate-800">{inv.description}</p>
                        <p className="text-[11.5px] text-slate-400"><span className="font-mono">{inv.number}</span> · issued {formatDate(inv.issued_at)}{inv.paid_at ? ` · paid ${formatDate(inv.paid_at)}` : ''}</p>
                      </div>
                      <div className="flex shrink-0 items-center gap-2.5">
                        <Badge tone={statusTone(inv.status) as any}>{inv.status}</Badge>
                        <span className="text-[13px] font-extrabold text-slate-900">{inr(inv.total)}</span>
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </Card>
          </div>
        )}

        {tab === 'attendance' && (
          <Card title="Attendance history" subtitle="Recent gym check-ins" padded={false}>
            {(data.attendance || []).length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<CalendarCheck size={20} />} title="No check-ins yet" text="Use the Check in button above when this member visits." /> : (
              <div className="overflow-x-auto">
                <table className="w-full text-left text-[13px]">
                  <thead className="border-b border-slate-100 bg-slate-50/60 text-[11px] uppercase tracking-wide text-slate-400">
                    <tr><th className="px-5 py-3 font-semibold">Date & time</th><th className="px-3 py-3 font-semibold">Branch</th><th className="px-3 py-3 font-semibold">Method</th><th className="px-5 py-3 font-semibold">Notes</th></tr>
                  </thead>
                  <tbody className="divide-y divide-slate-50">
                    {(data.attendance || []).map((a: any) => (
                      <tr key={a.id}>
                        <td className="px-5 py-3 font-medium text-slate-800">{formatDateTime(a.check_in_at)}</td>
                        <td className="px-3 py-3 text-slate-600">{a.branch_name || '—'}</td>
                        <td className="px-3 py-3"><Badge tone="slate">{titleCase(a.method || 'manual')}</Badge></td>
                        <td className="px-5 py-3 text-slate-500">{a.notes || '—'}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </Card>
        )}
      </div>

      {/* Measurement modal */}
      <MeasurementModal open={modal === 'measure'} onClose={() => setModal('')} slug={slug} memberId={memberId} onSaved={() => { toast('Measurement recorded.'); setModal(''); load(); }} />
      {/* Membership modal */}
      <AddMembershipModal open={modal === 'membership'} onClose={() => setModal('')} slug={slug} memberId={memberId} plans={plans} onSaved={() => { toast('Membership added.'); setModal(''); load(); }} />
      {/* Edit modal */}
      {modal === 'edit' && <EditMemberModal member={m} slug={slug} memberId={memberId} onClose={() => setModal('')} onSaved={() => { toast('Member profile updated.'); setModal(''); load(); }} />}
      {/* Freeze modal */}
      {modal === 'freeze' && activeMs && <FreezeModal membership={activeMs} slug={slug} memberId={memberId} onClose={() => setModal('')} onSaved={() => { toast('Membership frozen.'); setModal(''); load(); }} />}

      {/* Assign workout modal */}
      <Modal open={modal === 'assignW'} onClose={() => setModal('')} title="Assign a workout plan" subtitle={`Choose a plan for ${m.full_name}.`} size="md">
        <div className="space-y-2.5">
          {workouts.length === 0 && <p className="text-sm text-slate-500">No workout plans yet. Create one in the Workouts section.</p>}
          {workouts.map((p) => (
            <button key={p.id} type="button" disabled={!!busy} onClick={() => act(`aw-${p.id}`, () => api(`/gym/members/${memberId}/workout-plans/${p.id}/assign`, { method: 'POST', tenant: slug, body: {} }), 'Workout plan assigned.')} className="flex w-full items-center justify-between gap-3 rounded-2xl border border-slate-200 p-4 text-left transition hover:border-slate-400 hover:bg-slate-50">
              <span><span className="block text-[13.5px] font-bold text-slate-900">{p.name}</span><span className="block text-[12px] text-slate-500">{goalLabel(p.goal)} · {p.difficulty ? titleCase(p.difficulty) : ''} · {p.days_count ?? p.days_per_week ?? '—'} days · {p.assigned_count ?? 0} assigned</span></span>
              <Plus size={17} className="shrink-0 text-slate-400" />
            </button>
          ))}
        </div>
      </Modal>

      {/* Assign diet modal */}
      <Modal open={modal === 'assignD'} onClose={() => setModal('')} title="Assign a diet plan" subtitle={`Choose a nutrition plan for ${m.full_name}.`} size="md">
        <div className="space-y-2.5">
          {diets.length === 0 && <p className="text-sm text-slate-500">No diet plans yet. Create one in the Nutrition section.</p>}
          {diets.map((p) => (
            <button key={p.id} type="button" disabled={!!busy} onClick={() => act(`ad-${p.id}`, () => api(`/gym/members/${memberId}/diet-plans/${p.id}/assign`, { method: 'POST', tenant: slug, body: {} }), 'Diet plan assigned.')} className="flex w-full items-center justify-between gap-3 rounded-2xl border border-slate-200 p-4 text-left transition hover:border-slate-400 hover:bg-slate-50">
              <span><span className="block text-[13.5px] font-bold text-slate-900">{p.name}</span><span className="block text-[12px] text-slate-500">{goalLabel(p.goal)} · {p.target_calories} kcal · {p.meals_count ?? 0} meals</span></span>
              <Plus size={17} className="shrink-0 text-slate-400" />
            </button>
          ))}
        </div>
      </Modal>

      {/* Coach assign modal */}
      {modal === 'coach' && <CoachModal slug={slug} memberId={memberId} member={m} coaches={coaches} nutritionists={nutritionists} onClose={() => setModal('')} onSaved={() => { toast('Coach assignment updated.'); setModal(''); load(); }} />}
    </div>
  );
}

function MeasurementModal({ open, onClose, slug, memberId, onSaved }: { open: boolean; onClose: () => void; slug: string; memberId: string; onSaved: () => void }) {
  const [f, setF] = useState<any>({ weight_kg: '', height_cm: '', body_fat_pct: '', muscle_mass_kg: '', waist_cm: '', chest_cm: '', hip_cm: '', arm_cm: '', thigh_cm: '', notes: '' });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const set = (k: string, v: any) => setF((c: any) => ({ ...c, [k]: v }));
  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true); setError('');
    try {
      const body: any = { notes: f.notes };
      ['weight_kg', 'height_cm', 'body_fat_pct', 'muscle_mass_kg', 'waist_cm', 'chest_cm', 'hip_cm', 'arm_cm', 'thigh_cm'].forEach((k) => { if (f[k] !== '' && f[k] !== null) body[k] = Number(f[k]); });
      await api(`/gym/members/${memberId}/measurements`, { method: 'POST', tenant: slug, body });
      onSaved();
    } catch (err: any) { setError(err.message || 'Could not save measurement.'); } finally { setBusy(false); }
  };
  return (
    <Modal open={open} onClose={onClose} title="Record measurement" subtitle="Add today's body measurements for this member." size="md"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="meas-form" loading={busy}>Save measurement</Button></>}>
      <form id="meas-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3">
          {[
            ['weight_kg', 'Weight (kg)'], ['height_cm', 'Height (cm)'], ['body_fat_pct', 'Body fat (%)'],
            ['muscle_mass_kg', 'Muscle mass (kg)'], ['waist_cm', 'Waist (cm)'], ['chest_cm', 'Chest (cm)'],
            ['hip_cm', 'Hip (cm)'], ['arm_cm', 'Arm (cm)'], ['thigh_cm', 'Thigh (cm)'],
          ].map(([k, label]) => (
            <Field key={k} label={label}><Input type="number" step="0.1" value={f[k]} onChange={(e) => set(k, e.target.value)} placeholder="—" /></Field>
          ))}
        </div>
        <Field label="Notes"><Textarea value={f.notes} onChange={(e) => set('notes', e.target.value)} rows={2} placeholder="Optional notes" /></Field>
      </form>
    </Modal>
  );
}

function AddMembershipModal({ open, onClose, slug, memberId, plans, onSaved }: { open: boolean; onClose: () => void; slug: string; memberId: string; plans: any[]; onSaved: () => void }) {
  const [f, setF] = useState<any>({ plan_id: plans[0]?.id || '', start_date: todayISO(), offer_code: '', record_payment: true, payment_method: 'cash', notes: '' });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const set = (k: string, v: any) => setF((c: any) => ({ ...c, [k]: v }));
  useEffect(() => { if (open) { setError(''); setF((c: any) => ({ ...c, plan_id: c.plan_id || plans[0]?.id || '', start_date: todayISO() })); } }, [open, plans]);
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      await api(`/gym/members/${memberId}/memberships`, { method: 'POST', tenant: slug, body: { ...f, plan_id: f.plan_id, start_date: f.start_date, offer_code: f.offer_code || '', record_payment: f.record_payment, payment_method: f.payment_method, notes: f.notes } });
      onSaved();
    } catch (err: any) { setError(err.message || 'Could not add membership.'); } finally { setBusy(false); }
  };
  const plan = plans.find((p) => p.id === f.plan_id);
  return (
    <Modal open={open} onClose={onClose} title="Add membership" subtitle="New or renewed membership for this member." size="md"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="ms-form" loading={busy}>Add membership</Button></>}>
      <form id="ms-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <Field label="Plan" required>
          <Select value={f.plan_id} onChange={(e) => set('plan_id', e.target.value)} required>
            {plans.length === 0 && <option value="">No active plans available</option>}
            {plans.map((p) => <option key={p.id} value={p.id}>{p.name} · {inr(p.price)} · {p.duration_months} months</option>)}
          </Select>
        </Field>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Start date" required><Input type="date" value={f.start_date} onChange={(e) => set('start_date', e.target.value)} required /></Field>
          <Field label="Offer code"><Input value={f.offer_code} onChange={(e) => set('offer_code', e.target.value.toUpperCase())} placeholder="Optional" /></Field>
        </div>
        {plan && <div className="rounded-xl bg-slate-50 px-4 py-3 text-[13px] text-slate-600">Plan price <strong className="text-slate-900">{inr(plan.price)}</strong> for {plan.duration_months} month{plan.duration_months === 1 ? '' : 's'}.</div>}
        <label className="flex items-start gap-3 rounded-xl border border-slate-200 p-3.5 text-[13px]">
          <input type="checkbox" checked={f.record_payment} onChange={(e) => set('record_payment', e.target.checked)} className="mt-0.5 h-4 w-4 accent-slate-900" />
          <span><span className="block font-semibold text-slate-800">Payment received now</span><span className="block text-[12px] text-slate-500">Activates the membership immediately and marks the invoice paid.</span></span>
        </label>
        {f.record_payment && (
          <Field label="Payment method">
            <Select value={f.payment_method} onChange={(e) => set('payment_method', e.target.value)}><option value="cash">Cash</option><option value="upi">UPI</option><option value="card">Card</option><option value="netbanking">Netbanking</option></Select>
          </Field>
        )}
        <Field label="Notes"><Input value={f.notes} onChange={(e) => set('notes', e.target.value)} placeholder="Optional" /></Field>
      </form>
    </Modal>
  );
}

function EditMemberModal({ member, slug, memberId, onClose, onSaved }: { member: any; slug: string; memberId: string; onClose: () => void; onSaved: () => void }) {
  const [f, setF] = useState<any>({
    full_name: member.full_name || '', phone: member.phone || '', date_of_birth: member.date_of_birth ? String(member.date_of_birth).slice(0, 10) : '',
    gender: member.gender || '', height_cm: member.height_cm ?? '', goal: member.goal || 'general_fitness', activity_level: member.activity_level || 'moderate',
    medical_conditions: member.medical_conditions || '', injuries: member.injuries || '', emergency_contact_name: member.emergency_contact_name || '',
    emergency_contact_phone: member.emergency_contact_phone || '', address: member.address || '', city: member.city || '', notes: member.notes || '', status: member.status || 'active',
  });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const set = (k: string, v: any) => setF((c: any) => ({ ...c, [k]: v }));
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      const body: any = { ...f };
      if (body.height_cm === '' || body.height_cm === null) delete body.height_cm; else body.height_cm = Number(body.height_cm);
      if (!body.date_of_birth) delete body.date_of_birth;
      await api(`/gym/members/${memberId}`, { method: 'PATCH', tenant: slug, body });
      onSaved();
    } catch (err: any) { setError(err.message || 'Could not update member.'); } finally { setBusy(false); }
  };
  return (
    <Modal open onClose={onClose} title="Edit member profile" subtitle={`Update ${member.full_name}'s details.`} size="lg"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="edit-mem-form" loading={busy}>Save changes</Button></>}>
      <form id="edit-mem-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Full name" required><Input value={f.full_name} onChange={(e) => set('full_name', e.target.value)} required /></Field>
          <Field label="Phone"><Input value={f.phone} onChange={(e) => set('phone', e.target.value)} /></Field>
          <Field label="Date of birth"><Input type="date" value={f.date_of_birth} onChange={(e) => set('date_of_birth', e.target.value)} /></Field>
          <Field label="Gender"><Select value={f.gender} onChange={(e) => set('gender', e.target.value)}><option value="">Not set</option><option value="male">Male</option><option value="female">Female</option><option value="other">Other</option><option value="prefer_not_to_say">Prefer not to say</option></Select></Field>
          <Field label="Height (cm)"><Input type="number" step="0.1" value={f.height_cm} onChange={(e) => set('height_cm', e.target.value)} /></Field>
          <Field label="Goal"><Select value={f.goal} onChange={(e) => set('goal', e.target.value)}><option value="fat_loss">Lose fat</option><option value="weight_loss">Lose weight</option><option value="muscle_gain">Build muscle</option><option value="strength">Strength</option><option value="endurance">Endurance</option><option value="general_fitness">General fitness</option></Select></Field>
          <Field label="Activity level"><Select value={f.activity_level} onChange={(e) => set('activity_level', e.target.value)}><option value="light">Light</option><option value="moderate">Moderate</option><option value="active">Active</option><option value="very_active">Very active</option></Select></Field>
          <Field label="Member status"><Select value={f.status} onChange={(e) => set('status', e.target.value)}><option value="active">Active</option><option value="inactive">Inactive</option></Select></Field>
          <Field label="Emergency contact name"><Input value={f.emergency_contact_name} onChange={(e) => set('emergency_contact_name', e.target.value)} /></Field>
          <Field label="Emergency contact phone"><Input value={f.emergency_contact_phone} onChange={(e) => set('emergency_contact_phone', e.target.value)} /></Field>
          <Field label="City"><Input value={f.city} onChange={(e) => set('city', e.target.value)} /></Field>
          <Field label="Address"><Input value={f.address} onChange={(e) => set('address', e.target.value)} /></Field>
          <Field label="Medical conditions" className="sm:col-span-2"><Textarea value={f.medical_conditions} onChange={(e) => set('medical_conditions', e.target.value)} rows={2} /></Field>
          <Field label="Injuries" className="sm:col-span-2"><Textarea value={f.injuries} onChange={(e) => set('injuries', e.target.value)} rows={2} /></Field>
          <Field label="Internal notes" className="sm:col-span-2"><Textarea value={f.notes} onChange={(e) => set('notes', e.target.value)} rows={2} /></Field>
        </div>
      </form>
    </Modal>
  );
}

function FreezeModal({ membership, slug, memberId, onClose, onSaved }: { membership: any; slug: string; memberId: string; onClose: () => void; onSaved: () => void }) {
  const [f, setF] = useState<any>({ start_date: todayISO(), end_date: todayISO(7), reason: '' });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      await api(`/gym/members/${memberId}/memberships/${membership.id}/freeze`, { method: 'POST', tenant: slug, body: f });
      onSaved();
    } catch (err: any) { setError(err.message || 'Could not freeze membership.'); } finally { setBusy(false); }
  };
  return (
    <Modal open onClose={onClose} title="Freeze membership" subtitle={`Pause ${membership.plan_name} temporarily.`} size="sm"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="freeze-form" loading={busy}>Freeze membership</Button></>}>
      <form id="freeze-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <div className="grid grid-cols-2 gap-3">
          <Field label="From" required><Input type="date" value={f.start_date} onChange={(e) => setF({ ...f, start_date: e.target.value })} required /></Field>
          <Field label="Until" required><Input type="date" value={f.end_date} min={f.start_date} onChange={(e) => setF({ ...f, end_date: e.target.value })} required /></Field>
        </div>
        <Field label="Reason"><Input value={f.reason} onChange={(e) => setF({ ...f, reason: e.target.value })} placeholder="e.g. Travel, medical" /></Field>
      </form>
    </Modal>
  );
}

function CoachModal({ slug, memberId, member, coaches, nutritionists, onClose, onSaved }: { slug: string; memberId: string; member: any; coaches: any[]; nutritionists: any[]; onClose: () => void; onSaved: () => void }) {
  const [trainerId, setTrainerId] = useState(member.trainer_id || '');
  const [nutritionistId, setNutritionistId] = useState(member.nutritionist_id || '');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      await api(`/gym/members/${memberId}/trainer`, { method: 'PATCH', tenant: slug, body: { trainer_id: trainerId || null, nutritionist_id: nutritionistId || null } });
      onSaved();
    } catch (err: any) { setError(err.message || 'Could not update coaches.'); } finally { setBusy(false); }
  };
  return (
    <Modal open onClose={onClose} title="Assign coaches" subtitle="Choose who guides this member's training and nutrition." size="sm"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="coach-form" loading={busy}>Save</Button></>}>
      <form id="coach-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <Field label="Trainer">
          <Select value={trainerId} onChange={(e) => setTrainerId(e.target.value)}>
            <option value="">Unassigned</option>
            {coaches.map((t) => <option key={t.id} value={t.id}>{t.full_name}</option>)}
          </Select>
        </Field>
        <Field label="Nutritionist">
          <Select value={nutritionistId} onChange={(e) => setNutritionistId(e.target.value)}>
            <option value="">Unassigned</option>
            {nutritionists.map((t) => <option key={t.id} value={t.id}>{t.full_name}</option>)}
          </Select>
        </Field>
      </form>
    </Modal>
  );
}
