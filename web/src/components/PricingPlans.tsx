'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { ArrowRight, Check, Sparkles } from 'lucide-react';
import { api } from '@/lib/api';
import { cx, inr } from '@/lib/format';

type Plan = {
  id: string;
  code: string;
  name: string;
  audience: 'gym' | 'individual';
  description?: string;
  price_monthly: number;
  price_quarterly: number;
  price_yearly: number;
  trial_days: number;
  features: string[];
  max_clients?: number | null;
  max_trainers?: number | null;
  max_branches?: number | null;
  is_active?: boolean;
  sort_order?: number;
};

const FALLBACK: Plan[] = [
  { id: 'p1', code: 'gym_starter', name: 'Gym Starter', audience: 'gym', description: 'For single-location gyms getting started digitally.', price_monthly: 1999, price_quarterly: 5699, price_yearly: 19999, trial_days: 14, features: ['Up to 100 active members', '3 trainers and 1 branch', 'Branded public website', 'Memberships, invoices and payments', 'Member progress tracking'], max_clients: 100, max_trainers: 3, max_branches: 1 },
  { id: 'p2', code: 'gym_growth', name: 'Gym Growth', audience: 'gym', description: 'For growing gyms and studios with multiple trainers.', price_monthly: 4999, price_quarterly: 14299, price_yearly: 49999, trial_days: 14, features: ['Up to 1,000 active members', '15 trainers and 3 branches', 'Custom domain + white-label branding', 'Trainer & nutritionist workspaces', 'Workout and diet plan builders', 'Priority support'], max_clients: 1000, max_trainers: 15, max_branches: 3 },
  { id: 'p3', code: 'gym_enterprise', name: 'Gym Enterprise', audience: 'gym', description: 'For multi-location chains and franchises.', price_monthly: 9999, price_quarterly: 28599, price_yearly: 99999, trial_days: 14, features: ['Unlimited members, trainers & branches', 'Multi-branch analytics and reports', 'Custom domains for every location', 'Dedicated onboarding & account manager', 'API access and data export'], max_clients: null, max_trainers: null, max_branches: null },
  { id: 'p4', code: 'individual_free', name: 'JourneyFit Free', audience: 'individual', description: 'Everything you need to start moving.', price_monthly: 0, price_quarterly: 0, price_yearly: 0, trial_days: 0, features: ['Workout logging & library', 'Basic progress tracking', 'Daily activity & hydration logs', 'Community articles'], max_clients: null, max_trainers: null, max_branches: null },
  { id: 'p5', code: 'individual_pro', name: 'JourneyFit Pro', audience: 'individual', description: 'For people who want a plan that adapts to them.', price_monthly: 499, price_quarterly: 1299, price_yearly: 4499, trial_days: 7, features: ['Everything in Free', 'Unlimited workout plans from templates', 'Personalised diet plans & macros', 'Fitness assessments & goal tracking', 'Premium coaching library', 'Progress exports'], max_clients: null, max_trainers: null, max_branches: null },
];

const cycleMonths = { monthly: 1, quarterly: 3, yearly: 12 } as const;
type Cycle = keyof typeof cycleMonths;

export default function PricingPlans({ initialAudience = 'gym' }: { initialAudience?: 'gym' | 'individual' }) {
  const [plans, setPlans] = useState<Plan[]>(FALLBACK);
  const [audience, setAudience] = useState<'gym' | 'individual'>(initialAudience);
  const [cycle, setCycle] = useState<Cycle>('monthly');

  useEffect(() => {
    api<{ plans: Plan[] }>('/public/plans')
      .then((res) => {
        if (res.plans?.length) setPlans(res.plans);
      })
      .catch(() => {});
  }, []);

  const visible = plans.filter((p) => p.audience === audience && p.is_active !== false).sort((a, b) => (a.sort_order || 0) - (b.sort_order || 0) || a.price_monthly - b.price_monthly);
  const price = (p: Plan) => (cycle === 'monthly' ? p.price_monthly : cycle === 'quarterly' ? p.price_quarterly : p.price_yearly);
  const popular = audience === 'gym' ? 'gym_growth' : 'individual_pro';

  return (
    <div>
      <div className="mb-9 flex flex-col items-center justify-center gap-3 sm:flex-row">
        <div className="inline-flex rounded-xl border border-slate-200 bg-slate-100 p-1">
          {(['gym', 'individual'] as const).map((a) => (
            <button
              key={a}
              onClick={() => setAudience(a)}
              className={cx('rounded-lg px-5 py-2 text-sm font-semibold transition', audience === a ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-800')}
            >
              {a === 'gym' ? 'For gyms' : 'For individuals'}
            </button>
          ))}
        </div>
        {audience === 'individual' && (
          <div className="inline-flex rounded-xl border border-slate-200 bg-slate-100 p-1">
            {(['monthly', 'quarterly', 'yearly'] as Cycle[]).map((c) => (
              <button
                key={c}
                onClick={() => setCycle(c)}
                className={cx('rounded-lg px-3.5 py-2 text-[13px] font-semibold capitalize transition', cycle === c ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-800')}
              >
                {c}
                {c === 'yearly' && <span className="ml-1 text-[11px] font-bold text-emerald-600">-25%</span>}
              </button>
            ))}
          </div>
        )}
      </div>

      <div className="grid gap-5 lg:grid-cols-3">
        {visible.map((p) => {
          const isPopular = p.code === popular;
          const monthlyEq = price(p) / cycleMonths[cycle];
          return (
            <div
              key={p.id}
              className={cx(
                'relative flex flex-col rounded-3xl border p-7 transition',
                isPopular ? 'border-[#0B1220] bg-[#0B1220] text-white shadow-[0_30px_80px_-30px_rgba(11,18,32,.65)]' : 'border-slate-200 bg-white shadow-soft hover:-translate-y-0.5 hover:shadow-lg',
              )}
            >
              {isPopular && (
                <span className="absolute -top-3 left-1/2 inline-flex -translate-x-1/2 items-center gap-1 rounded-full bg-lime-500 px-3 py-1 text-[11px] font-bold uppercase tracking-wider text-[#08130A]">
                  <Sparkles size={12} /> Most popular
                </span>
              )}
              <div className="flex items-start justify-between gap-3">
                <div>
                  <h3 className={cx('text-lg font-extrabold tracking-tight', isPopular ? 'text-white' : 'text-slate-900')}>{p.name}</h3>
                  <p className={cx('mt-1.5 text-[13px] leading-relaxed', isPopular ? 'text-slate-300' : 'text-slate-500')}>{p.description}</p>
                </div>
              </div>
              <div className="mt-6 flex items-end gap-1.5">
                <span className={cx('font-display text-[40px] font-extrabold leading-none', isPopular ? 'text-white' : 'text-slate-900')}>{price(p) === 0 ? 'Free' : inr(price(p))}</span>
                {price(p) > 0 && <span className={cx('pb-1 text-[13px]', isPopular ? 'text-slate-400' : 'text-slate-500')}>/{cycle === 'monthly' ? 'mo' : cycle === 'quarterly' ? 'quarter' : 'year'}</span>}
              </div>
              {cycle !== 'monthly' && price(p) > 0 && <p className={cx('mt-1.5 text-xs', isPopular ? 'text-lime-300' : 'text-emerald-600')}>≈ {inr(Math.round(monthlyEq))}/month billed {cycle}</p>}
              {p.trial_days > 0 && <p className={cx('mt-1 text-xs', isPopular ? 'text-slate-400' : 'text-slate-500')}>{p.trial_days}-day free trial · no card required</p>}
              <ul className="mt-6 flex-1 space-y-3">
                {p.features.map((f, i) => (
                  <li key={i} className="flex items-start gap-2.5 text-[13.5px] leading-snug">
                    <span className={cx('mt-0.5 flex h-4 w-4 shrink-0 items-center justify-center rounded-full', isPopular ? 'bg-lime-500/20 text-lime-400' : 'bg-emerald-50 text-emerald-600')}>
                      <Check size={11} strokeWidth={3} />
                    </span>
                    <span className={isPopular ? 'text-slate-200' : 'text-slate-600'}>{f}</span>
                  </li>
                ))}
              </ul>
              <Link
                href={p.audience === 'gym' ? `/partner?plan=${p.code}` : `/signup?plan=${p.code}`}
                className={cx('mt-7 inline-flex w-full items-center justify-center gap-2 rounded-xl px-4 py-3 text-sm font-bold transition', isPopular ? 'bg-lime-500 text-[#08130A] hover:bg-lime-400' : 'bg-[#0B1220] text-white hover:bg-[#182740]')}
              >
                {p.audience === 'gym' ? (p.trial_days > 0 ? 'Start free trial' : 'Get started') : price(p) === 0 ? 'Start for free' : 'Start with Pro'}
                <ArrowRight size={16} />
              </Link>
            </div>
          );
        })}
      </div>
      <p className="mt-5 text-center text-xs text-slate-500">
        {audience === 'gym' ? 'All gym plans include a branded public website, member CRM, billing, trainer tools and a 14-day free trial.' : 'Prices in INR. Cancel or change your plan anytime from your membership page.'}
      </p>
    </div>
  );
}
