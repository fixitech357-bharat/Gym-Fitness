import Link from 'next/link';
import {
  Activity,
  ArrowRight,
  BadgeCheck,
  BarChart3,
  Building2,
  CalendarCheck,
  CreditCard,
  Dumbbell,
  Globe2,
  HeartPulse,
  LayoutDashboard,
  MessageSquare,
  Salad,
  ShieldCheck,
  Smartphone,
  Sparkles,
  Star,
  UserCog,
  Users,
} from 'lucide-react';
import Logo from '@/components/Logo';
import PricingPlans from '@/components/PricingPlans';

export default function LandingPage() {
  return (
    <div className="min-h-screen bg-white text-slate-900">
      {/* NAV */}
      <header className="fixed inset-x-0 top-0 z-50 border-b border-white/[.06] bg-[#070D18]/85 backdrop-blur-xl">
        <div className="mx-auto flex h-[68px] max-w-7xl items-center justify-between px-5 lg:px-8">
          <Logo dark href="/" />
          <nav className="hidden items-center gap-8 text-[13.5px] font-medium text-slate-300 lg:flex">
            <a href="#platform" className="transition hover:text-white">Platform</a>
            <a href="#for-gyms" className="transition hover:text-white">For gyms</a>
            <a href="#roles" className="transition hover:text-white">For everyone</a>
            <a href="#pricing" className="transition hover:text-white">Pricing</a>
            <Link href="/gym/power-gym" className="transition hover:text-white">Live gym demo</Link>
          </nav>
          <div className="flex items-center gap-2.5">
            <Link href="/login" className="hidden rounded-xl px-4 py-2 text-[13.5px] font-semibold text-slate-200 transition hover:bg-white/10 sm:inline-flex">Log in</Link>
            <Link href="/partner" className="inline-flex items-center gap-1.5 rounded-xl bg-lime-500 px-4 py-2.5 text-[13.5px] font-bold text-[#08130A] shadow-[0_10px_24px_-8px_rgba(111,207,63,.7)] transition hover:bg-lime-400">
              Start free <ArrowRight size={15} />
            </Link>
          </div>
        </div>
      </header>

      {/* HERO */}
      <section className="relative overflow-hidden bg-[#070D18] pb-24 pt-[132px] text-white lg:pb-32 lg:pt-[160px]">
        <div className="absolute inset-0 bg-grid-dark opacity-70" />
        <div className="absolute -left-48 top-0 h-[520px] w-[520px] rounded-full bg-lime-500/20 blur-[140px]" />
        <div className="absolute -right-32 top-40 h-[460px] w-[460px] rounded-full bg-emerald-400/10 blur-[130px]" />
        <div className="relative mx-auto grid max-w-7xl items-center gap-14 px-5 lg:grid-cols-[1.02fr_.98fr] lg:px-8">
          <div className="animate-fade-up">
            <span className="inline-flex items-center gap-2 rounded-full border border-lime-400/25 bg-lime-400/10 px-3.5 py-1.5 text-[12px] font-semibold text-lime-300">
              <Sparkles size={13} /> The all-in-one fitness operating system
            </span>
            <h1 className="font-display mt-6 text-[44px] font-extrabold leading-[1.03] text-balance sm:text-[58px] lg:text-[64px]">
              Run your gym.
              <br />
              Grow your members.
              <br />
              <span className="bg-gradient-to-r from-lime-300 via-lime-400 to-emerald-400 bg-clip-text text-transparent">Own your fitness.</span>
            </h1>
            <p className="mt-6 max-w-xl text-[16.5px] leading-relaxed text-slate-300">
              JourneyFitDaily brings your branded gym website, memberships, payments, trainers, workouts, nutrition and member progress into one beautifully simple platform — plus a personal fitness app for everyone else.
            </p>
            <div className="mt-8 flex flex-wrap items-center gap-3">
              <Link href="/partner" className="inline-flex items-center gap-2 rounded-2xl bg-lime-500 px-6 py-3.5 text-[15px] font-bold text-[#08130A] shadow-[0_16px_40px_-10px_rgba(111,207,63,.8)] transition hover:bg-lime-400">
                Launch your gym — free 14 days <ArrowRight size={17} />
              </Link>
              <Link href="/gym/power-gym" className="inline-flex items-center gap-2 rounded-2xl border border-white/15 bg-white/[.06] px-6 py-3.5 text-[15px] font-semibold text-white transition hover:bg-white/[.12]">
                <Globe2 size={17} className="text-lime-400" /> See a live branded gym site
              </Link>
            </div>
            <div className="mt-8 flex flex-wrap items-center gap-x-6 gap-y-2 text-[12.5px] text-slate-400">
              <span className="inline-flex items-center gap-1.5"><BadgeCheck size={15} className="text-lime-400" /> No card required</span>
              <span className="inline-flex items-center gap-1.5"><BadgeCheck size={15} className="text-lime-400" /> Live in minutes</span>
              <span className="inline-flex items-center gap-1.5"><BadgeCheck size={15} className="text-lime-400" /> Cancel anytime</span>
            </div>
          </div>

          <div className="relative mx-auto w-full max-w-[560px] animate-fade-up">
            <div className="absolute -inset-4 rounded-[38px] bg-gradient-to-tr from-lime-500/20 via-transparent to-emerald-400/10 blur-2xl" />
            <div className="relative overflow-hidden rounded-[32px] border border-white/10 bg-[#0B1220] shadow-2xl">
              <img src="/images/hero-athlete.jpg" alt="Athlete training in a modern gym" className="h-[420px] w-full object-cover sm:h-[500px]" />
              <div className="absolute inset-0 bg-gradient-to-t from-[#070D18] via-[#070D18]/20 to-transparent" />
              <div className="absolute left-5 top-5 flex items-center gap-2 rounded-full bg-black/45 px-3 py-1.5 text-[11px] font-semibold text-white backdrop-blur-md">
                <span className="h-1.5 w-1.5 rounded-full bg-lime-400" /> Member app · Today&apos;s workout
              </div>
              <div className="absolute bottom-5 left-5 right-5 flex flex-wrap items-end justify-between gap-3">
                <div>
                  <p className="text-[11px] font-bold uppercase tracking-[0.18em] text-lime-400">Weekly progress</p>
                  <p className="mt-1 text-[22px] font-extrabold tracking-tight text-white">4 workouts · 1,840 kcal</p>
                  <p className="mt-1 text-[12.5px] text-slate-300">12-day streak · +18% from last week</p>
                </div>
                <div className="flex gap-1.5">
                  {[55, 80, 45, 95, 70, 88, 60].map((h, i) => (
                    <span key={i} className={`w-2.5 rounded-full ${i === 4 ? 'bg-lime-400' : 'bg-white/25'}`} style={{ height: h * 0.45 }} />
                  ))}
                </div>
              </div>
            </div>
            <div className="absolute -right-3 top-16 hidden rounded-2xl border border-white/10 bg-white p-3.5 text-slate-900 shadow-2xl sm:block">
              <div className="flex items-center gap-2.5">
                <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-emerald-50 text-emerald-600"><CreditCard size={17} /></span>
                <div>
                  <p className="text-[10.5px] font-semibold uppercase tracking-wide text-slate-500">Payment received</p>
                  <p className="text-sm font-extrabold">₹2,499 · Quarterly plan</p>
                </div>
              </div>
            </div>
            <div className="absolute -left-4 bottom-24 hidden rounded-2xl border border-white/10 bg-white p-3.5 text-slate-900 shadow-2xl sm:block">
              <div className="flex items-center gap-2.5">
                <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-lime-100 text-lime-700"><Users size={17} /></span>
                <div>
                  <p className="text-[10.5px] font-semibold uppercase tracking-wide text-slate-500">Today at Power Gym</p>
                  <p className="text-sm font-extrabold">86 check-ins · 4 renewals</p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <div className="relative mx-auto mt-16 max-w-7xl px-5 lg:px-8">
          <div className="grid gap-px overflow-hidden rounded-2xl border border-white/10 bg-white/10 sm:grid-cols-2 lg:grid-cols-4">
            {[
              { icon: Building2, title: 'White-label gym websites', text: 'Your brand, your domain' },
              { icon: CreditCard, title: 'Memberships & UPI payments', text: 'Recurring billing built in' },
              { icon: Dumbbell, title: 'Workouts & nutrition', text: 'Plans for every member' },
              { icon: ShieldCheck, title: 'Multi-tenant & secure', text: 'Strict role-based access' },
            ].map((f) => (
              <div key={f.title} className="flex items-center gap-3.5 bg-[#0B1220]/95 px-5 py-5">
                <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-lime-400/10 text-lime-400"><f.icon size={19} /></span>
                <div>
                  <p className="text-[13.5px] font-bold text-white">{f.title}</p>
                  <p className="text-[12px] text-slate-400">{f.text}</p>
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* PLATFORM FEATURES */}
      <section id="platform" className="relative bg-[#F6F8F5] py-24">
        <div className="mx-auto max-w-7xl px-5 lg:px-8">
          <div className="mx-auto max-w-2xl text-center">
            <p className="eyebrow text-lime-600">One platform · every fitness business</p>
            <h2 className="font-display mt-3 text-[34px] font-extrabold leading-tight text-slate-900 sm:text-[42px]">Everything you need to run a modern fitness business</h2>
            <p className="mt-4 text-[15.5px] leading-relaxed text-slate-500">Replace five disconnected tools with one connected system — from the first website visit to the hundredth workout logged.</p>
          </div>
          <div className="mt-14 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
            {[
              { icon: Globe2, title: 'Branded website & custom domains', text: 'Every gym gets a ready-made, mobile-first website with its own colours, logo, hero, plans, trainers and online joining. Connect a custom domain with DNS verification.', tone: 'bg-orange-50 text-orange-600' },
              { icon: Users, title: 'Member CRM & health records', text: 'A complete profile for every member: contact details, goals, measurements, medical notes, emergency contacts, consent records, memberships and payments.', tone: 'bg-blue-50 text-blue-600' },
              { icon: CreditCard, title: 'Memberships, invoices & payments', text: 'Sell monthly, quarterly or annual plans with offers and discounts. Generate invoices, collect sandbox or Razorpay payments, track dues and auto-extend plans.', tone: 'bg-emerald-50 text-emerald-600' },
              { icon: Dumbbell, title: 'Workout builder & assignment', text: 'Build reusable workout plans with days, sets, reps and rest. Assign them to members or let trainers share templates. Members log every session and get coach feedback.', tone: 'bg-violet-50 text-violet-600' },
              { icon: Salad, title: 'Nutrition plans & daily logging', text: 'Create diet plans with target macros and meals. Members log meals, water and activity, and see calories, protein and trends against their plan.', tone: 'bg-rose-50 text-rose-600' },
              { icon: BarChart3, title: 'Owner & trainer dashboards', text: 'Live revenue, new members, attendance, renewals due, top members and trainer performance. Trainers see their own clients, plans and unread messages.', tone: 'bg-cyan-50 text-cyan-700' },
              { icon: MessageSquare, title: 'Messaging, announcements & reminders', text: 'Trainers and members chat inside the gym workspace. Send announcements to all, trainers or clients. Automated reminders cover expiries, payments, birthdays and inactivity.', tone: 'bg-amber-50 text-amber-700' },
              { icon: HeartPulse, title: 'Progress, assessments & goals', text: 'Track weight, body fat, muscle mass, waist and BMI over time. Run fitness assessments and set measurable goals with progress bars.', tone: 'bg-pink-50 text-pink-600' },
              { icon: UserCog, title: 'Super Admin control centre', text: 'Approve gyms, manage users and subscriptions, edit plans, broadcast notifications, review audit logs, monitor system health and toggle feature flags.', tone: 'bg-slate-100 text-slate-700' },
            ].map((f) => (
              <div key={f.title} className="group rounded-3xl border border-slate-200/80 bg-white p-6 shadow-[0_1px_2px_rgba(15,23,42,.04)] transition hover:-translate-y-1 hover:shadow-lg">
                <span className={`flex h-12 w-12 items-center justify-center rounded-2xl ${f.tone}`}><f.icon size={22} /></span>
                <h3 className="mt-5 text-[16.5px] font-bold tracking-tight text-slate-900">{f.title}</h3>
                <p className="mt-2 text-[13.5px] leading-relaxed text-slate-500">{f.text}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* FOR GYMS SPLIT */}
      <section id="for-gyms" className="bg-white py-24">
        <div className="mx-auto grid max-w-7xl items-center gap-14 px-5 lg:grid-cols-2 lg:px-8">
          <div className="relative order-2 lg:order-1">
            <div className="overflow-hidden rounded-[32px] border border-slate-200 shadow-2xl">
              <img src="/images/gym-interior.jpg" alt="Premium gym interior" className="h-[440px] w-full object-cover" />
            </div>
            <div className="absolute -bottom-7 left-6 right-6 rounded-2xl border border-slate-200 bg-white p-4 shadow-xl sm:left-10 sm:right-auto sm:w-[330px]">
              <div className="flex items-center gap-2 text-[11px] font-bold uppercase tracking-[0.14em] text-slate-500"><Globe2 size={13} className="text-orange-500" /> Your branded site is live</div>
              <div className="mt-2.5 flex items-center gap-2 rounded-xl bg-slate-50 px-3 py-2 text-[13px] font-semibold text-slate-700">
                <span className="h-2 w-2 rounded-full bg-emerald-500" /> power-gym.yourdomain.com
                <BadgeCheck size={15} className="ml-auto text-emerald-500" />
              </div>
              <p className="mt-2.5 text-xs text-slate-500">Custom colours, logo, hero, plans, trainers, offers and online join — ready on day one.</p>
            </div>
          </div>
          <div className="order-1 lg:order-2 lg:pl-6">
            <p className="eyebrow text-orange-600">For gym owners & studio managers</p>
            <h2 className="font-display mt-3 text-[34px] font-extrabold leading-tight text-slate-900 sm:text-[42px]">Your gym deserves more than a spreadsheet and a WhatsApp group</h2>
            <p className="mt-4 text-[15.5px] leading-relaxed text-slate-500">Bring every part of your gym online with a workspace your team will actually enjoy using — and a public website that turns visitors into paying members.</p>
            <ul className="mt-7 space-y-4">
              {[
                { title: 'Launch a white-label site in minutes', text: 'Pick your colours, add your trainers and plans, and share your link. Custom domain verification is built into Settings.' },
                { title: 'Collect payments and stop chasing dues', text: 'Online join creates the member, membership and invoice automatically. Track paid, pending and failed payments in one place.' },
                { title: 'Give trainers a workspace they love', text: 'Trainers only see their assigned clients, can assign plans, review logs and reply to messages without stepping on each other.' },
                { title: 'Know your numbers every morning', text: 'Revenue, new members, today\'s check-ins, upcoming renewals, attendance trends and plan performance — all live.' },
              ].map((b) => (
                <li key={b.title} className="flex gap-3.5">
                  <span className="mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-lime-100 text-lime-700"><BadgeCheck size={14} /></span>
                  <div>
                    <p className="text-[14.5px] font-bold text-slate-900">{b.title}</p>
                    <p className="mt-0.5 text-[13.5px] leading-relaxed text-slate-500">{b.text}</p>
                  </div>
                </li>
              ))}
            </ul>
            <div className="mt-8 flex flex-wrap gap-3">
              <Link href="/partner" className="btn-primary">Start your free trial <ArrowRight size={16} /></Link>
              <Link href="/gym/fitzone" className="btn-outline">Visit FitZone demo site</Link>
            </div>
          </div>
        </div>
      </section>

      {/* ROLES */}
      <section id="roles" className="relative overflow-hidden bg-[#0B1220] py-24 text-white">
        <div className="absolute inset-0 bg-grid-dark opacity-60" />
        <div className="absolute right-0 top-0 h-[380px] w-[380px] rounded-full bg-lime-500/15 blur-[120px]" />
        <div className="relative mx-auto max-w-7xl px-5 lg:px-8">
          <div className="mx-auto max-w-2xl text-center">
            <p className="eyebrow text-lime-400">Built for every role</p>
            <h2 className="font-display mt-3 text-[34px] font-extrabold leading-tight sm:text-[42px]">One login. A workspace made for you.</h2>
            <p className="mt-4 text-[15.5px] leading-relaxed text-slate-300">Owners, trainers, members and platform admins each get a focused experience with exactly the right permissions.</p>
          </div>
          <div className="mt-14 grid gap-5 md:grid-cols-2 lg:grid-cols-4">
            {[
              { icon: LayoutDashboard, title: 'Gym owners', text: 'Full control of members, staff, plans, payments, reports, branding and billing.', href: '/login', link: 'Open owner demo', color: 'from-orange-500/20 to-orange-500/5', iconColor: 'text-orange-400', img: '/images/gym-interior.jpg' },
              { icon: Activity, title: 'Trainers & nutritionists', text: 'A focused client list with plans, workout feedback, diet tools and messaging.', href: '/login', link: 'Open trainer demo', color: 'from-blue-500/20 to-blue-500/5', iconColor: 'text-blue-400', img: '/images/trainer-coach.jpg' },
              { icon: Smartphone, title: 'Members & individuals', text: 'Today\'s workout, meal and water logging, measurements, goals, plans and coach chat.', href: '/login', link: 'Open member demo', color: 'from-lime-500/20 to-lime-500/5', iconColor: 'text-lime-400', img: '/images/hero-athlete.jpg' },
              { icon: ShieldCheck, title: 'Platform super admin', text: 'Approve tenants, manage plans and subscriptions, broadcast, and monitor everything.', href: '/login', link: 'Open admin demo', color: 'from-violet-500/20 to-violet-500/5', iconColor: 'text-violet-400', img: '/images/nutrition-bowl.jpg' },
            ].map((r) => (
              <Link key={r.title} href={r.href} className="group relative overflow-hidden rounded-3xl border border-white/10 bg-white/[.04] transition hover:-translate-y-1 hover:bg-white/[.07]">
                <div className="h-36 overflow-hidden">
                  <img src={r.img} alt="" className="h-full w-full object-cover opacity-70 transition duration-500 group-hover:scale-105 group-hover:opacity-90" />
                </div>
                <div className="p-6">
                  <span className={`flex h-10 w-10 items-center justify-center rounded-xl bg-gradient-to-br ${r.color} ${r.iconColor}`}><r.icon size={19} /></span>
                  <h3 className="mt-4 text-[17px] font-bold">{r.title}</h3>
                  <p className="mt-2 min-h-[60px] text-[13px] leading-relaxed text-slate-300">{r.text}</p>
                  <span className="mt-4 inline-flex items-center gap-1.5 text-[13px] font-bold text-lime-400 transition group-hover:gap-2.5">{r.link} <ArrowRight size={14} /></span>
                </div>
              </Link>
            ))}
          </div>
          <div className="mt-6 flex flex-wrap items-center justify-center gap-x-6 gap-y-2 rounded-2xl border border-white/10 bg-white/[.03] px-6 py-4 text-[13px] text-slate-300">
            <span className="inline-flex items-center gap-2"><Star size={14} className="text-lime-400" /> Demo accounts are pre-filled on the login page</span>
            <span className="inline-flex items-center gap-2"><CalendarCheck size={14} className="text-lime-400" /> Live data: 3 active gyms, 16 members, real invoices & logs</span>
          </div>
        </div>
      </section>

      {/* MEMBER APP SPLIT */}
      <section className="bg-white py-24">
        <div className="mx-auto grid max-w-7xl items-center gap-14 px-5 lg:grid-cols-2 lg:px-8">
          <div>
            <p className="eyebrow text-emerald-600">For members & individual users</p>
            <h2 className="font-display mt-3 text-[34px] font-extrabold leading-tight text-slate-900 sm:text-[42px]">Your entire fitness routine, in one calm place</h2>
            <p className="mt-4 text-[15.5px] leading-relaxed text-slate-500">Whether you train at a JourneyFitDaily gym or on your own, your daily plan, progress and coach are always one tap away.</p>
            <div className="mt-8 grid gap-4 sm:grid-cols-2">
              {[
                { icon: Dumbbell, title: 'Today\'s workout', text: 'See the day\'s exercises with sets, reps and rest. Log the session in seconds and keep your streak alive.' },
                { icon: Salad, title: 'Nutrition that fits', text: 'Follow your assigned diet plan, log meals and water, and see macros against your daily targets.' },
                { icon: Activity, title: 'Progress you can see', text: 'Weight, body fat, BMI, measurements, assessments and weekly activity trends in one clear timeline.' },
                { icon: MessageSquare, title: 'Your coach, one message away', text: 'Chat with your trainer, get feedback on workouts and never miss an announcement.' },
              ].map((f) => (
                <div key={f.title} className="rounded-2xl border border-slate-200 bg-slate-50/60 p-5">
                  <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-white text-emerald-600 shadow-sm"><f.icon size={19} /></span>
                  <h3 className="mt-3.5 text-[14.5px] font-bold text-slate-900">{f.title}</h3>
                  <p className="mt-1.5 text-[13px] leading-relaxed text-slate-500">{f.text}</p>
                </div>
              ))}
            </div>
            <div className="mt-8 flex flex-wrap gap-3">
              <Link href="/signup" className="btn-lime">Start your fitness journey <ArrowRight size={16} /></Link>
              <Link href="/login" className="btn-outline">Try the member demo</Link>
            </div>
          </div>
          <div className="relative">
            <div className="grid grid-cols-2 gap-4">
              <img src="/images/nutrition-bowl.jpg" alt="Healthy high-protein meal" className="col-span-2 h-[250px] w-full rounded-[28px] object-cover shadow-xl" />
              <div className="rounded-[24px] border border-slate-200 bg-white p-5 shadow-soft">
                <p className="text-[11px] font-bold uppercase tracking-[0.14em] text-slate-400">Today\'s fuel</p>
                <p className="mt-2 text-[28px] font-extrabold tracking-tight text-slate-900">1,670 <span className="text-sm font-semibold text-slate-400">/ 1,800 kcal</span></p>
                <div className="mt-3 h-2 overflow-hidden rounded-full bg-slate-100"><div className="h-full w-[92%] rounded-full bg-emerald-500" /></div>
                <div className="mt-4 grid grid-cols-3 gap-2 text-center text-[11px]">
                  <div className="rounded-xl bg-slate-50 py-2"><p className="font-extrabold text-slate-900">118g</p><p className="text-slate-500">Protein</p></div>
                  <div className="rounded-xl bg-slate-50 py-2"><p className="font-extrabold text-slate-900">164g</p><p className="text-slate-500">Carbs</p></div>
                  <div className="rounded-xl bg-slate-50 py-2"><p className="font-extrabold text-slate-900">54g</p><p className="text-slate-500">Fat</p></div>
                </div>
              </div>
              <div className="rounded-[24px] bg-[#0B1220] p-5 text-white shadow-soft">
                <p className="text-[11px] font-bold uppercase tracking-[0.14em] text-lime-400">Weekly streak</p>
                <p className="mt-2 text-[34px] font-extrabold leading-none tracking-tight">12 days</p>
                <div className="mt-4 flex items-end gap-1.5">
                  {[40, 65, 30, 90, 70, 100, 55].map((h, i) => (
                    <span key={i} className={`flex-1 rounded-md ${i === 5 ? 'bg-lime-400' : 'bg-white/15'}`} style={{ height: h * 0.45 }} />
                  ))}
                </div>
                <p className="mt-3 text-[11.5px] text-slate-400">Push · Pull · Legs · Core</p>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* PRICING */}
      <section id="pricing" className="bg-[#F6F8F5] py-24">
        <div className="mx-auto max-w-7xl px-5 lg:px-8">
          <div className="mx-auto mb-10 max-w-2xl text-center">
            <p className="eyebrow text-lime-600">Simple pricing</p>
            <h2 className="font-display mt-3 text-[34px] font-extrabold leading-tight text-slate-900 sm:text-[42px]">Plans that grow with your gym — and your goals</h2>
            <p className="mt-4 text-[15.5px] leading-relaxed text-slate-500">Start with a 14-day free trial. Upgrade, downgrade or cancel whenever you like.</p>
          </div>
          <PricingPlans initialAudience="gym" />
        </div>
      </section>

      {/* CTA */}
      <section className="bg-white pb-24">
        <div className="mx-auto max-w-7xl px-5 lg:px-8">
          <div className="relative overflow-hidden rounded-[36px] bg-[#0B1220] px-7 py-14 text-center text-white sm:px-14">
            <div className="absolute inset-0 bg-grid-dark opacity-60" />
            <div className="absolute -left-20 -top-20 h-72 w-72 rounded-full bg-lime-500/25 blur-[100px]" />
            <div className="absolute -bottom-24 -right-10 h-72 w-72 rounded-full bg-emerald-400/15 blur-[100px]" />
            <div className="relative mx-auto max-w-2xl">
              <span className="inline-flex items-center gap-2 rounded-full border border-lime-400/25 bg-lime-400/10 px-3.5 py-1.5 text-[12px] font-semibold text-lime-300"><Sparkles size={13} /> Your next member is searching for you</span>
              <h2 className="font-display mt-5 text-[34px] font-extrabold leading-tight sm:text-[44px]">Give your gym the digital home it deserves</h2>
              <p className="mt-4 text-[15.5px] leading-relaxed text-slate-300">Launch your branded site, start collecting payments and give every member a fitness journey worth staying for.</p>
              <div className="mt-8 flex flex-wrap justify-center gap-3">
                <Link href="/partner" className="inline-flex items-center gap-2 rounded-2xl bg-lime-500 px-6 py-3.5 text-[15px] font-bold text-[#08130A] transition hover:bg-lime-400">Start your free trial <ArrowRight size={17} /></Link>
                <Link href="/login" className="inline-flex items-center gap-2 rounded-2xl border border-white/15 bg-white/[.06] px-6 py-3.5 text-[15px] font-semibold text-white transition hover:bg-white/[.12]">Explore demo accounts</Link>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* FOOTER */}
      <footer className="border-t border-slate-200 bg-[#F6F8F5] pb-10 pt-14">
        <div className="mx-auto max-w-7xl px-5 lg:px-8">
          <div className="grid gap-10 sm:grid-cols-2 lg:grid-cols-4">
            <div>
              <Logo href="/" />
              <p className="mt-4 max-w-xs text-[13px] leading-relaxed text-slate-500">The all-in-one fitness platform for gyms, trainers and individuals. White-label websites, memberships, workouts, nutrition and growth — in one place.</p>
            </div>
            <div>
              <p className="text-[12px] font-bold uppercase tracking-[0.14em] text-slate-400">Product</p>
              <ul className="mt-4 space-y-2.5 text-[13.5px] text-slate-600">
                <li><a href="#platform" className="hover:text-slate-900">Platform features</a></li>
                <li><a href="#pricing" className="hover:text-slate-900">Pricing</a></li>
                <li><Link href="/gym/power-gym" className="hover:text-slate-900">Power Gym demo site</Link></li>
                <li><Link href="/gym/fitzone" className="hover:text-slate-900">FitZone demo site</Link></li>
              </ul>
            </div>
            <div>
              <p className="text-[12px] font-bold uppercase tracking-[0.14em] text-slate-400">Get started</p>
              <ul className="mt-4 space-y-2.5 text-[13.5px] text-slate-600">
                <li><Link href="/partner" className="hover:text-slate-900">List your gym</Link></li>
                <li><Link href="/signup" className="hover:text-slate-900">Create a personal account</Link></li>
                <li><Link href="/login" className="hover:text-slate-900">Log in</Link></li>
              </ul>
            </div>
            <div>
              <p className="text-[12px] font-bold uppercase tracking-[0.14em] text-slate-400">Demo workspaces</p>
              <ul className="mt-4 space-y-2.5 text-[13.5px] text-slate-600">
                <li><Link href="/login" className="hover:text-slate-900">Gym owner & trainer</Link></li>
                <li><Link href="/login" className="hover:text-slate-900">Member & individual</Link></li>
                <li><Link href="/login" className="hover:text-slate-900">Super Admin</Link></li>
              </ul>
            </div>
          </div>
          <div className="mt-12 flex flex-col items-center justify-between gap-3 border-t border-slate-200 pt-6 text-[12.5px] text-slate-500 sm:flex-row">
            <p>© {new Date().getFullYear()} JourneyFitDaily. Built for gyms and the people who train in them.</p>
            <p className="flex items-center gap-1.5"><ShieldCheck size={14} className="text-emerald-600" /> Privacy-first · Consent-based health data</p>
          </div>
        </div>
      </footer>
    </div>
  );
}
