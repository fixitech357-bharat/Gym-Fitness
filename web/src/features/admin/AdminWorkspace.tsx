'use client';

import { useCallback, useEffect, useMemo, useState } from 'react';
import Link from 'next/link';
import { useParams, useRouter } from 'next/navigation';
import {
  Activity,
  Apple,
  BarChart3,
  Building2,
  CreditCard,
  FileClock,
  IndianRupee,
  LayoutDashboard,
  Megaphone,
  Play,
  RefreshCw,
  Settings,
  ShieldCheck,
  Users,
} from 'lucide-react';
import { AppShell, type NavItem } from '@/components/Shell';
import { DonutChart, TrendChart } from '@/components/charts';
import { Avatar, Badge, Button, Card, EmptyState, ErrorState, Field, Input, Modal, PageHeader, PageLoader, Select, StatCard, Textarea } from '@/components/ui';
import { useToast } from '@/components/Toast';
import { api, logoutRequest } from '@/lib/api';
import { cx, formatDate, formatDateTime, inr, mrrOf, statusTone, titleCase } from '@/lib/format';
import { AdminFoodLibrary } from '@/features/library/FoodLibrary';

const KEYS = ['overview', 'tenants', 'users', 'subscriptions', 'plans', 'analytics', 'food-library', 'audit', 'settings'] as const;
type Key = (typeof KEYS)[number];

export default function AdminWorkspace() {
  const params = useParams<{ section?: string[] }>();
  const router = useRouter();
  const raw = params?.section?.[0] || 'overview';
  const section: Key = (KEYS as readonly string[]).includes(raw) ? (raw as Key) : 'overview';
  const [me, setMe] = useState<any>(null);

  useEffect(() => {
    api('/auth/me')
      .then((m) => {
        if (!(m.platform_roles || []).length) {
          router.replace((m.primary_redirect as string) || '/app');
          return;
        }
        setMe(m);
      })
      .catch(() => router.replace('/login'));
  }, [router]);

  const onLogout = async () => {
    try { await logoutRequest(); } catch { /* ignore */ }
    router.push('/login');
  };

  const base = '/admin';
  const nav: NavItem[] = useMemo(
    () => [
      { key: 'overview', label: 'Overview', href: base, icon: LayoutDashboard, mobile: true },
      { key: 'tenants', label: 'Gyms', href: `${base}/tenants`, icon: Building2, mobile: true },
      { key: 'users', label: 'Users', href: `${base}/users`, icon: Users, mobile: true },
      { key: 'subscriptions', label: 'Subscriptions', href: `${base}/subscriptions`, icon: CreditCard, mobile: true },
      { key: 'plans', label: 'Plans', href: `${base}/plans`, icon: IndianRupee },
      { key: 'analytics', label: 'Analytics', href: `${base}/analytics`, icon: BarChart3 },
      { key: 'food-library', label: 'Food library', href: `${base}/food-library`, icon: Apple },
      { key: 'audit', label: 'Audit logs', href: `${base}/audit`, icon: FileClock },
      { key: 'settings', label: 'Platform settings', href: `${base}/settings`, icon: Settings, mobile: true },
    ],
    [base],
  );

  if (!me) return <div className="min-h-screen bg-[#F4F6F4]"><PageLoader label="Opening the admin console…" /></div>;
  const roleName = (me.platform_roles || [])[0]?.name || (me.platform_roles || [])[0] || 'Admin';

  return (
    <AppShell
      nav={nav}
      active={section}
      theme="admin"
      brand={{ name: 'JourneyFitDaily', sub: 'Platform control centre', href: base }}
      user={{ name: me.user?.full_name || 'Admin', email: me.user?.email || '', role: String(roleName).replace(/_/g, ' ') }}
      onLogout={onLogout}
      headerNote="Platform control centre"
    >
      {section === 'overview' && <AdminOverview />}
      {section === 'tenants' && <AdminTenants />}
      {section === 'users' && <AdminUsers />}
      {section === 'subscriptions' && <AdminSubscriptions />}
      {section === 'plans' && <AdminPlans />}
      {section === 'analytics' && <AdminAnalytics />}
      {section === 'food-library' && <AdminFoodLibrary />}
      {section === 'audit' && <AdminAudit />}
      {section === 'settings' && <AdminSettings />}
    </AppShell>
  );
}

function useAdminGet<T = any>(path: string) {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);
  const load = useCallback(() => {
    setLoading(true);
    setError('');
    api(path)
      .then((r) => setData(r))
      .catch((e) => setError(e.message || 'Could not load this data.'))
      .finally(() => setLoading(false));
  }, [path]);
  useEffect(() => { load(); }, [load]);
  return { data, error, loading, load, setData };
}

/* ==================== Overview ==================== */

function AdminOverview() {
  const { data, error, loading, load } = useAdminGet('/admin/overview');
  if (loading && !data) return <PageLoader label="Loading platform overview…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  if (!data) return null;
  const m = data.metrics || {};
  const monthly: any[] = data.monthly || [];
  const tenants: any[] = data.recent_tenants || [];
  const failed: any[] = data.failed_payments || [];
  const health = data.system_health || {};
  const revByProduct = Object.entries(data.revenue_by_product || {}).map(([name, value]) => ({ name: titleCase(name), value: Number(value) }));

  return (
    <div>
      <PageHeader eyebrow="Super admin" title="Platform overview" subtitle="Live view of all gyms, users and revenue across JourneyFitDaily."
        actions={<Button variant="outline" onClick={load} icon={<RefreshCw size={15} className={loading ? 'animate-spin' : ''} />}>Refresh</Button>} />
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Gym tenants" value={Number(m.active_tenants || 0)} hint={`${m.pending_tenants || 0} pending approval`} icon={<Building2 size={19} />} tone="navy" />
        <StatCard label="Monthly recurring revenue" value={inr(m.mrr, true)} hint={`ARR ${inr(m.arr, true)}`} icon={<IndianRupee size={19} />} tone="green" />
        <StatCard label="Active users" value={Number(m.active_users || 0).toLocaleString('en-IN')} hint={`${m.new_users_this_month || 0} new this month`} icon={<Users size={19} />} tone="blue" />
        <StatCard label="Outstanding" value={inr(m.outstanding_amount, true)} hint={`${m.outstanding_count || 0} invoices · ${m.failed_payments_30d || 0} failed payments`} icon={<CreditCard size={19} />} tone="amber" />
      </div>

      <div className="mt-5 grid gap-5 xl:grid-cols-[1.5fr_1fr]">
        <Card title="Revenue trend" subtitle="Platform revenue across all products">
          <TrendChart data={monthly} xKey="month" series={[{ key: 'revenue', label: 'Revenue', color: '#6FCF3F' }]} money height={250} />
        </Card>
        <Card title="Revenue by product" subtitle="Last 30 days">
          <DonutChart data={revByProduct} centerLabel="total" height={215} />
          <div className="mt-3 space-y-1.5">
            {revByProduct.map((p, i) => (
              <div key={p.name} className="flex items-center justify-between text-[12.5px]">
                <span className="flex items-center gap-2 text-slate-600"><span className="h-2 w-2 rounded-full" style={{ background: ['#6FCF3F', '#0B1220', '#F97316', '#3B82F6', '#A855F7'][i % 5] }} /> {p.name}</span>
                <span className="font-semibold text-slate-800">{inr(p.value)}</span>
              </div>
            ))}
          </div>
        </Card>
      </div>

      <div className="mt-5 grid gap-5 xl:grid-cols-3">
        <Card title="Recent gyms" subtitle="Newest tenants on the platform" padded={false} action={<Link href="/admin/tenants" className="text-xs font-bold text-slate-500 hover:text-slate-900">All gyms</Link>}>
          {tenants.length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<Building2 size={19} />} title="No gyms yet" /> : (
            <ul className="divide-y divide-slate-50">
              {tenants.slice(0, 6).map((t: any) => (
                <li key={t.id} className="flex items-center justify-between gap-3 px-5 py-3">
                  <div className="flex min-w-0 items-center gap-3">
                    <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-slate-900 text-[12px] font-extrabold text-lime-400">{(t.name || '?').slice(0, 1)}</span>
                    <span className="min-w-0"><span className="block truncate text-[13px] font-bold text-slate-900">{t.name}</span><span className="block truncate text-[11.5px] text-slate-400">{t.city || t.slug} · joined {formatDate(t.created_at)}</span></span>
                  </div>
                  <Badge tone={statusTone(t.status) as any} dot>{t.status}</Badge>
                </li>
              ))}
            </ul>
          )}
        </Card>
        <Card title="Failed payments" subtitle="Needs attention" padded={false}>
          {failed.length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<CreditCard size={19} />} title="No failed payments" text="All recent payments succeeded." /> : (
            <ul className="divide-y divide-slate-50">
              {failed.slice(0, 6).map((f: any) => (
                <li key={f.id} className="px-5 py-3">
                  <div className="flex items-center justify-between gap-3"><p className="truncate text-[13px] font-semibold text-slate-800">{f.payer || f.tenant_name || 'Customer'}</p><span className="shrink-0 text-[13px] font-extrabold text-red-600">{inr(f.amount)}</span></div>
                  <p className="mt-0.5 text-[11.5px] text-slate-400">{f.description || f.invoice_number} · {f.provider || 'payment'} · {f.reason || 'failed'}</p>
                </li>
              ))}
            </ul>
          )}
        </Card>
        <Card title="System health">
          <div className="space-y-3 text-[13px]">
            {Object.entries(health).map(([k, v]) => (
              <div key={k} className="flex items-center justify-between gap-3 border-b border-slate-50 pb-2.5 last:border-0 last:pb-0">
                <span className="text-slate-500">{titleCase(k)}</span>
                <span className="max-w-[60%] truncate font-semibold text-slate-800">{typeof v === 'object' ? JSON.stringify(v) : String(v)}</span>
              </div>
            ))}
            <div className="flex items-center justify-between gap-3"><span className="text-slate-500">Subscriptions</span><span className="font-semibold text-slate-800">{m.active_subscriptions || 0} active · {m.gym_subscriptions || 0} gym · {m.individual_subscriptions || 0} individual</span></div>
          </div>
        </Card>
      </div>
      <div className="mt-5 grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Gym memberships revenue" value={inr(m.revenue_memberships, true)} hint="Membership payments processed" icon={<IndianRupee size={19} />} tone="slate" />
        <StatCard label="Individual subscriptions" value={inr(m.revenue_individual, true)} hint="D2C premium revenue" icon={<Activity size={19} />} tone="green" />
        <StatCard label="Failed amount (30d)" value={inr(m.failed_amount_30d, true)} hint={`${m.failed_payments_30d || 0} failed payments`} icon={<CreditCard size={19} />} tone="red" />
        <StatCard label="Active products" value={m.active_products ?? '—'} hint="Live subscription products" icon={<ShieldCheck size={18} />} tone="navy" />
      </div>
    </div>
  );
}

/* ==================== Tenants ==================== */

function AdminTenants() {
  const { toast } = useToast();
  const { data, error, loading, load } = useAdminGet('/admin/tenants');
  const [busy, setBusy] = useState('');
  const [q, setQ] = useState('');
  const [filter, setFilter] = useState('all');

  const setStatus = async (t: any, status: string) => {
    const label = status === 'active' ? 'Approve' : status === 'suspended' ? 'Suspend' : 'Reactivate';
    if (!window.confirm(`${label} ${t.name}?`)) return;
    setBusy(t.id);
    try {
      await api(`/admin/tenants/${t.id}/status`, { method: 'PATCH', body: { status, reason: `Set by platform admin (${label.toLowerCase()})` } });
      toast(`${t.name} is now ${status}.`);
      load();
    } catch (e: any) { toast(e.message || 'Could not update gym status.', 'error'); } finally { setBusy(''); }
  };

  if (loading && !data) return <PageLoader label="Loading gyms…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  const all: any[] = data?.tenants || [];
  const list = all.filter((t) => (filter === 'all' || t.status === filter) && `${t.name} ${t.slug} ${t.email} ${t.city}`.toLowerCase().includes(q.toLowerCase()));

  return (
    <div>
      <PageHeader title="Gyms" subtitle={`${all.length} gym tenants on the platform. Approve pending gyms and manage access.`}
        actions={<Button variant="outline" onClick={load} icon={<RefreshCw size={15} className={loading ? 'animate-spin' : ''} />}>Refresh</Button>} />
      <div className="grid gap-4 sm:grid-cols-4">
        <StatCard label="Total gyms" value={all.length} icon={<Building2 size={19} />} tone="navy" />
        <StatCard label="Active" value={all.filter((t) => t.status === 'active').length} icon={<ShieldCheck size={19} />} tone="green" />
        <StatCard label="Pending approval" value={all.filter((t) => t.status === 'pending').length} icon={<FileClock size={19} />} tone="amber" />
        <StatCard label="Suspended" value={all.filter((t) => t.status === 'suspended').length} icon={<CreditCard size={19} />} tone="red" />
      </div>
      <Card className="mt-5" padded={false}>
        <div className="flex flex-col gap-3 border-b border-slate-100 p-4 sm:flex-row sm:items-center sm:justify-between sm:px-5">
          <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Search gym, city, email…" className="input sm:max-w-xs" />
          <div className="flex flex-wrap gap-1.5">
            {['all', 'active', 'pending', 'suspended', 'inactive'].map((f) => (
              <button key={f} type="button" onClick={() => setFilter(f)} className={cx('rounded-lg px-3 py-1.5 text-[12px] font-semibold capitalize', filter === f ? 'bg-[#0B1220] text-white' : 'bg-slate-100 text-slate-600 hover:bg-slate-200')}>{f}</button>
            ))}
          </div>
        </div>
        {list.length === 0 ? <EmptyState className="m-5" icon={<Building2 size={20} />} title="No gyms match" text="Try another filter or search." /> : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[900px] text-left text-[13px]">
              <thead className="border-b border-slate-100 bg-slate-50/60 text-[11px] uppercase tracking-wide text-slate-400">
                <tr><th className="px-5 py-3 font-semibold">Gym</th><th className="px-3 py-3 font-semibold">Owner</th><th className="px-3 py-3 font-semibold">Plan</th><th className="px-3 py-3 font-semibold">Usage</th><th className="px-3 py-3 font-semibold">Status</th><th className="px-3 py-3 font-semibold">Joined</th><th className="px-5 py-3 text-right font-semibold">Actions</th></tr>
              </thead>
              <tbody className="divide-y divide-slate-50">
                {list.map((t) => (
                  <tr key={t.id}>
                    <td className="px-5 py-3.5">
                      <p className="font-bold text-slate-900">{t.name}</p>
                      <p className="text-[11.5px] text-slate-500">{t.slug}{t.city ? ` · ${t.city}` : ''}</p>
                      <Link href={`/gym/${t.slug}`} target="_blank" className="text-[11.5px] font-semibold text-lime-700 hover:underline">Open public site ↗</Link>
                    </td>
                    <td className="px-3 py-3.5"><p className="text-slate-700">{t.email || '—'}</p>{t.phone && <p className="text-[11.5px] text-slate-400">{t.phone}</p>}</td>
                    <td className="px-3 py-3.5"><p className="font-medium text-slate-800">{t.plan_name || '—'}</p><p className="text-[11.5px] text-slate-400">{t.billing_cycle ? titleCase(t.billing_cycle) : ''}{t.amount ? ` · ${inr(t.amount)}` : ''}</p></td>
                    <td className="px-3 py-3.5 text-slate-600"><span className="font-semibold text-slate-800">{t.members ?? 0}</span> members · <span className="font-semibold text-slate-800">{t.staff ?? 0}</span> staff</td>
                    <td className="px-3 py-3.5"><Badge tone={statusTone(t.status) as any} dot>{t.status}</Badge></td>
                    <td className="px-3 py-3.5 text-slate-500">{formatDate(t.created_at)}</td>
                    <td className="px-5 py-3.5">
                      <div className="flex justify-end gap-1.5">
                        {t.status === 'pending' && <Button variant="gym" size="sm" loading={busy === t.id} onClick={() => setStatus(t, 'active')}>Approve</Button>}
                        {t.status === 'active' && <Button variant="danger" size="sm" loading={busy === t.id} onClick={() => setStatus(t, 'suspended')}>Suspend</Button>}
                        {(t.status === 'suspended' || t.status === 'inactive') && <Button variant="outline" size="sm" loading={busy === t.id} onClick={() => setStatus(t, 'active')}>Reactivate</Button>}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>
    </div>
  );
}

/* ==================== Users ==================== */

function AdminUsers() {
  const { toast } = useToast();
  const { data, error, loading, load } = useAdminGet('/admin/users');
  const [q, setQ] = useState('');
  const [busy, setBusy] = useState('');
  const [role, setRole] = useState('all');
  const [viewUser, setViewUser] = useState<any>(null);
  const [progress, setProgress] = useState<any>(null);
  const [pBusy, setPBusy] = useState(false);

  const openUser = async (u: any) => {
    setViewUser(u);
    setProgress(null);
    setPBusy(true);
    try {
      setProgress(await api(`/admin/users/${u.id}/progress`));
    } catch (e: any) { toast(e.message || 'Could not load user progress.', 'error'); } finally { setPBusy(false); }
  };

  const setStatus = async (u: any, status: string) => {
    if (!window.confirm(`${status === 'suspended' ? 'Suspend' : 'Reactivate'} ${u.full_name}?`)) return;
    setBusy(u.id);
    try {
      await api(`/admin/users/${u.id}/status`, { method: 'PATCH', body: { status, reason: 'Set by platform admin' } });
      toast(`${u.full_name} is now ${status}.`);
      load();
    } catch (e: any) { toast(e.message || 'Could not update user.', 'error'); } finally { setBusy(''); }
  };

  if (loading && !data) return <PageLoader label="Loading users…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  const all: any[] = data?.users || [];
  const roleCodes = Array.from(new Set(all.flatMap((u) => u.role_codes || []))).sort() as string[];
  const list = all.filter((u) => (role === 'all' || (u.role_codes || []).includes(role)) && `${u.full_name} ${u.email} ${(u.role_codes || []).join(' ')} ${u.gyms || ''}`.toLowerCase().includes(q.toLowerCase()));

  return (
    <div>
      <PageHeader title="Users" subtitle={`${all.length} user accounts across every gym and the D2C portal.`}
        actions={<Button variant="outline" onClick={load} icon={<RefreshCw size={15} className={loading ? 'animate-spin' : ''} />}>Refresh</Button>} />
      <Card padded={false}>
        <div className="flex flex-col gap-3 border-b border-slate-100 p-4 sm:flex-row sm:items-center sm:justify-between sm:px-5">
          <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Search name, email, gym or role…" className="input sm:max-w-sm" />
          <select value={role} onChange={(e) => setRole(e.target.value)} className="input w-auto min-w-[180px]">
            <option value="all">All roles</option>
            {roleCodes.map((r) => <option key={r} value={r}>{titleCase(r)}</option>)}
          </select>
        </div>
        {list.length === 0 ? <EmptyState className="m-5" icon={<Users size={20} />} title="No users match" text="Try another search or role." /> : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[840px] text-left text-[13px]">
              <thead className="border-b border-slate-100 bg-slate-50/60 text-[11px] uppercase tracking-wide text-slate-400">
                <tr><th className="px-5 py-3 font-semibold">User</th><th className="px-3 py-3 font-semibold">Roles</th><th className="px-3 py-3 font-semibold">Gym</th><th className="px-3 py-3 font-semibold">Last login</th><th className="px-3 py-3 font-semibold">Status</th><th className="px-5 py-3 text-right font-semibold">Actions</th></tr>
              </thead>
              <tbody className="divide-y divide-slate-50">
                {list.slice(0, 100).map((u) => (
                  <tr key={u.id}>
                    <td className="px-5 py-3"><div className="flex items-center gap-3"><Avatar name={u.full_name} size={32} /><div><p className="font-bold text-slate-900">{u.full_name}</p><p className="text-[11.5px] text-slate-500">{u.email}{u.phone ? ` · ${u.phone}` : ''}</p></div></div></td>
                    <td className="px-3 py-3"><div className="flex flex-wrap gap-1">{(u.role_codes || []).map((r: string) => <Badge key={r} tone={r.includes('admin') || r === 'gym_owner' ? 'navy' : r === 'gym_client' ? 'lime' : 'slate'}>{titleCase(r)}</Badge>)}</div></td>
                    <td className="px-3 py-3 text-slate-600">{Array.isArray(u.gyms) ? u.gyms.join(', ') : (u.gyms || '—')}</td>
                    <td className="px-3 py-3 text-slate-500">{u.last_login_at ? formatDate(u.last_login_at) : 'Never'}</td>
                    <td className="px-3 py-3"><Badge tone={statusTone(u.status) as any} dot>{u.status}</Badge></td>
                    <td className="px-5 py-3 text-right">
                      <div className="flex justify-end gap-1.5">
                        <Button variant="outline" size="sm" onClick={() => openUser(u)}>View</Button>
                        {u.status === 'active' ? <Button variant="danger" size="sm" loading={busy === u.id} onClick={() => setStatus(u, 'suspended')}>Suspend</Button> : <Button variant="outline" size="sm" loading={busy === u.id} onClick={() => setStatus(u, 'active')}>Activate</Button>}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>
      {list.length > 100 && <p className="mt-2 text-[12px] text-slate-400">Showing first 100 users. Use search to narrow down.</p>}

      <Modal open={!!viewUser} onClose={() => { setViewUser(null); setProgress(null); }} title={viewUser?.full_name || 'User progress'} subtitle={`${viewUser?.email || ''} · meals, photos, workouts and progress`} size="xl">
        {pBusy && !progress ? <PageLoader label="Loading progress…" /> : !progress ? <EmptyState icon={<Activity size={20} />} title="No progress data" text="Could not load progress for this user." /> : (
          <div className="space-y-5">
            {(() => {
              const m = progress.measurements || [];
              const latest = m[0] || {};
              const ws = progress.workout_summary || {};
              const daily = progress.nutrition_daily || [];
              const meals30 = daily.reduce((a: number, d: any) => a + Number(d.meal_count || 0), 0);
              return (
                <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                  <div className="rounded-xl bg-slate-50 px-3 py-2.5"><p className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Weight</p><p className="text-[16px] font-extrabold text-slate-900">{latest.weight_kg ? `${latest.weight_kg} kg` : '—'}</p></div>
                  <div className="rounded-xl bg-slate-50 px-3 py-2.5"><p className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Body fat</p><p className="text-[16px] font-extrabold text-slate-900">{latest.body_fat_pct ? `${latest.body_fat_pct}%` : '—'}</p></div>
                  <div className="rounded-xl bg-slate-50 px-3 py-2.5"><p className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Workouts (30d)</p><p className="text-[16px] font-extrabold text-slate-900">{ws.count ?? 0} · {ws.calories_burned ?? 0} kcal</p></div>
                  <div className="rounded-xl bg-slate-50 px-3 py-2.5"><p className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Meals (30d)</p><p className="text-[16px] font-extrabold text-slate-900">{meals30}</p></div>
                </div>
              );
            })()}

            <div>
              <h4 className="text-[12px] font-bold uppercase tracking-wide text-slate-400">Meal photos ({((progress.nutrition_photos || []).length)})</h4>
              {((progress.nutrition_photos || []).length) === 0 ? <p className="mt-2 text-[12.5px] text-slate-500">No meal photos uploaded yet.</p> : (
                <div className="mt-2 grid grid-cols-2 gap-3 sm:grid-cols-4 lg:grid-cols-6">
                  {(progress.nutrition_photos || []).map((p: any) => (
                    <a key={p.id} href={p.photo_url} target="_blank" rel="noreferrer" className="overflow-hidden rounded-xl border border-slate-100 bg-slate-50">
                      <img src={p.photo_url} alt={p.food_name} className="h-24 w-full object-cover" />
                      <div className="px-2 py-1.5"><p className="truncate text-[11.5px] font-bold text-slate-800">{p.food_name}</p><p className="truncate text-[10.5px] text-slate-500">{formatDate(p.log_date)} · {Math.round(Number(p.calories || 0))} kcal</p></div>
                    </a>
                  ))}
                </div>
              )}
            </div>

            <div className="grid gap-5 lg:grid-cols-2">
              <div>
                <h4 className="text-[12px] font-bold uppercase tracking-wide text-slate-400">Measurements</h4>
                {((progress.measurements || []).length) === 0 ? <p className="mt-2 text-[12.5px] text-slate-500">No measurements recorded.</p> : (
                  <div className="mt-2 overflow-x-auto">
                    <table className="w-full min-w-[360px] text-left text-[12.5px]">
                      <thead className="border-b border-slate-100 text-[11px] uppercase tracking-wide text-slate-400"><tr><th className="py-2 font-semibold">Date</th><th className="py-2 font-semibold">Weight</th><th className="py-2 font-semibold">Body fat</th><th className="py-2 font-semibold">Waist</th></tr></thead>
                      <tbody className="divide-y divide-slate-50">
                        {(progress.measurements || []).slice(0, 12).map((x: any) => (
                          <tr key={x.id}><td className="py-2 text-slate-600">{formatDate(x.recorded_at)}</td><td className="py-2 text-slate-700">{x.weight_kg ? `${x.weight_kg} kg` : '—'}</td><td className="py-2 text-slate-700">{x.body_fat_pct ? `${x.body_fat_pct}%` : '—'}</td><td className="py-2 text-slate-700">{x.waist_cm ? `${x.waist_cm} cm` : '—'}</td></tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}

                <h4 className="mt-5 text-[12px] font-bold uppercase tracking-wide text-slate-400">Goals</h4>
                {((progress.goals || []).length) === 0 ? <p className="mt-2 text-[12.5px] text-slate-500">No goals set.</p> : (
                  <ul className="mt-2 space-y-2">
                    {(progress.goals || []).map((g: any) => (
                      <li key={g.id} className="flex items-center justify-between gap-3 rounded-xl bg-slate-50 px-3 py-2 text-[12.5px]">
                        <div><p className="font-bold text-slate-800">{g.title}</p><p className="text-[11px] text-slate-500">{titleCase(g.goal_type)} · {g.status}</p></div>
                        <span className="shrink-0 font-semibold text-slate-700">{g.current_value} / {g.target_value || '—'} {g.unit || ''}</span>
                      </li>
                    ))}
                  </ul>
                )}
              </div>

              <div>
                <h4 className="text-[12px] font-bold uppercase tracking-wide text-slate-400">Recent workouts</h4>
                {((progress.workouts || []).length) === 0 ? <p className="mt-2 text-[12.5px] text-slate-500">No workouts logged.</p> : (
                  <ul className="mt-2 space-y-2">
                    {(progress.workouts || []).map((w: any, i: number) => (
                      <li key={i} className="flex items-center justify-between gap-3 rounded-xl bg-slate-50 px-3 py-2 text-[12.5px]">
                        <div><p className="font-bold text-slate-800">{w.workout_name}</p><p className="text-[11px] text-slate-500">{formatDate(w.completed_at)}</p></div>
                        <span className="shrink-0 text-slate-600">{w.duration_mins} min · {w.calories_burned} kcal</span>
                      </li>
                    ))}
                  </ul>
                )}

                <h4 className="mt-5 text-[12px] font-bold uppercase tracking-wide text-slate-400">Recent meals</h4>
                {((progress.nutrition_logs || []).length) === 0 ? <p className="mt-2 text-[12.5px] text-slate-500">No meals logged.</p> : (
                  <ul className="mt-2 divide-y divide-slate-50">
                    {(progress.nutrition_logs || []).slice(0, 15).map((l: any) => (
                      <li key={l.id} className="flex items-center justify-between gap-3 py-2 text-[12.5px]">
                        <div className="flex min-w-0 items-center gap-2.5">
                          {l.photo_url && <a href={l.photo_url} target="_blank" rel="noreferrer"><img src={l.photo_url} alt={l.food_name} className="h-10 w-10 rounded-lg object-cover" /></a>}
                          <div className="min-w-0"><p className="truncate font-semibold text-slate-800">{l.food_name}</p><p className="text-[11px] text-slate-500">{formatDate(l.log_date)} · {titleCase(l.meal_type)}{Number(l.quantity || 0) > 0 ? ` · ${l.quantity} ${l.unit || 'g'}` : ''}</p></div>
                        </div>
                        <span className="shrink-0 text-slate-600">{Math.round(Number(l.calories || 0))} kcal</span>
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
}

/* ==================== Subscriptions ==================== */

function AdminSubscriptions() {
  const { toast } = useToast();
  const { data, error, loading, load } = useAdminGet('/admin/subscriptions');
  const [busy, setBusy] = useState('');
  const [filter, setFilter] = useState('all');

  const change = async (s: any, status: string) => {
    if (!window.confirm(`Change ${s.tenant_name || s.user_name || 'subscription'} to ${status}?`)) return;
    setBusy(s.id);
    try {
      await api(`/admin/subscriptions/${s.id}/status`, { method: 'PATCH', body: { status, reason: 'Changed by platform admin' } });
      toast(`Subscription set to ${status}.`);
      load();
    } catch (e: any) { toast(e.message || 'Could not update subscription.', 'error'); } finally { setBusy(''); }
  };

  if (loading && !data) return <PageLoader label="Loading subscriptions…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  const all: any[] = data?.subscriptions || [];
  const list = all.filter((s) => filter === 'all' || s.status === filter);
  const totalMrr = all.filter((s) => s.status === 'active' || s.status === 'trialing').reduce((a, s) => a + Number(s.mrr || mrrOf(s.amount, s.billing_cycle)), 0);

  return (
    <div>
      <PageHeader title="Subscriptions" subtitle="Gym SaaS plans and individual premium memberships." />
      <div className="grid gap-4 sm:grid-cols-3">
        <StatCard label="Active subscriptions" value={all.filter((s) => s.status === 'active' || s.status === 'trialing').length} hint={`${all.length} total`} icon={<CreditCard size={19} />} tone="navy" />
        <StatCard label="Monthly recurring revenue" value={inr(totalMrr, true)} hint="From active subscriptions" icon={<IndianRupee size={19} />} tone="green" />
        <StatCard label="Past due / cancelled" value={all.filter((s) => s.status === 'past_due' || s.status === 'cancelled').length} hint="Needs follow up" icon={<Activity size={19} />} tone="amber" />
      </div>
      <Card className="mt-5" padded={false}>
        <div className="flex flex-wrap gap-1.5 border-b border-slate-100 p-4 sm:px-5">
          {['all', 'active', 'trialing', 'past_due', 'cancelled', 'paused'].map((f) => (
            <button key={f} type="button" onClick={() => setFilter(f)} className={cx('rounded-lg px-3 py-1.5 text-[12px] font-semibold capitalize', filter === f ? 'bg-[#0B1220] text-white' : 'bg-slate-100 text-slate-600 hover:bg-slate-200')}>{f.replace('_', ' ')}</button>
          ))}
        </div>
        {list.length === 0 ? <EmptyState className="m-5" icon={<CreditCard size={20} />} title="No subscriptions here" text="Try another filter." /> : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[880px] text-left text-[13px]">
              <thead className="border-b border-slate-100 bg-slate-50/60 text-[11px] uppercase tracking-wide text-slate-400">
                <tr><th className="px-5 py-3 font-semibold">Subscriber</th><th className="px-3 py-3 font-semibold">Plan</th><th className="px-3 py-3 font-semibold">Billing</th><th className="px-3 py-3 font-semibold">Period end</th><th className="px-3 py-3 font-semibold">Status</th><th className="px-5 py-3 text-right font-semibold">Actions</th></tr>
              </thead>
              <tbody className="divide-y divide-slate-50">
                {list.map((s) => (
                  <tr key={s.id}>
                    <td className="px-5 py-3"><p className="font-bold text-slate-900">{s.tenant_name || s.user_name || 'Subscriber'}</p><p className="text-[11.5px] text-slate-500">{s.tenant_slug ? `gym · /gym/${s.tenant_slug}` : s.user_email || 'Individual'}</p></td>
                    <td className="px-3 py-3"><p className="font-medium text-slate-800">{s.plan_name}</p><Badge tone={s.audience === 'individual' ? 'lime' : 'blue'}>{s.audience || 'gym'}</Badge></td>
                    <td className="px-3 py-3 text-slate-600">{inr(s.amount)} <span className="text-[11.5px] text-slate-400">/ {s.billing_cycle}</span></td>
                    <td className="px-3 py-3 text-slate-500">{formatDate(s.current_period_end || s.trial_ends_at)}</td>
                    <td className="px-3 py-3"><Badge tone={statusTone(s.status) as any} dot>{s.status}</Badge></td>
                    <td className="px-5 py-3">
                      <div className="flex justify-end gap-1.5">
                        {s.status !== 'active' && <Button variant="outline" size="sm" loading={busy === s.id} onClick={() => change(s, 'active')}>Activate</Button>}
                        {s.status !== 'cancelled' && <Button variant="danger" size="sm" loading={busy === s.id} onClick={() => change(s, 'cancelled')}>Cancel</Button>}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>
    </div>
  );
}

/* ==================== Plans ==================== */

function AdminPlans() {
  const { toast } = useToast();
  const { data, error, loading, load } = useAdminGet('/admin/plans');
  const [busy, setBusy] = useState('');
  const toggle = async (p: any) => {
    setBusy(p.id);
    try {
      await api(`/admin/plans/${p.id}`, { method: 'PATCH', body: { is_active: !p.is_active } });
      toast(`${p.name} ${!p.is_active ? 'activated' : 'deactivated'}.`);
      load();
    } catch (e: any) { toast(e.message || 'Could not update plan.', 'error'); } finally { setBusy(''); }
  };
  if (loading && !data) return <PageLoader label="Loading plans…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  const plans: any[] = data?.plans || [];
  return (
    <div>
      <PageHeader title="Platform plans" subtitle="Pricing plans for gyms and individual premium users." />
      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {plans.map((p) => (
          <div key={p.id} className={cx('card flex flex-col p-5', !p.is_active && 'opacity-70')}>
            <div className="flex items-start justify-between gap-2">
              <div><h3 className="text-[16px] font-extrabold text-slate-900">{p.name}</h3><p className="mt-0.5 text-[12px] text-slate-500">{p.description || p.code}</p></div>
              <Badge tone={p.audience === 'individual' ? 'lime' : 'blue'}>{p.audience || 'gym'}</Badge>
            </div>
            <div className="mt-4 grid grid-cols-3 gap-2 rounded-xl bg-slate-50 px-3 py-2.5 text-center text-[11.5px]">
              <div><p className="text-slate-400">Monthly</p><p className="font-bold text-slate-900">{inr(p.price_monthly)}</p></div>
              <div><p className="text-slate-400">Quarterly</p><p className="font-bold text-slate-900">{inr(p.price_quarterly)}</p></div>
              <div><p className="text-slate-400">Yearly</p><p className="font-bold text-slate-900">{inr(p.price_yearly)}</p></div>
            </div>
            <p className="mt-3 text-[12px] text-slate-500">Limits: {p.max_clients ?? '∞'} members · {p.max_trainers ?? '∞'} trainers · {p.max_branches ?? '∞'} branches{p.trial_days ? ` · ${p.trial_days}-day trial` : ''}</p>
            {(p.features || []).length > 0 && <ul className="mt-3 flex-1 space-y-1.5 text-[12px] text-slate-600">{p.features.slice(0, 4).map((f: string, i: number) => <li key={i} className="flex items-start gap-2"><span className="mt-1 h-1 w-1 shrink-0 rounded-full bg-slate-400" />{f}</li>)}</ul>}
            <div className="mt-4 flex items-center justify-between border-t border-slate-100 pt-3.5">
              <span className="text-[12px] text-slate-500"><strong className="font-bold text-slate-900">{p.subscribers ?? 0}</strong> subscribers</span>
              <Button variant={p.is_active ? 'danger' : 'outline'} size="sm" loading={busy === p.id} onClick={() => toggle(p)}>{p.is_active ? 'Deactivate' : 'Activate'}</Button>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

/* ==================== Analytics ==================== */

function AdminAnalytics() {
  const { data, error, loading, load } = useAdminGet('/admin/analytics');
  if (loading && !data) return <PageLoader label="Loading analytics…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  if (!data) return null;
  const monthly: any[] = data.monthly || [];
  const byGym: any[] = data.revenue_by_gym || [];
  const roles = (data.role_distribution || []).map((r: any) => ({ name: titleCase(r.role), value: Number(r.users || 0) }));
  const plans = (data.plan_distribution || []).map((p: any) => ({ name: `${p.plan} (${p.audience})`, value: Number(p.subscriptions || 0) }));
  return (
    <div>
      <PageHeader title="Analytics" subtitle="Revenue and user trends across the whole platform." actions={<Button variant="outline" onClick={load} icon={<RefreshCw size={15} className={loading ? 'animate-spin' : ''} />}>Refresh</Button>} />
      <div className="grid gap-5 xl:grid-cols-[1.5fr_1fr]">
        <Card title="Revenue by product" subtitle="Monthly revenue split across the platform">
          <TrendChart data={monthly} xKey="month" series={[{ key: 'gym_saas', label: 'Gym SaaS', color: '#6FCF3F' }, { key: 'gym_memberships', label: 'Gym memberships', color: '#0B1220' }, { key: 'individual', label: 'Individual', color: '#F97316' }]} money height={270} />
        </Card>
        <Card title="Users by role" subtitle="Distribution of all accounts">
          <DonutChart data={roles} centerLabel="users" height={230} />
          <div className="mt-3 grid grid-cols-2 gap-1.5">
            {roles.slice(0, 8).map((r: any, i: number) => <div key={r.name} className="flex items-center justify-between text-[12px]"><span className="flex items-center gap-1.5 text-slate-600"><span className="h-2 w-2 rounded-full" style={{ background: ['#6FCF3F', '#0B1220', '#F97316', '#3B82F6', '#A855F7', '#14B8A6', '#EF4444'][i % 7] }} />{r.name}</span><span className="font-semibold text-slate-800">{r.value}</span></div>)}
          </div>
        </Card>
      </div>
      <div className="mt-5 grid gap-5 xl:grid-cols-2">
        <Card title="Revenue by gym" subtitle="Top gyms by processed revenue" padded={false}>
          {byGym.length === 0 ? <EmptyState className="m-5" icon={<Building2 size={19} />} title="No gym revenue yet" /> : (
            <div className="overflow-x-auto">
              <table className="w-full text-left text-[13px]">
                <thead className="border-b border-slate-100 bg-slate-50/60 text-[11px] uppercase tracking-wide text-slate-400"><tr><th className="px-5 py-2.5 font-semibold">Gym</th><th className="px-3 py-2.5 font-semibold">Members</th><th className="px-5 py-2.5 text-right font-semibold">Revenue</th></tr></thead>
                <tbody className="divide-y divide-slate-50">
                  {byGym.map((g: any) => (
                    <tr key={g.id || g.slug}><td className="px-5 py-3"><p className="font-semibold text-slate-800">{g.name}</p><p className="text-[11.5px] text-slate-400">/{g.slug}</p></td><td className="px-3 py-3 text-slate-600">{g.members ?? 0}</td><td className="px-5 py-3 text-right font-extrabold text-slate-900">{inr(g.revenue)}</td></tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </Card>
        <Card title="Subscriptions by plan" subtitle="Active subscribers per plan">
          <DonutChart data={plans} centerLabel="plans" height={230} />
        </Card>
      </div>
    </div>
  );
}

/* ==================== Audit ==================== */

function AdminAudit() {
  const { data, error, loading, load } = useAdminGet('/admin/audit-logs');
  const [q, setQ] = useState('');
  if (loading && !data) return <PageLoader label="Loading audit logs…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  const all: any[] = data?.logs || [];
  const list = all.filter((l) => `${l.action} ${l.actor_email || ''} ${l.entity_type || ''} ${l.tenant_name || ''}`.toLowerCase().includes(q.toLowerCase()));
  return (
    <div>
      <PageHeader title="Audit logs" subtitle="Every important action on the platform is recorded here." actions={<Button variant="outline" onClick={load} icon={<RefreshCw size={15} className={loading ? 'animate-spin' : ''} />}>Refresh</Button>} />
      <Card padded={false}>
        <div className="border-b border-slate-100 p-4 sm:px-5"><input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Filter by action, user, gym…" className="input sm:max-w-sm" /></div>
        {list.length === 0 ? <EmptyState className="m-5" icon={<FileClock size={20} />} title="No audit events" text="Actions will be logged here as they happen." /> : (
          <div className="max-h-[65vh] overflow-auto">
            <table className="w-full min-w-[760px] text-left text-[13px]">
              <thead className="sticky top-0 border-b border-slate-100 bg-slate-50 text-[11px] uppercase tracking-wide text-slate-400"><tr><th className="px-5 py-3 font-semibold">When</th><th className="px-3 py-3 font-semibold">Actor</th><th className="px-3 py-3 font-semibold">Action</th><th className="px-3 py-3 font-semibold">Entity</th><th className="px-5 py-3 font-semibold">Gym</th></tr></thead>
              <tbody className="divide-y divide-slate-50">
                {list.slice(0, 200).map((l) => (
                  <tr key={l.id}>
                    <td className="whitespace-nowrap px-5 py-3 text-slate-500">{formatDateTime(l.created_at)}</td>
                    <td className="px-3 py-3 text-slate-700">{l.actor_email || 'System'}</td>
                    <td className="px-3 py-3"><Badge tone={l.action.startsWith('admin') ? 'purple' : l.action.includes('delete') || l.action.includes('failed') ? 'red' : 'slate'}>{l.action}</Badge></td>
                    <td className="px-3 py-3 text-slate-500">{l.entity_type}{l.entity_id ? ` · ${String(l.entity_id).slice(0, 8)}` : ''}</td>
                    <td className="px-5 py-3 text-slate-600">{l.tenant_name || '—'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>
    </div>
  );
}

/* ==================== Settings ==================== */

function AdminSettings() {
  const { toast } = useToast();
  const { data, error, loading, load } = useAdminGet('/admin/settings');
  const [busy, setBusy] = useState('');
  const [bcOpen, setBcOpen] = useState(false);
  const [jobs, setJobs] = useState<any>(null);
  const [bc, setBc] = useState({ title: '', body: '', audience: 'all' });
  const [bcErr, setBcErr] = useState('');
  const [bcBusy, setBcBusy] = useState(false);

  const toggleFlag = async (f: any) => {
    setBusy(f.id);
    try {
      await api(`/admin/feature-flags/${f.id}`, { method: 'PATCH', body: { is_enabled: !f.is_enabled } });
      toast(`${f.name} ${!f.is_enabled ? 'enabled' : 'disabled'}.`);
      load();
    } catch (e: any) { toast(e.message || 'Could not update feature flag.', 'error'); } finally { setBusy(''); }
  };

  const runJobs = async () => {
    setBusy('jobs');
    try {
      const r = await api('/admin/jobs/run', { method: 'POST', body: {} });
      setJobs(r.counts || r);
      toast('Scheduled jobs completed.');
      load();
    } catch (e: any) { toast(e.message || 'Could not run jobs.', 'error'); } finally { setBusy(''); }
  };

  const sendBroadcast = async (e: React.FormEvent) => {
    e.preventDefault();
    setBcBusy(true); setBcErr('');
    try {
      const r = await api('/admin/notifications/broadcast', { method: 'POST', body: bc });
      toast(`Broadcast sent to ${r.recipients ?? r.count ?? 'users'}.`);
      setBcOpen(false);
      setBc({ title: '', body: '', audience: 'all' });
    } catch (err: any) { setBcErr(err.message || 'Could not send broadcast.'); } finally { setBcBusy(false); }
  };

  if (loading && !data) return <PageLoader label="Loading platform settings…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  const config = data?.config || {};
  const flags: any[] = data?.feature_flags || [];

  return (
    <div>
      <PageHeader title="Platform settings" subtitle="Environment, maintenance tools and feature rollouts."
        actions={
          <>
            <Button variant="outline" loading={busy === 'jobs'} onClick={runJobs} icon={<Play size={15} />}>Run scheduled jobs</Button>
            <Button variant="primary" onClick={() => { setBcErr(''); setBcOpen(true); }} icon={<Megaphone size={15} />}>Send broadcast</Button>
          </>
        } />
      {jobs && (
        <div className="mb-5 rounded-2xl border border-emerald-100 bg-emerald-50 px-4 py-3 text-[13px] text-emerald-800">
          <p className="font-bold">Scheduled jobs finished</p>
          <p className="mt-1">{Object.entries(jobs).map(([k, v]) => `${titleCase(k)}: ${typeof v === 'object' ? JSON.stringify(v) : v}`).join(' · ')}</p>
        </div>
      )}
      <div className="grid gap-5 xl:grid-cols-[.8fr_1.2fr]">
        <Card title="Environment" subtitle="Read-only platform configuration">
          <div className="space-y-3 text-[13px]">
            {Object.entries(config).map(([k, v]) => (
              <div key={k} className="flex items-start justify-between gap-4 border-b border-slate-50 pb-2.5 last:border-0 last:pb-0">
                <span className="text-slate-500">{titleCase(k)}</span>
                <span className="max-w-[62%] break-words text-right font-semibold text-slate-800">{typeof v === 'object' ? JSON.stringify(v) : String(v)}</span>
              </div>
            ))}
          </div>
        </Card>
        <Card title="Feature flags" subtitle="Turn platform capabilities on or off for everyone." padded={false}>
          <ul className="divide-y divide-slate-50">
            {flags.map((f) => (
              <li key={f.id} className="flex items-center justify-between gap-4 px-5 py-3.5">
                <div className="min-w-0">
                  <p className="text-[13.5px] font-bold text-slate-900">{f.name}</p>
                  <p className="mt-0.5 text-[12px] text-slate-500">{f.description}</p>
                  <p className="mt-1 flex items-center gap-2 text-[11px] text-slate-400"><span className="font-mono">{f.code}</span>{f.audience && <Badge tone="slate">{titleCase(f.audience)}</Badge>}</p>
                </div>
                <button type="button" role="switch" aria-checked={!!f.is_enabled} disabled={busy === f.id} onClick={() => toggleFlag(f)} className={cx('relative h-6 w-11 shrink-0 rounded-full transition disabled:opacity-50', f.is_enabled ? 'bg-lime-500' : 'bg-slate-300')}>
                  <span className={cx('absolute top-0.5 h-5 w-5 rounded-full bg-white shadow transition', f.is_enabled ? 'left-[22px]' : 'left-0.5')} />
                </button>
              </li>
            ))}
          </ul>
        </Card>
      </div>

      {bcOpen && (
        <Modal open onClose={() => setBcOpen(false)} title="Send broadcast notification" subtitle="Sends an in-app notification to the selected audience." size="md"
          footer={<><Button variant="outline" onClick={() => setBcOpen(false)}>Cancel</Button><Button variant="primary" type="submit" form="bc-form" loading={bcBusy} icon={<Megaphone size={15} />}>Send broadcast</Button></>}>
          <form id="bc-form" onSubmit={sendBroadcast} className="space-y-4">
            {bcErr && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{bcErr}</p>}
            <Field label="Audience"><Select value={bc.audience} onChange={(e) => setBc({ ...bc, audience: e.target.value })}><option value="all">Everyone</option><option value="clients">Members & D2C users</option><option value="independent">Individual premium users</option><option value="gym_owners">Gym owners</option><option value="trainers">Trainers & nutritionists</option></Select></Field>
            <Field label="Title" required><Input value={bc.title} onChange={(e) => setBc({ ...bc, title: e.target.value })} placeholder="e.g. New feature: AI workout builder" required /></Field>
            <Field label="Message" required><Textarea value={bc.body} onChange={(e) => setBc({ ...bc, body: e.target.value })} rows={4} placeholder="Write the announcement…" required /></Field>
          </form>
        </Modal>
      )}
    </div>
  );
}
