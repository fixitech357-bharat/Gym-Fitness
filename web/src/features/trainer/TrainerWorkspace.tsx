'use client';

import { useCallback, useEffect, useMemo, useState } from 'react';
import Link from 'next/link';
import { useParams, useRouter } from 'next/navigation';
import {
  Activity,
  BarChart3,
  CalendarCheck,
  ClipboardList,
  Dumbbell,
  ExternalLink,
  LayoutDashboard,
  MessageSquare,
  RefreshCw,
  Salad,
  Users,
} from 'lucide-react';
import { AppShell, type NavItem } from '@/components/Shell';
import { Avatar, Badge, Button, Card, EmptyState, ErrorState, PageHeader, PageLoader, Progress, StatCard } from '@/components/ui';
import { api, logoutRequest } from '@/lib/api';
import { formatDate, formatDateTime, goalLabel, titleCase, timeAgo } from '@/lib/format';
import GymMembers from '@/features/gym/GymMembers';
import { GymWorkouts } from '@/features/gym/GymTraining';
import { GymMessages } from '@/features/gym/GymWorkspace';

const KEYS = ['overview', 'clients', 'workouts', 'diets', 'messages'] as const;
type Key = (typeof KEYS)[number];

export default function TrainerWorkspace({ slug }: { slug: string }) {
  const params = useParams<{ section?: string[] }>();
  const router = useRouter();
  const sectionRaw = params?.section?.[0] || 'overview';
  const clientId = params?.section?.[1] || '';
  const section: Key = (KEYS as readonly string[]).includes(sectionRaw) ? (sectionRaw as Key) : 'overview';
  const [me, setMe] = useState<any>(null);
  const [dashboard, setDashboard] = useState<any>(null);
  const [settings, setSettings] = useState<any>(null);
  const [error, setError] = useState('');

  const loadDash = useCallback(() => {
    api('/gym/dashboard/trainer', { tenant: slug }).then(setDashboard).catch(() => {});
  }, [slug]);

  useEffect(() => {
    api('/auth/me')
      .then((m) => {
        const ws = (m.workspaces || []).find((w: any) => w.slug === slug && w.kind === 'staff');
        if (!ws) {
          router.replace('/login');
          return;
        }
        if (ws.role_code !== 'trainer' && ws.role_code !== 'nutritionist') {
          router.replace(`/gym/${slug}/dashboard`);
          return;
        }
        setMe(m);
        loadDash();
        api('/gym/settings', { tenant: slug }).then(setSettings).catch(() => {});
      })
      .catch(() => router.replace(`/gym/${slug}/login`));
  }, [router, slug, loadDash]);

  const onLogout = async () => {
    try { await logoutRequest(); } catch { /* ignore */ }
    router.push(`/gym/${slug}/login`);
  };

  const base = `/gym/${slug}/trainer`;
  const nav: NavItem[] = useMemo(
    () => [
      { key: 'overview', label: 'Overview', href: base, icon: LayoutDashboard, mobile: true },
      { key: 'clients', label: 'My clients', href: `${base}/clients`, icon: Users, mobile: true },
      { key: 'workouts', label: 'Workout plans', href: `${base}/workouts`, icon: ClipboardList, mobile: true },
      { key: 'diets', label: 'Diet plans', href: `${base}/diets`, icon: Salad, mobile: true },
      { key: 'messages', label: 'Messages', href: `${base}/messages`, icon: MessageSquare, badge: Number(dashboard?.stats?.unread_messages || 0), mobile: true },
    ],
    [base, dashboard],
  );

  if (!me) return <div className="min-h-screen bg-[#F4F6F4]"><PageLoader label="Opening your trainer workspace…" /></div>;

  const ws = (me.workspaces || []).find((w: any) => w.slug === slug);
  const branding = settings?.branding || {};
  const primary = branding.primary_color || ws?.primary_color || '#6FCF3F';
  const gymName = settings?.profile?.name || ws?.name || 'Gym';
  const logoSrc = branding.logo_url || ws?.logo_url || '';

  return (
    <AppShell
      nav={nav}
      active={section}
      theme="gym"
      brand={{ name: gymName, sub: ws?.role_name || 'Trainer', logoUrl: logoSrc || null, href: base, color: primary, accent: branding.accent_color || primary, markOnly: !!logoSrc }}
      user={{ name: me.user?.full_name || 'Coach', email: me.user?.email || '', role: ws?.role_name || 'Trainer' }}
      onLogout={onLogout}
      headerNote={gymName}
      topbarExtra={
        <span className="hidden h-10 items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3.5 text-[12.5px] font-semibold text-slate-500 sm:inline-flex">
          <Dumbbell size={14} /> {dashboard?.trainer?.specialization || 'Coach'}
        </span>
      }
    >
      {section === 'overview' && <TrainerOverview slug={slug} data={dashboard} reload={loadDash} />}
      {section === 'clients' && <GymMembers slug={slug} memberId={clientId} />}
      {section === 'workouts' && <GymWorkouts slug={slug} />}
      {section === 'diets' && <TrainerDiets slug={slug} />}
      {section === 'messages' && <GymMessages slug={slug} onRead={loadDash} />}
    </AppShell>
  );
}

function TrainerOverview({ slug, data, reload }: { slug: string; data: any; reload: () => void }) {
  const [busy, setBusy] = useState(false);
  if (!data) return <PageLoader label="Loading your dashboard…" />;
  const t = data.trainer || {};
  const s = data.stats || {};
  const clients: any[] = data.clients || [];
  const logs: any[] = data.recent_logs || [];
  const hour = new Date().getHours();
  const greeting = hour < 12 ? 'Good morning' : hour < 17 ? 'Good afternoon' : 'Good evening';
  const firstName = (t.full_name || 'Coach').split(' ')[0];

  return (
    <div>
      <PageHeader
        eyebrow={`${t.kind === 'nutritionist' ? 'Nutritionist' : 'Trainer'} workspace`}
        title={`${greeting}, ${firstName}`}
        subtitle="Track your clients, review their workouts and keep them motivated."
        actions={<Button variant="outline" loading={busy} onClick={() => { setBusy(true); reload(); setTimeout(() => setBusy(false), 500); }} icon={<RefreshCw size={15} className={busy ? 'animate-spin' : ''} />}>Refresh</Button>}
      />
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="My clients" value={Number(s.total_clients || 0)} hint={`${s.active_clients || 0} active`} icon={<Users size={19} />} tone="navy" />
        <StatCard label="Workouts this week" value={Number(s.workouts_week || 0)} hint="Logged by your clients" icon={<Dumbbell size={19} />} tone="green" />
        <StatCard label="Check-ins this month" value={Number(s.checkins_month || 0)} hint={`${s.checkins_today || 0} today`} icon={<CalendarCheck size={19} />} tone="blue" />
        <StatCard label="Avg client progress" value={`${Math.round(Number(s.avg_progress || 0))}%`} hint={`${s.unread_messages || 0} unread message${Number(s.unread_messages || 0) === 1 ? '' : 's'}`} icon={<Activity size={19} />} tone="amber" />
      </div>

      <div className="mt-5 grid gap-5 xl:grid-cols-[1.15fr_.85fr]">
        <Card title="My clients" subtitle="Members assigned to you" padded={false} action={<Link href={`/gym/${slug}/trainer/clients`} className="text-xs font-bold text-slate-500 hover:text-slate-900">View all</Link>}>
          {clients.length === 0 ? (
            <EmptyState className="m-5 border-0 bg-transparent" icon={<Users size={20} />} title="No clients assigned yet" text="The gym owner can assign members to you from the members page." />
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full min-w-[560px] text-left text-[13px]">
                <thead className="border-b border-slate-100 bg-slate-50/60 text-[11px] uppercase tracking-wide text-slate-400">
                  <tr><th className="px-5 py-2.5 font-semibold">Client</th><th className="px-3 py-2.5 font-semibold">Goal</th><th className="px-3 py-2.5 font-semibold">Workouts / wk</th><th className="px-3 py-2.5 font-semibold">Progress</th><th className="px-5 py-2.5 text-right font-semibold">Last visit</th></tr>
                </thead>
                <tbody className="divide-y divide-slate-50">
                  {clients.slice(0, 8).map((c: any) => (
                    <tr key={c.id} className="transition hover:bg-slate-50/70">
                      <td className="px-5 py-3"><Link href={`/gym/${slug}/trainer/clients/${c.id}`} className="flex items-center gap-3"><Avatar name={c.full_name} size={32} /><span><span className="block font-bold text-slate-900 hover:underline">{c.full_name}</span><span className="block text-[11.5px] text-slate-500">{c.latest_weight ? `${c.latest_weight} kg` : 'No weight logged'}</span></span></Link></td>
                      <td className="px-3 py-3 text-slate-600">{goalLabel(c.goal)}</td>
                      <td className="px-3 py-3 font-bold text-slate-800">{c.workouts_week ?? 0}</td>
                      <td className="px-3 py-3"><div className="flex w-24 items-center gap-2"><Progress value={Number(c.progress || 0)} className="flex-1" /><span className="text-[11.5px] font-bold text-slate-600">{Math.round(Number(c.progress || 0))}%</span></div></td>
                      <td className="px-5 py-3 text-right text-slate-500">{c.last_checkin ? formatDate(c.last_checkin) : '—'}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </Card>

        <Card title="Recent workout logs" subtitle="Latest sessions from your clients" padded={false}>
          {logs.length === 0 ? (
            <EmptyState className="m-5 border-0 bg-transparent" icon={<Dumbbell size={20} />} title="No workouts logged yet" text="Client workout sessions will show up here." />
          ) : (
            <ul className="max-h-[360px] divide-y divide-slate-50 overflow-y-auto">
              {logs.slice(0, 10).map((l: any) => (
                <li key={l.id} className="flex items-start justify-between gap-3 px-5 py-3">
                  <div className="min-w-0">
                    <p className="truncate text-[13px] font-semibold text-slate-800">{l.user_name || 'Client'} <span className="font-normal text-slate-500">· {l.workout_name || 'Workout'}</span></p>
                    <p className="mt-0.5 text-[11.5px] text-slate-400">{formatDateTime(l.completed_at)} · {l.duration_mins || 0} min · {l.calories_burned || 0} kcal</p>
                  </div>
                  <span className="shrink-0 text-[11px] text-slate-400">{timeAgo(l.completed_at)}</span>
                </li>
              ))}
            </ul>
          )}
        </Card>
      </div>

      <div className="mt-5 grid gap-4 sm:grid-cols-3">
        <Link href={`/gym/${slug}/trainer/clients`} className="card flex items-center gap-4 p-5 transition hover:-translate-y-0.5 hover:shadow-lg">
          <span className="flex h-11 w-11 items-center justify-center rounded-2xl bg-[var(--gym-primary-soft)] text-slate-900"><Users size={20} /></span>
          <span><span className="block text-[14px] font-bold text-slate-900">My clients</span><span className="block text-[12px] text-slate-500">Progress, measurements & plans</span></span>
        </Link>
        <Link href={`/gym/${slug}/trainer/workouts`} className="card flex items-center gap-4 p-5 transition hover:-translate-y-0.5 hover:shadow-lg">
          <span className="flex h-11 w-11 items-center justify-center rounded-2xl bg-blue-50 text-blue-700"><ClipboardList size={20} /></span>
          <span><span className="block text-[14px] font-bold text-slate-900">Workout plans</span><span className="block text-[12px] text-slate-500">Build and assign routines</span></span>
        </Link>
        <Link href={`/gym/${slug}/trainer/messages`} className="card flex items-center gap-4 p-5 transition hover:-translate-y-0.5 hover:shadow-lg">
          <span className="flex h-11 w-11 items-center justify-center rounded-2xl bg-amber-50 text-amber-700"><MessageSquare size={20} /></span>
          <span><span className="block text-[14px] font-bold text-slate-900">Messages</span><span className="block text-[12px] text-slate-500">Answer your clients</span></span>
        </Link>
      </div>
    </div>
  );
}

function TrainerDiets({ slug }: { slug: string }) {
  const [plans, setPlans] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const load = useCallback(() => {
    setLoading(true); setError('');
    api('/gym/diet-plans', { tenant: slug }).then((r) => setPlans(r.plans || [])).catch((e) => setError(e.message || 'Could not load diet plans.')).finally(() => setLoading(false));
  }, [slug]);
  useEffect(() => { load(); }, [load]);

  return (
    <div>
      <PageHeader title="Diet plans" subtitle="Nutrition plans available at your gym. Assign a plan from a client's profile." />
      {loading && plans.length === 0 ? <PageLoader label="Loading diet plans…" /> : error && plans.length === 0 ? <ErrorState message={error} onRetry={load} /> : plans.length === 0 ? (
        <EmptyState icon={<Salad size={20} />} title="No diet plans yet" text="Your gym owner or nutritionist can create diet plans." />
      ) : (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {plans.map((p) => (
            <div key={p.id} className="card flex flex-col p-5">
              <div className="flex items-start justify-between gap-2">
                <div><h3 className="text-[15.5px] font-extrabold text-slate-900">{p.name}</h3><p className="mt-0.5 text-[12px] text-slate-500">{goalLabel(p.goal)}</p></div>
                <Badge tone={p.is_template ? 'purple' : 'green'}>{p.is_template ? 'Template' : 'Custom'}</Badge>
              </div>
              <p className="mt-3 line-clamp-2 min-h-[36px] text-[12.5px] leading-relaxed text-slate-500">{p.description || 'No description.'}</p>
              <div className="mt-4 grid grid-cols-4 gap-1.5 rounded-xl bg-slate-50 px-2.5 py-2.5 text-center text-[11px]">
                <div><p className="text-slate-400">kcal</p><p className="font-bold text-slate-900">{p.target_calories ?? '—'}</p></div>
                <div><p className="text-slate-400">Protein</p><p className="font-bold text-slate-900">{p.target_protein_g ?? '—'}g</p></div>
                <div><p className="text-slate-400">Carbs</p><p className="font-bold text-slate-900">{p.target_carbs_g ?? '—'}g</p></div>
                <div><p className="text-slate-400">Fat</p><p className="font-bold text-slate-900">{p.target_fat_g ?? '—'}g</p></div>
              </div>
              <div className="mt-4 flex items-center justify-between border-t border-slate-100 pt-3.5 text-[12px]">
                <span className="text-slate-400">{p.meals_count ?? 0} meals · {p.assigned_count ?? 0} assigned</span>
                <Link href={`/gym/${slug}/trainer/clients`} className="font-bold text-slate-700 hover:underline">Assign from client →</Link>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

void BarChart3; void ExternalLink; void titleCase;
