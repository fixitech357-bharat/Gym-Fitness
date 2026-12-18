'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { useParams } from 'next/navigation';
import { ArrowLeft, ShieldCheck } from 'lucide-react';
import LoginForm from '@/components/LoginForm';
import Logo from '@/components/Logo';
import { api } from '@/lib/api';
import { PageLoader } from '@/components/ui';

export default function GymLoginPage() {
  const params = useParams<{ slug: string }>();
  const slug = params?.slug || '';
  const [gym, setGym] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [notFound, setNotFound] = useState(false);

  useEffect(() => {
    if (!slug) return;
    api(`/public/gym/${slug}`)
      .then(setGym)
      .catch(() => setNotFound(true))
      .finally(() => setLoading(false));
  }, [slug]);

  if (loading) return <div className="min-h-screen bg-[#F6F8F5]"><PageLoader label="Loading gym…" /></div>;
  if (notFound || !gym) {
    return (
      <div className="flex min-h-screen flex-col items-center justify-center bg-[#F6F8F5] px-5 text-center">
        <p className="text-2xl font-extrabold text-slate-900">Gym not found</p>
        <p className="mt-2 text-sm text-slate-500">This gym site isn&apos;t available right now.</p>
        <Link href="/" className="btn-primary mt-5">Back to JourneyFitDaily</Link>
      </div>
    );
  }

  const b = gym.branding || {};
  const primary = b.primary_color || '#6FCF3F';
  const hero = b.hero_image_url || '/images/gym-interior.jpg';

  return (
    <div className="flex min-h-screen bg-white" style={{ ['--gym-primary' as any]: primary }}>
      <div className="relative hidden w-[45%] overflow-hidden bg-[#0B1220] lg:block">
        <img src={hero} alt={gym.gym?.name} className="absolute inset-0 h-full w-full object-cover opacity-60" />
        <div className="absolute inset-0 bg-gradient-to-t from-[#0B1220] via-[#0B1220]/70 to-[#0B1220]/30" />
        <div className="relative flex h-full flex-col justify-between p-10">
          <Link href={`/gym/${slug}`} className="inline-flex w-fit items-center gap-2 rounded-full border border-white/15 bg-black/25 px-3.5 py-1.5 text-[12px] font-semibold text-white backdrop-blur transition hover:bg-black/40">
            <ArrowLeft size={14} /> Back to gym website
          </Link>
          <div>
            <p className="eyebrow text-white/70">Member & team sign in</p>
            <h2 className="font-display mt-3 text-[38px] font-extrabold leading-tight text-white">{gym.gym?.name}</h2>
            <p className="mt-3 max-w-sm text-[14.5px] leading-relaxed text-slate-200">{b.tagline || 'Your fitness journey starts here.'}</p>
            <div className="mt-6 inline-flex items-center gap-2 rounded-xl border border-white/10 bg-white/10 px-4 py-2.5 text-[12.5px] font-medium text-white backdrop-blur">
              <ShieldCheck size={15} style={{ color: primary }} /> Secured by JourneyFitDaily
            </div>
          </div>
        </div>
      </div>
      <div className="flex w-full flex-col lg:w-[55%]">
        <div className="flex items-center justify-between px-5 py-5 sm:px-10">
          <div className="lg:hidden">
            <Logo href={`/gym/${slug}`} gymName={gym.gym?.name} gymLogo={b.logo_url} color={primary} />
          </div>
          <Link href="/login" className="ml-auto text-[13px] font-semibold text-slate-500 hover:text-slate-900">JourneyFitDaily login</Link>
        </div>
        <div className="flex flex-1 items-center justify-center px-5 pb-12 sm:px-10">
          <div className="w-full max-w-[420px]">
            <div className="hidden lg:block">
              <Logo href={`/gym/${slug}`} gymName={gym.gym?.name} gymLogo={b.logo_url} color={primary} />
            </div>
            <h1 className="font-display mt-6 text-[30px] font-extrabold tracking-tight text-slate-900">Welcome to {gym.gym?.name}</h1>
            <p className="mt-2 text-[14px] leading-relaxed text-slate-500">Sign in to your member app or gym workspace.</p>
            <div className="mt-7">
              <LoginForm gymSlug={slug} gymName={gym.gym?.name} brandColor={primary} />
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
