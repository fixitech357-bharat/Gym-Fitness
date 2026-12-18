'use client';

import React, { useCallback, useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { Bell, CheckCheck, ChevronRight, LogOut, Menu, X } from 'lucide-react';
import Logo from '@/components/Logo';
import { Avatar } from '@/components/ui';
import { api } from '@/lib/api';
import { cx, timeAgo } from '@/lib/format';

export type NavItem = {
  key: string;
  label: string;
  href: string;
  icon: React.ComponentType<{ size?: number | string; className?: string; strokeWidth?: number }>;
  badge?: number;
  mobile?: boolean;
};

type Brand = {
  name: string;
  sub?: string;
  logoUrl?: string | null;
  href: string;
  color?: string;
  accent?: string;
  markOnly?: boolean;
};

export function NotificationBell({ theme = 'gym' }: { theme?: 'gym' | 'admin' | 'member' }) {
  const [open, setOpen] = useState(false);
  const [items, setItems] = useState<any[]>([]);
  const [unread, setUnread] = useState(0);
  const [loading, setLoading] = useState(false);
  const ref = useRef<HTMLDivElement>(null);
  const router = useRouter();

  const load = useCallback(async () => {
    try {
      const res = await api('/notifications');
      setItems(res.notifications || []);
      setUnread(res.unread || 0);
    } catch {
      /* silent */
    }
  }, []);

  useEffect(() => {
    load();
    const t = setInterval(load, 60000);
    return () => clearInterval(t);
  }, [load]);

  useEffect(() => {
    const onDoc = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener('mousedown', onDoc);
    return () => document.removeEventListener('mousedown', onDoc);
  }, []);

  const openItem = async (n: any) => {
    if (!n.is_read) {
      try {
        await api(`/notifications/${n.id}/read`, { method: 'POST' });
        setItems((prev) => prev.map((p) => (p.id === n.id ? { ...p, is_read: true } : p)));
        setUnread((u) => Math.max(0, u - 1));
      } catch {
        /* ignore */
      }
    }
    setOpen(false);
    if (n.link) router.push(n.link);
  };

  const markAll = async () => {
    try {
      await api('/notifications/read-all', { method: 'POST' });
      setItems((prev) => prev.map((p) => ({ ...p, is_read: true })));
      setUnread(0);
    } catch {
      /* ignore */
    }
  };

  const accent = theme === 'member' ? '#6FCF3F' : theme === 'admin' ? '#6FCF3F' : 'var(--gym-primary, #6FCF3F)';

  return (
    <div className="relative" ref={ref}>
      <button
        type="button"
        onClick={() => {
          setOpen((o) => !o);
          if (!open) {
            setLoading(true);
            load().finally(() => setLoading(false));
          }
        }}
        className="relative flex h-10 w-10 items-center justify-center rounded-xl border border-slate-200 bg-white text-slate-600 transition hover:bg-slate-50 hover:text-slate-900"
        aria-label="Notifications"
      >
        <Bell size={18} />
        {unread > 0 && (
          <span className="absolute -right-1 -top-1 flex h-[18px] min-w-[18px] items-center justify-center rounded-full px-1 text-[10px] font-bold text-[#08130A]" style={{ background: accent }}>
            {unread > 9 ? '9+' : unread}
          </span>
        )}
      </button>
      {open && (
        <div className="absolute right-0 top-12 z-50 w-[min(92vw,380px)] overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-[0_24px_70px_-16px_rgba(15,23,42,.35)] animate-fade-up">
          <div className="flex items-center justify-between border-b border-slate-100 px-4 py-3">
            <p className="text-sm font-bold text-slate-900">Notifications {unread > 0 && <span className="ml-1 rounded-full bg-slate-100 px-1.5 py-0.5 text-[11px] text-slate-600">{unread} new</span>}</p>
            {unread > 0 && (
              <button onClick={markAll} className="inline-flex items-center gap-1 text-xs font-semibold text-slate-500 hover:text-slate-900">
                <CheckCheck size={14} /> Mark all read
              </button>
            )}
          </div>
          <div className="max-h-[360px] overflow-y-auto">
            {loading && items.length === 0 && <p className="px-4 py-8 text-center text-sm text-slate-400">Loading…</p>}
            {!loading && items.length === 0 && <p className="px-4 py-8 text-center text-sm text-slate-400">You&apos;re all caught up.</p>}
            {items.map((n) => (
              <button
                key={n.id}
                type="button"
                onClick={() => openItem(n)}
                className={cx('flex w-full items-start gap-3 border-b border-slate-50 px-4 py-3 text-left transition last:border-0 hover:bg-slate-50', !n.is_read && 'bg-lime-50/40')}
              >
                <span className={cx('mt-1.5 h-2 w-2 shrink-0 rounded-full', n.is_read ? 'bg-slate-200' : 'bg-lime-500')} />
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-[13px] font-semibold text-slate-900">{n.title}</span>
                  <span className="mt-0.5 line-clamp-2 block text-xs leading-relaxed text-slate-500">{n.body}</span>
                  <span className="mt-1 block text-[11px] text-slate-400">{timeAgo(n.created_at)}</span>
                </span>
              </button>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

export function AppShell({
  nav,
  active,
  brand,
  theme = 'gym',
  user,
  onLogout,
  children,
  headerNote,
  topbarExtra,
}: {
  nav: NavItem[];
  active: string;
  brand: Brand;
  theme?: 'gym' | 'admin' | 'member';
  user: { name: string; email: string; role?: string };
  onLogout: () => void;
  children: React.ReactNode;
  headerNote?: string;
  topbarExtra?: React.ReactNode;
}) {
  const [drawer, setDrawer] = useState(false);
  const primary = theme === 'gym' ? brand.color || '#6FCF3F' : '#6FCF3F';
  const accent = theme === 'gym' ? brand.accent || primary : '#6FCF3F';
  const style = {
    ['--gym-primary' as any]: primary,
    ['--gym-accent' as any]: accent,
    ['--gym-primary-soft' as any]: `${primary}22`,
  } as React.CSSProperties;

  const sidebar = (
    <div className="flex h-full flex-col">
      <div className="flex items-center justify-between px-5 pb-5 pt-6">
        {brand.markOnly ? (
          <div className="flex items-center gap-2.5">
            <LogoMarkCustom size={36} color={primary} />
            <div className="min-w-0">
              <p className="truncate text-[15px] font-extrabold tracking-tight text-white">{brand.name}</p>
              {brand.sub && <p className="truncate text-[11px] font-medium text-slate-400">{brand.sub}</p>}
            </div>
          </div>
        ) : (
          <Logo href={brand.href} dark size={34} />
        )}
        <button type="button" onClick={() => setDrawer(false)} className="rounded-lg p-1.5 text-slate-400 hover:bg-white/10 hover:text-white lg:hidden" aria-label="Close menu">
          <X size={18} />
        </button>
      </div>
      {brand.markOnly && brand.sub && <div className="mx-5 mb-3 h-px bg-white/10" />}
      {!brand.markOnly && brand.sub && <p className="-mt-1 px-5 pb-3 text-[12px] font-medium text-slate-400">{brand.sub}</p>}
      <nav className="flex-1 space-y-1 overflow-y-auto px-3 pb-4">
        {nav.map((item) => {
          const Icon = item.icon;
          const isActive = item.key === active;
          return (
            <Link
              key={item.key}
              href={item.href}
              onClick={() => setDrawer(false)}
              className={cx(
                'group flex items-center gap-3 rounded-xl px-3 py-2.5 text-[13.5px] font-semibold transition',
                isActive ? 'text-[#08130A] shadow-sm' : 'text-slate-300 hover:bg-white/[.07] hover:text-white',
              )}
              style={isActive ? { background: primary } : undefined}
            >
              <Icon size={18} strokeWidth={isActive ? 2.4 : 2} className={isActive ? 'text-[#08130A]' : 'text-slate-400 group-hover:text-white'} />
              <span className="flex-1">{item.label}</span>
              {typeof item.badge === 'number' && item.badge > 0 && (
                <span className={cx('rounded-full px-1.5 py-0.5 text-[10px] font-bold', isActive ? 'bg-black/15 text-[#08130A]' : 'bg-white/10 text-white')}>{item.badge}</span>
              )}
            </Link>
          );
        })}
      </nav>
      <div className="border-t border-white/10 p-3">
        <div className="flex items-center gap-3 rounded-xl bg-white/[.04] px-3 py-3">
          <Avatar name={user.name} size={36} />
          <div className="min-w-0 flex-1">
            <p className="truncate text-[13px] font-semibold text-white">{user.name}</p>
            <p className="truncate text-[11px] text-slate-400">{user.role || user.email}</p>
          </div>
          <button type="button" onClick={onLogout} className="rounded-lg p-2 text-slate-400 transition hover:bg-white/10 hover:text-white" aria-label="Log out" title="Log out">
            <LogOut size={16} />
          </button>
        </div>
      </div>
    </div>
  );

  const mobileNav = nav.filter((n) => n.mobile !== false).slice(0, 5);

  return (
    <div className="min-h-screen bg-[#F4F6F4]" style={style}>
      <aside className="fixed inset-y-0 left-0 z-40 hidden w-[258px] bg-[#0B1220] lg:block">
        <div className="pointer-events-none absolute inset-x-0 top-0 h-64 bg-gradient-to-b from-white/[.05] to-transparent" />
        <div className="relative h-full">{sidebar}</div>
      </aside>

      {drawer && (
        <div className="fixed inset-0 z-[90] lg:hidden">
          <div className="absolute inset-0 bg-slate-950/55 backdrop-blur-[2px]" onClick={() => setDrawer(false)} />
          <aside className="absolute inset-y-0 left-0 w-[280px] bg-[#0B1220] shadow-2xl animate-fade-up">{sidebar}</aside>
        </div>
      )}

      <div className="lg:pl-[258px]">
        <header className="sticky top-0 z-30 flex h-16 items-center justify-between gap-3 border-b border-slate-200/70 bg-white/85 px-4 backdrop-blur-xl sm:px-6 lg:px-8">
          <div className="flex min-w-0 items-center gap-3">
            <button type="button" onClick={() => setDrawer(true)} className="flex h-10 w-10 items-center justify-center rounded-xl border border-slate-200 bg-white text-slate-700 lg:hidden" aria-label="Open menu">
              <Menu size={19} />
            </button>
            <div className="min-w-0">
              <p className="truncate text-sm font-bold tracking-tight text-slate-900">{brand.markOnly ? brand.name : headerNote || 'Workspace'}</p>
              <p className="hidden truncate text-[12px] text-slate-500 sm:block">{brand.markOnly ? brand.sub || 'Powered by JourneyFitDaily' : brand.sub || 'JourneyFitDaily'}</p>
            </div>
          </div>
          <div className="flex items-center gap-2 sm:gap-3">
            {topbarExtra}
            <NotificationBell theme={theme} />
            <div className="hidden items-center gap-2.5 rounded-xl border border-slate-200 bg-white py-1.5 pl-1.5 pr-3.5 sm:flex">
              <Avatar name={user.name} size={30} />
              <div className="leading-tight">
                <p className="max-w-[140px] truncate text-[12.5px] font-semibold text-slate-900">{user.name}</p>
                <p className="max-w-[140px] truncate text-[11px] text-slate-500">{user.role || user.email}</p>
              </div>
            </div>
          </div>
        </header>

        <main className="mx-auto w-full max-w-[1480px] px-4 pb-28 pt-6 sm:px-6 lg:px-8 lg:pb-12">{children}</main>
      </div>

      {mobileNav.length > 0 && (
        <nav className="fixed inset-x-0 bottom-0 z-40 border-t border-slate-200 bg-white/95 pb-[env(safe-area-inset-bottom)] backdrop-blur-xl lg:hidden">
          <div className="mx-auto flex max-w-xl items-stretch justify-around">
            {mobileNav.map((item) => {
              const Icon = item.icon;
              const isActive = item.key === active;
              return (
                <Link key={item.key} href={item.href} className="flex flex-1 flex-col items-center gap-1 px-1 py-2.5 text-[10px] font-semibold" style={{ color: isActive ? primary === '#6FCF3F' ? '#3F8F1F' : primary : '#64748B' }}>
                  <span className={cx('flex h-8 w-11 items-center justify-center rounded-xl transition', isActive && 'bg-[var(--gym-primary-soft)]')}>
                    <Icon size={19} strokeWidth={isActive ? 2.5 : 2} />
                  </span>
                  <span className="max-w-full truncate">{item.label.split(' ')[0]}</span>
                </Link>
              );
            })}
          </div>
        </nav>
      )}
    </div>
  );
}

function LogoMarkCustom({ size, color }: { size: number; color: string }) {
  return (
    <span className="inline-flex shrink-0 items-center justify-center rounded-xl bg-white/10" style={{ width: size, height: size }}>
      <svg width={size * 0.62} height={size * 0.62} viewBox="0 0 24 24" fill="none">
        <path d="M5 13.5h3.2l1.6-4 2.8 8 1.7-4H19" stroke={color} strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" />
      </svg>
    </span>
  );
}

export { ChevronRight };
