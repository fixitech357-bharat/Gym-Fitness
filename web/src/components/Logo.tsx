import Link from 'next/link';
import { cx } from '@/lib/format';

export function LogoMark({ size = 36, color = '#6FCF3F', dark = false }: { size?: number; color?: string; dark?: boolean }) {
  return (
    <span
      className="inline-flex shrink-0 items-center justify-center rounded-[12px] shadow-sm"
      style={{ width: size, height: size, background: dark ? 'rgba(255,255,255,.08)' : '#0B1220' }}
    >
      <svg width={size * 0.62} height={size * 0.62} viewBox="0 0 24 24" fill="none" aria-hidden>
        <path d="M5 13.5h3.2l1.6-4 2.8 8 1.7-4H19" stroke={color} strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" />
      </svg>
    </span>
  );
}

export default function Logo({
  href = '/',
  dark = false,
  size = 36,
  gymName,
  gymLogo,
  color,
  className,
}: {
  href?: string;
  dark?: boolean;
  size?: number;
  gymName?: string;
  gymLogo?: string | null;
  color?: string;
  className?: string;
}) {
  if (gymName) {
    return (
      <Link href={href} className={cx('inline-flex items-center gap-2.5', className)}>
        {gymLogo ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img src={gymLogo} alt={gymName} width={size} height={size} className="h-9 w-9 rounded-xl object-cover" />
        ) : (
          <span
            className="inline-flex h-9 w-9 items-center justify-center rounded-xl text-sm font-black"
            style={{ background: color || 'var(--gym-primary)', color: '#08130A' }}
          >
            {gymName.slice(0, 1).toUpperCase()}
          </span>
        )}
        <span className={cx('text-[17px] font-extrabold tracking-tight', dark ? 'text-white' : 'text-slate-900')}>{gymName}</span>
      </Link>
    );
  }
  return (
    <Link href={href} className={cx('inline-flex items-center gap-2.5', className)}>
      <LogoMark size={size} dark={dark} color={color} />
      <span className={cx('text-[18px] font-extrabold tracking-[-0.03em]', dark ? 'text-white' : 'text-[#0B1220]')}>
        JourneyFit<span className="text-[#6FCF3F]">Daily</span>
      </span>
    </Link>
  );
}
