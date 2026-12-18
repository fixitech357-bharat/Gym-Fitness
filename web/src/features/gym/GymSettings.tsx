'use client';

import { useCallback, useEffect, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import {
  BadgeCheck,
  Building2,
  CheckCircle2,
  Copy,
  CreditCard,
  ExternalLink,
  Globe,
  Image as ImageIcon,
  IndianRupee,
  Palette,
  RefreshCw,
  Save,
  ShieldCheck,
  Trash2,
  Upload,
} from 'lucide-react';
import { useToast } from '@/components/Toast';
import { Badge, Button, Card, EmptyState, ErrorState, Field, Input, PageHeader, PageLoader, Progress, Select, Textarea } from '@/components/ui';
import { api } from '@/lib/api';
import { cx, formatDate, inr, statusTone, titleCase } from '@/lib/format';

const TABS = [
  { k: 'profile', l: 'Gym profile', icon: Building2 },
  { k: 'branding', l: 'Branding & website', icon: Palette },
  { k: 'domains', l: 'Custom domains', icon: Globe },
  { k: 'subscription', l: 'Subscription & billing', icon: CreditCard },
] as const;

export default function GymSettings({ slug, onSaved }: { slug: string; onSaved?: () => void }) {
  const [tab, setTab] = useState<(typeof TABS)[number]['k']>('profile');
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const load = useCallback(() => {
    setLoading(true);
    setError('');
    api('/gym/settings', { tenant: slug })
      .then(setData)
      .catch((e) => setError(e.message || 'Could not load settings.'))
      .finally(() => setLoading(false));
  }, [slug]);

  useEffect(() => {
    load();
  }, [load]);

  if (loading && !data) return <PageLoader label="Loading settings…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  if (!data) return null;

  return (
    <div>
      <PageHeader title="Settings" subtitle="Manage your gym profile, public website branding, domains and subscription."
        actions={<Link href={`/gym/${slug}`} target="_blank" className="btn-outline"><ExternalLink size={15} /> Open public site</Link>} />

      <div className="mb-5 flex gap-1.5 overflow-x-auto rounded-2xl border border-slate-200 bg-white p-1.5">
        {TABS.map((t) => (
          <button key={t.k} type="button" onClick={() => setTab(t.k)} className={cx('inline-flex shrink-0 items-center gap-2 rounded-xl px-3.5 py-2.5 text-[13px] font-semibold transition', tab === t.k ? 'bg-[#0B1220] text-white' : 'text-slate-500 hover:bg-slate-50 hover:text-slate-900')}>
            <t.icon size={15} /> {t.l}
          </button>
        ))}
      </div>

      {tab === 'profile' && <ProfileTab slug={slug} profile={data.profile} onSaved={load} />}
      {tab === 'branding' && <BrandingTab slug={slug} branding={data.branding || {}} onSaved={() => { load(); onSaved?.(); }} />}
      {tab === 'domains' && <DomainsTab slug={slug} />}
      {tab === 'subscription' && <SubscriptionTab slug={slug} subscription={data.subscription} />}
    </div>
  );
}

function ProfileTab({ slug, profile, onSaved }: { slug: string; profile: any; onSaved: () => void }) {
  const { toast } = useToast();
  const [f, setF] = useState<any>({ name: profile?.name || '', gym_type: profile?.gym_type || '', email: profile?.email || '', phone: profile?.phone || '', city: profile?.city || '', state: profile?.state || '', country: profile?.country || 'India' });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const set = (k: string, v: any) => setF((c: any) => ({ ...c, [k]: v }));
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      await api('/gym/settings/profile', { method: 'PATCH', tenant: slug, body: f });
      toast('Gym profile saved.');
      onSaved();
    } catch (err: any) { setError(err.message || 'Could not save profile.'); } finally { setBusy(false); }
  };
  return (
    <div className="grid gap-5 xl:grid-cols-[1.4fr_.6fr]">
      <Card title="Gym details" subtitle="Basic information about your business. Shown to members and used on invoices.">
        <form onSubmit={submit} className="space-y-4">
          {error && <p className="rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Gym name" required><Input value={f.name} onChange={(e) => set('name', e.target.value)} required /></Field>
            <Field label="Gym type"><Select value={f.gym_type} onChange={(e) => set('gym_type', e.target.value)}><option value="">Select type</option><option value="gym">Gym</option><option value="fitness_studio">Fitness studio</option><option value="crossfit">CrossFit box</option><option value="yoga_studio">Yoga studio</option><option value="pilates">Pilates studio</option><option value="martial_arts">Martial arts</option><option value="sports_academy">Sports academy</option><option value="wellness_center">Wellness centre</option></Select></Field>
            <Field label="Contact email" required><Input type="email" value={f.email} onChange={(e) => set('email', e.target.value)} required /></Field>
            <Field label="Contact phone"><Input value={f.phone} onChange={(e) => set('phone', e.target.value)} /></Field>
            <Field label="City"><Input value={f.city} onChange={(e) => set('city', e.target.value)} /></Field>
            <Field label="State"><Input value={f.state} onChange={(e) => set('state', e.target.value)} /></Field>
            <Field label="Country"><Input value={f.country} onChange={(e) => set('country', e.target.value)} /></Field>
          </div>
          <div className="flex justify-end pt-1"><Button variant="gym" type="submit" loading={busy} icon={<Save size={15} />}>Save changes</Button></div>
        </form>
      </Card>
      <div className="space-y-4">
        <Card title="Workspace links">
          <div className="space-y-3 text-[13px]">
            <div><p className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Public website</p><Link href={`/gym/${slug}`} target="_blank" className="mt-1 inline-flex items-center gap-1.5 font-bold text-slate-800 hover:underline">{slug}.journeyfitdaily.com <ExternalLink size={13} /></Link><p className="mt-1 text-[12px] text-slate-500">Also available at <span className="font-mono">/gym/{slug}</span> in this environment.</p></div>
            <div><p className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Member login</p><Link href={`/gym/${slug}/login`} className="mt-1 block font-semibold text-slate-700 hover:underline">/gym/{slug}/login</Link></div>
            <div><p className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Join online</p><Link href={`/gym/${slug}/join`} className="mt-1 block font-semibold text-slate-700 hover:underline">/gym/{slug}/join</Link></div>
          </div>
        </Card>
        <Card title="Account">
          <div className="space-y-1.5 text-[13px]">
            <p className="flex justify-between gap-3"><span className="text-slate-500">Plan</span><span className="font-bold text-slate-900">{profile?.status === 'pending' ? 'Pending approval' : titleCase(profile?.status)}</span></p>
            <p className="flex justify-between gap-3"><span className="text-slate-500">On JourneyFitDaily since</span><span className="font-semibold text-slate-800">{formatDate(profile?.created_at)}</span></p>
            <p className="flex justify-between gap-3"><span className="text-slate-500">Workspace ID</span><span className="font-mono text-[11px] text-slate-500">{String(profile?.id || '').slice(0, 8)}</span></p>
          </div>
        </Card>
      </div>
    </div>
  );
}

function BrandingTab({ slug, branding, onSaved }: { slug: string; branding: any; onSaved: () => void }) {
  const { toast } = useToast();
  const [f, setF] = useState<any>({
    tagline: branding.tagline || '', hero_title: branding.hero_title || '', hero_subtitle: branding.hero_subtitle || '', about: branding.about || '',
    primary_color: branding.primary_color || '#6FCF3F', secondary_color: branding.secondary_color || '#0B1220', accent_color: branding.accent_color || '#22C55E',
    hero_image_url: branding.hero_image_url || '', contact_email: branding.contact_email || '', contact_phone: branding.contact_phone || '', address: branding.address || '',
    instagram: branding.instagram || '', facebook: branding.facebook || '', youtube: branding.youtube || '',
  });
  const [logo, setLogo] = useState(branding.logo_url || '');
  const [busy, setBusy] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState('');
  const set = (k: string, v: any) => setF((c: any) => ({ ...c, [k]: v }));

  const save = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy(true); setError('');
    try {
      await api('/gym/settings/branding', { method: 'PATCH', tenant: slug, body: f });
      toast('Branding saved. Your public site is updated.');
      onSaved();
    } catch (err: any) { setError(err.message || 'Could not save branding.'); } finally { setBusy(false); }
  };

  const upload = async (file: File | null) => {
    if (!file) return;
    setUploading(true);
    try {
      const fd = new FormData();
      fd.append('logo', file);
      const r = await api('/gym/settings/logo', { method: 'POST', tenant: slug, formData: fd });
      setLogo(r.logo_url || '');
      toast('Logo uploaded.');
      onSaved();
    } catch (err: any) { toast(err.message || 'Could not upload logo.', 'error'); } finally { setUploading(false); }
  };

  return (
    <form onSubmit={save} className="grid gap-5 xl:grid-cols-[1.35fr_.65fr]">
      <div className="space-y-5">
        <Card title="Brand identity" subtitle="Your colours apply to your public site, member portal and gym workspace.">
          {error && <p className="mb-4 rounded-xl border border-red-100 bg-red-50 px-3.5 py-2.5 text-[12.5px] text-red-700">{error}</p>}
          <div className="grid gap-4 sm:grid-cols-3">
            {[
              { k: 'primary_color', label: 'Primary colour', hint: 'Buttons & highlights' },
              { k: 'secondary_color', label: 'Secondary colour', hint: 'Dark backgrounds' },
              { k: 'accent_color', label: 'Accent colour', hint: 'Small highlights' },
            ].map((c) => (
              <Field key={c.k} label={c.label} hint={c.hint}>
                <div className="flex items-center gap-2">
                  <input type="color" value={f[c.k]} onChange={(e) => set(c.k, e.target.value)} className="h-10 w-11 shrink-0 cursor-pointer rounded-lg border border-slate-200 bg-white p-1" />
                  <Input value={f[c.k]} onChange={(e) => set(c.k, e.target.value)} className="font-mono text-[12px] uppercase" />
                </div>
              </Field>
            ))}
          </div>
        </Card>

        <Card title="Website content" subtitle="Text shown on your public gym website.">
          <div className="grid gap-4">
            <Field label="Tagline"><Input value={f.tagline} onChange={(e) => set('tagline', e.target.value)} placeholder="e.g. Train hard. Live stronger." /></Field>
            <div className="grid gap-4 sm:grid-cols-2">
              <Field label="Hero title" hint="Leave blank to use the default welcome headline."><Input value={f.hero_title} onChange={(e) => set('hero_title', e.target.value)} placeholder="Welcome to our gym" /></Field>
              <Field label="Hero image URL" hint="Optional — defaults to a stock gym photo."><Input value={f.hero_image_url} onChange={(e) => set('hero_image_url', e.target.value)} placeholder="https://…" /></Field>
            </div>
            <Field label="Hero subtitle"><Textarea value={f.hero_subtitle} onChange={(e) => set('hero_subtitle', e.target.value)} rows={2} placeholder="A short line under the headline" /></Field>
            <Field label="About your gym"><Textarea value={f.about} onChange={(e) => set('about', e.target.value)} rows={4} placeholder="Tell members what makes your gym special" /></Field>
          </div>
        </Card>

        <Card title="Contact & social" subtitle="Shown in the website header, visit section and footer.">
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Public contact email"><Input value={f.contact_email} onChange={(e) => set('contact_email', e.target.value)} /></Field>
            <Field label="Public contact phone"><Input value={f.contact_phone} onChange={(e) => set('contact_phone', e.target.value)} /></Field>
            <Field label="Address" className="sm:col-span-2"><Input value={f.address} onChange={(e) => set('address', e.target.value)} /></Field>
            <Field label="Instagram URL"><Input value={f.instagram} onChange={(e) => set('instagram', e.target.value)} placeholder="https://instagram.com/…" /></Field>
            <Field label="Facebook URL"><Input value={f.facebook} onChange={(e) => set('facebook', e.target.value)} placeholder="https://facebook.com/…" /></Field>
            <Field label="YouTube URL"><Input value={f.youtube} onChange={(e) => set('youtube', e.target.value)} placeholder="https://youtube.com/…" /></Field>
          </div>
        </Card>
      </div>

      <aside className="space-y-5">
        <Card title="Logo" subtitle="Shown in the workspace sidebar and on your website.">
          <div className="flex flex-col items-center gap-4 rounded-2xl border border-dashed border-slate-200 bg-slate-50/60 p-5">
            {logo ? (
              // eslint-disable-next-line @next/next/no-img-element
              <img src={logo} alt="Gym logo" className="h-24 w-24 rounded-2xl border border-slate-200 bg-white object-cover shadow-sm" />
            ) : (
              <span className="flex h-24 w-24 items-center justify-center rounded-2xl border border-slate-200 bg-white text-slate-300"><ImageIcon size={30} /></span>
            )}
            <label className="btn-outline cursor-pointer">
              {uploading ? <RefreshCw size={15} className="animate-spin" /> : <Upload size={15} />}
              {uploading ? 'Uploading…' : logo ? 'Replace logo' : 'Upload logo'}
              <input type="file" accept="image/png,image/jpeg,image/webp" className="hidden" onChange={(e) => upload(e.target.files?.[0] || null)} />
            </label>
            <p className="text-center text-[11.5px] leading-relaxed text-slate-400">PNG, JPG or WebP. Square image works best.</p>
          </div>
        </Card>

        <Card title="Live preview">
          <div className="overflow-hidden rounded-2xl border border-slate-200">
            <div className="p-5 text-white" style={{ background: `linear-gradient(135deg, ${f.secondary_color}, ${f.secondary_color}DD)` }}>
              <div className="flex items-center gap-2.5">
                {logo ? <img src={logo} alt="" className="h-9 w-9 rounded-xl object-cover" /> : <span className="flex h-9 w-9 items-center justify-center rounded-xl text-[13px] font-black text-[#08130A]" style={{ background: f.primary_color }}>{'G'}</span>}
                <div>
                  <p className="text-[14px] font-extrabold">{branding?.subdomain || 'Your gym'}</p>
                  <p className="text-[10.5px] text-white/70">{f.tagline || 'Your tagline here'}</p>
                </div>
              </div>
              <p className="mt-4 text-[19px] font-extrabold leading-tight">{f.hero_title || 'Welcome to our gym'}</p>
              <button type="button" className="mt-3 rounded-lg px-3.5 py-2 text-[12px] font-bold text-[#08130A]" style={{ background: f.primary_color }}>Join now →</button>
            </div>
          </div>
          <div className="mt-4 flex justify-end"><Button variant="gym" type="submit" loading={busy} icon={<Save size={15} />}>Save branding</Button></div>
        </Card>
      </aside>
    </form>
  );
}

function DomainsTab({ slug }: { slug: string }) {
  const { toast } = useToast();
  const [domains, setDomains] = useState<any[]>([]);
  const [rootDomain, setRootDomain] = useState('journeyfitdaily.com');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [domain, setDomain] = useState('');
  const [busy, setBusy] = useState('');
  const [newRec, setNewRec] = useState<any>(null);

  const load = useCallback(() => {
    setLoading(true); setError('');
    api('/gym/settings/domains', { tenant: slug })
      .then((r) => { setDomains(r.domains || []); setRootDomain(r.root_domain || 'journeyfitdaily.com'); })
      .catch((e) => setError(e.message || 'Could not load domains.'))
      .finally(() => setLoading(false));
  }, [slug]);

  useEffect(() => { load(); }, [load]);

  const copy = (text: string) => { navigator.clipboard?.writeText(text).then(() => toast('Copied to clipboard.', 'info')).catch(() => {}); };

  const add = async (e: React.FormEvent) => {
    e.preventDefault(); setBusy('add');
    try {
      const r = await api('/gym/settings/domains', { method: 'POST', tenant: slug, body: { domain } });
      setNewRec(r); setDomain(''); toast('Domain added. Add the DNS records to verify it.');
      load();
    } catch (err: any) { toast(err.message || 'Could not add domain.', 'error'); } finally { setBusy(''); }
  };

  const verify = async (d: any) => {
    setBusy(d.id);
    try {
      const r = await api(`/gym/settings/domains/${d.id}/verify`, { method: 'POST', tenant: slug });
      if (r.verified) toast(`${d.domain} verified and connected.`); else toast(r.message || 'DNS records are not visible yet. Try again shortly.', 'info');
      load();
    } catch (err: any) { toast(err.message || 'Verification failed.', 'error'); } finally { setBusy(''); }
  };

  const remove = async (d: any) => {
    if (!window.confirm(`Remove ${d.domain} from your gym?`)) return;
    try { await api(`/gym/settings/domains/${d.id}`, { method: 'DELETE', tenant: slug }); toast('Domain removed.'); load(); } catch (err: any) { toast(err.message || 'Could not remove domain.', 'error'); }
  };

  return (
    <div className="space-y-5">
      <Card title="Connect your own domain" subtitle="Serve your gym website and member portal on a domain you own, like mygym.com.">
        <form onSubmit={add} className="flex flex-col gap-2.5 sm:flex-row">
          <Input value={domain} onChange={(e) => setDomain(e.target.value)} placeholder="e.g. mygym.com or fit.mygym.in" className="flex-1" />
          <Button variant="gym" type="submit" loading={busy === 'add'} disabled={!domain.trim()} icon={<Globe size={15} />}>Add domain</Button>
        </form>
        <p className="mt-2 text-[12px] text-slate-500">The free subdomain <span className="font-mono font-semibold text-slate-700">your-gym.{rootDomain.replace(/^www\./, '')}</span> is always active. Custom domains need DNS records.</p>
      </Card>

      {loading && domains.length === 0 ? <PageLoader label="Loading domains…" /> : error && domains.length === 0 ? <ErrorState message={error} onRetry={load} /> : domains.length === 0 ? (
        <EmptyState icon={<Globe size={20} />} title="No custom domains yet" text="Add a domain above to connect it to your branded gym site." />
      ) : (
        <div className="space-y-4">
          {domains.map((d) => (
            <Card key={d.id}>
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="flex items-start gap-3">
                  <span className={cx('flex h-11 w-11 items-center justify-center rounded-2xl', d.verified ? 'bg-emerald-50 text-emerald-700' : 'bg-amber-50 text-amber-700')}>{d.verified ? <BadgeCheck size={21} /> : <Globe size={20} />}</span>
                  <div>
                    <div className="flex flex-wrap items-center gap-2">
                      <p className="text-[15px] font-extrabold text-slate-900">{d.domain}</p>
                      <Badge tone={d.verified ? 'green' : 'amber'} dot>{d.verified ? 'Verified' : 'Pending verification'}</Badge>
                      {d.is_primary && <Badge tone="navy">Primary</Badge>}
                    </div>
                    <p className="mt-1 text-[12px] text-slate-500">{d.verified ? `Connected · SSL ${d.ssl_status || 'active'}` : 'Add the DNS records below, then click Verify.'}{d.verified_at ? ` · verified ${formatDate(d.verified_at)}` : ''}</p>
                  </div>
                </div>
                <div className="flex gap-2">
                  {!d.verified && <Button variant="primary" size="sm" loading={busy === d.id} onClick={() => verify(d)} icon={<RefreshCw size={13} />}>Verify now</Button>}
                  <Button variant="danger" size="sm" onClick={() => remove(d)} icon={<Trash2 size={13} />}>Remove</Button>
                </div>
              </div>
              {!d.verified && (
                <div className="mt-4 overflow-x-auto rounded-2xl border border-slate-200 bg-slate-50/70">
                  <table className="w-full min-w-[620px] text-left text-[12.5px]">
                    <thead className="border-b border-slate-200 text-[11px] uppercase tracking-wide text-slate-400"><tr><th className="px-4 py-2.5 font-semibold">Type</th><th className="px-3 py-2.5 font-semibold">Name / Host</th><th className="px-3 py-2.5 font-semibold">Value</th><th className="px-4 py-2.5" /></tr></thead>
                    <tbody className="divide-y divide-slate-200/70">
                      <tr>
                        <td className="px-4 py-3"><Badge tone="blue">TXT</Badge></td>
                        <td className="px-3 py-3 font-mono text-[12px]">{d.dns_txt_name || `_journeyfit.${d.domain}`}</td>
                        <td className="px-3 py-3 font-mono text-[12px] break-all">{d.dns_txt_value || `jfd-verify=${d.verification_token}`}</td>
                        <td className="px-4 py-3 text-right"><button type="button" onClick={() => copy(d.dns_txt_value || `jfd-verify=${d.verification_token}`)} className="rounded-lg p-1.5 text-slate-400 hover:bg-white hover:text-slate-800" aria-label="Copy TXT value"><Copy size={14} /></button></td>
                      </tr>
                      <tr>
                        <td className="px-4 py-3"><Badge tone="purple">CNAME</Badge></td>
                        <td className="px-3 py-3 font-mono text-[12px]">{d.domain}</td>
                        <td className="px-3 py-3 font-mono text-[12px]">{d.cname_target || rootDomain}</td>
                        <td className="px-4 py-3 text-right"><button type="button" onClick={() => copy(d.cname_target || rootDomain)} className="rounded-lg p-1.5 text-slate-400 hover:bg-white hover:text-slate-800" aria-label="Copy CNAME value"><Copy size={14} /></button></td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              )}
            </Card>
          ))}
        </div>
      )}
      {newRec && <p className="text-[12px] text-slate-500">Tip: DNS changes can take a few minutes to propagate. Verification checks the TXT record on the live domain.</p>}
      <div className="flex items-start gap-2.5 rounded-2xl border border-slate-200 bg-white p-4 text-[12px] leading-relaxed text-slate-500"><ShieldCheck size={17} className="mt-0.5 shrink-0 text-emerald-600" /> Verified domains get automatic HTTPS through the JourneyFitDaily edge. The platform must be reachable on your server for DNS verification to succeed.</div>
    </div>
  );
}

function SubscriptionTab({ slug, subscription }: { slug: string; subscription: any }) {
  const { toast } = useToast();
  const router = useRouter();
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [cycle, setCycle] = useState<'monthly' | 'yearly'>('monthly');
  const [busy, setBusy] = useState('');

  const load = useCallback(() => {
    setLoading(true); setError('');
    api('/gym/settings/subscription', { tenant: slug }).then(setData).catch((e) => setError(e.message || 'Could not load subscription.')).finally(() => setLoading(false));
  }, [slug]);

  useEffect(() => { load(); }, [load]);

  const checkout = async (plan: any) => {
    setBusy(plan.id);
    try {
      const r = await api('/gym/settings/subscription/checkout', { method: 'POST', tenant: slug, body: { plan_id: plan.id, billing_cycle: cycle } });
      router.push(r.redirect || `/checkout/${r.invoice_id}?gym=${slug}`);
    } catch (e: any) { toast(e.message || 'Could not start checkout.', 'error'); setBusy(''); }
  };

  if (loading && !data) return <PageLoader label="Loading subscription…" />;
  if (error && !data) return <ErrorState message={error} onRetry={load} />;
  if (!data) return null;

  const sub = data.subscription || subscription || {};
  const usage = data.usage || {};
  const plans: any[] = data.plans || [];
  const invoices: any[] = data.invoices || [];
  const priceOf = (p: any) => (cycle === 'yearly' ? p.price_yearly : p.price_monthly);

  return (
    <div className="space-y-5">
      <div className="grid gap-5 xl:grid-cols-[1fr_1.2fr]">
        <div className="relative overflow-hidden rounded-3xl bg-[#0B1220] p-6 text-white">
          <div className="pointer-events-none absolute -right-16 -top-16 h-56 w-56 rounded-full bg-lime-500/25 blur-3xl" />
          <div className="relative">
            <p className="text-[11px] font-bold uppercase tracking-[0.16em] text-lime-400">Current subscription</p>
            <div className="mt-2 flex flex-wrap items-center gap-2.5">
              <h2 className="font-display text-[28px] font-extrabold tracking-tight">{sub.plan_name || 'No plan'}</h2>
              <Badge tone={sub.status === 'active' ? 'green' : sub.status === 'trialing' ? 'amber' : 'red'} dot>{titleCase(sub.status || 'inactive')}</Badge>
            </div>
            <p className="mt-2 text-[13px] text-slate-300">
              {cycleLabel(sub.billing_cycle)} billing · <strong className="font-bold text-white">{inr(sub.amount)}</strong>
              {sub.status === 'trialing' && sub.trial_ends_at ? ` · trial ends ${formatDate(sub.trial_ends_at)}` : sub.current_period_end ? ` · renews ${formatDate(sub.current_period_end)}` : ''}
            </p>
            <div className="mt-5 grid gap-3 sm:grid-cols-3">
              {[
                { l: 'Members', u: usage.members ?? 0, max: sub.max_clients },
                { l: 'Trainers', u: usage.trainers ?? 0, max: sub.max_trainers },
                { l: 'Branches', u: usage.branches ?? 0, max: sub.max_branches },
              ].map((x) => (
                <div key={x.l} className="rounded-2xl bg-white/[.06] p-3.5">
                  <p className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">{x.l}</p>
                  <p className="mt-1 text-[16px] font-extrabold">{x.u} <span className="text-[12px] font-medium text-slate-400">/ {x.max ?? '∞'}</span></p>
                  <Progress value={x.max ? (Number(x.u) / Number(x.max)) * 100 : 0} color="#6FCF3F" className="mt-2 bg-white/10" />
                </div>
              ))}
            </div>
            {sub.current_period_end && (
              <p className="mt-4 text-[12px] text-slate-400">{sub.cancel_at_period_end ? `Cancels at period end (${formatDate(sub.current_period_end)})` : `Period: ${formatDate(sub.current_period_start)} – ${formatDate(sub.current_period_end)}`}</p>
            )}
          </div>
        </div>

        <Card title="Payment history" subtitle="Your JourneyFitDaily subscription invoices" padded={false}>
          {invoices.length === 0 ? <EmptyState className="m-5 border-0 bg-transparent" icon={<IndianRupee size={19} />} title="No invoices yet" text="Subscription invoices will appear here." /> : (
            <ul className="max-h-[290px] divide-y divide-slate-50 overflow-y-auto">
              {invoices.map((inv: any) => (
                <li key={inv.id} className="flex items-center justify-between gap-3 px-5 py-3">
                  <div className="min-w-0"><p className="truncate text-[13px] font-semibold text-slate-800">{inv.description}</p><p className="text-[11.5px] text-slate-400"><span className="font-mono">{inv.number}</span> · {formatDate(inv.issued_at)}{inv.paid_at ? ` · paid ${formatDate(inv.paid_at)}` : ''}</p></div>
                  <div className="flex shrink-0 items-center gap-2.5">
                    {inv.status !== 'paid' && inv.status !== 'cancelled' && <Link href={`/checkout/${inv.id}?gym=${slug}`} className="text-[12px] font-bold text-lime-700 hover:underline">Pay</Link>}
                    <Badge tone={statusTone(inv.status) as any}>{inv.status}</Badge>
                    <span className="w-20 text-right text-[13px] font-extrabold text-slate-900">{inr(inv.total)}</span>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </Card>
      </div>

      <Card title="Change your plan" subtitle="Upgrade or downgrade at any time. Changes are billed through a secure invoice checkout."
        action={<div className="inline-flex rounded-xl border border-slate-200 bg-slate-50 p-1"><button type="button" onClick={() => setCycle('monthly')} className={cx('rounded-lg px-3 py-1.5 text-[12.5px] font-semibold', cycle === 'monthly' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500')}>Monthly</button><button type="button" onClick={() => setCycle('yearly')} className={cx('rounded-lg px-3 py-1.5 text-[12.5px] font-semibold', cycle === 'yearly' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500')}>Yearly <span className="text-emerald-600">· save ~17%</span></button></div>}>
        <div className="grid gap-4 md:grid-cols-3">
          {plans.filter((p) => p.is_active !== false).map((p) => {
            const current = p.code === sub.plan_code;
            return (
              <div key={p.id} className={cx('relative flex flex-col rounded-3xl border p-5', current ? 'border-[#0B1220] bg-slate-50 ring-2 ring-[#0B1220]/5' : 'border-slate-200 bg-white')}>
                {current && <span className="absolute -top-2.5 right-4 rounded-full bg-[#0B1220] px-2.5 py-0.5 text-[10px] font-bold uppercase tracking-wide text-lime-400">Current plan</span>}
                <div className="flex items-center justify-between gap-2"><h3 className="text-[16px] font-extrabold text-slate-900">{p.name}</h3>{p.trial_days > 0 && <Badge tone="lime">{p.trial_days}-day trial</Badge>}</div>
                <p className="mt-1 min-h-[36px] text-[12px] leading-relaxed text-slate-500">{p.description}</p>
                <div className="mt-3 flex items-end gap-1"><span className="font-display text-[28px] font-extrabold leading-none text-slate-900">{inr(priceOf(p))}</span><span className="pb-0.5 text-[12px] text-slate-500">/ {cycle === 'yearly' ? 'year' : 'month'}</span></div>
                <ul className="mt-4 flex-1 space-y-2 text-[12.5px] text-slate-600">
                  <li className="flex items-center gap-2"><CheckCircle2 size={13} className="text-emerald-500" /> Up to {p.max_clients ?? '∞'} members</li>
                  <li className="flex items-center gap-2"><CheckCircle2 size={13} className="text-emerald-500" /> Up to {p.max_trainers ?? '∞'} trainers</li>
                  <li className="flex items-center gap-2"><CheckCircle2 size={13} className="text-emerald-500" /> {p.max_branches ?? '∞'} branch{p.max_branches === 1 ? '' : 'es'}</li>
                  {(p.features || []).slice(0, 3).map((f: string, i: number) => <li key={i} className="flex items-start gap-2"><CheckCircle2 size={13} className="mt-0.5 shrink-0 text-emerald-500" /> {f}</li>)}
                </ul>
                <Button variant={current ? 'outline' : 'primary'} className="mt-5 w-full" disabled={current || !!busy} loading={busy === p.id} onClick={() => checkout(p)}>{current ? 'Your current plan' : `Switch to ${p.name}`}</Button>
              </div>
            );
          })}
        </div>
        <p className="mt-4 text-[12px] text-slate-500">{data.razorpay_configured ? 'Razorpay is configured. You will complete payment on Razorpay’s secure checkout.' : 'Sandbox checkout is active in this environment — no real money is charged.'}</p>
      </Card>
    </div>
  );
}

function cycleLabel(c?: string | null) {
  return c === 'yearly' ? 'Yearly' : c === 'quarterly' ? 'Quarterly' : 'Monthly';
}
