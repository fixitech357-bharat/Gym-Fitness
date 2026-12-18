'use client';

import { Suspense, useState } from 'react';
import Link from 'next/link';
import { useRouter, useSearchParams } from 'next/navigation';
import { Activity, ArrowRight, Check, ShieldCheck, Sparkles } from 'lucide-react';
import Logo from '@/components/Logo';
import { Button, Field, Input, Select } from '@/components/ui';
import { api } from '@/lib/api';

function SignupInner() {
  const router = useRouter();
  const search = useSearchParams();
  const wantsPro = search.get('plan') === 'individual_pro';
  const [form, setForm] = useState({
    full_name: '',
    email: '',
    phone: '',
    password: '',
    gender: 'male',
    date_of_birth: '',
    height_cm: '170',
    weight_kg: '70',
    goal: 'general_fitness',
    activity_level: 'moderate',
    health_consent: false,
  });
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const set = (k: string, v: any) => setForm((f) => ({ ...f, [k]: v }));

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      const me = await api('/auth/register', {
        method: 'POST',
        body: {
          ...form,
          height_cm: Number(form.height_cm),
          weight_kg: Number(form.weight_kg),
        },
      });
      router.push(wantsPro ? '/app/membership?upgrade=pro' : me.primary_redirect || '/app');
      router.refresh();
    } catch (err: any) {
      setError(err.message || 'Could not create your account.');
      setLoading(false);
    }
  };

  return (
    <div className="flex min-h-screen bg-white">
      <div className="relative hidden w-[42%] overflow-hidden bg-[#070D18] lg:block">
        <img src="/images/nutrition-bowl.jpg" alt="" className="absolute inset-0 h-full w-full object-cover opacity-45" />
        <div className="absolute inset-0 bg-gradient-to-t from-[#070D18] via-[#070D18]/80 to-[#070D18]/40" />
        <div className="relative flex h-full flex-col justify-between p-10 xl:p-14">
          <Logo dark href="/" />
          <div>
            <span className="inline-flex items-center gap-2 rounded-full border border-lime-400/25 bg-lime-400/10 px-3.5 py-1.5 text-[12px] font-semibold text-lime-300"><Sparkles size={13} /> Free personal account</span>
            <h2 className="font-display mt-5 text-[38px] font-extrabold leading-[1.08] text-white">Your fittest year starts with one small step.</h2>
            <p className="mt-4 max-w-sm text-[14.5px] leading-relaxed text-slate-300">Create your free JourneyFitDaily account to log workouts, track meals and watch your progress add up.</p>
            <div className="mt-8 space-y-3">
              {['Workout plans & templates from certified coaches', 'Meal, water and activity logging with daily targets', 'Body measurements, BMI, goals and progress charts', 'Upgrade to Pro for personalised diet plans and more'].map((t) => (
                <div key={t} className="flex items-start gap-2.5 text-[13.5px] text-slate-200">
                  <span className="mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-lime-500/20 text-lime-400"><Check size={12} strokeWidth={3} /></span>
                  {t}
                </div>
              ))}
            </div>
          </div>
          <p className="flex items-center gap-2 text-[12px] text-slate-400"><ShieldCheck size={15} className="text-lime-400" /> Your health data is private, consented and exportable.</p>
        </div>
      </div>

      <div className="flex w-full flex-col lg:w-[58%]">
        <div className="flex items-center justify-between px-5 py-5 sm:px-10">
          <div className="lg:hidden"><Logo href="/" /></div>
          <div className="ml-auto flex items-center gap-2 text-[13px]">
            <span className="text-slate-500">Already have an account?</span>
            <Link href="/login" className="rounded-lg px-3 py-2 font-bold text-slate-900 hover:bg-slate-100">Log in</Link>
          </div>
        </div>
        <div className="flex flex-1 items-start justify-center px-5 pb-14 sm:px-10">
          <div className="w-full max-w-[520px]">
            <p className="eyebrow text-lime-600">Create your account</p>
            <h1 className="font-display mt-2 text-[32px] font-extrabold tracking-tight text-slate-900">Start your fitness journey</h1>
            <p className="mt-2 text-[14px] leading-relaxed text-slate-500">Free forever for the basics. You can upgrade to Pro whenever you&apos;re ready.</p>
            {wantsPro && (
              <div className="mt-4 flex items-center gap-2 rounded-xl border border-lime-200 bg-lime-50 px-4 py-3 text-[13px] font-medium text-lime-800">
                <Sparkles size={15} /> Pro selected — after creating your account you&apos;ll go straight to Pro checkout.
              </div>
            )}
            <form onSubmit={submit} className="mt-7 space-y-5">
              {error && <div className="rounded-xl border border-red-100 bg-red-50 px-4 py-3 text-[13px] font-medium text-red-700">{error}</div>}
              <div className="grid gap-4 sm:grid-cols-2">
                <Field label="Full name" required className="sm:col-span-2">
                  <Input value={form.full_name} onChange={(e) => set('full_name', e.target.value)} placeholder="e.g. Aisha Kapoor" required />
                </Field>
                <Field label="Email address" required>
                  <Input type="email" value={form.email} onChange={(e) => set('email', e.target.value)} placeholder="you@example.com" required />
                </Field>
                <Field label="Phone (optional)">
                  <Input value={form.phone} onChange={(e) => set('phone', e.target.value)} placeholder="+91 98xxx xxxxx" />
                </Field>
                <Field label="Password" required hint="At least 8 characters with a letter and a number.">
                  <Input type="password" value={form.password} onChange={(e) => set('password', e.target.value)} placeholder="Create a strong password" required />
                </Field>
                <Field label="Date of birth" required>
                  <Input type="date" value={form.date_of_birth} onChange={(e) => set('date_of_birth', e.target.value)} required />
                </Field>
                <Field label="Gender">
                  <Select value={form.gender} onChange={(e) => set('gender', e.target.value)}>
                    <option value="male">Male</option>
                    <option value="female">Female</option>
                    <option value="other">Other</option>
                    <option value="prefer_not_to_say">Prefer not to say</option>
                  </Select>
                </Field>
                <div className="grid grid-cols-2 gap-4">
                  <Field label="Height (cm)" required>
                    <Input type="number" min={80} max={250} value={form.height_cm} onChange={(e) => set('height_cm', e.target.value)} required />
                  </Field>
                  <Field label="Weight (kg)" required>
                    <Input type="number" min={20} max={400} step="0.1" value={form.weight_kg} onChange={(e) => set('weight_kg', e.target.value)} required />
                  </Field>
                </div>
                <Field label="Your main goal">
                  <Select value={form.goal} onChange={(e) => set('goal', e.target.value)}>
                    <option value="fat_loss">Lose fat</option>
                    <option value="weight_loss">Lose weight</option>
                    <option value="muscle_gain">Build muscle</option>
                    <option value="strength">Get stronger</option>
                    <option value="endurance">Improve endurance</option>
                    <option value="general_fitness">General fitness</option>
                  </Select>
                </Field>
                <Field label="Activity level">
                  <Select value={form.activity_level} onChange={(e) => set('activity_level', e.target.value)}>
                    <option value="light">Lightly active</option>
                    <option value="moderate">Moderately active</option>
                    <option value="active">Very active</option>
                    <option value="very_active">Athlete</option>
                  </Select>
                </Field>
              </div>
              <label className="flex items-start gap-3 rounded-2xl border border-slate-200 bg-slate-50/70 p-4 text-[12.5px] leading-relaxed text-slate-600">
                <input type="checkbox" checked={form.health_consent} onChange={(e) => set('health_consent', e.target.checked)} className="mt-0.5 h-4 w-4 rounded border-slate-300 accent-lime-600" required />
                <span>
                  <strong className="font-semibold text-slate-800">Health data consent.</strong> I consent to JourneyFitDaily storing my height, weight, measurements, activity and nutrition information to provide fitness tracking. I understand I can export or delete my account at any time from my profile.
                </span>
              </label>
              <Button type="submit" variant="primary" size="lg" loading={loading} icon={<ArrowRight size={17} />} className="w-full">
                Create my free account
              </Button>
              <p className="text-center text-[12.5px] text-slate-500">
                Want to manage a gym instead? <Link href="/partner" className="font-bold text-slate-900 underline decoration-lime-500 decoration-2 underline-offset-2">List your gym</Link>
              </p>
            </form>
          </div>
        </div>
      </div>
    </div>
  );
}

export default function SignupPage() {
  return (
    <Suspense fallback={<div className="min-h-screen bg-white" />}>
      <SignupInner />
    </Suspense>
  );
}
