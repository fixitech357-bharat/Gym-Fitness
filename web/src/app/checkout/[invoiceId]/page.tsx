'use client';

import { Suspense, useCallback, useEffect, useState } from 'react';
import Link from 'next/link';
import { useParams, useSearchParams } from 'next/navigation';
import {
  ArrowLeft,
  ArrowRight,
  Building2,
  CheckCircle2,
  Loader2,
  Lock,
  ReceiptText,
  ShieldCheck,
  Smartphone,
  TriangleAlert,
  XCircle,
} from 'lucide-react';
import Logo from '@/components/Logo';
import { PageLoader } from '@/components/ui';
import { api, apiUrl } from '@/lib/api';
import { cx, formatDate, inr, statusTone } from '@/lib/format';

function CheckoutInner() {
  const params = useParams<{ invoiceId: string }>();
  const search = useSearchParams();
  const invoiceId = params?.invoiceId || '';
  const gymSlug = search.get('gym') || '';
  const [data, setData] = useState<any>(null);
  const [gym, setGym] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [authError, setAuthError] = useState('');
  const [loadError, setLoadError] = useState('');
  const [method] = useState('upi');
  const [paying, setPaying] = useState<'success' | 'fail' | null>(null);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    setLoadError('');
    setAuthError('');
    try {
      const res = await api(`/payments/invoices/${invoiceId}`);
      setData(res);
      if (res.invoice?.status === 'paid') setSuccess(true);
    } catch (e: any) {
      if (e.status === 401) setAuthError('Please sign in with the account you just created to complete this payment.');
      else setLoadError(e.message || 'Could not load this invoice.');
    } finally {
      setLoading(false);
    }
  }, [invoiceId]);

  useEffect(() => {
    load();
  }, [load]);

  useEffect(() => {
    if (!gymSlug) return;
    api(`/public/gym/${gymSlug}`).then(setGym).catch(() => {});
  }, [gymSlug]);

  const invoice = data?.invoice;

  const pay = async (simulate: 'success' | 'failure') => {
    setError('');
    setPaying(simulate === 'success' ? 'success' : 'fail');
    try {
      await api(`/payments/invoices/${invoiceId}/pay`, { method: 'POST', body: { method, simulate } });
      if (simulate === 'failure') {
        setError('Your payment could not be completed. This was a simulated failure — no money was charged. You can try again.');
        await load();
      } else {
        await load();
        setSuccess(true);
      }
    } catch (e: any) {
      setError(e.message || 'Payment failed. Please try again.');
    } finally {
      setPaying(null);
    }
  };

  const homeHref = gymSlug ? `/app?gym=${gymSlug}` : '/app';
  const brand = gym?.branding || {};
  const primary = brand.primary_color || '#6FCF3F';

  if (loading && !data) {
    return (
      <div className="min-h-screen bg-[#F5F7F5]">
        <PageLoader label="Loading secure checkout…" />
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-[#F5F7F5]" style={{ ['--gym-primary' as any]: primary }}>
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex h-16 max-w-5xl items-center justify-between px-5">
          <Logo href="/" />
          <span className="inline-flex items-center gap-1.5 text-[12px] font-semibold text-slate-500"><Lock size={13} className="text-emerald-600" /> Secure checkout</span>
        </div>
      </header>

      <div className="mx-auto max-w-5xl px-5 py-10">
        {authError ? (
          <div className="mx-auto max-w-md rounded-3xl border border-slate-200 bg-white p-8 text-center shadow-soft">
            <span className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-amber-50 text-amber-600"><Lock size={22} /></span>
            <h1 className="mt-4 text-xl font-extrabold text-slate-900">Sign in to complete payment</h1>
            <p className="mt-2 text-sm leading-relaxed text-slate-500">{authError}</p>
            <Link href="/login" className="btn-primary mt-5 w-full">Go to login <ArrowRight size={16} /></Link>
          </div>
        ) : loadError ? (
          <div className="mx-auto max-w-md rounded-3xl border border-red-100 bg-white p-8 text-center shadow-soft">
            <span className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-red-50 text-red-600"><XCircle size={22} /></span>
            <h1 className="mt-4 text-xl font-extrabold text-slate-900">Could not open checkout</h1>
            <p className="mt-2 text-sm text-slate-500">{loadError}</p>
            <Link href="/" className="btn-primary mt-5">Back to home</Link>
          </div>
        ) : success ? (
          <div className="mx-auto max-w-xl animate-fade-up">
            <div className="overflow-hidden rounded-[32px] border border-slate-200 bg-white shadow-[0_30px_80px_-40px_rgba(15,23,42,.35)]">
              <div className="relative bg-[#0B1220] px-8 pb-10 pt-9 text-center text-white">
                <div className="absolute inset-0 bg-grid-dark opacity-50" />
                <div className="relative">
                  <span className="mx-auto flex h-16 w-16 items-center justify-center rounded-full bg-lime-500 text-[#08130A] shadow-[0_0_0_10px_rgba(111,207,63,.18)]"><CheckCircle2 size={34} /></span>
                  <h1 className="font-display mt-5 text-[30px] font-extrabold tracking-tight">Payment successful!</h1>
                  <p className="mt-2 text-[14px] text-slate-300">Your membership is now active. A receipt is available in your account.</p>
                </div>
              </div>
              <div className="p-7">
                <div className="space-y-3 rounded-2xl bg-slate-50 p-5 text-[13.5px]">
                  <div className="flex justify-between gap-3"><span className="text-slate-500">Invoice</span><span className="font-semibold text-slate-900">{invoice?.number}</span></div>
                  <div className="flex justify-between gap-3"><span className="text-slate-500">Description</span><span className="max-w-[60%] text-right font-medium text-slate-800">{invoice?.description}</span></div>
                  <div className="flex justify-between gap-3"><span className="text-slate-500">Paid on</span><span className="font-medium text-slate-800">{formatDate(invoice?.paid_at || new Date().toISOString())}</span></div>
                  <div className="flex justify-between gap-3"><span className="text-slate-500">Method</span><span className="font-medium capitalize text-slate-800">{invoice?.payment_method || method}</span></div>
                  <div className="flex items-end justify-between gap-3 border-t border-dashed border-slate-200 pt-3"><span className="font-semibold text-slate-600">Amount paid</span><span className="font-display text-[26px] font-extrabold tracking-tight text-slate-900">{inr(invoice?.total)}</span></div>
                </div>
                <div className="mt-6 grid gap-2.5 sm:grid-cols-2">
                  <Link href={homeHref} className="btn-primary w-full">Go to my app <ArrowRight size={16} /></Link>
                  <Link href={`${homeHref.split('?')[0]}${homeHref.includes('?') ? homeHref.split('?')[1] ? `?${homeHref.split('?')[1]}` : '' : ''}`} className="btn-outline w-full" onClick={(e) => e.preventDefault()}>
                    <ReceiptText size={15} /> Receipt saved
                  </Link>
                </div>
                {gymSlug && (
                  <p className="mt-4 text-center text-[12.5px] text-slate-500">
                    Welcome to {gym?.gym?.name || 'your gym'}! Your trainer and gym team can now see your membership.{' '}
                    <Link href={`/gym/${gymSlug}`} className="font-bold text-slate-900 underline underline-offset-2">Visit gym site</Link>
                  </p>
                )}
              </div>
            </div>
          </div>
        ) : (
          <div className="grid gap-6 lg:grid-cols-[1fr_360px]">
            <div>
              <Link href="/" className="inline-flex items-center gap-1.5 text-[13px] font-semibold text-slate-500 hover:text-slate-900"><ArrowLeft size={15} /> Back</Link>
              <p className="eyebrow mt-5 text-lime-600">Complete your payment</p>
              <h1 className="font-display mt-2 text-[30px] font-extrabold tracking-tight text-slate-900 sm:text-[36px]">Almost there!</h1>
              <p className="mt-2 text-[14.5px] leading-relaxed text-slate-500">Pay for your membership with UPI. Your invoice is reserved for 30 minutes.</p>

              {invoice?.status === 'failed' && (
                <div className="mt-5 flex items-start gap-2.5 rounded-xl border border-red-100 bg-red-50 px-4 py-3 text-[13px] font-medium text-red-700">
                  <TriangleAlert size={16} className="mt-0.5 shrink-0" /> Your last payment attempt failed. You can try again below.
                </div>
              )}
              {error && (
                <div className="mt-5 flex items-start gap-2.5 rounded-xl border border-red-100 bg-red-50 px-4 py-3 text-[13px] font-medium text-red-700">
                  <XCircle size={16} className="mt-0.5 shrink-0" /> {error}
                </div>
              )}

              <div className="card mt-6 overflow-hidden">
                <div className="border-b border-slate-100 px-6 py-4">
                  <h2 className="text-[15px] font-bold text-slate-900">Pay with UPI</h2>
                  <p className="mt-0.5 text-[12.5px] text-slate-500">Google Pay, PhonePe, Paytm or any UPI app. Demo checkout — no real money is charged.</p>
                </div>
                <div className="p-4">
                  <div className="flex items-center gap-3 rounded-2xl border border-slate-900 bg-slate-50 px-4 py-3.5 ring-2 ring-slate-900/10">
                    <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-[#0B1220] text-lime-400"><Smartphone size={19} /></span>
                    <span className="min-w-0 flex-1">
                      <span className="block text-[14px] font-bold text-slate-900">UPI</span>
                      <span className="block truncate text-[12px] text-slate-500">GPay, PhonePe, Paytm &amp; more</span>
                    </span>
                    <span className="flex h-4 w-4 items-center justify-center rounded-full border border-slate-900 bg-slate-900"><span className="h-1.5 w-1.5 rounded-full bg-white" /></span>
                  </div>
                </div>
                <div className="border-t border-slate-100 bg-slate-50/60 px-6 py-5">
                  <button onClick={() => pay('success')} disabled={paying !== null} className="btn bg-[#0B1220] w-full py-3.5 text-[15px] text-white hover:bg-[#182740]">
                    {paying === 'success' ? <Loader2 size={17} className="animate-spin" /> : <Lock size={16} />}
                    {paying === 'success' ? 'Processing payment…' : `Pay ${inr(invoice?.total)} with UPI`}
                  </button>
                  {data?.sandbox_allowed !== false && (
                    <button type="button" onClick={() => pay('failure')} disabled={paying !== null} className="mx-auto mt-3 block text-[12px] font-semibold text-slate-400 underline-offset-2 hover:text-red-500 hover:underline">
                      Simulate a failed payment
                    </button>
                  )}
                  <p className="mt-4 flex items-center justify-center gap-1.5 text-[11.5px] text-slate-400"><ShieldCheck size={13} className="text-emerald-500" /> UPI payments are confirmed instantly in demo mode</p>
                </div>
              </div>
            </div>

            <aside>
              <div className="sticky top-6 space-y-4">
                <div className="overflow-hidden rounded-3xl border border-slate-200 bg-white shadow-soft">
                  <div className="relative h-24">
                    <img src={brand.hero_image_url || '/images/gym-interior.jpg'} alt="" className="h-full w-full object-cover" />
                    <div className="absolute inset-0 bg-gradient-to-t from-[#0B1220]/85 to-transparent" />
                    <div className="absolute bottom-3 left-4 flex items-center gap-2 text-white">
                      {gymSlug ? <Building2 size={15} style={{ color: primary }} /> : <ShieldCheck size={15} style={{ color: primary }} />}
                      <span className="text-[13px] font-bold">{gym?.gym?.name || invoice?.gym_name || 'JourneyFitDaily'}</span>
                    </div>
                  </div>
                  <div className="p-5">
                    <p className="text-[11px] font-bold uppercase tracking-[0.14em] text-slate-400">Order summary</p>
                    <p className="mt-2.5 text-[14px] font-bold leading-snug text-slate-900">{invoice?.description}</p>
                    <div className="mt-4 space-y-2.5 text-[13px]">
                      <div className="flex justify-between gap-3"><span className="text-slate-500">Invoice</span><span className="font-mono text-[12px] font-semibold text-slate-700">{invoice?.number}</span></div>
                      {(invoice?.line_items || []).map((li: any, i: number) => (
                        <div key={i} className="flex justify-between gap-3"><span className="text-slate-500">{li.description || 'Item'}</span><span className="font-medium text-slate-800">{inr(li.amount || 0)}</span></div>
                      ))}
                      <div className="flex justify-between gap-3"><span className="text-slate-500">Subtotal</span><span className="font-medium text-slate-800">{inr(invoice?.subtotal)}</span></div>
                      {Number(invoice?.discount) > 0 && <div className="flex justify-between gap-3 text-emerald-600"><span>Discount</span><span className="font-semibold">− {inr(invoice?.discount)}</span></div>}
                      {Number(invoice?.tax) > 0 && <div className="flex justify-between gap-3"><span className="text-slate-500">Tax</span><span className="font-medium text-slate-800">{inr(invoice?.tax)}</span></div>}
                      <div className="flex justify-between gap-3"><span className="text-slate-500">Due date</span><span className="font-medium text-slate-800">{formatDate(invoice?.due_date)}</span></div>
                    </div>
                    <div className="mt-4 flex items-end justify-between border-t border-dashed border-slate-200 pt-4">
                      <span className="text-[13px] font-semibold text-slate-600">Total due</span>
                      <span className="font-display text-[28px] font-extrabold tracking-tight text-slate-900">{inr(invoice?.total)}</span>
                    </div>
                  </div>
                </div>
                <div className="flex items-start gap-2.5 rounded-2xl border border-slate-200 bg-white p-4 text-[12px] leading-relaxed text-slate-500 shadow-soft">
                  <ShieldCheck size={17} className="mt-0.5 shrink-0 text-emerald-600" /> Your membership activates automatically once payment succeeds. A receipt is saved to your account.
                </div>
              </div>
            </aside>
          </div>
        )}
      </div>
    </div>
  );
}

export default function CheckoutPage() {
  return (
    <Suspense fallback={<div className="min-h-screen bg-[#F5F7F5]"><PageLoader label="Loading secure checkout…" /></div>}>
      <CheckoutInner />
    </Suspense>
  );
}
