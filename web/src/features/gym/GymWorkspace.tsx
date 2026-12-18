'use client';

import { useCallback, useEffect, useMemo, useState } from 'react';
import Link from 'next/link';
import { useParams, useRouter } from 'next/navigation';
import {
  ArrowDownRight,
  ArrowUpRight,
  BarChart3,
  Building2,
  CalendarCheck,
  ClipboardList,
  CreditCard,
  Dumbbell,
  ExternalLink,
  IndianRupee,
  LayoutDashboard,
  Megaphone,
  MessageSquare,
  RefreshCw,
  Salad,
  Settings,
  UserCog,
  Users,
} from 'lucide-react';
import { AppShell, type NavItem } from '@/components/Shell';
import { DonutChart, TrendChart } from '@/components/charts';
import { Badge, Button, Card, EmptyState, ErrorState, PageHeader, PageLoader, Progress, StatCard } from '@/components/ui';
import { api, logoutRequest } from '@/lib/api';
import { cx, formatDate, formatDateTime, goalLabel, inr, statusTone, timeAgo } from '@/lib/format';
import GymMembers from '@/features/gym/GymMembers';
import { GymBranches, GymPlans, GymStaff, GymTrainers } from '@/features/gym/GymCatalog';
import { GymDiets, GymWorkouts } from '@/features/gym/GymTraining';
import GymSettings from '@/features/gym/GymSettings';

const SECTION_KEYS = ['overview', 'members', 'trainers', 'plans', 'workouts', 'diets', 'messages', 'reports', 'branches', 'staff', 'settings'] as const;
type SectionKey = (typeof SECTION_KEYS)[number];

export default function GymWorkspace({ slug }: { slug: string }) {
  const params = useParams<{ section?: string[] }>();
  const router = useRouter();
  const sectionRaw = (params?.section?.[0] || 'overview') as string;
  const memberId = params?.section?.[1] || '';
  const section: SectionKey = (SECTION_KEYS as readonly string[]).includes(sectionRaw) ? (sectionRaw as SectionKey) : 'overview';
  const [me, setMe] = useState<any>(null);
  const [settings, setSettings] = useState<any>(null);
  const [unread, setUnread] = useState(0);
  const [fatal, setFatal] = useState('');

  const loadMeta = useCallback(async () => {
    try {
      const m = await api('/auth/me');
      const ws = (m.workspaces || []).find((w: any) => w.slug === slug && w.kind === 'staff');
      if (!ws) {
        router.replace('/login');
        return;
      }
      if (ws.role_code === 'trainer' || ws.role_code === 'nutritionist') {
        router.replace(`/gym/${slug}/trainer`);
        return;
      }
      setMe(m);
      api('/gym/settings', { tenant: slug }).then(setSettings).catch(() => {});
      api('/gym/messages/threads', { tenant: slug }).then((r) => setUnread((r.threads || []).reduce((a: number, t: any) => a + Number(t.unread || 0), 0))).catch(() => {});
    } catch {
      setFatal('Your session has expired. Please sign in again.');
    }
  }, [router, slug]);

  useEffect(() => {
    loadMeta();
  }, [loadMeta]);

  const onLogout = async () => {
    try {
      await logoutRequest();
    } catch {
      /* ignore */
    }
    router.push(`/gym/${slug}/login`);
  };

  const base = `/gym/${slug}/dashboard`;
  const nav: NavItem[] = useMemo(
    () => [
      { key: 'overview', label: 'Overview', href: base, icon: LayoutDashboard, mobile: true },
      { key: 'members', label: 'Members', href: `${base}/members`, icon: Users, mobile: true },
      { key: 'trainers', label: 'Trainers', href: `${base}/trainers`, icon: Dumbbell },
      { key: 'plans', label: 'Plans & offers', href: `${base}/plans`, icon: CreditCard },
      { key: 'workouts', label: 'Workouts', href: `${base}/workouts`, icon: ClipboardList },
      { key: 'diets', label: 'Nutrition', href: `${base}/diets`, icon: Salad },
      { key: 'messages', label: 'Messages', href: `${base}/messages`, icon: MessageSquare, badge: unread, mobile: true },
      { key: 'reports', label: 'Reports', href: `${base}/reports`, icon: BarChart3 },
      { key: 'branches', label: 'Branches', href: `${base}/branches`, icon: Building2 },
      { key: 'staff', label: 'Team', href: `${base}/staff`, icon: UserCog },
      { key: 'settings', label: 'Settings', href: `${base}/settings`, icon: Settings, mobile: true },
    ],
    [base, unread],
  );

  if (fatal) {
    return (
      <div className="flex min-h-screen flex-col items-center justify-center bg-[#F4F6F4] px-5 text-center">
        <p className="text-xl font-extrabold text-slate-900">{fatal}</p>
        <Link href={`/gym/${slug}/login`} className="btn-primary mt-5">Sign in</Link>
      </div>
    );
  }
  if (!me) return <div className="min-h-screen bg-[#F4F6F4]"><PageLoader label="Opening your gym workspace…" /></div>;

  const ws = (me.workspaces || []).find((w: any) => w.slug === slug);
  const branding = settings?.branding || {};
  const primary = branding.primary_color || ws?.primary_color || '#6FCF3F';
  const accent = branding.accent_color || primary;
  const gymName = settings?.profile?.name || ws?.name || 'Gym';
  const logoSrc = branding.logo_url || ws?.logo_url || '';

  return (
    <AppShell
      nav={nav}
      active={section}
      theme="gym"
      brand={{
        name: gymName,
        sub: ws?.role_name || 'Owner workspace',
        logoUrl: logoSrc || null,
        href: base,
        color: primary,
        accent,
        markOnly: !!logoSrc,
      }}
      user={{ name: me.user?.full_name || 'User', email: me.user?.email || '', role: ws?.role_name || 'Gym team' }}
      onLogout={onLogout}
      headerNote={gymName}
      topbarExtra={
        <a href={`/gym/${slug}`} target="_blank" rel="noreferrer" className="hidden h-10 items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3.5 text-[12.5px] font-semibold text-slate-600 transition hover:bg-slate-50 hover:text-slate-900 sm:inline-flex">
          <ExternalLink size={14} /> View site
        </a>
      }
    >
      {section === 'overview' && <GymOverview slug={slug} name={gymName} userName={me.user?.full_name || ''} />}
      {section === 'members' && <GymMembers slug={slug} memberId={memberId} />}
      {section === 'trainers' && <GymTrainers slug={slug} />}
      {section === 'plans' && <GymPlans slug={slug} />}
      {section === 'workouts' && <GymWorkouts slug={slug} />}
      {section === 'diets' && <GymDiets slug={slug} />}
      {section === 'messages' && <GymMessages slug={slug} onRead={() => api('/gym/messages/threads', { tenant: slug }).then((r) => setUnread((r.threads || []).reduce((a: number, t: any) => a + Number(t.unread || 0), 0))).catch(() => {})} />}
      {section === 'reports' && <GymReports slug={slug} />}
      {section === 'branches' && <GymBranches slug={slug} />}
      {section === 'staff' && <GymStaff slug={slug} />}
      {section === 'settings' && <GymSettings slug={slug} onSaved={loadMeta} />}
    </AppShell>
  );
}

/* ==================== Overview ==================== */

function GymOverview({ slug, name, userName }: { slug: string; name: string; userName: string }) {
  const [data, setData] = useState<any>(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);

  const load = useCallback(() => {
    setLoading(true);
    setError('');
    api('/gym/dashboard', { tenant: slug })
      .then(setData)
      .catch((e) => setError(e.message || 'Could not load the dashboard.'))
      .finally(() => setLoading(false));
  }, [slug]);

  useEffect(() => {
    load();
  }, [load]);

  if (loading && !data) return <PageLoader label="Loading dashboard…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  if (!data) return null;

  const s = data.stats || {};
  const monthName = new Date().toLocaleDateString('en-IN', { month: 'long' });
  const hour = new Date().getHours();
  const greeting = hour < 12 ? 'Good morning' : hour < 17 ? 'Good afternoon' : 'Good evening';
  const firstName = (userName || '').split(' ')[0];
  const growth = Number(s.revenue_growth_pct || 0);
  const monthly = data.monthly || [];
  const planDist = (data.plan_distribution || []).map((p: any) => ({ name: p.name || 'Other', value: Number(p.count || 0) }));

  return (
    <div>
      <PageHeader
        eyebrow={name}
        title={`${greeting}, ${firstName}`}
        subtitle={`Here's what's happening at ${name} in ${monthName}.`}
        actions={
          <>
            <Link href={`/gym/${slug}/dashboard/members?add=1`} className="btn btn-gym"><Users size={16} /> Add member</Link>
            <Button variant="outline" onClick={load} icon={<RefreshCw size={15} className={loading ? 'animate-spin' : ''} />}>Refresh</Button>
          </>
        }
      />

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Total members" value={Number(s.total_members || 0).toLocaleString('en-IN')} hint={`${s.active_members || 0} active · ${s.new_members_this_month || 0} new this month`} icon={<Users size={19} />} tone="navy" />
        <StatCard label="Revenue this month" value={inr(s.month_revenue)} hint={`${inr(s.total_revenue)} all time`} icon={<IndianRupee size={19} />} tone="green" trend={growth ? { value: `${growth > 0 ? '+' : ''}${growth}% vs last month`, up: growth >= 0 } : undefined} />
        <StatCard label="Check-ins today" value={Number(s.checkins_today || 0).toLocaleString('en-IN')} hint={`${s.attendance_rate ?? 0}% avg attendance rate`} icon={<CalendarCheck size={19} />} tone="blue" />
        <StatCard label="Team & locations" value={`${s.total_trainers || 0} / ${s.branches || 0}`} hint={`${s.total_trainers || 0} coaches · ${s.branches || 0} ${(s.branches || 0) === 1 ? 'branch' : 'branches'} · ${s.active_plans || 0} plans`} icon={<Dumbbell size={19} />} tone="amber" />
      </div>

      <div className="mt-5 grid gap-5 xl:grid-cols-[1.5fr_1fr]">
        <Card title="Revenue trend" subtitle="Monthly collected revenue" action={<span className="text-xs font-medium text-slate-400">Last {monthly.length} months</span>}>
          <TrendChart data={monthly} xKey="month" series={[{ key: 'revenue', label: 'Revenue', color: 'var(--gym-primary, #6FCF3F)' }]} money height={250} />
        </Card>
        <Card title="Plan distribution" subtitle="Active memberships by plan">
          <DonutChart data={planDist} centerLabel="members" height={215} />
          <div className="mt-3 space-y-1.5">
            {planDist.map((p: any, i: number) => (
              <div key={p.name} className="flex items-center justify-between text-[12.5px]">
                <span className="flex items-center gap-2 text-slate-600"><span className="h-2 w-2 rounded-full" style={{ background: ['#6FCF3F', '#0B1220', '#F97316', '#3B82F6', '#A855F7'][i % 5] }} /> {p.name}</span>
                <span className="font-semibold text-slate-800">{p.value}</span>
              </div>
            ))}
          </div>
        </Card>
      </div>

      <div className="mt-5 grid gap-5 xl:grid-cols-3">
        <Card title="Recent check-ins" subtitle="Latest member visits" action={<Link href={`/gym/${slug}/dashboard/members`} className="text-xs font-bold text-slate-500 hover:text-slate-900">All members</Link>} bodyClassName="p-0 sm:p-0">
          {(data.recent_checkins || []).length === 0 ? (
            <EmptyState className="m-5 border-0 bg-transparent" icon={<CalendarCheck size={19} />} title="No check-ins yet" text="Check-ins will show here as members visit." />
          ) : (
            <ul className="divide-y divide-slate-50">
              {(data.recent_checkins || []).slice(0, 6).map((c: any) => (
                <li key={c.id} className="flex items-center justify-between gap-3 px-5 py-3">
                  <div className="flex min-w-0 items-center gap-3">
                    <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-[var(--gym-primary-soft)] text-[12px] font-extrabold text-slate-800">{(c.name || '?').slice(0, 1)}</span>
                    <span className="min-w-0">
                      <span className="block truncate text-[13px] font-semibold text-slate-800">{c.name}</span>
                      <span className="block truncate text-[11.5px] text-slate-400">{c.branch || 'Main branch'}</span>
                    </span>
                  </div>
                  <span className="shrink-0 text-[11.5px] font-medium text-slate-400">{timeAgo(c.check_in_at)}</span>
                </li>
              ))}
            </ul>
          )}
        </Card>

        <Card title="Recent payments" subtitle="Latest membership collections" bodyClassName="p-0 sm:p-0">
          {(data.recent_payments || []).length === 0 ? (
            <EmptyState className="m-5 border-0 bg-transparent" icon={<IndianRupee size={19} />} title="No payments yet" text="Collected payments will appear here." />
          ) : (
            <ul className="divide-y divide-slate-50">
              {(data.recent_payments || []).slice(0, 6).map((p: any) => (
                <li key={p.id} className="flex items-center justify-between gap-3 px-5 py-3">
                  <div className="min-w-0">
                    <p className="truncate text-[13px] font-semibold text-slate-800">{p.payer || 'Member'}</p>
                    <p className="truncate text-[11.5px] text-slate-400">{p.description} · {p.method ? String(p.method).toUpperCase() : 'Paid'} · {timeAgo(p.paid_at)}</p>
                  </div>
                  <span className="shrink-0 text-[13px] font-extrabold text-emerald-700">+{inr(p.total)}</span>
                </li>
              ))}
            </ul>
          )}
        </Card>

        <Card title="Upcoming renewals" subtitle="Memberships expiring in the next 30 days">
          {(data.upcoming_renewals || []).length === 0 ? (
            <EmptyState className="border-0 bg-transparent" icon={<CalendarCheck size={19} />} title="No renewals due soon" text="You're all caught up on upcoming expiries." />
          ) : (
            <ul className="space-y-3">
              {(data.upcoming_renewals || []).slice(0, 6).map((r: any) => (
                <li key={r.client_id || r.id} className="flex items-center justify-between gap-3">
                  <div className="min-w-0">
                    <p className="truncate text-[13px] font-semibold text-slate-800">{r.name || r.full_name || r.client_name}</p>
                    <p className="text-[11.5px] text-slate-400">{r.plan_name || 'Membership'} · expires {formatDate(r.expiry_date || r.end_date)}</p>
                  </div>
                  <Link href={`/gym/${slug}/dashboard/members/${r.client_id || r.id}`} className="shrink-0 text-[12px] font-bold text-slate-600 hover:text-slate-900">View</Link>
                </li>
              ))}
            </ul>
          )}
        </Card>
      </div>

      <div className="mt-5 grid gap-4 sm:grid-cols-3">
        <Link href={`/gym/${slug}/dashboard/messages`} className="card flex items-center gap-4 p-5 transition hover:-translate-y-0.5 hover:shadow-lg">
          <span className="flex h-11 w-11 items-center justify-center rounded-2xl bg-[var(--gym-primary-soft)] text-slate-900"><Megaphone size={20} /></span>
          <span><span className="block text-[14px] font-bold text-slate-900">Message members</span><span className="block text-[12px] text-slate-500">Replies and announcements</span></span>
        </Link>
        <Link href={`/gym/${slug}/dashboard/workouts`} className="card flex items-center gap-4 p-5 transition hover:-translate-y-0.5 hover:shadow-lg">
          <span className="flex h-11 w-11 items-center justify-center rounded-2xl bg-blue-50 text-blue-700"><ClipboardList size={20} /></span>
          <span><span className="block text-[14px] font-bold text-slate-900">Workout plans</span><span className="block text-[12px] text-slate-500">Build and assign routines</span></span>
        </Link>
        <Link href={`/gym/${slug}/dashboard/reports`} className="card flex items-center gap-4 p-5 transition hover:-translate-y-0.5 hover:shadow-lg">
          <span className="flex h-11 w-11 items-center justify-center rounded-2xl bg-amber-50 text-amber-700"><BarChart3 size={20} /></span>
          <span><span className="block text-[14px] font-bold text-slate-900">Reports</span><span className="block text-[12px] text-slate-500">Revenue, attendance & members</span></span>
        </Link>
      </div>
    </div>
  );
}

/* ==================== Messages & announcements ==================== */

function GymMessages({ slug, onRead }: { slug: string; onRead: () => void }) {
  const [threads, setThreads] = useState<any[]>([]);
  const [active, setActive] = useState<any>(null);
  const [thread, setThread] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [threadLoading, setThreadLoading] = useState(false);
  const [reply, setReply] = useState('');
  const [sending, setSending] = useState(false);
  const [error, setError] = useState('');
  const [annOpen, setAnnOpen] = useState(false);
  const [ann, setAnn] = useState({ title: '', body: '', audience: 'clients' });
  const [annBusy, setAnnBusy] = useState(false);
  const [annMsg, setAnnMsg] = useState('');
  const [annError, setAnnError] = useState('');

  const loadThreads = useCallback(() => {
    setLoading(true);
    api('/gym/messages/threads', { tenant: slug })
      .then((r) => {
        const list = r.threads || [];
        setThreads(list);
        setActive((cur: any) => cur || list[0] || null);
      })
      .catch(() => setThreads([]))
      .finally(() => setLoading(false));
  }, [slug]);

  useEffect(() => {
    loadThreads();
  }, [loadThreads]);

  const openThread = useCallback(
    async (t: any) => {
      setActive(t);
      setThreadLoading(true);
      setThread(null);
      try {
        const r = await api(`/gym/members/${t.client_id}/messages`, { tenant: slug });
        setThread(r);
        onRead();
        loadThreads();
      } catch {
        setThread(null);
      } finally {
        setThreadLoading(false);
      }
    },
    [slug, onRead, loadThreads],
  );

  useEffect(() => {
    if (active?.client_id && !thread) openThread(active);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [active?.client_id]);

  const send = async () => {
    if (!active || !reply.trim()) return;
    setSending(true);
    setError('');
    try {
      await api(`/gym/members/${active.client_id}/messages`, { method: 'POST', tenant: slug, body: { body: reply.trim() } });
      setReply('');
      const r = await api(`/gym/members/${active.client_id}/messages`, { tenant: slug });
      setThread(r);
      loadThreads();
    } catch (e: any) {
      setError(e.message || 'Message could not be sent.');
    } finally {
      setSending(false);
    }
  };

  const sendAnnouncement = async (e: React.FormEvent) => {
    e.preventDefault();
    setAnnBusy(true);
    setAnnError('');
    setAnnMsg('');
    try {
      const r = await api('/gym/announcements', { method: 'POST', tenant: slug, body: ann });
      setAnnMsg(`Announcement sent to ${r.recipients ?? 'your members'}.`);
      setAnn({ title: '', body: '', audience: 'clients' });
      setAnnOpen(false);
    } catch (err: any) {
      setAnnError(err.message || 'Announcement could not be sent.');
    } finally {
      setAnnBusy(false);
    }
  };

  return (
    <div>
      <PageHeader
        title="Messages"
        subtitle="Reply to member questions and send announcements to everyone."
        actions={<Button variant="primary" onClick={() => { setAnnError(''); setAnnMsg(''); setAnnOpen(true); }} icon={<Megaphone size={16} />}>New announcement</Button>}
      />
      {annMsg && <div className="mb-4 rounded-xl border border-emerald-100 bg-emerald-50 px-4 py-3 text-[13px] font-medium text-emerald-700">{annMsg}</div>}

      <div className="grid gap-5 lg:grid-cols-[320px_1fr]">
        <Card title="Conversations" subtitle={`${threads.length} member${threads.length === 1 ? '' : 's'}`} padded={false}>
          {loading ? (
            <PageLoader label="Loading conversations…" />
          ) : threads.length === 0 ? (
            <EmptyState className="m-5" icon={<MessageSquare size={19} />} title="No conversations yet" text="When members message your gym, their conversations will appear here." />
          ) : (
            <ul className="max-h-[560px] divide-y divide-slate-50 overflow-y-auto">
              {threads.map((t) => (
                <li key={t.client_id}>
                  <button type="button" onClick={() => openThread(t)} className={cx('flex w-full items-start gap-3 px-4 py-3.5 text-left transition hover:bg-slate-50', active?.client_id === t.client_id && 'bg-[var(--gym-primary-soft)]/50')}>
                    <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-slate-900 text-[12px] font-extrabold text-white">{(t.name || '?').slice(0, 1)}</span>
                    <span className="min-w-0 flex-1">
                      <span className="flex items-center justify-between gap-2">
                        <span className="truncate text-[13.5px] font-bold text-slate-900">{t.name}</span>
                        <span className="shrink-0 text-[10.5px] text-slate-400">{t.last_message_at ? timeAgo(t.last_message_at) : ''}</span>
                      </span>
                      <span className="mt-0.5 line-clamp-1 block text-[12px] text-slate-500">{t.last_sender === 'staff' ? 'You: ' : ''}{t.last_message || 'No messages yet'}</span>
                    </span>
                    {Number(t.unread) > 0 && <span className="mt-1 flex h-5 min-w-5 items-center justify-center rounded-full bg-[var(--gym-primary)] px-1.5 text-[10px] font-extrabold text-[#08130A]">{t.unread}</span>}
                  </button>
                </li>
              ))}
            </ul>
          )}
        </Card>

        <Card
          title={active ? thread?.client?.full_name || active.name : 'Select a conversation'}
          subtitle={active ? `Goal: ${goalLabel(active.goal || thread?.client?.goal)}` : 'Choose a member on the left to read and reply.'}
          bodyClassName="flex h-[520px] flex-col p-0 sm:p-0"
          action={active && <Link href={`/gym/${slug}/dashboard/members/${active.client_id}`} className="text-xs font-bold text-slate-500 hover:text-slate-900">View profile</Link>}
        >
          {!active ? (
            <EmptyState className="m-6 flex-1" icon={<MessageSquare size={19} />} title="No conversation selected" text="Pick a member conversation to start messaging." />
          ) : threadLoading ? (
            <PageLoader label="Loading messages…" />
          ) : (
            <>
              <div className="flex-1 space-y-3 overflow-y-auto bg-slate-50/60 p-5">
                {(!thread?.messages || thread.messages.length === 0) && (
                  <p className="py-10 text-center text-[13px] text-slate-400">No messages yet. Start the conversation below.</p>
                )}
                {(thread?.messages || []).map((m: any) => {
                  const mine = m.sender_type === 'staff' || m.sender === 'staff' || m.is_staff || m.sender_kind === 'staff' || (m.sender_id && m.sender_id === thread?.staff?.id);
                  return (
                    <div key={m.id} className={cx('flex', mine ? 'justify-end' : 'justify-start')}>
                      <div className={cx('max-w-[78%] rounded-2xl px-4 py-2.5 text-[13px] leading-relaxed shadow-sm', mine ? 'rounded-br-md bg-[#0B1220] text-white' : 'rounded-bl-md border border-slate-200 bg-white text-slate-700')}>
                        <p className="whitespace-pre-wrap">{m.body}</p>
                        <p className={cx('mt-1 text-[10.5px]', mine ? 'text-slate-400' : 'text-slate-400')}>{formatDateTime(m.created_at)}</p>
                      </div>
                    </div>
                  );
                })}
              </div>
              {error && <p className="border-t border-red-100 bg-red-50 px-4 py-2 text-[12px] text-red-700">{error}</p>}
              <div className="border-t border-slate-100 bg-white p-3">
                <div className="flex items-end gap-2">
                  <textarea value={reply} onChange={(e) => setReply(e.target.value)} onKeyDown={(e) => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); send(); } }} rows={2} placeholder="Type a reply…" className="input min-h-[46px] flex-1 resize-none py-2.5" />
                  <Button variant="primary" loading={sending} disabled={!reply.trim()} onClick={send}>Send</Button>
                </div>
              </div>
            </>
          )}
        </Card>
      </div>

      {annOpen && (
        <div className="fixed inset-0 z-[100] flex items-center justify-center p-4">
          <div className="absolute inset-0 bg-slate-950/50 backdrop-blur-[2px]" onClick={() => setAnnOpen(false)} />
          <form onSubmit={sendAnnouncement} className="relative w-full max-w-lg overflow-hidden rounded-3xl bg-white shadow-2xl animate-fade-up">
            <div className="flex items-center justify-between border-b border-slate-100 px-6 py-4">
              <div>
                <h3 className="text-lg font-bold text-slate-900">New announcement</h3>
                <p className="text-sm text-slate-500">Sent as an in-app notification to your audience.</p>
              </div>
              <button type="button" onClick={() => setAnnOpen(false)} className="text-sm font-semibold text-slate-400 hover:text-slate-700">Close</button>
            </div>
            <div className="space-y-4 px-6 py-5">
              {annError && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] font-medium text-red-700">{annError}</p>}
              <div>
                <label className="label">Audience</label>
                <select value={ann.audience} onChange={(e) => setAnn({ ...ann, audience: e.target.value })} className="input">
                  <option value="clients">All members</option>
                  <option value="trainers">Trainers & nutritionists</option>
                  <option value="staff">All staff</option>
                  <option value="all">Everyone</option>
                </select>
              </div>
              <div>
                <label className="label">Title</label>
                <input value={ann.title} onChange={(e) => setAnn({ ...ann, title: e.target.value })} placeholder="e.g. Extended hours this weekend" className="input" required />
              </div>
              <div>
                <label className="label">Message</label>
                <textarea value={ann.body} onChange={(e) => setAnn({ ...ann, body: e.target.value })} rows={4} placeholder="Write your announcement…" className="input resize-y" required />
              </div>
            </div>
            <div className="flex items-center justify-end gap-2 border-t border-slate-100 bg-slate-50/60 px-6 py-4">
              <Button variant="outline" onClick={() => setAnnOpen(false)}>Cancel</Button>
              <Button type="submit" variant="primary" loading={annBusy} icon={<Megaphone size={15} />}>Send announcement</Button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}

/* ==================== Reports ==================== */

function GymReports({ slug }: { slug: string }) {
  const [data, setData] = useState<any>(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);
  const [range, setRange] = useState('all');

  const load = useCallback(() => {
    setLoading(true);
    setError('');
    api(`/gym/reports${range !== 'all' ? `?range=${range}` : ''}`, { tenant: slug })
      .then(setData)
      .catch((e) => setError(e.message || 'Could not load reports.'))
      .finally(() => setLoading(false));
  }, [slug, range]);

  useEffect(() => {
    load();
  }, [load]);

  if (loading && !data) return <PageLoader label="Crunching the numbers…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  if (!data) return null;

  const s = data.summary || {};
  const ms = data.membership_status || {};
  const statusData = [
    { name: 'Active', value: Number(ms.active || 0), color: '#6FCF3F' },
    { name: 'Frozen', value: Number(ms.frozen || 0), color: '#3B82F6' },
    { name: 'Pending', value: Number(ms.pending || 0), color: '#F59E0B' },
    { name: 'Expired', value: Number(ms.expired || 0), color: '#94A3B8' },
    { name: 'Cancelled', value: Number(ms.cancelled || 0), color: '#EF4444' },
  ].filter((x) => x.value > 0);

  return (
    <div>
      <PageHeader
        title="Reports"
        subtitle={`Business performance for ${data.scope === 'branch' ? 'your branch' : 'the whole gym'}${data.branch_name ? ` · ${data.branch_name}` : ''}.`}
        actions={
          <select value={range} onChange={(e) => setRange(e.target.value)} className="input w-auto min-w-[160px]">
            <option value="all">All time</option>
            <option value="30">Last 30 days</option>
            <option value="90">Last 90 days</option>
            <option value="180">Last 6 months</option>
            <option value="365">Last 12 months</option>
          </select>
        }
      />

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Total revenue" value={inr(s.total_revenue)} hint={`${inr(s.month_revenue)} this month`} icon={<IndianRupee size={19} />} tone="green" />
        <StatCard label="Active memberships" value={Number(s.active_memberships || 0).toLocaleString('en-IN')} hint={`${s.total_members || 0} total members`} icon={<Users size={19} />} tone="navy" />
        <StatCard label="Outstanding dues" value={inr(s.outstanding_amount)} hint={`${s.outstanding_count || 0} unpaid invoice${Number(s.outstanding_count || 0) === 1 ? '' : 's'}`} icon={<CreditCard size={19} />} tone="amber" />
        <StatCard label="Renewals due (30d)" value={Number(s.renewals_due_30d || 0).toLocaleString('en-IN')} hint={`${s.failed_payments || 0} failed payments`} icon={<CalendarCheck size={19} />} tone="blue" />
      </div>

      <div className="mt-5 grid gap-5 xl:grid-cols-2">
        <Card title="Revenue & new members" subtitle="Monthly collections and member growth">
          <TrendChart data={data.monthly || []} xKey="month" series={[{ key: 'revenue', label: 'Revenue', color: 'var(--gym-primary, #6FCF3F)' }, { key: 'new_members', label: 'New members', color: '#0B1220' }]} height={250} />
        </Card>
        <Card title="Attendance trend" subtitle="Monthly check-ins at the gym">
          <TrendChart data={data.attendance_monthly || []} xKey="month" series={[{ key: 'checkins', label: 'Check-ins', color: '#3B82F6' }]} height={250} />
        </Card>
        <Card title="Revenue by plan" subtitle="Collected revenue per membership plan">
          {(data.revenue_by_plan || []).length === 0 ? (
            <EmptyState icon={<CreditCard size={19} />} title="No plan revenue yet" text="Revenue will appear here after memberships are sold." />
          ) : (
            <div className="space-y-4">
              {(data.revenue_by_plan || []).map((p: any) => {
                const max = Math.max(...(data.revenue_by_plan || []).map((x: any) => Number(x.revenue || 0)), 1);
                return (
                  <div key={p.plan}>
                    <div className="mb-1.5 flex items-center justify-between text-[13px]">
                      <span className="font-semibold text-slate-700">{p.plan}</span>
                      <span className="text-slate-500"><span className="font-bold text-slate-900">{inr(p.revenue)}</span> · {p.memberships} sold</span>
                    </div>
                    <Progress value={(Number(p.revenue || 0) / max) * 100} />
                  </div>
                );
              })}
            </div>
          )}
        </Card>
        <Card title="Membership status" subtitle="Current state of all memberships">
          <DonutChart data={statusData} centerLabel="memberships" height={215} />
        </Card>
      </div>

      <div className="mt-5 grid gap-5 xl:grid-cols-2">
        <Card title="Most active members" subtitle="By gym check-ins in the last 30 days" padded={false}>
          {(data.top_members || []).length === 0 ? (
            <EmptyState className="m-5" icon={<Users size={19} />} title="No check-ins yet" text="Active members will be ranked here." />
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-left text-[13px]">
                <thead className="border-b border-slate-100 text-[11px] uppercase tracking-wide text-slate-400">
                  <tr><th className="px-5 py-2.5 font-semibold">Member</th><th className="px-3 py-2.5 font-semibold">Check-ins (30d)</th><th className="px-5 py-2.5 text-right font-semibold">Last visit</th></tr>
                </thead>
                <tbody className="divide-y divide-slate-50">
                  {(data.top_members || []).map((m: any, i: number) => (
                    <tr key={m.id}>
                      <td className="px-5 py-3"><Link href={`/gym/${slug}/dashboard/members/${m.id}`} className="font-semibold text-slate-800 hover:underline">{i + 1}. {m.name}</Link></td>
                      <td className="px-3 py-3 font-bold text-slate-900">{m.checkins_30d}</td>
                      <td className="px-5 py-3 text-right text-slate-500">{m.last_checkin ? formatDate(m.last_checkin) : '—'}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </Card>
        <Card title="Trainer performance" subtitle="Clients and engagement in the last 30 days" padded={false}>
          {(data.trainer_performance || []).length === 0 ? (
            <EmptyState className="m-5" icon={<Dumbbell size={19} />} title="No trainers yet" text="Add trainers to track their performance." />
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-left text-[13px]">
                <thead className="border-b border-slate-100 text-[11px] uppercase tracking-wide text-slate-400">
                  <tr><th className="px-5 py-2.5 font-semibold">Coach</th><th className="px-3 py-2.5 font-semibold">Clients</th><th className="px-3 py-2.5 font-semibold">Check-ins</th><th className="px-5 py-2.5 text-right font-semibold">Workouts</th></tr>
                </thead>
                <tbody className="divide-y divide-slate-50">
                  {(data.trainer_performance || []).map((t: any) => (
                    <tr key={t.id}>
                      <td className="px-5 py-3"><p className="font-semibold text-slate-800">{t.name}</p><p className="text-[11.5px] text-slate-400">{t.specialization || t.kind} · {t.branch || 'All branches'}</p></td>
                      <td className="px-3 py-3 font-bold text-slate-900">{t.clients}</td>
                      <td className="px-3 py-3 text-slate-600">{t.checkins_30d}</td>
                      <td className="px-5 py-3 text-right text-slate-600">{t.workouts_30d}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </Card>
      </div>

      <Card className="mt-5" title="Outstanding invoices" subtitle="Unpaid or failed membership invoices" padded={false}>
        {(data.outstanding_invoices || []).length === 0 ? (
          <EmptyState className="m-5 border-0 bg-transparent" icon={<CreditCard size={19} />} title="No outstanding invoices" text="All membership invoices are settled." />
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-[13px]">
              <thead className="border-b border-slate-100 text-[11px] uppercase tracking-wide text-slate-400">
                <tr><th className="px-5 py-2.5 font-semibold">Invoice</th><th className="px-3 py-2.5 font-semibold">Member</th><th className="px-3 py-2.5 font-semibold">Due</th><th className="px-3 py-2.5 font-semibold">Status</th><th className="px-5 py-2.5 text-right font-semibold">Amount</th></tr>
              </thead>
              <tbody className="divide-y divide-slate-50">
                {(data.outstanding_invoices || []).map((inv: any) => (
                  <tr key={inv.id}>
                    <td className="px-5 py-3"><p className="font-mono text-[12px] font-semibold text-slate-700">{inv.number}</p><p className="text-[11.5px] text-slate-400">{inv.description}</p></td>
                    <td className="px-3 py-3 text-slate-700">{inv.payer_name || inv.payer || '—'}</td>
                    <td className="px-3 py-3 text-slate-500">{formatDate(inv.due_date)}</td>
                    <td className="px-3 py-3"><Badge tone={statusTone(inv.status)}>{inv.status}</Badge></td>
                    <td className="px-5 py-3 text-right font-bold text-slate-900">{inr(inv.total)}</td>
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

export { GymReports, GymMessages, GymOverview };
/* helpers kept for overview/report imports */
void ArrowDownRight; void ArrowUpRight; void IndianRupee;
