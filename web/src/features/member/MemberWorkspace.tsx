'use client';

import { Suspense, useCallback, useEffect, useMemo, useState } from 'react';
import Link from 'next/link';
import { useParams, useRouter, useSearchParams } from 'next/navigation';
import {
  Activity,
  Apple,
  BookOpen,
  Camera,
  CheckCircle2,
  CreditCard,
  Download,
  Droplets,
  Dumbbell,
  Flame,
  Images,
  LayoutDashboard,
  LogOut,
  MessageSquare,
  Plus,
  Ruler,
  Salad,
  ShieldCheck,
  Target,
  Trash2,
  TrendingUp,
  Trophy,
  User,
} from 'lucide-react';
import { AppShell, type NavItem } from '@/components/Shell';
import { WeeklyBars } from '@/components/charts';
import { Badge, Button, Card, EmptyState, ErrorState, Field, Input, Modal, PageHeader, PageLoader, Progress, Select, StatCard, Textarea } from '@/components/ui';
import { useToast } from '@/components/Toast';
import { api, apiUrl, logoutRequest } from '@/lib/api';
import { cx, formatDate, formatDateTime, goalLabel, inr, statusTone, titleCase, todayISO } from '@/lib/format';
import { FoodLibrarySection, WorkoutGuideSection } from '@/features/library/FoodLibrary';

const KEYS = ['home', 'workouts', 'nutrition', 'progress', 'messages', 'food-library', 'workout-guide', 'library', 'membership', 'profile'] as const;
type Key = (typeof KEYS)[number];

export default function MemberPage() {
  return (
    <Suspense fallback={<div className="min-h-screen bg-[#F4F6F4]"><PageLoader label="Opening your fitness portal…" /></div>}>
      <MemberWorkspace />
    </Suspense>
  );
}

function MemberWorkspace() {
  const params = useParams<{ section?: string[] }>();
  const search = useSearchParams();
  const router = useRouter();
  const raw = params?.section?.[0] || 'home';
  const section: Key = (KEYS as readonly string[]).includes(raw) ? (raw as Key) : 'home';
  const gymSlug = search.get('gym') || '';
  const [me, setMe] = useState<any>(null);
  const [float, setFloat] = useState<any>(null);
  const [gym, setGym] = useState<any>(null);

  const call = useCallback(<T = any,>(path: string, opts: any = {}) => api<T>(path, { gym: gymSlug || undefined, ...opts }), [gymSlug]);

  useEffect(() => {
    api('/auth/me')
      .then((m) => {
        const ws = gymSlug ? (m.workspaces || []).find((w: any) => w.slug === gymSlug) : null;
        if (gymSlug && !ws) {
          router.replace('/app');
          return;
        }
        setMe(m);
      })
      .catch(() => router.replace(gymSlug ? `/gym/${gymSlug}/login` : '/login'));
  }, [gymSlug, router]);

  useEffect(() => {
    if (gymSlug) api(`/public/gym/${gymSlug}`).then(setGym).catch(() => {});
  }, [gymSlug]);

  const onLogout = async () => {
    try { await logoutRequest(); } catch { /* ignore */ }
    router.push(gymSlug ? `/gym/${gymSlug}/login` : '/login');
  };

  const base = gymSlug ? `/app?gym=${encodeURIComponent(gymSlug)}` : '/app';
  const href = (k: string) => (k === 'home' ? base : gymSlug ? `/app/${k}?gym=${encodeURIComponent(gymSlug)}` : `/app/${k}`);
  const nav: NavItem[] = useMemo(
    () => [
      { key: 'home', label: 'Home', href: href('home'), icon: LayoutDashboard, mobile: true },
      { key: 'workouts', label: 'Workouts', href: href('workouts'), icon: Dumbbell, mobile: true },
      { key: 'nutrition', label: 'Nutrition', href: href('nutrition'), icon: Salad, mobile: true },
      { key: 'progress', label: 'Progress', href: href('progress'), icon: TrendingUp, mobile: true },
      { key: 'messages', label: 'Messages', href: href('messages'), icon: MessageSquare },
      { key: 'food-library', label: 'Food Library', href: href('food-library'), icon: Apple, mobile: true },
      { key: 'workout-guide', label: 'Gym Guide', href: href('workout-guide'), icon: ShieldCheck },
      { key: 'library', label: 'Library', href: href('library'), icon: BookOpen },
      { key: 'membership', label: 'Membership', href: href('membership'), icon: CreditCard },
      { key: 'profile', label: 'Profile', href: href('profile'), icon: User, mobile: true },
    ],
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [gymSlug],
  );

  if (!me) return <div className="min-h-screen bg-[#F4F6F4]"><PageLoader label="Opening your fitness portal…" /></div>;

  const ws = gymSlug ? (me.workspaces || []).find((w: any) => w.slug === gymSlug) : null;
  const brandPrimary = gym?.branding?.primary_color || ws?.primary_color || '#6FCF3F';
  const brandName = gym?.gym?.name || ws?.name || 'JourneyFitDaily';
  const logoSrc = gym?.branding?.logo_url || ws?.logo_url || '';

  return (
    <AppShell
      nav={nav}
      active={section}
      theme="member"
      brand={ws ? { name: brandName, sub: 'Member portal', logoUrl: logoSrc || null, href: base, color: brandPrimary, accent: gym?.branding?.accent_color || brandPrimary, markOnly: !!logoSrc } : { name: 'JourneyFitDaily', sub: 'Fitness portal', href: base }}
      user={{ name: me.user?.full_name || 'Member', email: me.user?.email || '', role: ws ? `Member · ${brandName}` : me.premium ? 'Premium member' : 'Free member' }}
      onLogout={onLogout}
      headerNote={ws ? brandName : 'JourneyFitDaily'}
      topbarExtra={ws ? <Link href={`/gym/${gymSlug}`} className="hidden h-10 items-center rounded-xl border border-slate-200 bg-white px-3.5 text-[12.5px] font-semibold text-slate-600 hover:bg-slate-50 sm:inline-flex">{brandName}</Link> : undefined}
    >
      {section === 'home' && <HomeSection call={call} gymSlug={gymSlug} setFloat={setFloat} />}
      {section === 'workouts' && <WorkoutsSection call={call} />}
      {section === 'nutrition' && <NutritionSection call={call} />}
      {section === 'progress' && <ProgressSection call={call} />}
      {section === 'messages' && <MessagesSection call={call} gymSlug={gymSlug} />}
      {section === 'food-library' && <FoodLibrarySection call={call} />}
      {section === 'workout-guide' && <WorkoutGuideSection call={call} />}
      {section === 'library' && <LibrarySection call={call} />}
      {section === 'membership' && <MembershipSection call={call} gymSlug={gymSlug} />}
      {section === 'profile' && <ProfileSection call={call} me={me} gymSlug={gymSlug} />}
      {float}
    </AppShell>
  );
}

function useLoad<T = any>(fetcher: () => Promise<T>, deps: any[]) {
  const [data, setData] = useState<T | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const load = useCallback(() => {
    setLoading(true);
    setError('');
    fetcher()
      .then(setData)
      .catch((e) => setError(e.message || 'Could not load this data.'))
      .finally(() => setLoading(false));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, deps);
  useEffect(() => { load(); }, [load]);
  return { data, loading, error, load };
}

/* ==================== Home ==================== */

function HomeSection({ call, gymSlug, setFloat }: { call: any; gymSlug: string; setFloat: (v: any) => void }) {
  const { data, loading, error, load } = useLoad(() => call('/me/dashboard'), [call]);
  if (loading && !data) return <PageLoader label="Loading your dashboard…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  if (!data) return null;
  const s = data.summary || {};
  const u = data.user || {};
  const n = data.nutrition_today || {};
  const act = data.activity_today || {};
  const hour = new Date().getHours();
  const greeting = hour < 12 ? 'Good morning' : hour < 17 ? 'Good afternoon' : 'Good evening';
  const pct = (a: number, b: number) => (Number(b) > 0 ? Math.min(100, (Number(a || 0) / Number(b)) * 100) : 0);

  return (
    <div>
      <PageHeader
        eyebrow={data.gym?.name || 'JourneyFitDaily'}
        title={`${greeting}, ${u.first_name || 'there'}`}
        subtitle={data.gym ? `You're training with ${data.gym.name}${data.gym.trainer_name ? ` · Coach ${data.gym.trainer_name}` : ''}. Keep going!` : data.premium ? 'Your premium fitness dashboard.' : 'Your fitness dashboard.'}
        actions={<>
          <button className="btn btn-gym" onClick={() => setFloat(<LogWorkoutModal call={call} onClose={() => setFloat(null)} onSaved={() => { setFloat(null); load(); }} plans={data.plan ? [data.plan] : []} />)}><Dumbbell size={15} /> Log workout</button>
        </>}
      />
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Current weight" value={s.weight_kg ? `${s.weight_kg} kg` : '—'} hint={s.weight_change !== null && s.weight_change !== undefined ? `${Number(s.weight_change) > 0 ? '+' : ''}${s.weight_change} kg since last check` : 'Add a measurement'} icon={<Activity size={19} />} tone="navy" />
        <StatCard label="Workouts this week" value={s.workouts_this_week ?? 0} hint={`${s.minutes_this_week ?? 0} active minutes`} icon={<Dumbbell size={19} />} tone="green" />
        <StatCard label="Calories today" value={`${n.calories ?? 0}`} hint={`of ${n.target_calories ?? 0} kcal target`} icon={<Flame size={19} />} tone="amber" />
        <StatCard label="Movement streak" value={`${s.streak ?? 0} day${Number(s.streak || 0) === 1 ? '' : 's'}`} hint={`${act.steps ?? 0} steps · ${act.calories_burned ?? 0} kcal burned today`} icon={<TrendingUp size={19} />} tone="blue" />
      </div>

      <div className="mt-5 grid gap-5 xl:grid-cols-[1.2fr_.8fr]">
        <Card title="Today's workout" subtitle={data.today_day ? `${data.today_day.title}${data.today_day.focus ? ` · ${titleCase(data.today_day.focus)}` : ''}` : data.plan ? `${data.plan.name} · next session` : 'No workout planned for today'} action={<Link href={`${gymSlug ? '/app/workouts?gym=' + gymSlug : '/app/workouts'}`} className="text-xs font-bold text-slate-500 hover:text-slate-900">All workouts</Link>}>
          {data.today_day ? (
            <div>
              <div className="space-y-2.5">
                {(data.today_day.exercises || []).map((ex: any) => (
                  <div key={ex.id} className="flex items-center justify-between gap-3 rounded-xl border border-slate-200 px-4 py-3">
                    <div><p className="text-[13.5px] font-bold text-slate-800">{ex.name}</p><p className="text-[11.5px] text-slate-400">{ex.muscle_group ? titleCase(ex.muscle_group) : ''}{ex.equipment ? ` · ${ex.equipment}` : ''}</p></div>
                    <span className="shrink-0 text-[12px] font-semibold text-slate-600">{ex.sets} × {ex.reps}{ex.rest_seconds ? ` · ${ex.rest_seconds}s rest` : ''}</span>
                  </div>
                ))}
              </div>
              <button className="btn btn-gym mt-4" onClick={() => setFloat(<LogWorkoutModal call={call} onClose={() => setFloat(null)} onSaved={() => { setFloat(null); load(); }} plans={data.plan ? [data.plan] : []} defaultName={data.today_day.title} />)}><CheckCircle2 size={15} /> Mark as done</button>
            </div>
          ) : data.plan ? (
            <div><p className="text-[13px] text-slate-500">{data.plan.name} · {data.plan.days_per_week} days per week · {data.plan.weeks} weeks</p><Link href={`${gymSlug ? '/app/workouts?gym=' + gymSlug : '/app/workouts'}`} className="btn btn-gym mt-4">Open my plan</Link></div>
          ) : (
            <EmptyState className="border-0 bg-transparent" icon={<Dumbbell size={20} />} title="No plan yet" text="Choose a plan from the Workouts tab or log a quick session." />
          )}
        </Card>

        <Card title="Today's nutrition" subtitle="Calories & macros" action={<Link href={`${gymSlug ? '/app/nutrition?gym=' + gymSlug : '/app/nutrition'}`} className="text-xs font-bold text-slate-500 hover:text-slate-900">Log meal</Link>}>
          <div className="space-y-4">
            <div><div className="mb-1.5 flex justify-between text-[12.5px]"><span className="text-slate-500">Calories</span><span className="font-bold text-slate-900">{n.calories ?? 0} / {n.target_calories ?? 0} kcal</span></div><Progress value={pct(n.calories, n.target_calories)} /></div>
            {[['Protein', n.protein_g, n.target_protein_g, 'g'], ['Carbs', n.carbs_g, n.target_carbs_g, 'g'], ['Fat', n.fat_g, n.target_fat_g, 'g']].map(([l, a, b, u]: any) => (
              <div key={l}><div className="mb-1.5 flex justify-between text-[12.5px]"><span className="text-slate-500">{l}</span><span className="font-semibold text-slate-700">{Math.round(Number(a || 0))} / {b ?? 0}{u}</span></div><Progress value={pct(a, b)} /></div>
            ))}
            <div><div className="mb-1.5 flex justify-between text-[12.5px]"><span className="flex items-center gap-1.5 text-slate-500"><Droplets size={14} className="text-blue-500" /> Water</span><span className="font-semibold text-slate-700">{n.water_ml ?? 0} / {n.water_target_ml ?? 2500} ml</span></div><Progress value={pct(n.water_ml, n.water_target_ml)} /></div>
          </div>
        </Card>
      </div>

      <div className="mt-5 grid gap-5 xl:grid-cols-3">
        <Card title="Weekly activity" subtitle="Calories burned per day" className="xl:col-span-1">
          <WeeklyBars data={(data.weekly_activity || []).map((d: any) => ({ ...d, calories: d.calories_burned || 0 }))} dataKey="calories" height={150} color="#6FCF3F" />
          <div className="mt-2 flex justify-between text-[11px] text-slate-400"><span>{(data.weekly_activity || [])[0]?.label}</span><span>Today</span></div>
        </Card>
        <Card title="My goals" subtitle="Progress toward your targets" action={<Link href={`${gymSlug ? '/app/progress?gym=' + gymSlug : '/app/progress'}`} className="text-xs font-bold text-slate-500 hover:text-slate-900">Manage</Link>}>
          {(data.goals || []).length === 0 ? <EmptyState className="border-0 bg-transparent" icon={<Target size={19} />} title="No goals yet" text="Set a goal to stay focused." /> : (
            <div className="space-y-3.5">
              {(data.goals || []).slice(0, 4).map((g: any) => (
                <div key={g.id}>
                  <div className="mb-1.5 flex justify-between gap-2 text-[12.5px]"><span className="font-semibold text-slate-800">{g.title}</span><span className="shrink-0 text-slate-500">{g.current_value ?? 0} / {g.target_value ?? '—'} {g.unit || ''}</span></div>
                  <Progress value={Number(g.progress || 0)} />
                </div>
              ))}
            </div>
          )}
        </Card>
        <Card title="Recent workouts" subtitle="Your latest sessions" padded={false}>
          {(data.recent_logs || []).length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<Dumbbell size={19} />} title="No workouts logged yet" text="Log your first session to see it here." /> : (
            <ul className="divide-y divide-slate-50">
              {(data.recent_logs || []).slice(0, 5).map((l: any) => (
                <li key={l.id} className="flex items-center justify-between gap-3 px-5 py-3">
                  <div className="min-w-0"><p className="truncate text-[13px] font-semibold text-slate-800">{l.workout_name}</p><p className="text-[11.5px] text-slate-400">{formatDate(l.completed_at)} · {l.duration_mins || 0} min</p></div>
                  <span className="shrink-0 text-[12px] font-bold text-slate-700">{l.calories_burned || 0} kcal</span>
                </li>
              ))}
            </ul>
          )}
        </Card>
      </div>
    </div>
  );
}

/* ==================== Workouts ==================== */

function LogWorkoutModal({ call, plans, defaultName, onClose, onSaved }: { call: any; plans: any[]; defaultName?: string; onClose: () => void; onSaved: () => void }) {
  const [f, setF] = useState<any>({ workout_name: defaultName || '', duration_mins: 45, calories_burned: 300, notes: '' });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      await call('/me/workout-logs', { method: 'POST', body: { workout_name: f.workout_name, duration_mins: Number(f.duration_mins || 0), calories_burned: Number(f.calories_burned || 0), notes: f.notes, exercises: [] } });
      onSaved();
    } catch (err: any) { setError(err.message || 'Could not log workout.'); } finally { setBusy(false); }
  };
  return (
    <Modal open onClose={onClose} title="Log a workout" subtitle="Record a completed training session." size="sm"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="logw-form" loading={busy}>Save workout</Button></>}>
      <form id="logw-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <Field label="Workout name" required><Input value={f.workout_name} onChange={(e) => setF({ ...f, workout_name: e.target.value })} required placeholder="e.g. Upper Body Strength" /></Field>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Duration (min)"><Input type="number" min={1} value={f.duration_mins} onChange={(e) => setF({ ...f, duration_mins: e.target.value })} /></Field>
          <Field label="Calories burned"><Input type="number" min={0} value={f.calories_burned} onChange={(e) => setF({ ...f, calories_burned: e.target.value })} /></Field>
        </div>
        <Field label="Notes"><Textarea value={f.notes} onChange={(e) => setF({ ...f, notes: e.target.value })} rows={2} placeholder="How did it feel?" /></Field>
        {plans.length > 0 && <p className="text-[11.5px] text-slate-400">Tip: use the workout day name to keep your logs organised.</p>}
      </form>
    </Modal>
  );
}

function WorkoutsSection({ call }: { call: any }) {
  const { toast } = useToast();
  const { data, loading, error, load } = useLoad(() => call('/me/workouts'), [call]);
  const [logOpen, setLogOpen] = useState(false);
  const [busy, setBusy] = useState('');
  const [openDay, setOpenDay] = useState<any>(null);

  if (loading && !data) return <PageLoader label="Loading workouts…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  if (!data) return null;
  const plans: any[] = data.plans || [];
  const templates: any[] = data.templates || [];
  const logs: any[] = data.logs || [];

  const useTemplate = async (t: any) => {
    setBusy(t.id);
    try {
      await call('/me/workout-plans/from-template', { method: 'POST', body: { template_id: t.id } });
      toast(`"${t.name}" added to your plans.`);
      load();
    } catch (e: any) { toast(e.message || 'Could not add plan.', 'error'); } finally { setBusy(''); }
  };

  const delLog = async (l: any) => {
    if (!window.confirm('Delete this workout log?')) return;
    try { await call(`/me/workout-logs/${l.id}`, { method: 'DELETE' }); toast('Workout log removed.'); load(); } catch (e: any) { toast(e.message || 'Could not delete log.', 'error'); }
  };

  return (
    <div>
      <PageHeader title="Workouts" subtitle={data.is_gym_client ? 'Your gym workout plans and training history.' : 'Build your own routine or start from a template.'} actions={<Button variant="gym" onClick={() => setLogOpen(true)} icon={<Plus size={16} />}>Log workout</Button>} />

      <div className="grid gap-4 sm:grid-cols-3">
        <StatCard label="My plans" value={plans.length} hint={data.is_gym_client ? 'Assigned by your gym' : 'Personal plans'} icon={<Dumbbell size={19} />} tone="navy" />
        <StatCard label="Workouts this week" value={data.weekly_count ?? 0} hint="Keep the streak alive" icon={<Flame size={19} />} tone="green" />
        <StatCard label="Total logged" value={logs.length} hint="All time sessions" icon={<CheckCircle2 size={19} />} tone="blue" />
      </div>

      <div className="mt-5 grid gap-5 xl:grid-cols-[1.15fr_.85fr]">
        <div className="space-y-5">
          <Card title="My workout plans" subtitle="Tap a day to see exercises" padded={false}>
            {plans.length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<Dumbbell size={20} />} title="No workout plan yet" text={data.is_gym_client ? 'Your trainer has not assigned a plan yet. You can still log workouts.' : 'Pick a template on the right to get started.'} /> : (
              <div className="divide-y divide-slate-50">
                {plans.map((p: any) => (
                  <div key={p.id} className="p-5">
                    <div className="flex flex-wrap items-start justify-between gap-2">
                      <div><h3 className="text-[15px] font-extrabold text-slate-900">{p.name}</h3><p className="mt-0.5 text-[12px] text-slate-500">{goalLabel(p.goal)} · {titleCase(p.difficulty || 'all levels')} · {p.weeks} weeks · {p.days_per_week} days/week</p></div>
                      <Badge tone="green">Active</Badge>
                    </div>
                    {p.description && <p className="mt-2 text-[12.5px] leading-relaxed text-slate-500">{p.description}</p>}
                    <div className="mt-3 space-y-2">
                      {(p.days || []).map((d: any) => (
                        <div key={d.id} className="rounded-xl border border-slate-200">
                          <button type="button" onClick={() => setOpenDay(openDay === d.id ? null : d.id)} className="flex w-full items-center justify-between gap-3 px-4 py-2.5 text-left">
                            <span className="text-[13px] font-bold text-slate-800">{d.title || `Day ${d.day_number}`}{d.is_rest ? ' · Rest' : ''}</span>
                            <span className="text-[11.5px] font-semibold text-slate-400">{d.is_rest ? 'Recovery' : `${(d.exercises || []).length} exercises`} {openDay === d.id ? '▲' : '▼'}</span>
                          </button>
                          {openDay === d.id && (
                            <div className="space-y-2 border-t border-slate-100 px-4 py-3">
                              {d.is_rest ? <p className="text-[12.5px] text-slate-500">Rest day — stretch, walk and hydrate.</p> : (d.exercises || []).map((ex: any) => (
                                <div key={ex.id} className="flex items-center justify-between gap-3 text-[12.5px]">
                                  <span className="font-medium text-slate-700">{ex.name}<span className="block text-[11px] font-normal text-slate-400">{ex.muscle_group ? titleCase(ex.muscle_group) : ''}</span></span>
                                  <span className="shrink-0 font-semibold text-slate-600">{ex.sets} × {ex.reps}{ex.rest_seconds ? ` · ${ex.rest_seconds}s` : ''}</span>
                                </div>
                              ))}
                            </div>
                          )}
                        </div>
                      ))}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </Card>

          <Card title="Workout history" subtitle="Your logged sessions" padded={false}>
            {logs.length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<Flame size={20} />} title="No workouts logged yet" text="Log your first session with the button above." /> : (
              <ul className="divide-y divide-slate-50">
                {logs.slice(0, 15).map((l: any) => (
                  <li key={l.id} className="flex items-start justify-between gap-3 px-5 py-3.5">
                    <div className="min-w-0">
                      <p className="truncate text-[13px] font-bold text-slate-800">{l.workout_name}</p>
                      <p className="text-[11.5px] text-slate-400">{formatDateTime(l.completed_at)} · {l.duration_mins || 0} min · {l.calories_burned || 0} kcal</p>
                      {l.notes && <p className="mt-1 text-[12px] text-slate-500">{l.notes}</p>}
                      {l.trainer_feedback && <p className="mt-1.5 rounded-lg bg-lime-50 px-2.5 py-1.5 text-[12px] text-lime-800"><strong>Coach feedback:</strong> {l.trainer_feedback}</p>}
                    </div>
                    {l.user_id === l.user_id && <button onClick={() => delLog(l)} className="shrink-0 rounded-lg p-1.5 text-slate-400 hover:bg-red-50 hover:text-red-600" aria-label="Delete log"><Trash2 size={14} /></button>}
                  </li>
                ))}
              </ul>
            )}
          </Card>
        </div>

        <div className="space-y-5">
          {templates.length > 0 && (
            <Card title="Plan templates" subtitle="Ready-made programmes you can start" padded={false}>
              <ul className="divide-y divide-slate-50">
                {templates.map((t: any) => (
                  <li key={t.id} className="px-5 py-4">
                    <div className="flex items-start justify-between gap-3">
                      <div><p className="text-[13.5px] font-bold text-slate-900">{t.name}</p><p className="mt-0.5 text-[12px] text-slate-500">{goalLabel(t.goal)} · {titleCase(t.difficulty || 'all levels')} · {t.days_per_week} days/week · {t.weeks} weeks</p></div>
                      {t.is_global && <Badge tone="navy">JourneyFit</Badge>}
                    </div>
                    {t.description && <p className="mt-1.5 text-[12px] leading-relaxed text-slate-500">{t.description}</p>}
                    <Button variant="outline" size="sm" className="mt-3" loading={busy === t.id} onClick={() => useTemplate(t)} icon={<Plus size={13} />}>{t.is_global && !data.premium ? 'Add plan' : 'Use template'}</Button>
                  </li>
                ))}
              </ul>
            </Card>
          )}
          {templates.length === 0 && <Card><EmptyState className="border-0 bg-transparent" icon={<BookOpen size={19} />} title="No templates available" text="Templates from JourneyFitDaily will appear here." /></Card>}
        </div>
      </div>

      {logOpen && <LogWorkoutModal call={call} plans={plans} onClose={() => setLogOpen(false)} onSaved={() => { toast('Workout logged. Great job!'); setLogOpen(false); load(); }} />}
    </div>
  );
}

/* ==================== Nutrition ==================== */

function NutritionSection({ call }: { call: any }) {
  const { toast } = useToast();
  const { data, loading, error, load } = useLoad(() => call('/me/nutrition'), [call]);
  const [mealOpen, setMealOpen] = useState(false);
  const [f, setF] = useState<any>({ meal_type: 'breakfast', food_name: '', quantity: '', unit: 'g', calories: 300, protein_g: 20, carbs_g: 35, fat_g: 10, notes: '', photo_url: '' });
  const [photoFile, setPhotoFile] = useState<File | null>(null);
  const [photoPreview, setPhotoPreview] = useState('');
  const [busy, setBusy] = useState(false);
  const resetMealForm = () => {
    setF({ meal_type: 'breakfast', food_name: '', quantity: '', unit: 'g', calories: 300, protein_g: 20, carbs_g: 35, fat_g: 10, notes: '', photo_url: '' });
    setPhotoFile(null);
    setPhotoPreview('');
  };

  if (loading && !data) return <PageLoader label="Loading nutrition…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  if (!data) return null;
  const t = data.targets || {};
  const tot = data.totals || {};
  const pct = (a: number, b: number) => (Number(b) > 0 ? Math.min(100, (Number(a || 0) / Number(b)) * 100) : 0);
  const plan = data.plan;
  const logs: any[] = data.logs || [];

  const addWater = async (amount: number) => {
    try {
      await call('/me/hydration', { method: 'POST', body: { amount_ml: amount, log_date: todayISO() } });
      toast(`Added ${amount} ml of water.`);
      load();
    } catch (e: any) { toast(e.message || 'Could not log water.', 'error'); }
  };

  const addMeal = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true);
    try {
      let photoUrl = f.photo_url || '';
      if (photoFile) {
        const fd = new FormData();
        fd.append('photo', photoFile);
        const up = await call('/me/nutrition/photo', { method: 'POST', formData: fd });
        photoUrl = up.photo_url || '';
      }
      const body: any = { ...f, photo_url: photoUrl, log_date: todayISO(), calories: Number(f.calories || 0), protein_g: Number(f.protein_g || 0), carbs_g: Number(f.carbs_g || 0), fat_g: Number(f.fat_g || 0) };
      if (f.quantity !== '' && f.quantity !== null && f.quantity !== undefined) body.quantity = Number(f.quantity); else delete body.quantity;
      await call('/me/nutrition/logs', { method: 'POST', body });
      toast('Meal logged.');
      setMealOpen(false);
      resetMealForm();
      load();
    } catch (err: any) { toast(err.message || 'Could not log meal.', 'error'); } finally { setBusy(false); }
  };

  const delLog = async (l: any) => {
    try { await call(`/me/nutrition/logs/${l.id}`, { method: 'DELETE' }); toast('Meal removed.'); load(); } catch (e: any) { toast(e.message || 'Could not remove meal.', 'error'); }
  };

  return (
    <div>
      <PageHeader title="Nutrition" subtitle={plan ? `Following: ${plan.name} · ${plan.target_calories} kcal target` : 'Track your meals, macros and water.'} actions={<Button variant="gym" onClick={() => setMealOpen(true)} icon={<Plus size={16} />}>Log meal</Button>} />

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Calories" value={`${Math.round(Number(tot.calories || 0))}`} hint={`of ${t.calories ?? 0} kcal`} icon={<Flame size={19} />} tone="amber" />
        <StatCard label="Protein" value={`${Math.round(Number(tot.protein_g || 0))} g`} hint={`of ${t.protein_g ?? 0} g`} icon={<Salad size={19} />} tone="green" />
        <StatCard label="Carbs" value={`${Math.round(Number(tot.carbs_g || 0))} g`} hint={`of ${t.carbs_g ?? 0} g`} icon={<Activity size={19} />} tone="blue" />
        <StatCard label="Fat" value={`${Math.round(Number(tot.fat_g || 0))} g`} hint={`of ${t.fat_g ?? 0} g`} icon={<Droplets size={19} />} tone="navy" />
      </div>

      <div className="mt-5 grid gap-5 xl:grid-cols-[1fr_1fr]">
        <div className="space-y-5">
          <Card title="Today's progress" subtitle={formatDate(data.date)}>
            <div className="space-y-4">
              <div><div className="mb-1.5 flex justify-between text-[12.5px]"><span className="text-slate-500">Calories</span><span className="font-bold text-slate-900">{Math.round(Number(tot.calories || 0))} / {t.calories ?? 0} kcal</span></div><Progress value={pct(tot.calories, t.calories)} /></div>
              {[['Protein', tot.protein_g, t.protein_g, 'g'], ['Carbs', tot.carbs_g, t.carbs_g, 'g'], ['Fat', tot.fat_g, t.fat_g, 'g']].map(([l, a, b, u]: any) => (
                <div key={l}><div className="mb-1.5 flex justify-between text-[12.5px]"><span className="text-slate-500">{l}</span><span className="font-semibold text-slate-700">{Math.round(Number(a || 0))} / {b ?? 0}{u}</span></div><Progress value={pct(a, b)} /></div>
              ))}
            </div>
          </Card>

          <Card title="Water intake" subtitle={`${data.water_ml ?? 0} of ${t.water_ml ?? 2500} ml`}>
            <Progress value={pct(data.water_ml, t.water_ml)} className="h-2.5" />
            <div className="mt-4 flex flex-wrap gap-2">
              {[250, 500, 750].map((ml) => <Button key={ml} variant="outline" size="sm" onClick={() => addWater(ml)} icon={<Droplets size={14} className="text-blue-500" />}>+{ml} ml</Button>)}
            </div>
            <p className="mt-3 text-[12px] text-slate-500">{(data.hydration_logs || []).length} hydration {Number((data.hydration_logs || []).length) === 1 ? 'entry' : 'entries'} today.</p>
          </Card>

          <Card title="Daily suggestions" subtitle="Tips based on today's log">
            <ul className="space-y-2">
              {(data.suggestions || []).map((s: string, i: number) => (
                <li key={i} className="flex items-start gap-2 text-[12.5px] text-slate-600"><span className="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-lime-500" />{s}</li>
              ))}
            </ul>
          </Card>

          <Card title="Weekly calories" subtitle="Last 7 days" className="hidden xl:block">
            <WeeklyBars data={(data.weekly || []).map((d: any) => ({ label: d.label, calories: d.calories }))} dataKey="calories" height={150} color="#F97316" />
          </Card>
        </div>

        <div className="space-y-5">
          <Card title="Today's meals" subtitle={`${logs.length} logged`} padded={false}>
            {logs.length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<Salad size={20} />} title="No meals logged today" text="Log what you eat to track your calories and macros." action={<Button variant="gym" size="sm" onClick={() => setMealOpen(true)}>Log meal</Button>} /> : (
              <ul className="divide-y divide-slate-50">
                {logs.map((l: any) => (
                  <li key={l.id} className="flex items-start justify-between gap-3 px-5 py-3">
                    <div className="flex min-w-0 items-start gap-3">
                      {l.photo_url && <a href={l.photo_url} target="_blank" rel="noreferrer" className="shrink-0"><img src={l.photo_url} alt={l.food_name} className="h-14 w-14 rounded-xl object-cover" /></a>}
                      <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-2"><Badge tone="lime">{titleCase(l.meal_type)}</Badge><p className="text-[13px] font-bold text-slate-800">{l.food_name}</p></div>
                        <p className="mt-1 text-[11.5px] text-slate-400">{Number(l.quantity || 0) > 0 ? `${l.quantity} ${l.unit || 'g'} · ` : ''}{Math.round(Number(l.calories || 0))} kcal · P {Math.round(Number(l.protein_g || 0))}g · C {Math.round(Number(l.carbs_g || 0))}g · F {Math.round(Number(l.fat_g || 0))}g</p>
                        {l.notes && <p className="mt-0.5 text-[12px] text-slate-500">{l.notes}</p>}
                      </div>
                    </div>
                    <button onClick={() => delLog(l)} className="shrink-0 rounded-lg p-1.5 text-slate-400 hover:bg-red-50 hover:text-red-600" aria-label="Delete meal"><Trash2 size={14} /></button>
                  </li>
                ))}
              </ul>
            )}
          </Card>

          <Card title={plan ? `Diet plan · ${plan.name}` : 'Diet plan'} subtitle={plan ? `${plan.target_calories} kcal · P ${plan.target_protein_g}g · C ${plan.target_carbs_g}g · F ${plan.target_fat_g}g` : undefined} padded={false}>
            {!plan ? <EmptyState className="m-5 border-0 bg-transparent" icon={<Salad size={20} />} title="No diet plan assigned" text="Join a gym or ask your coach to assign a nutrition plan." /> : (
              <div className="divide-y divide-slate-50">
                {Object.entries((plan.meals || []).reduce((acc: any, m: any) => { const d = m.day_number || 1; (acc[d] = acc[d] || []).push(m); return acc; }, {})).map(([day, meals]: any) => (
                  <div key={day} className="px-5 py-4">
                    <p className="text-[11px] font-bold uppercase tracking-wide text-slate-400">Day {day}</p>
                    <div className="mt-2 space-y-2.5">
                      {meals.map((m: any) => (
                        <div key={m.id} className="flex items-start justify-between gap-3">
                          <div><p className="text-[13px] font-semibold text-slate-800">{titleCase(m.meal_type)} · {m.title}</p>{m.description && <p className="text-[12px] leading-relaxed text-slate-500">{m.description}</p>}</div>
                          <span className="shrink-0 text-[11.5px] font-semibold text-slate-500">{m.calories ?? 0} kcal</span>
                        </div>
                      ))}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </Card>
        </div>
      </div>

      <div className="mt-5 grid gap-5 xl:grid-cols-[1.4fr_.6fr]">
        <MealGallery call={call} />
        <Leaderboard call={call} />
      </div>

      {mealOpen && (
        <Modal open onClose={() => setMealOpen(false)} title="Log a meal" subtitle="Add what you ate to today's nutrition." size="md"
          footer={<><Button variant="outline" onClick={() => { setMealOpen(false); resetMealForm(); }}>Cancel</Button><Button variant="primary" type="submit" form="meal-log-form" loading={busy}>Log meal</Button></>}>
          <form id="meal-log-form" onSubmit={addMeal} className="space-y-4">
            <div className="grid gap-4 sm:grid-cols-2">
              <Field label="Meal"><Select value={f.meal_type} onChange={(e) => setF({ ...f, meal_type: e.target.value })}><option value="breakfast">Breakfast</option><option value="lunch">Lunch</option><option value="dinner">Dinner</option><option value="snack">Snack</option><option value="pre_workout">Pre-workout</option><option value="post_workout">Post-workout</option></Select></Field>
              <Field label="Food / meal name" required><Input value={f.food_name} onChange={(e) => setF({ ...f, food_name: e.target.value })} required placeholder="e.g. Paneer bhurji with roti" /></Field>
              <Field label="Quantity / weight"><Input type="number" min={0} step="any" value={f.quantity} onChange={(e) => setF({ ...f, quantity: e.target.value })} placeholder="e.g. 150" /></Field>
              <Field label="Unit"><Select value={f.unit} onChange={(e) => setF({ ...f, unit: e.target.value })}><option value="g">g (grams)</option><option value="ml">ml</option><option value="piece">piece</option><option value="bowl">bowl</option><option value="katori">katori</option><option value="plate">plate</option><option value="cup">cup</option><option value="roti">roti</option><option value="serving">serving</option></Select></Field>
              <Field label="Calories (kcal)" required><Input type="number" min={0} value={f.calories} onChange={(e) => setF({ ...f, calories: e.target.value })} required /></Field>
              <Field label="Protein (g)"><Input type="number" min={0} value={f.protein_g} onChange={(e) => setF({ ...f, protein_g: e.target.value })} /></Field>
              <Field label="Carbs (g)"><Input type="number" min={0} value={f.carbs_g} onChange={(e) => setF({ ...f, carbs_g: e.target.value })} /></Field>
              <Field label="Fat (g)"><Input type="number" min={0} value={f.fat_g} onChange={(e) => setF({ ...f, fat_g: e.target.value })} /></Field>
            </div>
            <Field label="Meal photo" hint="PNG, JPG or WebP up to 5 MB. The photo is saved to your meal gallery.">
              <input
                type="file"
                accept="image/png,image/jpeg,image/webp"
                onChange={(e) => {
                  const file = e.target.files?.[0] || null;
                  if (photoPreview) URL.revokeObjectURL(photoPreview);
                  setPhotoFile(file);
                  setPhotoPreview(file ? URL.createObjectURL(file) : '');
                }}
                className="input py-1.5 text-[12px]"
              />
            </Field>
            {photoPreview && (
              <div className="flex items-center gap-3 rounded-xl border border-slate-100 bg-slate-50 p-2.5">
                <img src={photoPreview} alt="Meal preview" className="h-16 w-16 rounded-lg object-cover" />
                <button type="button" className="text-[12px] font-semibold text-slate-500 hover:text-red-600" onClick={() => { if (photoPreview) URL.revokeObjectURL(photoPreview); setPhotoFile(null); setPhotoPreview(''); }}>Remove photo</button>
              </div>
            )}
            <Field label="Notes"><Input value={f.notes} onChange={(e) => setF({ ...f, notes: e.target.value })} placeholder="Optional" /></Field>
          </form>
        </Modal>
      )}
    </div>
  );
}

function MealGallery({ call }: { call: any }) {
  const [period, setPeriod] = useState<'day' | 'month' | 'year'>('day');
  const [date, setDate] = useState(todayISO());
  const { data, loading, error, load } = useLoad(() => call(`/me/nutrition/history?period=${period}&date=${date}`), [call, period, date]);
  const photos: any[] = data?.photos || [];
  const days: any[] = data?.days || [];
  const tot = data?.totals || {};
  return (
    <Card title="Meal gallery" subtitle="View your meals and photos by day, month or year" padded={false}>
      <div className="flex flex-wrap items-center gap-2 border-b border-slate-100 px-5 py-3">
        <div className="flex gap-1.5">
          {(['day', 'month', 'year'] as const).map((p) => (
            <button key={p} type="button" onClick={() => setPeriod(p)} className={cx('rounded-lg px-3 py-1.5 text-[12px] font-semibold capitalize', period === p ? 'bg-[#0B1220] text-white' : 'bg-slate-100 text-slate-600 hover:bg-slate-200')}>{p}</button>
          ))}
        </div>
        <input type="date" value={date} onChange={(e) => setDate(e.target.value || todayISO())} className="input ml-auto w-auto py-1.5 text-[12px]" aria-label="Pick a date" />
      </div>
      {loading && !data ? <div className="p-5"><PageLoader label="Loading meals…" /></div> : error && !data ? <div className="p-5"><ErrorState message={error} onRetry={load} /></div> : data && (
        <div className="p-5">
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <div className="rounded-xl bg-slate-50 px-3 py-2.5"><p className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Meals</p><p className="text-[16px] font-extrabold text-slate-900">{tot.meal_count ?? 0}</p></div>
            <div className="rounded-xl bg-slate-50 px-3 py-2.5"><p className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Calories</p><p className="text-[16px] font-extrabold text-slate-900">{Math.round(Number(tot.calories || 0))} kcal</p></div>
            <div className="rounded-xl bg-slate-50 px-3 py-2.5"><p className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Protein</p><p className="text-[16px] font-extrabold text-slate-900">{Math.round(Number(tot.protein_g || 0))} g</p></div>
            <div className="rounded-xl bg-slate-50 px-3 py-2.5"><p className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Photos</p><p className="text-[16px] font-extrabold text-slate-900">{tot.photo_count ?? 0}</p></div>
          </div>
          <h4 className="mt-5 flex items-center gap-1.5 text-[12px] font-bold uppercase tracking-wide text-slate-400"><Camera size={13} /> Photos ({photos.length})</h4>
          {photos.length === 0 ? <p className="mt-2 text-[12.5px] text-slate-500">No meal photos in this {period}.</p> : (
            <div className="mt-2 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
              {photos.map((p: any) => (
                <a key={p.id} href={p.photo_url} target="_blank" rel="noreferrer" className="group overflow-hidden rounded-xl border border-slate-100 bg-slate-50">
                  <img src={p.photo_url} alt={p.food_name} className="h-28 w-full object-cover transition group-hover:scale-[1.02]" />
                  <div className="px-2.5 py-2">
                    <p className="truncate text-[12px] font-bold text-slate-800">{p.food_name}</p>
                    <p className="truncate text-[11px] text-slate-500">{formatDate(p.log_date)} · {Math.round(Number(p.calories || 0))} kcal{Number(p.quantity || 0) > 0 ? ` · ${p.quantity} ${p.unit || 'g'}` : ''}</p>
                  </div>
                </a>
              ))}
            </div>
          )}
          <h4 className="mt-5 flex items-center gap-1.5 text-[12px] font-bold uppercase tracking-wide text-slate-400"><Images size={13} /> Day-wise summary ({days.length})</h4>
          {days.length === 0 ? <p className="mt-2 text-[12.5px] text-slate-500">No meals logged in this {period}.</p> : (
            <div className="mt-2 overflow-x-auto">
              <table className="w-full min-w-[420px] text-left text-[12.5px]">
                <thead className="border-b border-slate-100 text-[11px] uppercase tracking-wide text-slate-400"><tr><th className="py-2 font-semibold">Date</th><th className="py-2 font-semibold">Meals</th><th className="py-2 font-semibold">Calories</th><th className="py-2 font-semibold">Protein</th><th className="py-2 font-semibold">Photos</th></tr></thead>
                <tbody className="divide-y divide-slate-50">
                  {days.slice(0, 90).map((d: any) => (
                    <tr key={d.date}><td className="py-2 font-semibold text-slate-700">{formatDate(d.date)}</td><td className="py-2 text-slate-600">{d.meal_count}</td><td className="py-2 text-slate-600">{Math.round(Number(d.calories || 0))} kcal</td><td className="py-2 text-slate-600">{Math.round(Number(d.protein_g || 0))} g</td><td className="py-2 text-slate-600">{d.photo_count}</td></tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      )}
    </Card>
  );
}

function Leaderboard({ call }: { call: any }) {
  const [period, setPeriod] = useState<'week' | 'month'>('week');
  const { data, loading, error, load } = useLoad(() => call(`/me/leaderboard?period=${period}`), [call, period]);
  const rows: any[] = data?.leaderboard || [];
  const me = data?.me || {};
  return (
    <Card title="Leaderboard" subtitle="Points for workouts, meals and water logged" padded={false}>
      <div className="flex gap-1.5 border-b border-slate-100 px-5 py-3">
        {(['week', 'month'] as const).map((p) => (
          <button key={p} type="button" onClick={() => setPeriod(p)} className={cx('rounded-lg px-3 py-1.5 text-[12px] font-semibold capitalize', period === p ? 'bg-[#0B1220] text-white' : 'bg-slate-100 text-slate-600 hover:bg-slate-200')}>{p}</button>
        ))}
      </div>
      {loading && !data ? <div className="p-5"><PageLoader label="Loading leaderboard…" /></div> : error && !data ? <div className="p-5"><ErrorState message={error} onRetry={load} /></div> : (
        <div className="p-5">
          <p className="mb-3 flex items-center gap-1.5 rounded-xl bg-lime-50 px-3 py-2 text-[12.5px] font-semibold text-lime-800"><Trophy size={14} /> Your rank: {me.rank > 0 ? `#${me.rank}` : '—'} · {me.points || 0} points</p>
          {rows.length === 0 ? <p className="text-[12.5px] text-slate-500">No activity yet. Log a meal or a workout to join the board.</p> : (
            <ul className="divide-y divide-slate-50">
              {rows.map((u: any) => (
                <li key={u.user_id} className="flex items-center justify-between gap-3 py-2.5">
                  <div className="flex min-w-0 items-center gap-2.5">
                    <span className={cx('flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-[11.5px] font-bold', u.rank === 1 ? 'bg-amber-100 text-amber-700' : u.rank === 2 ? 'bg-slate-200 text-slate-700' : u.rank === 3 ? 'bg-orange-100 text-orange-700' : 'bg-slate-100 text-slate-500')}>{u.rank}</span>
                    <div className="min-w-0"><p className="truncate text-[13px] font-bold text-slate-800">{u.full_name}{u.is_me ? ' (You)' : ''}</p><p className="text-[11px] text-slate-400">{u.workouts} workouts · {u.meals} meals · {u.water} water logs</p></div>
                  </div>
                  <span className="shrink-0 text-[13px] font-extrabold text-slate-900">{u.points} pts</span>
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </Card>
  );
}

/* ==================== Progress ==================== */

function ProgressSection({ call }: { call: any }) {
  const { toast } = useToast();
  const meas = useLoad(() => call('/me/measurements'), [call]);
  const goals = useLoad(() => call('/me/goals'), [call]);
  const assess = useLoad(() => call('/me/assessments'), [call]);
  const [mOpen, setMOpen] = useState(false);
  const [gOpen, setGOpen] = useState(false);
  const [m, setM] = useState<any>({ weight_kg: '', height_cm: '', body_fat_pct: '', muscle_mass_kg: '', waist_cm: '', chest_cm: '', notes: '' });
  const [g, setG] = useState<any>({ title: '', goal_type: 'weight_loss', target_value: '', current_value: '', unit: 'kg', target_date: '' });
  const [busy, setBusy] = useState('');

  if (meas.loading && !meas.data) return <PageLoader label="Loading your progress…" />;
  if (meas.error && !meas.data) return <ErrorState message={meas.error} onRetry={meas.load} />;
  const measurements: any[] = (meas.data?.measurements || []).slice().sort((a: any, b: any) => String(a.recorded_at).localeCompare(String(b.recorded_at)));
  const weightData = measurements.map((x: any) => ({ label: formatDate(x.recorded_at).slice(0, 6), weight: Number(x.weight_kg || 0) }));
  const goalList: any[] = goals.data?.goals || [];

  const addMeasure = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy('m');
    try {
      const body: any = { notes: m.notes || '' };
      ['weight_kg', 'height_cm', 'body_fat_pct', 'muscle_mass_kg', 'waist_cm', 'chest_cm'].forEach((k) => { if (m[k] !== '' && m[k] !== null) body[k] = Number(m[k]); });
      await call('/me/measurements', { method: 'POST', body });
      toast('Measurement saved.');
      setMOpen(false);
      setM({ weight_kg: '', height_cm: '', body_fat_pct: '', muscle_mass_kg: '', waist_cm: '', chest_cm: '', notes: '' });
      meas.load();
    } catch (err: any) { toast(err.message || 'Could not save measurement.', 'error'); } finally { setBusy(''); }
  };

  const addGoal = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy('g');
    try {
      const body: any = { title: g.title, goal_type: g.goal_type, unit: g.unit, status: 'active', target_date: g.target_date || '' };
      if (g.target_value !== '') body.target_value = Number(g.target_value);
      if (g.current_value !== '') body.current_value = Number(g.current_value);
      await call('/me/goals', { method: 'POST', body });
      toast('Goal added.');
      setGOpen(false);
      setG({ title: '', goal_type: 'weight_loss', target_value: '', current_value: '', unit: 'kg', target_date: '' });
      goals.load();
    } catch (err: any) { toast(err.message || 'Could not add goal.', 'error'); } finally { setBusy(''); }
  };

  const delGoal = async (x: any) => {
    if (!window.confirm(`Delete goal "${x.title}"?`)) return;
    try { await call(`/me/goals/${x.id}`, { method: 'DELETE' }); toast('Goal deleted.'); goals.load(); } catch (e: any) { toast(e.message || 'Could not delete goal.', 'error'); }
  };

  const latest = measurements[measurements.length - 1];
  const first = measurements[0];
  const change = latest && first ? Number(latest.weight_kg || 0) - Number(first.weight_kg || 0) : null;

  return (
    <div>
      <PageHeader title="Progress" subtitle="Track your body measurements, goals and fitness assessments."
        actions={<><Button variant="outline" onClick={() => setGOpen(true)} icon={<Target size={15} />}>Add goal</Button><Button variant="gym" onClick={() => setMOpen(true)} icon={<Ruler size={15} />}>Add measurement</Button></>} />

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Latest weight" value={latest?.weight_kg ? `${latest.weight_kg} kg` : '—'} hint={change !== null ? `${change > 0 ? '+' : ''}${change.toFixed(1)} kg overall` : 'Record a measurement'} icon={<Activity size={19} />} tone="navy" />
        <StatCard label="Body fat" value={latest?.body_fat_pct ? `${latest.body_fat_pct}%` : '—'} hint={latest?.bmi ? `BMI ${latest.bmi}` : ''} icon={<TrendingUp size={19} />} tone="green" />
        <StatCard label="Active goals" value={goalList.filter((x) => x.status === 'active').length} hint={`${goalList.length} total goals`} icon={<Target size={19} />} tone="blue" />
        <StatCard label="Measurements" value={measurements.length} hint={latest ? `Last ${formatDate(latest.recorded_at)}` : 'None yet'} icon={<Ruler size={19} />} tone="amber" />
      </div>

      <div className="mt-5 grid gap-5 xl:grid-cols-[1.15fr_.85fr]">
        <Card title="Weight trend" subtitle="Your weight over time">
          {weightData.length < 2 ? <EmptyState className="border-0 bg-transparent" icon={<TrendingUp size={20} />} title="Not enough data yet" text="Add at least two measurements to see your trend." /> : (
            <div className="flex h-[230px] items-end gap-2">
              {weightData.map((d: any, i: number) => {
                const max = Math.max(...weightData.map((x: any) => x.weight), 1);
                const min = Math.min(...weightData.map((x: any) => x.weight), 0) - 2;
                const h = Math.max(8, ((d.weight - min) / (max - min || 1)) * 100);
                return (
                  <div key={i} className="flex flex-1 flex-col items-center gap-1.5">
                    <span className="text-[10.5px] font-bold text-slate-600">{d.weight}</span>
                    <div className="w-full max-w-[42px] rounded-t-lg bg-gradient-to-t from-lime-500 to-lime-300" style={{ height: `${h}%`, minHeight: 8 }} title={`${d.label}: ${d.weight} kg`} />
                    <span className="text-[10px] text-slate-400">{d.label}</span>
                  </div>
                );
              })}
            </div>
          )}
        </Card>

        <Card title="My goals" subtitle="What you're working toward" padded={false}>
          {goalList.length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<Target size={20} />} title="No goals yet" text="Set a target to track your progress." action={<Button variant="outline" size="sm" onClick={() => setGOpen(true)}>Add goal</Button>} /> : (
            <ul className="divide-y divide-slate-50">
              {goalList.map((x: any) => (
                <li key={x.id} className="px-5 py-4">
                  <div className="flex items-start justify-between gap-3">
                    <div><p className="text-[13.5px] font-bold text-slate-800">{x.title}</p><p className="text-[11.5px] text-slate-400">{goalLabel(x.goal_type)} · {x.target_date ? `target ${formatDate(x.target_date)}` : 'no deadline'} · {titleCase(x.status)}</p></div>
                    <div className="flex items-center gap-1.5"><span className="text-[12px] font-bold text-slate-700">{x.current_value ?? 0} / {x.target_value ?? '—'} {x.unit || ''}</span><button onClick={() => delGoal(x)} className="rounded-lg p-1.5 text-slate-400 hover:bg-red-50 hover:text-red-600" aria-label="Delete goal"><Trash2 size={14} /></button></div>
                  </div>
                  <Progress value={Number(x.progress || 0)} className="mt-2" />
                </li>
              ))}
            </ul>
          )}
        </Card>
      </div>

      <div className="mt-5 grid gap-5 xl:grid-cols-[1fr_1fr]">
        <Card title="Measurement history" padded={false}>
          {measurements.length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<Ruler size={20} />} title="No measurements yet" text="Add your first measurement to begin tracking." /> : (
            <div className="overflow-x-auto">
              <table className="w-full min-w-[520px] text-left text-[13px]">
                <thead className="border-b border-slate-100 bg-slate-50/60 text-[11px] uppercase tracking-wide text-slate-400"><tr><th className="px-5 py-2.5 font-semibold">Date</th><th className="px-3 py-2.5 font-semibold">Weight</th><th className="px-3 py-2.5 font-semibold">Body fat</th><th className="px-3 py-2.5 font-semibold">Waist</th><th className="px-5 py-2.5 font-semibold">BMI</th></tr></thead>
                <tbody className="divide-y divide-slate-50">
                  {measurements.slice().reverse().slice(0, 10).map((x: any) => (
                    <tr key={x.id}><td className="px-5 py-3 text-slate-600">{formatDate(x.recorded_at)}</td><td className="px-3 py-3 font-semibold text-slate-800">{x.weight_kg ? `${x.weight_kg} kg` : '—'}</td><td className="px-3 py-3 text-slate-600">{x.body_fat_pct ? `${x.body_fat_pct}%` : '—'}</td><td className="px-3 py-3 text-slate-600">{x.waist_cm ? `${x.waist_cm} cm` : '—'}</td><td className="px-5 py-3 text-slate-600">{x.bmi || '—'}</td></tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </Card>
        <Card title="Fitness assessments" subtitle="Recorded by you or your gym" padded={false}>
          {(assess.data?.assessments || []).length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<CheckCircle2 size={20} />} title="No assessments yet" text="Fitness test results will appear here." /> : (
            <ul className="divide-y divide-slate-50">
              {(assess.data?.assessments || []).map((a: any) => (
                <li key={a.id} className="px-5 py-3.5">
                  <div className="flex items-center justify-between gap-3"><p className="text-[13px] font-bold text-slate-800">Score {a.score ?? '—'} / 100</p><span className="text-[11.5px] text-slate-400">{formatDate(a.assessed_at)}</span></div>
                  <p className="mt-1 text-[12px] text-slate-500">{a.pushups ?? 0} push-ups · {a.situps ?? 0} sit-ups · {a.squats ?? 0} squats · plank {a.plank_seconds ?? 0}s · resting HR {a.resting_heart_rate ?? '—'} bpm</p>
                </li>
              ))}
            </ul>
          )}
        </Card>
      </div>

      {mOpen && (
        <Modal open onClose={() => setMOpen(false)} title="Add measurement" subtitle="Log your body measurements." size="md" footer={<><Button variant="outline" onClick={() => setMOpen(false)}>Cancel</Button><Button variant="primary" type="submit" form="mm-form" loading={busy === 'm'}>Save measurement</Button></>}>
          <form id="mm-form" onSubmit={addMeasure} className="grid gap-4 sm:grid-cols-2">
            {[['weight_kg', 'Weight (kg)'], ['height_cm', 'Height (cm)'], ['body_fat_pct', 'Body fat (%)'], ['muscle_mass_kg', 'Muscle mass (kg)'], ['waist_cm', 'Waist (cm)'], ['chest_cm', 'Chest (cm)']].map(([k, l]) => (
              <Field key={k} label={l}><Input type="number" step="0.1" value={m[k]} onChange={(e) => setM({ ...m, [k]: e.target.value })} placeholder="—" /></Field>
            ))}
            <Field label="Notes" className="sm:col-span-2"><Input value={m.notes} onChange={(e) => setM({ ...m, notes: e.target.value })} placeholder="Optional" /></Field>
          </form>
        </Modal>
      )}
      {gOpen && (
        <Modal open onClose={() => setGOpen(false)} title="Add a goal" subtitle="Set a target to work toward." size="md" footer={<><Button variant="outline" onClick={() => setGOpen(false)}>Cancel</Button><Button variant="primary" type="submit" form="goal-form" loading={busy === 'g'}>Add goal</Button></>}>
          <form id="goal-form" onSubmit={addGoal} className="grid gap-4 sm:grid-cols-2">
            <Field label="Goal title" required className="sm:col-span-2"><Input value={g.title} onChange={(e) => setG({ ...g, title: e.target.value })} required placeholder="e.g. Reach 72 kg" /></Field>
            <Field label="Goal type"><Select value={g.goal_type} onChange={(e) => setG({ ...g, goal_type: e.target.value })}><option value="weight_loss">Weight loss</option><option value="fat_loss">Fat loss</option><option value="muscle_gain">Muscle gain</option><option value="strength">Strength</option><option value="endurance">Endurance</option><option value="consistency">Consistency</option><option value="general_fitness">General fitness</option></Select></Field>
            <Field label="Unit"><Input value={g.unit} onChange={(e) => setG({ ...g, unit: e.target.value })} placeholder="kg, cm, workouts…" /></Field>
            <Field label="Current value"><Input type="number" step="0.1" value={g.current_value} onChange={(e) => setG({ ...g, current_value: e.target.value })} placeholder="e.g. 79" /></Field>
            <Field label="Target value" required><Input type="number" step="0.1" value={g.target_value} onChange={(e) => setG({ ...g, target_value: e.target.value })} required placeholder="e.g. 72" /></Field>
            <Field label="Target date" className="sm:col-span-2"><Input type="date" value={g.target_date} onChange={(e) => setG({ ...g, target_date: e.target.value })} /></Field>
          </form>
        </Modal>
      )}
    </div>
  );
}

/* ==================== Messages ==================== */

function MessagesSection({ call, gymSlug }: { call: any; gymSlug: string }) {
  const { data, loading, error, load } = useLoad(() => call('/me/messages'), [call]);
  const [text, setText] = useState('');
  const [busy, setBusy] = useState(false);
  if (loading && !data) return <PageLoader label="Loading messages…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  if (!data) return null;
  const msgs: any[] = data.messages || [];

  const send = async () => {
    if (!text.trim()) return;
    setBusy(true);
    try { await call('/me/messages', { method: 'POST', body: { body: text.trim() } }); setText(''); load(); } catch (e: any) { /* toast not needed */ } finally { setBusy(false); }
  };

  if (!data.available) {
    return (
      <div>
        <PageHeader title="Messages" subtitle="Talk to your gym and coach." />
        <EmptyState icon={<MessageSquare size={22} />} title="Messaging is for gym members" text={data.reason || 'Join a gym and your gym team can chat with you here.'} action={gymSlug ? undefined : <Link href="/#gyms" className="btn-primary">Find a gym</Link>} />
      </div>
    );
  }

  return (
    <div>
      <PageHeader title="Messages" subtitle={`Chat with ${data.gym?.name || 'your gym'}${data.coach?.full_name ? ` · Coach ${data.coach.full_name}` : ''}`} />
      <Card title={data.coach?.full_name || data.gym?.name || 'Conversation'} subtitle="Messages with your gym team" bodyClassName="flex h-[540px] flex-col p-0 sm:p-0">
        <div className="flex-1 space-y-3 overflow-y-auto bg-slate-50/60 p-5">
          {msgs.length === 0 && <p className="py-10 text-center text-[13px] text-slate-400">No messages yet. Say hello to your gym team!</p>}
          {msgs.map((m: any) => (
            <div key={m.id} className={cx('flex', m.mine ? 'justify-end' : 'justify-start')}>
              <div className={cx('max-w-[78%] rounded-2xl px-4 py-2.5 text-[13px] leading-relaxed shadow-sm', m.mine ? 'rounded-br-md bg-[#0B1220] text-white' : 'rounded-bl-md border border-slate-200 bg-white text-slate-700')}>
                {!m.mine && m.from_name && <p className="mb-1 text-[11px] font-bold text-slate-500">{m.from_name}</p>}
                <p className="whitespace-pre-wrap">{m.body}</p>
                <p className="mt-1 text-[10.5px] text-slate-400">{formatDateTime(m.created_at)}</p>
              </div>
            </div>
          ))}
        </div>
        <div className="border-t border-slate-100 bg-white p-3">
          <div className="flex items-end gap-2">
            <textarea value={text} onChange={(e) => setText(e.target.value)} onKeyDown={(e) => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); send(); } }} rows={2} placeholder="Type a message…" className="input min-h-[46px] flex-1 resize-none py-2.5" />
            <Button variant="primary" loading={busy} disabled={!text.trim()} onClick={send}>Send</Button>
          </div>
        </div>
      </Card>
    </div>
  );
}

/* ==================== Library ==================== */

function LibrarySection({ call }: { call: any }) {
  const { data, loading, error, load } = useLoad(() => call('/me/content'), [call]);
  const [article, setArticle] = useState<any>(null);
  const [open, setOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  if (loading && !data) return <PageLoader label="Loading library…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  const articles: any[] = data?.articles || [];

  const read = async (a: any) => {
    if (a.locked) { window.location.href = `${gymQuery()}/membership`; return; }
    setBusy(true);
    try {
      const r = await call(`/me/content/${a.slug}`);
      setArticle(r.article || a);
      setOpen(true);
    } catch {
      setArticle(a); setOpen(true);
    } finally { setBusy(false); }
  };
  const gymQuery = () => (typeof window !== 'undefined' && new URLSearchParams(window.location.search).get('gym') ? `/app?gym=${new URLSearchParams(window.location.search).get('gym')}` : '/app');

  return (
    <div>
      <PageHeader title="Library" subtitle="Expert articles on training, nutrition and healthy habits." />
      {articles.length === 0 ? <EmptyState icon={<BookOpen size={20} />} title="No articles yet" text="New articles will appear here." /> : (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          {articles.map((a) => (
            <button key={a.id} type="button" onClick={() => read(a)} className="card flex flex-col overflow-hidden text-left transition hover:-translate-y-0.5 hover:shadow-lg">
              <div className="relative h-36 bg-slate-100">
                {a.cover_image ? <img src={a.cover_image} alt="" className="h-full w-full object-cover" /> : <div className="flex h-full w-full items-center justify-center bg-gradient-to-br from-slate-800 to-slate-900 text-lime-400"><BookOpen size={32} /></div>}
                {a.locked && <span className="absolute right-3 top-3 rounded-full bg-[#0B1220] px-2.5 py-1 text-[10.5px] font-bold text-lime-400">Premium</span>}
              </div>
              <div className="flex flex-1 flex-col p-4">
                <Badge tone="lime" className="self-start">{titleCase(a.category)}</Badge>
                <h3 className="mt-2 text-[14px] font-extrabold leading-snug text-slate-900">{a.title}</h3>
                <p className="mt-1.5 line-clamp-3 flex-1 text-[12.5px] leading-relaxed text-slate-500">{a.excerpt}</p>
                <p className="mt-3 text-[11.5px] text-slate-400">{a.author_name} · {a.read_minutes} min read</p>
              </div>
            </button>
          ))}
        </div>
      )}
      {open && article && (
        <Modal open onClose={() => setOpen(false)} title={article.title} subtitle={`${article.author_name || 'JourneyFitDaily'} · ${article.read_minutes || 3} min read`} size="lg">
          {article.cover_image && <img src={article.cover_image} alt="" className="mb-4 h-52 w-full rounded-2xl object-cover" />}
          {article.excerpt && <p className="mb-3 text-[14px] font-medium leading-relaxed text-slate-700">{article.excerpt}</p>}
          <div className="whitespace-pre-wrap text-[13.5px] leading-relaxed text-slate-600">{article.content || article.body || 'Full article content is not available in this preview.'}</div>
        </Modal>
      )}
      {busy && <p className="mt-3 text-center text-[12px] text-slate-400">Opening article…</p>}
    </div>
  );
}

/* ==================== Membership ==================== */

function MembershipSection({ call, gymSlug }: { call: any; gymSlug: string }) {
  const { toast } = useToast();
  const router = useRouter();
  const { data, loading, error, load } = useLoad(() => call('/me/subscription'), [call]);
  const [cycle, setCycle] = useState<'monthly' | 'yearly'>('monthly');
  const [busy, setBusy] = useState('');

  if (loading && !data) return <PageLoader label="Loading membership…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  if (!data) return null;

  const sub = data.subscription;
  const gym = data.gym;
  const memberships: any[] = data.memberships || [];
  const gymInvoices: any[] = data.gym_invoices || [];
  const invoices: any[] = data.invoices || [];
  const plans: any[] = (data.plans || []).filter((p: any) => p.audience === 'individual' || !p.audience);

  const checkout = async (p: any) => {
    setBusy(p.id);
    try {
      const r = await call('/me/subscription/checkout', { method: 'POST', body: { plan_id: p.id, billing_cycle: cycle } });
      if (r.redirect) router.push(r.redirect);
      else if (r.invoice_id) router.push(`/checkout/${r.invoice_id}`);
      else { toast('Checkout created. Check your invoices.'); load(); }
    } catch (e: any) { toast(e.message || 'Could not start checkout.', 'error'); } finally { setBusy(''); }
  };

  return (
    <div>
      <PageHeader title="Membership & billing" subtitle="Your plans, invoices and premium subscription." />

      {gym && (
        <div className="mb-5 grid gap-5 xl:grid-cols-[1fr_1.2fr]">
          <div className="relative overflow-hidden rounded-3xl bg-[#0B1220] p-6 text-white">
            <div className="pointer-events-none absolute -right-16 -top-16 h-56 w-56 rounded-full bg-lime-500/25 blur-3xl" />
            <div className="relative">
              <p className="text-[11px] font-bold uppercase tracking-[0.16em]" style={{ color: gym.primary_color || '#6FCF3F' }}>{gym.name} membership</p>
              {memberships.length === 0 ? (
                <><h2 className="font-display mt-2 text-[26px] font-extrabold">No active membership</h2><p className="mt-2 text-[13px] text-slate-300">Ask your gym team to add a membership for you.</p><Link href={`/gym/${gymSlug}`} className="btn-white mt-4">Visit gym site</Link></>
              ) : (
                <>
                  <div className="mt-2 flex flex-wrap items-center gap-2.5"><h2 className="font-display text-[28px] font-extrabold tracking-tight">{memberships[0].plan_name}</h2><Badge tone={statusTone(memberships[0].status) as any} dot>{titleCase(memberships[0].status)}</Badge></div>
                  <p className="mt-2 text-[13px] text-slate-300">{formatDate(memberships[0].start_date)} → {formatDate(memberships[0].end_date)} · {inr(memberships[0].total)}</p>
                  <div className="mt-4 grid gap-3 text-[12.5px] text-slate-200 sm:grid-cols-2">
                    {gym.trainer_name && <p>Trainer: <strong className="text-white">{gym.trainer_name}</strong></p>}
                    {gym.nutritionist_name && <p>Nutritionist: <strong className="text-white">{gym.nutritionist_name}</strong></p>}
                  </div>
                  {memberships.length > 1 && <p className="mt-3 text-[12px] text-slate-400">{memberships.length - 1} previous membership{memberships.length - 1 === 1 ? '' : 's'} on record.</p>}
                </>
              )}
            </div>
          </div>
          <Card title="Gym invoices" subtitle="Membership payments to your gym" padded={false}>
            {gymInvoices.length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<CreditCard size={20} />} title="No invoices yet" text="Your gym invoices will appear here." /> : (
              <ul className="max-h-[260px] divide-y divide-slate-50 overflow-y-auto">
                {gymInvoices.map((inv: any) => (
                  <li key={inv.id} className="flex items-center justify-between gap-3 px-5 py-3">
                    <div className="min-w-0"><p className="truncate text-[13px] font-semibold text-slate-800">{inv.description}</p><p className="text-[11.5px] text-slate-400"><span className="font-mono">{inv.number}</span> · {formatDate(inv.issued_at)}{inv.paid_at ? ` · paid ${formatDate(inv.paid_at)}` : ''}</p></div>
                    <div className="flex shrink-0 items-center gap-2.5">
                      {inv.status !== 'paid' && inv.status !== 'cancelled' && <Link href={`/checkout/${inv.id}${gymSlug ? `?gym=${gymSlug}` : ''}`} className="text-[12px] font-bold text-lime-700 hover:underline">Pay</Link>}
                      <Badge tone={statusTone(inv.status) as any}>{inv.status}</Badge>
                      <span className="w-20 text-right text-[13px] font-extrabold text-slate-900">{inr(inv.total)}</span>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </Card>
        </div>
      )}

      {sub && (
        <div className="mb-5 grid gap-5 xl:grid-cols-[1fr_1.2fr]">
          <div className="relative overflow-hidden rounded-3xl bg-[#0B1220] p-6 text-white">
            <div className="pointer-events-none absolute -right-16 -top-16 h-56 w-56 rounded-full bg-lime-500/25 blur-3xl" />
            <div className="relative">
              <p className="text-[11px] font-bold uppercase tracking-[0.16em] text-lime-400">JourneyFitDaily Premium</p>
              <div className="mt-2 flex flex-wrap items-center gap-2.5"><h2 className="font-display text-[28px] font-extrabold tracking-tight">{sub.plan_name}</h2><Badge tone={statusTone(sub.status) as any} dot>{titleCase(sub.status)}</Badge></div>
              <p className="mt-2 text-[13px] text-slate-300">{titleCase(sub.billing_cycle)} billing · <strong className="text-white">{inr(sub.amount)}</strong>{sub.status === 'trialing' && sub.trial_ends_at ? ` · trial ends ${formatDate(sub.trial_ends_at)}` : sub.current_period_end ? ` · renews ${formatDate(sub.current_period_end)}` : ''}</p>
            </div>
          </div>
          <Card title="Premium invoices" padded={false}>
            {invoices.length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<CreditCard size={20} />} title="No premium invoices yet" /> : (
              <ul className="max-h-[260px] divide-y divide-slate-50 overflow-y-auto">
                {invoices.map((inv: any) => (
                  <li key={inv.id} className="flex items-center justify-between gap-3 px-5 py-3">
                    <div className="min-w-0"><p className="truncate text-[13px] font-semibold text-slate-800">{inv.description}</p><p className="text-[11.5px] text-slate-400"><span className="font-mono">{inv.number}</span> · {formatDate(inv.issued_at)}</p></div>
                    <div className="flex shrink-0 items-center gap-2.5">
                      {inv.status !== 'paid' && inv.status !== 'cancelled' && <Link href={`/checkout/${inv.id}`} className="text-[12px] font-bold text-lime-700 hover:underline">Pay</Link>}
                      <Badge tone={statusTone(inv.status) as any}>{inv.status}</Badge>
                      <span className="w-20 text-right text-[13px] font-extrabold text-slate-900">{inr(inv.total)}</span>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </Card>
        </div>
      )}

      <Card title={sub ? 'Change your premium plan' : 'Go Premium'}
        subtitle="Unlock advanced programmes, progress insights and every article in the library."
        action={<div className="inline-flex rounded-xl border border-slate-200 bg-slate-50 p-1"><button type="button" onClick={() => setCycle('monthly')} className={cx('rounded-lg px-3 py-1.5 text-[12.5px] font-semibold', cycle === 'monthly' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500')}>Monthly</button><button type="button" onClick={() => setCycle('yearly')} className={cx('rounded-lg px-3 py-1.5 text-[12.5px] font-semibold', cycle === 'yearly' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500')}>Yearly</button></div>}>
        {plans.length === 0 ? <EmptyState className="border-0 bg-transparent" icon={<CreditCard size={20} />} title="No premium plans available" text="Premium plans will appear here when available." /> : (
          <div className="grid gap-4 md:grid-cols-2">
            {plans.map((p) => {
              const current = sub && p.code === sub.plan_code && sub.status === 'active';
              const price = cycle === 'yearly' ? p.price_yearly : p.price_monthly;
              return (
                <div key={p.id} className={cx('relative flex flex-col rounded-3xl border p-5', current ? 'border-[#0B1220] bg-slate-50' : 'border-slate-200 bg-white')}>
                  <div className="flex items-start justify-between gap-2"><div><h3 className="text-[16px] font-extrabold text-slate-900">{p.name}</h3><p className="mt-0.5 text-[12px] text-slate-500">{p.description}</p></div>{current && <Badge tone="navy">Current</Badge>}</div>
                  <div className="mt-3 flex items-end gap-1"><span className="font-display text-[28px] font-extrabold leading-none text-slate-900">{inr(price)}</span><span className="pb-0.5 text-[12px] text-slate-500">/ {cycle === 'yearly' ? 'year' : 'month'}</span></div>
                  {p.trial_days > 0 && <p className="mt-1 text-[12px] font-semibold text-emerald-600">{p.trial_days}-day free trial</p>}
                  <ul className="mt-3 flex-1 space-y-1.5 text-[12.5px] text-slate-600">{(p.features || []).slice(0, 4).map((f: string, i: number) => <li key={i} className="flex items-start gap-2"><CheckCircle2 size={13} className="mt-0.5 shrink-0 text-emerald-500" /> {f}</li>)}</ul>
                  <Button variant={current ? 'outline' : 'primary'} className="mt-4 w-full" disabled={!!current || !!busy} loading={busy === p.id} onClick={() => checkout(p)}>{current ? 'Your current plan' : sub ? `Switch to ${p.name}` : `Subscribe to ${p.name}`}</Button>
                </div>
              );
            })}
          </div>
        )}
        <p className="mt-4 text-[12px] text-slate-500">Sandbox checkout is used in this environment — no real money is charged.</p>
      </Card>
    </div>
  );
}

/* ==================== Profile ==================== */

function ProfileSection({ call, me, gymSlug }: { call: any; me: any; gymSlug: string }) {
  const { toast } = useToast();
  const router = useRouter();
  const { data, loading, error, load } = useLoad(() => call('/me/profile'), [call]);
  const [f, setF] = useState<any>(null);
  const [busy, setBusy] = useState('');

  useEffect(() => {
    if (data) {
      const u = data.user || {};
      const p = data.profile || {};
      const pref = data.preferences || {};
      setF({
        full_name: u.full_name || '', phone: u.phone || '', date_of_birth: p.date_of_birth ? String(p.date_of_birth).slice(0, 10) : '', gender: p.gender || '',
        height_cm: p.height_cm ?? '', goal: p.goal || 'general_fitness', activity_level: p.activity_level || 'moderate', medical_notes: p.medical_notes || '',
        health_consent: !!p.health_consent, email_notifications: pref.email_notifications !== false, push_notifications: pref.push_notifications !== false,
        sms_notifications: !!pref.sms_notifications, workout_reminders: pref.workout_reminders !== false,
      });
    }
  }, [data]);

  if (loading && !data) return <PageLoader label="Loading your profile…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  if (!data || !f) return null;
  const set = (k: string, v: any) => setF((c: any) => ({ ...c, [k]: v }));

  const save = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy('save');
    try {
      const body: any = {
        full_name: f.full_name, phone: f.phone, gender: f.gender, goal: f.goal, activity_level: f.activity_level, medical_notes: f.medical_notes, health_consent: f.health_consent,
        preferences: { email_notifications: f.email_notifications, push_notifications: f.push_notifications, sms_notifications: f.sms_notifications, workout_reminders: f.workout_reminders },
      };
      if (f.height_cm !== '' && f.height_cm !== null) body.height_cm = Number(f.height_cm);
      if (f.date_of_birth) body.date_of_birth = f.date_of_birth;
      await call('/me/profile', { method: 'PATCH', body });
      toast('Profile saved.');
      load();
    } catch (err: any) { toast(err.message || 'Could not save profile.', 'error'); } finally { setBusy(''); }
  };

  const exportData = async () => {
    setBusy('export');
    try {
      const res = await fetch(apiUrl('/me/export', { gym: gymSlug || undefined }), { credentials: 'same-origin' });
      if (!res.ok) throw new Error('Export failed.');
      const text = await res.text();
      const blob = new Blob([text], { type: 'application/json' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url; a.download = 'journeyfitdaily-my-data.json'; a.click();
      URL.revokeObjectURL(url);
      toast('Your data export has been downloaded.');
    } catch (e: any) { toast(e.message || 'Could not export data.', 'error'); } finally { setBusy(''); }
  };

  const deleteAccount = async () => {
    if (!window.confirm('Delete your account and personal data? This cannot be undone.')) return;
    setBusy('delete');
    try {
      await call('/me/account', { method: 'DELETE' });
      toast('Your account has been deleted.');
      await logoutRequest().catch(() => {});
      router.push('/');
    } catch (e: any) { toast(e.message || 'Could not delete account.', 'error'); setBusy(''); }
  };

  return (
    <div>
      <PageHeader title="Profile & settings" subtitle="Manage your personal details, health data consent and privacy." />
      <div className="grid gap-5 xl:grid-cols-[1.3fr_.7fr]">
        <form onSubmit={save} className="space-y-5">
          <Card title="Personal details">
            <div className="grid gap-4 sm:grid-cols-2">
              <Field label="Full name" required><Input value={f.full_name} onChange={(e) => set('full_name', e.target.value)} required /></Field>
              <Field label="Email"><Input value={data.user?.email || ''} disabled /></Field>
              <Field label="Phone"><Input value={f.phone} onChange={(e) => set('phone', e.target.value)} /></Field>
              <Field label="Date of birth"><Input type="date" value={f.date_of_birth} onChange={(e) => set('date_of_birth', e.target.value)} /></Field>
              <Field label="Gender"><Select value={f.gender} onChange={(e) => set('gender', e.target.value)}><option value="">Not set</option><option value="male">Male</option><option value="female">Female</option><option value="other">Other</option><option value="prefer_not_to_say">Prefer not to say</option></Select></Field>
              <Field label="Height (cm)"><Input type="number" step="0.1" value={f.height_cm} onChange={(e) => set('height_cm', e.target.value)} /></Field>
              <Field label="Fitness goal"><Select value={f.goal} onChange={(e) => set('goal', e.target.value)}><option value="fat_loss">Lose fat</option><option value="weight_loss">Lose weight</option><option value="muscle_gain">Build muscle</option><option value="strength">Strength</option><option value="endurance">Endurance</option><option value="general_fitness">General fitness</option></Select></Field>
              <Field label="Activity level"><Select value={f.activity_level} onChange={(e) => set('activity_level', e.target.value)}><option value="light">Lightly active</option><option value="moderate">Moderately active</option><option value="active">Very active</option><option value="very_active">Athlete</option></Select></Field>
              <Field label="Medical notes / injuries" className="sm:col-span-2"><Textarea value={f.medical_notes} onChange={(e) => set('medical_notes', e.target.value)} rows={2} placeholder="Anything your coach should know" /></Field>
            </div>
          </Card>

          <Card title="Health data consent">
            <label className="flex items-start gap-3 rounded-2xl border border-slate-200 bg-slate-50/60 p-4 text-[12.5px] leading-relaxed text-slate-600">
              <input type="checkbox" checked={f.health_consent} onChange={(e) => set('health_consent', e.target.checked)} className="mt-0.5 h-4 w-4 accent-slate-900" />
              <span><strong className="text-slate-800">I consent to health & fitness data processing.</strong> This lets your gym and JourneyFitDaily store your measurements, goals, workouts and nutrition logs to deliver your plans. You can withdraw consent at any time.</span>
            </label>
          </Card>

          <Card title="Notification preferences">
            <div className="grid gap-3 sm:grid-cols-2">
              {[['workout_reminders', 'Workout reminders', 'Daily nudges to train'], ['email_notifications', 'Email notifications', 'Receipts and important updates'], ['push_notifications', 'Push notifications', 'Messages and plan updates'], ['sms_notifications', 'SMS notifications', 'Critical alerts only']].map(([k, l, d]) => (
                <label key={k} className="flex cursor-pointer items-start gap-3 rounded-xl border border-slate-200 p-3.5 text-[13px]">
                  <input type="checkbox" checked={!!f[k]} onChange={(e) => set(k, e.target.checked)} className="mt-0.5 h-4 w-4 accent-slate-900" />
                  <span><span className="block font-semibold text-slate-800">{l}</span><span className="block text-[11.5px] text-slate-500">{d}</span></span>
                </label>
              ))}
            </div>
          </Card>

          <div className="flex justify-end"><Button variant="gym" type="submit" loading={busy === 'save'} icon={<CheckCircle2 size={15} />}>Save profile</Button></div>
        </form>

        <aside className="space-y-5">
          <Card title="Account">
            <div className="space-y-2 text-[13px]">
              <p className="flex justify-between gap-3"><span className="text-slate-500">Account email</span><span className="max-w-[60%] truncate font-semibold text-slate-800">{data.user?.email}</span></p>
              <p className="flex justify-between gap-3"><span className="text-slate-500">Premium</span><Badge tone={data.premium ? 'green' : 'slate'}>{data.premium ? 'Active' : 'Free'}</Badge></p>
              <p className="flex justify-between gap-3"><span className="text-slate-500">Gym portal</span><span className="font-semibold text-slate-800">{gymSlug || 'None'}</span></p>
              {data.platform_admin && <p className="pt-1"><Link href="/admin" className="font-bold text-slate-900 underline underline-offset-2">Open admin console →</Link></p>}
            </div>
          </Card>
          <Card title="Your data" subtitle="Privacy controls">
            <div className="space-y-3">
              <Button variant="outline" className="w-full" loading={busy === 'export'} onClick={exportData} icon={<Download size={15} />}>Export my data (JSON)</Button>
              <p className="text-[12px] leading-relaxed text-slate-500">Download a copy of your profile, measurements, workouts, nutrition logs and goals.</p>
            </div>
          </Card>
          <Card title="Delete account" subtitle="Permanent action">
            <p className="text-[12.5px] leading-relaxed text-slate-500">Deletes your personal data and signs you out. This cannot be undone.</p>
            <Button variant="danger" className="mt-3 w-full" loading={busy === 'delete'} onClick={deleteAccount} icon={<Trash2 size={15} />}>Delete my account</Button>
          </Card>
          <Card title="Session">
            <Button variant="outline" className="w-full" onClick={async () => { await logoutRequest().catch(() => {}); router.push(gymSlug ? `/gym/${gymSlug}/login` : '/login'); }} icon={<LogOut size={15} />}>Sign out</Button>
          </Card>
        </aside>
      </div>
    </div>
  );
}

void LogOut;
