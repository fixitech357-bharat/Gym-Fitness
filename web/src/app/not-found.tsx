import Link from 'next/link';
import Logo from '@/components/Logo';

export default function NotFound() {
  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-[#F5F7F5] px-5 text-center">
      <Logo href="/" />
      <p className="font-display mt-8 text-[84px] font-extrabold leading-none tracking-tight text-slate-900">404</p>
      <h1 className="mt-2 text-[24px] font-extrabold text-slate-900">We couldn&apos;t find that page</h1>
      <p className="mt-2 max-w-md text-[14px] leading-relaxed text-slate-500">The page may have moved, or the gym you&apos;re looking for isn&apos;t available yet. Check the link and try again.</p>
      <div className="mt-6 flex flex-wrap justify-center gap-2.5">
        <Link href="/" className="btn-primary">Back to home</Link>
        <Link href="/login" className="btn-outline">Log in</Link>
      </div>
    </div>
  );
}
