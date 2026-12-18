'use client';

import { useCallback, useEffect, useState } from 'react';
import {
  ArrowLeft,
  CalendarDays,
  ClipboardList,
  Clock,
  Dumbbell,
  Edit3,
  Flame,
  Plus,
  Salad,
  Trash2,
  Users,
} from 'lucide-react';
import { useToast } from '@/components/Toast';
import { Badge, Button, Card, EmptyState, ErrorState, Field, Input, Modal, PageHeader, PageLoader, Select, StatCard, Textarea } from '@/components/ui';
import { api } from '@/lib/api';
import { cx, formatDate, goalLabel, titleCase } from '@/lib/format';

/* ==================== Workout plans ==================== */

export function GymWorkouts({ slug }: { slug: string }) {
  const { toast } = useToast();
  const [plans, setPlans] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [selected, setSelected] = useState<string>('');
  const [modal, setModal] = useState<{ open: boolean; plan: any }>({ open: false, plan: null });

  const load = useCallback(() => {
    setLoading(true);
    setError('');
    api('/gym/workout-plans', { tenant: slug })
      .then((r) => setPlans(r.plans || []))
      .catch((e) => setError(e.message || 'Could not load workout plans.'))
      .finally(() => setLoading(false));
  }, [slug]);

  useEffect(() => {
    load();
  }, [load]);

  if (selected) {
    return <WorkoutDetail slug={slug} planId={selected} onBack={() => { setSelected(''); load(); }} onEdit={(p) => setModal({ open: true, plan: p })} />;
  }

  const templates = plans.filter((p) => p.is_template);
  const custom = plans.filter((p) => !p.is_template);

  return (
    <div>
      <PageHeader
        title="Workout plans"
        subtitle="Build training programmes and assign them to members from their profile."
        actions={<Button variant="gym" onClick={() => setModal({ open: true, plan: null })} icon={<Plus size={16} />}>New workout plan</Button>}
      />
      <div className="grid gap-4 sm:grid-cols-3">
        <StatCard label="Total plans" value={plans.length} hint={`${templates.length} templates · ${custom.length} custom`} icon={<ClipboardList size={19} />} tone="navy" />
        <StatCard label="Active plans" value={plans.filter((p) => p.status === 'active').length} hint="Published and available" icon={<Flame size={19} />} tone="green" />
        <StatCard label="Member assignments" value={plans.reduce((a, p) => a + Number(p.assigned_count || 0), 0)} hint="Across all plans" icon={<Users size={19} />} tone="blue" />
      </div>

      {loading && plans.length === 0 ? <PageLoader label="Loading workout plans…" /> : error && plans.length === 0 ? <ErrorState message={error} onRetry={load} /> : plans.length === 0 ? (
        <EmptyState className="mt-5" icon={<ClipboardList size={20} />} title="No workout plans yet" text="Create your first training plan, add days and exercises." action={<Button variant="gym" onClick={() => setModal({ open: true, plan: null })}>New workout plan</Button>} />
      ) : (
        <div className="mt-5 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {plans.map((p) => (
            <button key={p.id} type="button" onClick={() => setSelected(p.id)} className="card flex flex-col p-5 text-left transition hover:-translate-y-0.5 hover:shadow-lg">
              <div className="flex items-start justify-between gap-2">
                <div className="min-w-0">
                  <h3 className="truncate text-[15.5px] font-extrabold text-slate-900">{p.name}</h3>
                  <p className="mt-0.5 text-[12px] text-slate-500">{goalLabel(p.goal)} · {p.difficulty ? titleCase(p.difficulty) : 'All levels'}</p>
                </div>
                <Badge tone={p.is_global ? 'navy' : p.is_template ? 'purple' : 'blue'}>{p.is_global ? 'JourneyFit' : p.is_template ? 'Template' : 'Custom'}</Badge>
              </div>
              <p className="mt-3 line-clamp-2 min-h-[36px] text-[12.5px] leading-relaxed text-slate-500">{p.description || 'No description.'}</p>
              <div className="mt-4 grid grid-cols-3 gap-2 rounded-xl bg-slate-50 px-3 py-2.5 text-center text-[11.5px]">
                <div><p className="text-slate-400">Days</p><p className="font-bold text-slate-900">{p.days_count ?? 0}</p></div>
                <div><p className="text-slate-400">Per week</p><p className="font-bold text-slate-900">{p.days_per_week ?? '—'}</p></div>
                <div><p className="text-slate-400">Assigned</p><p className="font-bold text-slate-900">{p.assigned_count ?? 0}</p></div>
              </div>
              <div className="mt-4 flex items-center justify-between border-t border-slate-100 pt-3.5 text-[12px]">
                <span className="text-slate-400">By {p.created_by_name || 'JourneyFitDaily'}</span>
                <span className="font-bold text-slate-700">Open builder →</span>
              </div>
            </button>
          ))}
        </div>
      )}

      {modal.open && (
        <WorkoutPlanModal
          slug={slug}
          plan={modal.plan}
          onClose={() => setModal({ open: false, plan: null })}
          onSaved={(id, msg) => { toast(msg); setModal({ open: false, plan: null }); if (!modal.plan && id) setSelected(id); else load(); }}
        />
      )}
    </div>
  );
}

function WorkoutPlanModal({ slug, plan, onClose, onSaved }: { slug: string; plan: any; onClose: () => void; onSaved: (id: string, msg: string) => void }) {
  const [f, setF] = useState<any>({
    name: plan?.name || '', description: plan?.description || '', goal: plan?.goal || 'general_fitness', difficulty: plan?.difficulty || 'beginner',
    weeks: plan?.weeks ?? 4, days_per_week: plan?.days_per_week ?? 3, is_template: plan?.is_template ?? false, status: plan?.status || 'active',
  });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const set = (k: string, v: any) => setF((c: any) => ({ ...c, [k]: v }));
  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true); setError('');
    try {
      const body = { ...f, weeks: Number(f.weeks || 4), days_per_week: Number(f.days_per_week || 3) };
      if (plan) {
        await api(`/gym/workout-plans/${plan.id}`, { method: 'PATCH', tenant: slug, body });
        onSaved(plan.id, 'Workout plan updated.');
      } else {
        const r = await api('/gym/workout-plans', { method: 'POST', tenant: slug, body });
        onSaved(r.id || r.plan_id || r.plan?.id || '', 'Workout plan created.');
      }
    } catch (err: any) {
      setError(err.message || 'Could not save workout plan.');
    } finally {
      setBusy(false);
    }
  };
  return (
    <Modal open onClose={onClose} title={plan ? 'Edit workout plan' : 'New workout plan'} subtitle="Set the goal, level and weekly schedule." size="md"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="wp-form" loading={busy}>{plan ? 'Save changes' : 'Create plan'}</Button></>}>
      <form id="wp-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <Field label="Plan name" required><Input value={f.name} onChange={(e) => set('name', e.target.value)} required placeholder="e.g. 4-Week Strength Builder" /></Field>
        <Field label="Description"><Textarea value={f.description} onChange={(e) => set('description', e.target.value)} rows={2} placeholder="What is this plan for?" /></Field>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Goal"><Select value={f.goal} onChange={(e) => set('goal', e.target.value)}><option value="fat_loss">Fat loss</option><option value="muscle_gain">Muscle gain</option><option value="strength">Strength</option><option value="endurance">Endurance</option><option value="general_fitness">General fitness</option></Select></Field>
          <Field label="Difficulty"><Select value={f.difficulty} onChange={(e) => set('difficulty', e.target.value)}><option value="beginner">Beginner</option><option value="intermediate">Intermediate</option><option value="advanced">Advanced</option></Select></Field>
          <Field label="Duration (weeks)"><Input type="number" min={1} max={52} value={f.weeks} onChange={(e) => set('weeks', e.target.value)} /></Field>
          <Field label="Days per week"><Input type="number" min={1} max={7} value={f.days_per_week} onChange={(e) => set('days_per_week', e.target.value)} /></Field>
          <Field label="Status"><Select value={f.status} onChange={(e) => set('status', e.target.value)}><option value="active">Active</option><option value="draft">Draft</option></Select></Field>
          <Field label="Template"><Select value={f.is_template ? 'yes' : 'no'} onChange={(e) => set('is_template', e.target.value === 'yes')}><option value="no">Custom plan</option><option value="yes">Save as template</option></Select></Field>
        </div>
      </form>
    </Modal>
  );
}

function WorkoutDetail({ slug, planId, onBack, onEdit }: { slug: string; planId: string; onBack: () => void; onEdit: (p: any) => void }) {
  const { toast } = useToast();
  const [plan, setPlan] = useState<any>(null);
  const [exercises, setExercises] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [dayOpen, setDayOpen] = useState(false);
  const [exDay, setExDay] = useState<any>(null);

  const load = useCallback(() => {
    setLoading(true); setError('');
    api(`/gym/workout-plans/${planId}`, { tenant: slug }).then((r) => setPlan(r.plan || r)).catch((e) => setError(e.message || 'Could not load plan.')).finally(() => setLoading(false));
  }, [slug, planId]);

  useEffect(() => { load(); }, [load]);
  useEffect(() => { api('/gym/exercises', { tenant: slug }).then((r) => setExercises(r.exercises || [])).catch(() => {}); }, [slug]);

  const delPlan = async () => {
    if (!window.confirm('Delete this workout plan? Member assignments for this plan will also be removed.')) return;
    try { await api(`/gym/workout-plans/${planId}`, { method: 'DELETE', tenant: slug }); toast('Workout plan deleted.'); onBack(); } catch (e: any) { toast(e.message || 'Could not delete plan.', 'error'); }
  };

  const delDay = async (d: any) => {
    if (!window.confirm(`Delete day ${d.day_number} — ${d.title}?`)) return;
    try { await api(`/gym/workout-days/${d.id}`, { method: 'DELETE', tenant: slug }); toast('Day deleted.'); load(); } catch (e: any) { toast(e.message || 'Could not delete day.', 'error'); }
  };

  const delEx = async (ex: any) => {
    if (!window.confirm(`Remove "${ex.name}" from this day?`)) return;
    try { await api(`/gym/workout-exercises/${ex.id}`, { method: 'DELETE', tenant: slug }); toast('Exercise removed.'); load(); } catch (e: any) { toast(e.message || 'Could not remove exercise.', 'error'); }
  };

  if (loading && !plan) return <PageLoader label="Loading workout plan…" />;
  if (error && !plan) return <div><button onClick={onBack} className="btn-outline btn-sm mb-4"><ArrowLeft size={14} /> All workout plans</button><ErrorState message={error} onRetry={load} /></div>;
  if (!plan) return null;
  const days: any[] = plan.days || [];

  return (
    <div>
      <button onClick={onBack} className="mb-4 inline-flex items-center gap-1.5 text-[13px] font-semibold text-slate-500 hover:text-slate-900"><ArrowLeft size={15} /> All workout plans</button>
      <div className="card overflow-hidden">
        <div className="h-2 w-full bg-[var(--gym-primary)]" />
        <div className="flex flex-col gap-4 p-5 sm:p-6 lg:flex-row lg:items-center lg:justify-between">
          <div>
            <div className="flex flex-wrap items-center gap-2">
              <h1 className="font-display text-[26px] font-extrabold tracking-tight text-slate-900">{plan.name}</h1>
              <Badge tone={plan.status === 'active' ? 'green' : 'amber'} dot>{titleCase(plan.status || 'active')}</Badge>
              {plan.is_template && <Badge tone="purple">Template</Badge>}
            </div>
            <p className="mt-1.5 max-w-2xl text-[13.5px] leading-relaxed text-slate-500">{plan.description || 'No description.'}</p>
            <div className="mt-3 flex flex-wrap gap-x-5 gap-y-1 text-[12.5px] text-slate-600">
              <span className="inline-flex items-center gap-1.5"><Flame size={14} /> {goalLabel(plan.goal)}</span>
              <span className="inline-flex items-center gap-1.5"><Dumbbell size={14} /> {titleCase(plan.difficulty || 'all levels')}</span>
              <span className="inline-flex items-center gap-1.5"><CalendarDays size={14} /> {plan.weeks} weeks · {plan.days_per_week} days/week</span>
              <span className="inline-flex items-center gap-1.5"><Users size={14} /> {plan.assigned_count ?? 0} assigned</span>
            </div>
          </div>
          <div className="flex flex-wrap gap-2">
            <Button variant="outline" onClick={() => onEdit(plan)} icon={<Edit3 size={15} />}>Edit plan</Button>
            <Button variant="danger" onClick={delPlan} icon={<Trash2 size={15} />}>Delete</Button>
            <Button variant="gym" onClick={() => setDayOpen(true)} icon={<Plus size={15} />}>Add day</Button>
          </div>
        </div>
      </div>

      {days.length === 0 ? (
        <EmptyState className="mt-5" icon={<CalendarDays size={20} />} title="No days in this plan yet" text="Add training days and fill them with exercises." action={<Button variant="gym" onClick={() => setDayOpen(true)} icon={<Plus size={15} />}>Add day</Button>} />
      ) : (
        <div className="mt-5 space-y-4">
          {days.map((d) => (
            <Card key={d.id} title={`Day ${d.day_number} · ${d.title || (d.is_rest ? 'Rest day' : 'Training')}`} subtitle={d.focus || (d.is_rest ? 'Recover and stretch' : '')}
              action={
                <div className="flex gap-1.5">
                  {!d.is_rest && <Button variant="outline" size="sm" onClick={() => setExDay(d)} icon={<Plus size={13} />}>Add exercise</Button>}
                  <Button variant="danger" size="sm" onClick={() => delDay(d)} icon={<Trash2 size={13} />} />
                </div>
              }>
              {d.is_rest ? (
                <p className="text-[13px] text-slate-500">Rest day — light walking, stretching and hydration recommended.</p>
              ) : (d.exercises || []).length === 0 ? (
                <p className="text-[13px] text-slate-400">No exercises yet. Add the first exercise for this day.</p>
              ) : (
                <div className="overflow-x-auto">
                  <table className="w-full min-w-[560px] text-left text-[13px]">
                    <thead className="border-b border-slate-100 text-[11px] uppercase tracking-wide text-slate-400">
                      <tr><th className="py-2 pr-3 font-semibold">Exercise</th><th className="px-2 py-2 font-semibold">Sets</th><th className="px-2 py-2 font-semibold">Reps</th><th className="px-2 py-2 font-semibold">Rest</th><th className="px-2 py-2 font-semibold">Load / Time</th><th className="py-2 pl-2 text-right font-semibold" /></tr>
                    </thead>
                    <tbody className="divide-y divide-slate-50">
                      {(d.exercises || []).map((ex: any) => (
                        <tr key={ex.id}>
                          <td className="py-2.5 pr-3"><p className="font-semibold text-slate-800">{ex.name}</p>{ex.muscle_group && <p className="text-[11.5px] text-slate-400">{titleCase(ex.muscle_group)}{ex.equipment ? ` · ${ex.equipment}` : ''}</p>}{ex.notes && <p className="text-[11.5px] italic text-slate-400">{ex.notes}</p>}</td>
                          <td className="px-2 py-2.5 font-bold text-slate-800">{ex.sets ?? '—'}</td>
                          <td className="px-2 py-2.5 text-slate-600">{ex.reps || '—'}</td>
                          <td className="px-2 py-2.5 text-slate-600">{ex.rest_seconds ? `${ex.rest_seconds}s` : '—'}</td>
                          <td className="px-2 py-2.5 text-slate-600">{ex.weight_kg ? `${ex.weight_kg} kg` : ex.duration_mins ? `${ex.duration_mins} min` : '—'}</td>
                          <td className="py-2.5 pl-2 text-right"><button type="button" onClick={() => delEx(ex)} className="rounded-lg p-1.5 text-slate-400 transition hover:bg-red-50 hover:text-red-600" aria-label="Remove exercise"><Trash2 size={14} /></button></td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </Card>
          ))}
        </div>
      )}

      {dayOpen && <AddDayModal slug={slug} planId={planId} nextNumber={days.length + 1} onClose={() => setDayOpen(false)} onSaved={() => { toast('Day added.'); setDayOpen(false); load(); }} />}
      {exDay && <AddExerciseModal slug={slug} day={exDay} exercises={exercises} onClose={() => setExDay(null)} onSaved={() => { toast('Exercise added.'); setExDay(null); load(); }} />}
    </div>
  );
}

function AddDayModal({ slug, planId, nextNumber, onClose, onSaved }: { slug: string; planId: string; nextNumber: number; onClose: () => void; onSaved: () => void }) {
  const [f, setF] = useState<any>({ title: '', focus: '', day_number: nextNumber, is_rest: false });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      await api(`/gym/workout-plans/${planId}/days`, { method: 'POST', tenant: slug, body: { title: f.title, focus: f.focus, day_number: Number(f.day_number || nextNumber), is_rest: f.is_rest } });
      onSaved();
    } catch (err: any) { setError(err.message || 'Could not add day.'); } finally { setBusy(false); }
  };
  return (
    <Modal open onClose={onClose} title="Add training day" subtitle="Group exercises into a day of the week." size="sm"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="day-form" loading={busy}>Add day</Button></>}>
      <form id="day-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <div className="grid grid-cols-2 gap-3">
          <Field label="Day number" required><Input type="number" min={1} value={f.day_number} onChange={(e) => setF({ ...f, day_number: e.target.value })} required /></Field>
          <Field label="Type"><Select value={f.is_rest ? 'rest' : 'workout'} onChange={(e) => setF({ ...f, is_rest: e.target.value === 'rest' })}><option value="workout">Workout day</option><option value="rest">Rest day</option></Select></Field>
        </div>
        <Field label="Title" required><Input value={f.title} onChange={(e) => setF({ ...f, title: e.target.value })} placeholder={f.is_rest ? 'Active recovery' : 'Push day'} required /></Field>
        <Field label="Focus"><Input value={f.focus} onChange={(e) => setF({ ...f, focus: e.target.value })} placeholder="e.g. Chest, shoulders & triceps" /></Field>
      </form>
    </Modal>
  );
}

function AddExerciseModal({ slug, day, exercises, onClose, onSaved }: { slug: string; day: any; exercises: any[]; onClose: () => void; onSaved: () => void }) {
  const [f, setF] = useState<any>({ exercise_id: exercises[0]?.id || '', sets: 3, reps: '10-12', rest_seconds: 60, weight_kg: '', duration_mins: '', notes: '' });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const set = (k: string, v: any) => setF((c: any) => ({ ...c, [k]: v }));
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      const body: any = { exercise_id: f.exercise_id, sets: Number(f.sets || 0), reps: f.reps || '', rest_seconds: Number(f.rest_seconds || 0), notes: f.notes || '' };
      if (f.weight_kg !== '') body.weight_kg = Number(f.weight_kg);
      if (f.duration_mins !== '') body.duration_mins = Number(f.duration_mins);
      await api(`/gym/workout-days/${day.id}/exercises`, { method: 'POST', tenant: slug, body });
      onSaved();
    } catch (err: any) { setError(err.message || 'Could not add exercise.'); } finally { setBusy(false); }
  };
  return (
    <Modal open onClose={onClose} title={`Add exercise · Day ${day.day_number}`} subtitle={day.title || 'Training day'} size="md"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="ex-form" loading={busy}>Add exercise</Button></>}>
      <form id="ex-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <Field label="Exercise" required>
          <Select value={f.exercise_id} onChange={(e) => set('exercise_id', e.target.value)} required>
            {exercises.length === 0 && <option value="">No exercises in library</option>}
            {exercises.map((ex) => <option key={ex.id} value={ex.id}>{ex.name}{ex.muscle_group ? ` · ${titleCase(ex.muscle_group)}` : ''}</option>)}
          </Select>
        </Field>
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
          <Field label="Sets"><Input type="number" min={1} value={f.sets} onChange={(e) => set('sets', e.target.value)} /></Field>
          <Field label="Reps"><Input value={f.reps} onChange={(e) => set('reps', e.target.value)} placeholder="10-12" /></Field>
          <Field label="Rest (sec)"><Input type="number" min={0} value={f.rest_seconds} onChange={(e) => set('rest_seconds', e.target.value)} /></Field>
          <Field label="Weight (kg)"><Input type="number" step="0.5" value={f.weight_kg} onChange={(e) => set('weight_kg', e.target.value)} placeholder="—" /></Field>
        </div>
        <div className="grid gap-3 sm:grid-cols-2">
          <Field label="Duration (minutes)" hint="For timed exercises like planks or cardio."><Input type="number" min={0} value={f.duration_mins} onChange={(e) => set('duration_mins', e.target.value)} placeholder="Optional" /></Field>
          <Field label="Notes"><Input value={f.notes} onChange={(e) => set('notes', e.target.value)} placeholder="Form cues or tempo" /></Field>
        </div>
      </form>
    </Modal>
  );
}

/* ==================== Diet plans ==================== */

export function GymDiets({ slug }: { slug: string }) {
  const { toast } = useToast();
  const [plans, setPlans] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [selected, setSelected] = useState('');
  const [modal, setModal] = useState<{ open: boolean; plan: any }>({ open: false, plan: null });

  const load = useCallback(() => {
    setLoading(true); setError('');
    api('/gym/diet-plans', { tenant: slug }).then((r) => setPlans(r.plans || [])).catch((e) => setError(e.message || 'Could not load diet plans.')).finally(() => setLoading(false));
  }, [slug]);

  useEffect(() => { load(); }, [load]);

  if (selected) return <DietDetail slug={slug} planId={selected} onBack={() => { setSelected(''); load(); }} onEdit={(p) => setModal({ open: true, plan: p })} />;

  return (
    <div>
      <PageHeader title="Nutrition plans" subtitle="Create diet plans with daily meals and assign them to members from their profile."
        actions={<Button variant="gym" onClick={() => setModal({ open: true, plan: null })} icon={<Plus size={16} />}>New diet plan</Button>} />
      <div className="grid gap-4 sm:grid-cols-3">
        <StatCard label="Diet plans" value={plans.length} hint={`${plans.filter((p) => p.is_template).length} templates`} icon={<Salad size={19} />} tone="green" />
        <StatCard label="Active plans" value={plans.filter((p) => p.status === 'active').length} hint="Ready to assign" icon={<Flame size={19} />} tone="navy" />
        <StatCard label="Member assignments" value={plans.reduce((a, p) => a + Number(p.assigned_count || 0), 0)} hint="Across all diet plans" icon={<Users size={19} />} tone="blue" />
      </div>

      {loading && plans.length === 0 ? <PageLoader label="Loading diet plans…" /> : error && plans.length === 0 ? <ErrorState message={error} onRetry={load} /> : plans.length === 0 ? (
        <EmptyState className="mt-5" icon={<Salad size={20} />} title="No diet plans yet" text="Create a nutrition plan with meals for each day." action={<Button variant="gym" onClick={() => setModal({ open: true, plan: null })}>New diet plan</Button>} />
      ) : (
        <div className="mt-5 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {plans.map((p) => (
            <button key={p.id} type="button" onClick={() => setSelected(p.id)} className="card flex flex-col p-5 text-left transition hover:-translate-y-0.5 hover:shadow-lg">
              <div className="flex items-start justify-between gap-2">
                <div className="min-w-0"><h3 className="truncate text-[15.5px] font-extrabold text-slate-900">{p.name}</h3><p className="mt-0.5 text-[12px] text-slate-500">{goalLabel(p.goal)}</p></div>
                <Badge tone={p.is_global ? 'navy' : p.is_template ? 'purple' : 'green'}>{p.is_global ? 'JourneyFit' : p.is_template ? 'Template' : 'Custom'}</Badge>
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
                <span className="font-bold text-slate-700">Open builder →</span>
              </div>
            </button>
          ))}
        </div>
      )}

      {modal.open && <DietPlanModal slug={slug} plan={modal.plan} onClose={() => setModal({ open: false, plan: null })} onSaved={(id, msg) => { toast(msg); setModal({ open: false, plan: null }); if (!modal.plan && id) setSelected(id); else load(); }} />}
    </div>
  );
}

function DietPlanModal({ slug, plan, onClose, onSaved }: { slug: string; plan: any; onClose: () => void; onSaved: (id: string, msg: string) => void }) {
  const [f, setF] = useState<any>({
    name: plan?.name || '', description: plan?.description || '', goal: plan?.goal || 'general_fitness', target_calories: plan?.target_calories ?? 2000,
    target_protein_g: plan?.target_protein_g ?? 120, target_carbs_g: plan?.target_carbs_g ?? 220, target_fat_g: plan?.target_fat_g ?? 60, is_template: plan?.is_template ?? false, status: plan?.status || 'active',
  });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const set = (k: string, v: any) => setF((c: any) => ({ ...c, [k]: v }));
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      const body = { ...f, target_calories: Number(f.target_calories || 0), target_protein_g: Number(f.target_protein_g || 0), target_carbs_g: Number(f.target_carbs_g || 0), target_fat_g: Number(f.target_fat_g || 0) };
      if (plan) {
        await api(`/gym/diet-plans/${plan.id}`, { method: 'PATCH', tenant: slug, body });
        onSaved(plan.id, 'Diet plan updated.');
      } else {
        const r = await api('/gym/diet-plans', { method: 'POST', tenant: slug, body });
        onSaved(r.id || r.plan_id || r.plan?.id || '', 'Diet plan created.');
      }
    } catch (err: any) { setError(err.message || 'Could not save diet plan.'); } finally { setBusy(false); }
  };
  return (
    <Modal open onClose={onClose} title={plan ? 'Edit diet plan' : 'New diet plan'} subtitle="Set daily calorie and macro targets." size="md"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="dp-form" loading={busy}>{plan ? 'Save changes' : 'Create plan'}</Button></>}>
      <form id="dp-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <Field label="Plan name" required><Input value={f.name} onChange={(e) => set('name', e.target.value)} required placeholder="e.g. High-Protein Fat Loss" /></Field>
        <Field label="Description"><Textarea value={f.description} onChange={(e) => set('description', e.target.value)} rows={2} placeholder="Short summary of this nutrition plan" /></Field>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Goal"><Select value={f.goal} onChange={(e) => set('goal', e.target.value)}><option value="fat_loss">Fat loss</option><option value="weight_loss">Weight loss</option><option value="muscle_gain">Muscle gain</option><option value="strength">Strength</option><option value="endurance">Endurance</option><option value="general_fitness">General fitness</option></Select></Field>
          <Field label="Status"><Select value={f.status} onChange={(e) => set('status', e.target.value)}><option value="active">Active</option><option value="draft">Draft</option></Select></Field>
          <Field label="Target calories (kcal)"><Input type="number" min={800} value={f.target_calories} onChange={(e) => set('target_calories', e.target.value)} /></Field>
          <Field label="Template"><Select value={f.is_template ? 'yes' : 'no'} onChange={(e) => set('is_template', e.target.value === 'yes')}><option value="no">Custom plan</option><option value="yes">Save as template</option></Select></Field>
          <Field label="Protein (g)"><Input type="number" min={0} value={f.target_protein_g} onChange={(e) => set('target_protein_g', e.target.value)} /></Field>
          <Field label="Carbs (g)"><Input type="number" min={0} value={f.target_carbs_g} onChange={(e) => set('target_carbs_g', e.target.value)} /></Field>
          <Field label="Fat (g)"><Input type="number" min={0} value={f.target_fat_g} onChange={(e) => set('target_fat_g', e.target.value)} /></Field>
        </div>
      </form>
    </Modal>
  );
}

function DietDetail({ slug, planId, onBack, onEdit }: { slug: string; planId: string; onBack: () => void; onEdit: (p: any) => void }) {
  const { toast } = useToast();
  const [plan, setPlan] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [mealOpen, setMealOpen] = useState(false);

  const load = useCallback(() => {
    setLoading(true); setError('');
    api(`/gym/diet-plans/${planId}`, { tenant: slug }).then((r) => setPlan(r.plan || r)).catch((e) => setError(e.message || 'Could not load diet plan.')).finally(() => setLoading(false));
  }, [slug, planId]);

  useEffect(() => { load(); }, [load]);

  const delPlan = async () => {
    if (!window.confirm('Delete this diet plan? Member assignments for this plan will also be removed.')) return;
    try { await api(`/gym/diet-plans/${planId}`, { method: 'DELETE', tenant: slug }); toast('Diet plan deleted.'); onBack(); } catch (e: any) { toast(e.message || 'Could not delete plan.', 'error'); }
  };

  const delMeal = async (m: any) => {
    if (!window.confirm(`Delete "${m.title}"?`)) return;
    try { await api(`/gym/diet-meals/${m.id}`, { method: 'DELETE', tenant: slug }); toast('Meal removed.'); load(); } catch (e: any) { toast(e.message || 'Could not remove meal.', 'error'); }
  };

  if (loading && !plan) return <PageLoader label="Loading diet plan…" />;
  if (error && !plan) return <div><button onClick={onBack} className="btn-outline btn-sm mb-4"><ArrowLeft size={14} /> All diet plans</button><ErrorState message={error} onRetry={load} /></div>;
  if (!plan) return null;

  const meals: any[] = plan.meals || [];
  const byDay: Record<number, any[]> = {};
  meals.forEach((m) => { const d = Number(m.day_number || 1); (byDay[d] = byDay[d] || []).push(m); });
  const dayNums = Object.keys(byDay).map(Number).sort((a, b) => a - b);

  return (
    <div>
      <button onClick={onBack} className="mb-4 inline-flex items-center gap-1.5 text-[13px] font-semibold text-slate-500 hover:text-slate-900"><ArrowLeft size={15} /> All diet plans</button>
      <div className="card overflow-hidden">
        <div className="h-2 w-full bg-[var(--gym-primary)]" />
        <div className="flex flex-col gap-4 p-5 sm:p-6 lg:flex-row lg:items-center lg:justify-between">
          <div>
            <div className="flex flex-wrap items-center gap-2">
              <h1 className="font-display text-[26px] font-extrabold tracking-tight text-slate-900">{plan.name}</h1>
              <Badge tone={plan.status === 'active' ? 'green' : 'amber'} dot>{titleCase(plan.status || 'active')}</Badge>
              {plan.is_template && <Badge tone="purple">Template</Badge>}
            </div>
            <p className="mt-1.5 max-w-2xl text-[13.5px] leading-relaxed text-slate-500">{plan.description || 'No description.'}</p>
            <div className="mt-3 flex flex-wrap gap-x-5 gap-y-1 text-[12.5px] text-slate-600">
              <span className="inline-flex items-center gap-1.5"><Flame size={14} /> {goalLabel(plan.goal)}</span>
              <span className="inline-flex items-center gap-1.5"><Salad size={14} /> {plan.target_calories} kcal · P {plan.target_protein_g}g · C {plan.target_carbs_g}g · F {plan.target_fat_g}g</span>
              <span className="inline-flex items-center gap-1.5"><Users size={14} /> {plan.assigned_count ?? 0} assigned</span>
            </div>
          </div>
          <div className="flex flex-wrap gap-2">
            <Button variant="outline" onClick={() => onEdit(plan)} icon={<Edit3 size={15} />}>Edit plan</Button>
            <Button variant="danger" onClick={delPlan} icon={<Trash2 size={15} />}>Delete</Button>
            <Button variant="gym" onClick={() => setMealOpen(true)} icon={<Plus size={15} />}>Add meal</Button>
          </div>
        </div>
      </div>

      {dayNums.length === 0 ? (
        <EmptyState className="mt-5" icon={<Salad size={20} />} title="No meals added yet" text="Add meals for each day so members know exactly what to eat." action={<Button variant="gym" onClick={() => setMealOpen(true)} icon={<Plus size={15} />}>Add meal</Button>} />
      ) : (
        <div className="mt-5 space-y-4">
          {dayNums.map((d) => {
            const dayMeals = byDay[d].slice().sort((a, b) => String(a.meal_type).localeCompare(String(b.meal_type)));
            const totals = dayMeals.reduce((acc, m) => ({ cal: acc.cal + Number(m.calories || 0), p: acc.p + Number(m.protein_g || 0), c: acc.c + Number(m.carbs_g || 0), f: acc.f + Number(m.fat_g || 0) }), { cal: 0, p: 0, c: 0, f: 0 });
            return (
              <Card key={d} title={`Day ${d}`} subtitle={`${totals.cal} kcal · ${totals.p}g protein · ${totals.c}g carbs · ${totals.f}g fat`} padded={false}>
                <div className="divide-y divide-slate-50">
                  {dayMeals.map((m: any) => (
                    <div key={m.id} className="flex items-start justify-between gap-4 px-5 py-4">
                      <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-2">
                          <Badge tone="lime">{titleCase(m.meal_type || 'meal')}</Badge>
                          {m.time && <span className="inline-flex items-center gap-1 text-[11.5px] text-slate-400"><Clock size={12} /> {m.time}</span>}
                          <p className="text-[13.5px] font-bold text-slate-900">{m.title}</p>
                        </div>
                        {m.description && <p className="mt-1.5 whitespace-pre-wrap text-[12.5px] leading-relaxed text-slate-500">{m.description}</p>}
                        <p className="mt-2 text-[11.5px] font-medium text-slate-400">{m.calories ?? 0} kcal · P {m.protein_g ?? 0}g · C {m.carbs_g ?? 0}g · F {m.fat_g ?? 0}g</p>
                      </div>
                      <button type="button" onClick={() => delMeal(m)} className="shrink-0 rounded-lg p-1.5 text-slate-400 transition hover:bg-red-50 hover:text-red-600" aria-label="Delete meal"><Trash2 size={15} /></button>
                    </div>
                  ))}
                </div>
              </Card>
            );
          })}
        </div>
      )}

      {mealOpen && <AddMealModal slug={slug} planId={planId} nextDay={Math.max(1, ...dayNums)} onClose={() => setMealOpen(false)} onSaved={() => { toast('Meal added.'); setMealOpen(false); load(); }} />}
    </div>
  );
}

function AddMealModal({ slug, planId, nextDay, onClose, onSaved }: { slug: string; planId: string; nextDay: number; onClose: () => void; onSaved: () => void }) {
  const [f, setF] = useState<any>({ day_number: nextDay, meal_type: 'breakfast', title: '', description: '', calories: 400, protein_g: 25, carbs_g: 45, fat_g: 12, time: '08:00' });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const set = (k: string, v: any) => setF((c: any) => ({ ...c, [k]: v }));
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      await api(`/gym/diet-plans/${planId}/meals`, { method: 'POST', tenant: slug, body: { ...f, day_number: Number(f.day_number || 1), calories: Number(f.calories || 0), protein_g: Number(f.protein_g || 0), carbs_g: Number(f.carbs_g || 0), fat_g: Number(f.fat_g || 0) } });
      onSaved();
    } catch (err: any) { setError(err.message || 'Could not add meal.'); } finally { setBusy(false); }
  };
  return (
    <Modal open onClose={onClose} title="Add meal" subtitle="Add a meal to a day of this diet plan." size="md"
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="primary" type="submit" form="meal-form" loading={busy}>Add meal</Button></>}>
      <form id="meal-form" onSubmit={submit} className="space-y-4">
        {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
          <Field label="Day" required><Input type="number" min={1} max={14} value={f.day_number} onChange={(e) => set('day_number', e.target.value)} required /></Field>
          <Field label="Meal type" required>
            <Select value={f.meal_type} onChange={(e) => set('meal_type', e.target.value)}>
              <option value="breakfast">Breakfast</option><option value="lunch">Lunch</option><option value="dinner">Dinner</option><option value="snack">Snack</option><option value="pre_workout">Pre-workout</option><option value="post_workout">Post-workout</option>
            </Select>
          </Field>
          <Field label="Time"><Input type="time" value={f.time} onChange={(e) => set('time', e.target.value)} /></Field>
          <Field label="Calories (kcal)"><Input type="number" min={0} value={f.calories} onChange={(e) => set('calories', e.target.value)} /></Field>
        </div>
        <Field label="Meal title" required><Input value={f.title} onChange={(e) => set('title', e.target.value)} required placeholder="e.g. Oats with berries & whey" /></Field>
        <Field label="Description"><Textarea value={f.description} onChange={(e) => set('description', e.target.value)} rows={3} placeholder="Portions and preparation notes" /></Field>
        <div className="grid grid-cols-3 gap-3">
          <Field label="Protein (g)"><Input type="number" min={0} value={f.protein_g} onChange={(e) => set('protein_g', e.target.value)} /></Field>
          <Field label="Carbs (g)"><Input type="number" min={0} value={f.carbs_g} onChange={(e) => set('carbs_g', e.target.value)} /></Field>
          <Field label="Fat (g)"><Input type="number" min={0} value={f.fat_g} onChange={(e) => set('fat_g', e.target.value)} /></Field>
        </div>
      </form>
    </Modal>
  );
}

void formatDate; void cx;
