import Link from 'next/link';
import { BadgeCheck, Dumbbell, Quote, ShieldCheck, Sparkles } from 'lucide-react';
import Logo from '@/components/Logo';
import LoginForm from '@/components/LoginForm';

export const metadata = { title: 'Log in — JourneyFitDaily' };

export default function LoginPage() {
  return (
    <div className="flex min-h-screen bg-white">
      {/* Left visual panel */}
      <div className="relative hidden w-[46%] overflow-hidden bg-[#070D18] lg:block">
        <img src="/images/hero-athlete.jpg" alt="" className="absolute inset-0 h-full w-full object-cover opacity-55" />
        <div className="absolute inset-0 bg-gradient-to-t from-[#070D18] via-[#070D18]/75 to-[#070D18]/35" />
        <div className="absolute inset-0 bg-grid-dark opacity-40" />
        <div className="relative flex h-full flex-col justify-between p-10 xl:p-14">
          <Logo dark href="/" />
          <div>
            <span className="inline-flex items-center gap-2 rounded-full border border-lime-400/25 bg-lime-400/10 px-3.5 py-1.5 text-[12px] font-semibold text-lime-300">
              <Sparkles size={13} /> One workspace for every fitness journey
            </span>
            <h2 className="font-display mt-5 max-w-md text-[40px] font-extrabold leading-[1.08] text-white">
              Train hard.
              <br />
              Track smart.
              <br />
              <span className="text-lime-400">Stay consistent.</span>
            </h2>
            <p className="mt-4 max-w-sm text-[14.5px] leading-relaxed text-slate-300">
              Sign in to run your gym, coach your clients, or pick up right where your fitness journey left off.
            </p>
            <div className="mt-8 grid max-w-md gap-3">
              {[
                { icon: BadgeCheck, text: 'Role-based workspaces for owners, trainers, members and admins' },
                { icon: ShieldCheck, text: 'Secure, HttpOnly cookie sessions with strict tenant isolation' },
                { icon: Dumbbell, text: 'Workouts, nutrition, payments and progress in one place' },
              ].map((i) => (
                <div key={i.text} className="flex items-center gap-3 rounded-xl border border-white/10 bg-white/[.05] px-4 py-3 text-[13px] text-slate-200 backdrop-blur">
                  <i.icon size={17} className="shrink-0 text-lime-400" /> {i.text}
                </div>
              ))}
            </div>
          </div>
          <div className="flex items-center gap-3 text-[12px] text-slate-400">
            <Quote size={16} className="text-lime-400" />
            <span>Consent-first health data. Export or delete your account at any time.</span>
          </div>
        </div>
      </div>

      {/* Right form */}
      <div className="flex w-full flex-col lg:w-[54%]">
        <div className="flex items-center justify-between px-5 py-5 sm:px-10">
          <div className="lg:hidden">
            <Logo href="/" />
          </div>
          <div className="ml-auto flex items-center gap-2 text-[13px]">
            <Link href="/partner" className="rounded-lg px-3 py-2 font-semibold text-slate-600 hover:bg-slate-100">List your gym</Link>
            <Link href="/signup" className="rounded-lg bg-slate-900 px-3.5 py-2 font-bold text-white hover:bg-slate-800">Sign up free</Link>
          </div>
        </div>
        <div className="flex flex-1 items-center justify-center px-5 pb-12 sm:px-10">
          <div className="w-full max-w-[430px] animate-fade-up">
            <p className="eyebrow text-lime-600">Welcome back</p>
            <h1 className="font-display mt-2 text-[32px] font-extrabold tracking-tight text-slate-900">Sign in to your account</h1>
            <p className="mt-2 text-[14px] leading-relaxed text-slate-500">
              Use your email and password. We&apos;ll take you straight to the right workspace.
            </p>
            <div className="mt-7">
              <LoginForm showDemos />
            </div>
            <p className="mt-5 text-center text-[13px] text-slate-500">
              Own a gym?{' '}
              <Link href="/partner" className="font-bold text-slate-900 underline decoration-lime-500 decoration-2 underline-offset-2">Create a gym workspace</Link>
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
