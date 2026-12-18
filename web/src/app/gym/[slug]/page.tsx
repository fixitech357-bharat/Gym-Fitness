import Link from 'next/link';
import { notFound } from 'next/navigation';
import {
  ArrowRight,
  BadgeCheck,
  Clock,
  Dumbbell,
  Flame,
  Instagram,
  Facebook,
  MapPin,
  Phone,
  ShieldCheck,
  Sparkles,
  Star,
  Users,
  Youtube,
} from 'lucide-react';
import { SERVER_API } from '@/lib/api';
import { inr } from '@/lib/format';

export const dynamic = 'force-dynamic';

async function getGym(slug: string) {
  try {
    const res = await fetch(`${SERVER_API}/api/v1/public/gym/${slug}`, { cache: 'no-store' });
    if (!res.ok) return null;
    return await res.json();
  } catch {
    return null;
  }
}

export default async function GymPublicPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const data = await getGym(slug);
  if (!data?.gym) notFound();

  const { gym, branding: b = {}, plans = [], trainers = [], offers = [], branches = [], stats = {} } = data;
  const primary = b.primary_color || '#6FCF3F';
  const accent = b.accent_color || '#22C55E';
  const secondary = b.secondary_color || '#0B1220';
  const heroImg = b.hero_image_url || '/images/gym-interior.jpg';
  const pageStyle = { ['--gym-primary' as any]: primary, ['--gym-accent' as any]: accent } as React.CSSProperties;
  const trainersList = trainers.slice(0, 3);

  return (
    <div className="min-h-screen bg-[#F7F8F6] text-slate-900" style={pageStyle}>
      {/* Announcement strip */}
      {offers.length > 0 && (
        <div className="px-4 py-2 text-center text-[12.5px] font-semibold text-[#08130A]" style={{ background: primary }}>
          <Sparkles size={13} className="mr-1.5 inline" />
          Limited offer: use code <span className="mx-1 rounded-md bg-black/15 px-1.5 py-0.5 font-mono font-bold">{offers[0].code}</span> for {offers[0].discount_type === 'percent' ? `${Number(offers[0].discount_value)}% off` : `${inr(offers[0].discount_value)} off`} your membership
        </div>
      )}

      {/* Header */}
      <header className="sticky top-0 z-40 border-b border-slate-200/70 bg-white/90 backdrop-blur-xl">
        <div className="mx-auto flex h-[68px] max-w-7xl items-center justify-between px-5 lg:px-8">
          <Link href={`/gym/${slug}`} className="inline-flex items-center gap-2.5">
            {b.logo_url ? (
              // eslint-disable-next-line @next/next/no-img-element
              <img src={b.logo_url} alt={gym.name} className="h-10 w-10 rounded-xl object-cover" />
            ) : (
              <span className="inline-flex h-10 w-10 items-center justify-center rounded-xl text-[15px] font-black text-[#08130A]" style={{ background: primary }}>{gym.name.slice(0, 1)}</span>
            )}
            <span>
              <span className="block text-[16px] font-extrabold leading-tight tracking-tight text-slate-900">{gym.name}</span>
              <span className="block text-[10.5px] font-semibold uppercase tracking-[0.14em] text-slate-400">{gym.city || gym.gym_type || 'Fitness club'}</span>
            </span>
          </Link>
          <nav className="hidden items-center gap-7 text-[13.5px] font-semibold text-slate-600 lg:flex">
            <a href="#about" className="hover:text-slate-900">About</a>
            <a href="#membership" className="hover:text-slate-900">Membership</a>
            <a href="#team" className="hover:text-slate-900">Team</a>
            <a href="#visit" className="hover:text-slate-900">Visit us</a>
          </nav>
          <div className="flex items-center gap-2">
            <Link href={`/gym/${slug}/login`} className="hidden rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-[13px] font-bold text-slate-700 transition hover:bg-slate-50 sm:inline-flex">Member login</Link>
            <Link href={`/gym/${slug}/join`} className="inline-flex items-center gap-1.5 rounded-xl px-4 py-2.5 text-[13px] font-bold text-[#08130A] shadow-sm transition hover:brightness-95" style={{ background: primary }}>
              Join now <ArrowRight size={15} />
            </Link>
          </div>
        </div>
      </header>

      {/* Hero */}
      <section className="relative overflow-hidden bg-[#0B1220] text-white">
        <img src={heroImg} alt={gym.name} className="absolute inset-0 h-full w-full object-cover opacity-55" />
        <div className="absolute inset-0" style={{ background: `linear-gradient(100deg, ${secondary}F2 0%, ${secondary}CC 42%, ${secondary}55 100%)` }} />
        <div className="relative mx-auto grid max-w-7xl gap-10 px-5 py-20 sm:py-24 lg:grid-cols-[1.15fr_.85fr] lg:px-8 lg:py-28">
          <div>
            <span className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-3.5 py-1.5 text-[12px] font-semibold backdrop-blur" style={{ color: '#fff' }}>
              <span className="h-1.5 w-1.5 rounded-full" style={{ background: primary }} /> {b.tagline || gym.gym_type || 'Train • Track • Transform'}
            </span>
            <h1 className="font-display mt-6 max-w-2xl text-[42px] font-extrabold leading-[1.04] text-balance sm:text-[58px]">{b.hero_title || `Welcome to ${gym.name}`}</h1>
            <p className="mt-5 max-w-xl text-[16px] leading-relaxed text-slate-200">{b.hero_subtitle || 'Expert coaching, great equipment and a community that keeps you coming back.'}</p>
            <div className="mt-8 flex flex-wrap items-center gap-3">
              <Link href={`/gym/${slug}/join`} className="inline-flex items-center gap-2 rounded-2xl px-6 py-3.5 text-[15px] font-bold text-[#08130A] shadow-xl transition hover:brightness-95" style={{ background: primary }}>
                Start your membership <ArrowRight size={17} />
              </Link>
              <a href="#membership" className="inline-flex items-center gap-2 rounded-2xl border border-white/20 bg-white/10 px-6 py-3.5 text-[15px] font-semibold text-white backdrop-blur transition hover:bg-white/20">
                View plans
              </a>
            </div>
            <div className="mt-9 flex flex-wrap gap-x-7 gap-y-3 text-[13px] text-slate-200">
              {[
                { icon: Users, label: `${stats.members || '100'}+ active members` },
                { icon: Dumbbell, label: `${stats.trainers || '2'} expert coaches` },
                { icon: MapPin, label: `${stats.branches || 1} ${(stats.branches || 1) === 1 ? 'location' : 'locations'}` },
              ].map((i) => (
                <span key={i.label} className="inline-flex items-center gap-2">
                  <i.icon size={16} style={{ color: primary }} /> {i.label}
                </span>
              ))}
            </div>
          </div>
          <div className="hidden items-end justify-end lg:flex">
            <div className="w-full max-w-[330px] rounded-3xl border border-white/15 bg-black/30 p-5 backdrop-blur-md">
              <p className="text-[11px] font-bold uppercase tracking-[0.16em]" style={{ color: primary }}>Why train with us</p>
              <ul className="mt-4 space-y-3.5 text-[13px] text-slate-100">
                {['Personalised training plans for your goal', 'Coach check-ins and progress tracking', 'Flexible membership plans that fit your routine', 'A motivating community that shows up daily'].map((t) => (
                  <li key={t} className="flex items-start gap-2.5"><BadgeCheck size={16} className="mt-0.5 shrink-0" style={{ color: primary }} /> {t}</li>
                ))}
              </ul>
            </div>
          </div>
        </div>
      </section>

      {/* Value strip */}
      <section id="about" className="border-b border-slate-200 bg-white">
        <div className="mx-auto grid max-w-7xl gap-8 px-5 py-14 lg:grid-cols-[1.05fr_.95fr] lg:px-8">
          <div>
            <p className="eyebrow" style={{ color: primary }}>About {gym.name}</p>
            <h2 className="font-display mt-3 text-[30px] font-extrabold leading-tight tracking-tight text-slate-900 sm:text-[36px]">More than a gym. A place to become your best.</h2>
            <p className="mt-4 text-[15px] leading-relaxed text-slate-600">{b.about || `${gym.name} is a modern fitness destination built around expert coaching, a supportive community and results that last.`}</p>
            <div className="mt-7 grid gap-4 sm:grid-cols-3">
              {[
                { icon: Flame, title: 'Expert-led training', text: 'Coaches who plan, correct and motivate.' },
                { icon: ShieldCheck, title: 'Your pace, your plan', text: 'Every programme adapts to your level.' },
                { icon: Star, title: 'Progress you can see', text: 'Measurements, logs and regular check-ins.' },
              ].map((i) => (
                <div key={i.title}>
                  <span className="flex h-10 w-10 items-center justify-center rounded-xl text-[#08130A]" style={{ background: `${primary}26` }}>
                    <i.icon size={18} style={{ color: '#0B1220' }} />
                  </span>
                  <p className="mt-3 text-[13.5px] font-bold text-slate-900">{i.title}</p>
                  <p className="mt-1 text-[12.5px] leading-relaxed text-slate-500">{i.text}</p>
                </div>
              ))}
            </div>
          </div>
          <div className="relative">
            <img src={heroImg === '/images/hero-athlete.jpg' ? '/images/gym-interior.jpg' : heroImg} alt={`${gym.name} interior`} className="h-[350px] w-full rounded-[28px] object-cover shadow-xl sm:h-[400px]" />
            <div className="absolute -bottom-5 left-5 right-5 flex items-center justify-between gap-3 rounded-2xl border border-slate-200 bg-white px-5 py-4 shadow-xl sm:left-auto sm:right-6 sm:w-[270px]">
              <div>
                <p className="text-[11px] font-bold uppercase tracking-[0.14em] text-slate-400">Open today</p>
                <p className="mt-0.5 text-[14px] font-extrabold text-slate-900">{branches[0]?.opening_time || '05:00'} – {branches[0]?.closing_time || '22:00'}</p>
              </div>
              <span className="flex h-10 w-10 items-center justify-center rounded-xl text-[#08130A]" style={{ background: primary }}><Clock size={18} /></span>
            </div>
          </div>
        </div>
      </section>

      {/* Membership plans */}
      <section id="membership" className="mx-auto max-w-7xl px-5 py-20 lg:px-8">
        <div className="mx-auto max-w-2xl text-center">
          <p className="eyebrow" style={{ color: primary === '#F97316' ? '#C2410C' : primary }}>Membership plans</p>
          <h2 className="font-display mt-3 text-[32px] font-extrabold tracking-tight text-slate-900 sm:text-[38px]">Find the plan that fits your goals</h2>
          <p className="mt-3 text-[15px] leading-relaxed text-slate-500">Simple, transparent pricing. Join online in minutes — your membership starts as soon as you complete payment.</p>
        </div>
        <div className="mt-10 grid gap-5 md:grid-cols-3">
          {plans.map((p: any, i: number) => {
            const isFeatured = plans.length >= 3 ? i === 1 : i === 0;
            return (
              <div key={p.id} className={`relative flex flex-col rounded-3xl border p-7 transition ${isFeatured ? 'border-transparent bg-[#0B1220] text-white shadow-2xl' : 'border-slate-200 bg-white shadow-soft hover:shadow-lg'}`}>
                {isFeatured && (
                  <span className="absolute -top-3 left-1/2 -translate-x-1/2 rounded-full px-3 py-1 text-[10.5px] font-extrabold uppercase tracking-wider text-[#08130A]" style={{ background: primary }}>Most popular</span>
                )}
                <h3 className={`text-[17px] font-extrabold ${isFeatured ? 'text-white' : 'text-slate-900'}`}>{p.name}</h3>
                <p className={`mt-1.5 min-h-[40px] text-[13px] leading-relaxed ${isFeatured ? 'text-slate-300' : 'text-slate-500'}`}>{p.description}</p>
                <div className="mt-5 flex items-end gap-1.5">
                  <span className={`font-display text-[38px] font-extrabold leading-none ${isFeatured ? 'text-white' : 'text-slate-900'}`}>{inr(p.price)}</span>
                  <span className={`pb-1 text-[12.5px] ${isFeatured ? 'text-slate-400' : 'text-slate-500'}`}>/ {p.duration_months === 1 ? 'month' : p.duration_months === 12 ? 'year' : `${p.duration_months} months`}</span>
                </div>
                {p.joining_fee > 0 && <p className={`mt-1 text-[12px] ${isFeatured ? 'text-slate-400' : 'text-slate-500'}`}>+ one-time joining fee {inr(p.joining_fee)}</p>}
                {p.pt_sessions > 0 && <p className={`mt-1 text-[12px] font-semibold ${isFeatured ? 'text-lime-300' : 'text-emerald-600'}`}>Includes {p.pt_sessions} personal training sessions</p>}
                <ul className="mt-6 flex-1 space-y-3">
                  {(p.features || []).map((f: string, fi: number) => (
                    <li key={fi} className="flex items-start gap-2.5 text-[13.5px]">
                      <span className="mt-0.5 flex h-4 w-4 shrink-0 items-center justify-center rounded-full" style={{ background: isFeatured ? `${primary}33` : `${primary}1F`, color: isFeatured ? primary : '#0B1220' }}>
                        <BadgeCheck size={11} />
                      </span>
                      <span className={isFeatured ? 'text-slate-200' : 'text-slate-600'}>{f}</span>
                    </li>
                  ))}
                </ul>
                <Link href={`/gym/${slug}/join?plan=${p.id}`} className={`mt-7 inline-flex items-center justify-center gap-2 rounded-xl px-4 py-3.5 text-[14px] font-bold transition ${isFeatured ? 'text-[#08130A] hover:brightness-95' : 'bg-[#0B1220] text-white hover:bg-[#182740]'}`} style={isFeatured ? { background: primary } : undefined}>
                  Join with {p.name} <ArrowRight size={16} />
                </Link>
              </div>
            );
          })}
        </div>
        {offers.length > 0 && (
          <div className="mt-8 flex flex-wrap items-center justify-center gap-3">
            {offers.map((o: any) => (
              <span key={o.code} className="inline-flex items-center gap-2 rounded-full border border-dashed border-slate-300 bg-white px-4 py-2 text-[12.5px] font-medium text-slate-600">
                <Sparkles size={13} style={{ color: primary === '#F97316' ? '#C2410C' : primary }} /> {o.name}: code <span className="rounded bg-slate-100 px-1.5 py-0.5 font-mono font-bold text-slate-900">{o.code}</span> · {o.discount_type === 'percent' ? `${Number(o.discount_value)}% off` : `${inr(o.discount_value)} off`}
              </span>
            ))}
          </div>
        )}
      </section>

      {/* Trainers */}
      {trainersList.length > 0 && (
        <section id="team" className="bg-white py-20">
          <div className="mx-auto max-w-7xl px-5 lg:px-8">
            <div className="flex flex-wrap items-end justify-between gap-4">
              <div>
                <p className="eyebrow" style={{ color: primary === '#F97316' ? '#C2410C' : primary }}>Meet your coaches</p>
                <h2 className="font-display mt-3 text-[32px] font-extrabold tracking-tight text-slate-900 sm:text-[38px]">People who will push you forward</h2>
              </div>
              <Link href={`/gym/${slug}/join`} className="btn-primary">Start training <ArrowRight size={16} /></Link>
            </div>
            <div className="mt-10 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
              {trainersList.map((t: any, i: number) => (
                <div key={t.id} className="group overflow-hidden rounded-3xl border border-slate-200 bg-white shadow-soft transition hover:-translate-y-1 hover:shadow-xl">
                  <div className="relative h-60 overflow-hidden bg-slate-100">
                    <img src={i === 0 ? '/images/trainer-coach.jpg' : i === 1 ? '/images/gym-interior.jpg' : '/images/hero-athlete.jpg'} alt={t.name} className="h-full w-full object-cover transition duration-500 group-hover:scale-105" />
                    <div className="absolute inset-0 bg-gradient-to-t from-black/55 via-transparent to-transparent" />
                    <span className="absolute left-4 top-4 rounded-full bg-white/90 px-3 py-1 text-[11px] font-bold capitalize text-slate-800 backdrop-blur">{t.kind === 'nutritionist' ? 'Nutritionist' : 'Trainer'}</span>
                    <div className="absolute bottom-4 left-4 right-4 text-white">
                      <p className="text-[17px] font-extrabold">{t.name}</p>
                      <p className="text-[12px] text-slate-200">{t.specialization} · {t.experience_years} yrs experience</p>
                    </div>
                  </div>
                  <div className="p-5">
                    <p className="text-[13px] leading-relaxed text-slate-500">{t.bio || 'Dedicated coach helping members train safely and see results.'}</p>
                    {t.certification && <p className="mt-3 inline-flex items-center gap-1.5 text-[12px] font-semibold text-slate-700"><BadgeCheck size={14} style={{ color: primary === '#F97316' ? '#C2410C' : primary }} /> {t.certification}</p>}
                  </div>
                </div>
              ))}
            </div>
          </div>
        </section>
      )}

      {/* Visit */}
      <section id="visit" className="mx-auto max-w-7xl px-5 py-20 lg:px-8">
        <div className="grid gap-8 lg:grid-cols-[.9fr_1.1fr]">
          <div>
            <p className="eyebrow" style={{ color: primary === '#F97316' ? '#C2410C' : primary }}>Visit us</p>
            <h2 className="font-display mt-3 text-[32px] font-extrabold tracking-tight text-slate-900 sm:text-[38px]">Come in, look around, feel the energy</h2>
            <p className="mt-4 text-[14.5px] leading-relaxed text-slate-500">Drop by for a tour or call us to book a free trial session. Your first step is closer than you think.</p>
            <div className="mt-6 space-y-3.5 text-[13.5px] text-slate-700">
              {b.contact_phone && <p className="flex items-center gap-3"><span className="flex h-9 w-9 items-center justify-center rounded-xl bg-white shadow-sm"><Phone size={16} /></span>{b.contact_phone}</p>}
              {b.contact_email && <p className="flex items-center gap-3"><span className="flex h-9 w-9 items-center justify-center rounded-xl bg-white shadow-sm"><BadgeCheck size={16} /></span>{b.contact_email}</p>}
              {(b.address || gym.city) && <p className="flex items-center gap-3"><span className="flex h-9 w-9 items-center justify-center rounded-xl bg-white shadow-sm"><MapPin size={16} /></span>{b.address || `${gym.city}, ${gym.state || ''}`}</p>}
            </div>
            <div className="mt-7 overflow-hidden rounded-3xl border border-slate-200 shadow-soft">
              <img src={heroImg === '/images/gym-interior.jpg' ? '/images/hero-athlete.jpg' : '/images/gym-interior.jpg'} alt={`${gym.name}`} className="h-[190px] w-full object-cover" />
            </div>
          </div>
          <div className="grid gap-4">
            {branches.map((br: any) => (
              <div key={br.id} className="rounded-3xl border border-slate-200 bg-white p-6 shadow-soft">
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div>
                    <h3 className="text-[16px] font-extrabold text-slate-900">{br.name}</h3>
                    <p className="mt-1 flex items-center gap-1.5 text-[13px] text-slate-500"><MapPin size={14} /> {br.address || `${gym.city}, ${gym.state}`}</p>
                  </div>
                  <span className="rounded-full px-3 py-1 text-[11.5px] font-bold text-[#08130A]" style={{ background: `${primary}2E` }}>{br.opening_time} – {br.closing_time}</span>
                </div>
                {br.phone && <p className="mt-3 flex items-center gap-2 text-[13px] text-slate-600"><Phone size={14} /> {br.phone}</p>}
              </div>
            ))}
            <div className="relative overflow-hidden rounded-3xl bg-[#0B1220] p-7 text-white">
              <div className="absolute -right-10 -top-10 h-48 w-48 rounded-full opacity-30 blur-3xl" style={{ background: primary }} />
              <div className="relative">
                <p className="text-[11px] font-bold uppercase tracking-[0.16em]" style={{ color: primary }}>Ready when you are</p>
                <h3 className="font-display mt-2 text-[25px] font-extrabold leading-tight">Your first workout is waiting.</h3>
                <p className="mt-2 max-w-md text-[13.5px] leading-relaxed text-slate-300">Join online today, pick your start date and get instant access to your member app with your trainer, plan and progress tracking.</p>
                <Link href={`/gym/${slug}/join`} className="mt-5 inline-flex items-center gap-2 rounded-xl px-5 py-3 text-[14px] font-bold text-[#08130A] transition hover:brightness-95" style={{ background: primary }}>
                  Become a member <ArrowRight size={16} />
                </Link>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Footer */}
      <footer className="bg-[#0B1220] pb-10 pt-14 text-slate-300">
        <div className="mx-auto max-w-7xl px-5 lg:px-8">
          <div className="grid gap-10 sm:grid-cols-2 lg:grid-cols-4">
            <div className="lg:col-span-2">
              <div className="flex items-center gap-2.5">
                <span className="inline-flex h-9 w-9 items-center justify-center rounded-xl text-[14px] font-black text-[#08130A]" style={{ background: primary }}>{gym.name.slice(0, 1)}</span>
                <span className="text-[18px] font-extrabold text-white">{gym.name}</span>
              </div>
              <p className="mt-4 max-w-md text-[13px] leading-relaxed text-slate-400">{b.tagline || 'Train with purpose. Live stronger.'} {gym.gym_type ? `· ${gym.gym_type}` : ''} {gym.city ? `· ${gym.city}` : ''}</p>
              <div className="mt-5 flex items-center gap-2">
                {b.instagram && <a href={b.instagram} target="_blank" rel="noreferrer" className="flex h-9 w-9 items-center justify-center rounded-xl bg-white/10 text-white hover:bg-white/20" aria-label="Instagram"><Instagram size={16} /></a>}
                {b.facebook && <a href={b.facebook} target="_blank" rel="noreferrer" className="flex h-9 w-9 items-center justify-center rounded-xl bg-white/10 text-white hover:bg-white/20" aria-label="Facebook"><Facebook size={16} /></a>}
                {b.youtube && <a href={b.youtube} target="_blank" rel="noreferrer" className="flex h-9 w-9 items-center justify-center rounded-xl bg-white/10 text-white hover:bg-white/20" aria-label="YouTube"><Youtube size={16} /></a>}
              </div>
            </div>
            <div>
              <p className="text-[11.5px] font-bold uppercase tracking-[0.14em] text-slate-500">Explore</p>
              <ul className="mt-4 space-y-2.5 text-[13px]">
                <li><a href="#about" className="hover:text-white">About us</a></li>
                <li><a href="#membership" className="hover:text-white">Membership plans</a></li>
                <li><a href="#team" className="hover:text-white">Our coaches</a></li>
                <li><a href="#visit" className="hover:text-white">Locations & hours</a></li>
              </ul>
            </div>
            <div>
              <p className="text-[11.5px] font-bold uppercase tracking-[0.14em] text-slate-500">Members</p>
              <ul className="mt-4 space-y-2.5 text-[13px]">
                <li><Link href={`/gym/${slug}/login`} className="hover:text-white">Member login</Link></li>
                <li><Link href={`/gym/${slug}/join`} className="hover:text-white">Join online</Link></li>
                <li><Link href="/" className="hover:text-white">JourneyFitDaily</Link></li>
              </ul>
            </div>
          </div>
          <div className="mt-10 flex flex-col items-center justify-between gap-3 border-t border-white/10 pt-6 text-[12px] text-slate-500 sm:flex-row">
            <p>© {new Date().getFullYear()} {gym.name} {gym.city ? `· ${gym.city}` : ''}. All rights reserved.</p>
            <p className="flex items-center gap-1.5">Powered by <Link href="/" className="font-bold text-slate-300 hover:text-white">JourneyFitDaily</Link></p>
          </div>
        </div>
      </footer>
    </div>
  );
}
