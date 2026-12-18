'use client';

import React, { useEffect } from 'react';
import { AlertCircle, Inbox, Loader2, X } from 'lucide-react';
import { cx, initials } from '@/lib/format';

/* ---------------- Buttons ---------------- */

type BtnVariant = 'primary' | 'lime' | 'gym' | 'outline' | 'ghost' | 'danger' | 'white';
type BtnSize = 'sm' | 'md' | 'lg';

export function Button({
  variant = 'primary',
  size = 'md',
  loading = false,
  icon,
  children,
  className,
  disabled,
  type = 'button',
  ...rest
}: React.ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: BtnVariant;
  size?: BtnSize;
  loading?: boolean;
  icon?: React.ReactNode;
}) {
  const v: Record<BtnVariant, string> = {
    primary: 'btn bg-[#0B1220] text-white hover:bg-[#182740] shadow-sm',
    lime: 'btn bg-lime-500 text-[#08130A] hover:bg-lime-400 shadow-[0_10px_24px_-8px_rgba(111,207,63,.7)]',
    gym: 'btn btn-gym',
    outline: 'btn border border-slate-200 bg-white text-slate-700 hover:border-slate-300 hover:bg-slate-50',
    ghost: 'btn text-slate-600 hover:bg-slate-100 hover:text-slate-900',
    danger: 'btn bg-red-50 text-red-600 hover:bg-red-100',
    white: 'btn bg-white text-slate-900 hover:bg-slate-100 shadow-sm',
  };
  const s: Record<BtnSize, string> = { sm: 'px-3 py-1.5 text-[13px] rounded-lg gap-1.5', md: '', lg: 'px-5 py-3 text-[15px] rounded-xl' };
  return (
    <button type={type} disabled={disabled || loading} className={cx(v[variant], s[size], className)} {...rest}>
      {loading ? <Loader2 size={16} className="animate-spin" /> : icon}
      {children}
    </button>
  );
}

/* ---------------- Form fields ---------------- */

export function Field({
  label,
  hint,
  error,
  required,
  children,
  className,
}: {
  label?: string;
  hint?: string;
  error?: string;
  required?: boolean;
  children: React.ReactNode;
  className?: string;
}) {
  return (
    <div className={className}>
      {label && (
        <label className="label">
          {label} {required && <span className="text-red-500">*</span>}
        </label>
      )}
      {children}
      {error ? <p className="mt-1.5 text-xs font-medium text-red-600">{error}</p> : hint ? <p className="mt-1.5 text-xs text-slate-500">{hint}</p> : null}
    </div>
  );
}

export const Input = React.forwardRef<HTMLInputElement, React.InputHTMLAttributes<HTMLInputElement> & { gym?: boolean }>(
  function Input({ className, gym, ...rest }, ref) {
    return <input ref={ref} className={cx('input', gym && 'input-gym', className)} {...rest} />;
  },
);

export const Textarea = React.forwardRef<HTMLTextAreaElement, React.TextareaHTMLAttributes<HTMLTextAreaElement>>(
  function Textarea({ className, rows = 3, ...rest }, ref) {
    return <textarea ref={ref} rows={rows} className={cx('input min-h-[84px] resize-y', className)} {...rest} />;
  },
);

export const Select = React.forwardRef<HTMLSelectElement, React.SelectHTMLAttributes<HTMLSelectElement>>(
  function Select({ className, children, ...rest }, ref) {
    return (
      <select ref={ref} className={cx('input appearance-none bg-[url("data:image/svg+xml;charset=utf-8,%3Csvg xmlns=\'http://www.w3.org/2000/svg\' width=\'16\' height=\'16\' fill=\'none\' stroke=\'%2364748b\' stroke-width=\'2\'%3E%3Cpath d=\'m4 6 4 4 4-4\'/%3E%3C/svg%3E")] bg-[length:16px] bg-[right_12px_center] bg-no-repeat pr-9', className)} {...rest}>
        {children}
      </select>
    );
  },
);

/* ---------------- Badge ---------------- */

const badgeTones: Record<string, string> = {
  green: 'bg-emerald-50 text-emerald-700 ring-emerald-600/15',
  amber: 'bg-amber-50 text-amber-700 ring-amber-600/15',
  red: 'bg-red-50 text-red-700 ring-red-600/15',
  blue: 'bg-blue-50 text-blue-700 ring-blue-600/15',
  slate: 'bg-slate-100 text-slate-600 ring-slate-500/15',
  purple: 'bg-violet-50 text-violet-700 ring-violet-600/15',
  navy: 'bg-[#0B1220] text-white ring-white/10',
  lime: 'bg-lime-100 text-lime-800 ring-lime-600/20',
};

export function Badge({
  tone = 'slate',
  children,
  className,
  dot,
}: {
  tone?: keyof typeof badgeTones;
  children: React.ReactNode;
  className?: string;
  dot?: boolean;
}) {
  return (
    <span className={cx('inline-flex items-center gap-1.5 whitespace-nowrap rounded-full px-2.5 py-1 text-[11px] font-semibold capitalize ring-1 ring-inset', badgeTones[tone] || badgeTones.slate, className)}>
      {dot && <span className="h-1.5 w-1.5 rounded-full bg-current" />}
      {children}
    </span>
  );
}

/* ---------------- Card ---------------- */

export function Card({
  title,
  subtitle,
  action,
  children,
  className,
  bodyClassName,
  padded = true,
}: {
  title?: React.ReactNode;
  subtitle?: React.ReactNode;
  action?: React.ReactNode;
  children?: React.ReactNode;
  className?: string;
  bodyClassName?: string;
  padded?: boolean;
}) {
  return (
    <section className={cx('card', className)}>
      {(title || action) && (
        <div className="flex flex-wrap items-start justify-between gap-3 border-b border-slate-100 px-5 py-4 sm:px-6">
          <div>
            {title && <h3 className="text-[15px] font-bold tracking-tight text-slate-900">{title}</h3>}
            {subtitle && <p className="mt-0.5 text-[13px] text-slate-500">{subtitle}</p>}
          </div>
          {action && <div className="flex shrink-0 items-center gap-2">{action}</div>}
        </div>
      )}
      <div className={cx(padded && 'p-5 sm:p-6', bodyClassName)}>{children}</div>
    </section>
  );
}

/* ---------------- StatCard ---------------- */

export function StatCard({
  label,
  value,
  hint,
  icon,
  tone = 'slate',
  trend,
}: {
  label: string;
  value: React.ReactNode;
  hint?: React.ReactNode;
  icon?: React.ReactNode;
  tone?: 'slate' | 'green' | 'navy' | 'amber' | 'blue' | 'red';
  trend?: { value: string; up?: boolean };
}) {
  const tones: Record<string, string> = {
    slate: 'bg-slate-100 text-slate-700',
    green: 'bg-lime-100 text-lime-700',
    navy: 'bg-[#0B1220] text-lime-400',
    amber: 'bg-amber-100 text-amber-700',
    blue: 'bg-blue-100 text-blue-700',
    red: 'bg-red-100 text-red-600',
  };
  return (
    <div className="card p-5">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="text-[12px] font-semibold uppercase tracking-[0.08em] text-slate-500">{label}</p>
          <p className="mt-2 truncate text-[26px] font-extrabold leading-none tracking-tight text-slate-900">{value}</p>
          {(hint || trend) && (
            <div className="mt-2.5 flex flex-wrap items-center gap-2 text-xs text-slate-500">
              {trend && (
                <span className={cx('rounded-md px-1.5 py-0.5 font-semibold', trend.up === false ? 'bg-red-50 text-red-600' : 'bg-emerald-50 text-emerald-700')}>
                  {trend.value}
                </span>
              )}
              {hint && <span>{hint}</span>}
            </div>
          )}
        </div>
        {icon && <div className={cx('flex h-10 w-10 shrink-0 items-center justify-center rounded-xl', tones[tone])}>{icon}</div>}
      </div>
    </div>
  );
}

/* ---------------- Avatar ---------------- */

export function Avatar({ name, src, size = 38, className }: { name?: string | null; src?: string | null; size?: number; className?: string }) {
  return src ? (
    // eslint-disable-next-line @next/next/no-img-element
    <img src={src} alt={name || ''} style={{ width: size, height: size }} className={cx('shrink-0 rounded-full object-cover', className)} />
  ) : (
    <span
      style={{ width: size, height: size, fontSize: Math.max(11, size * 0.34) }}
      className={cx('inline-flex shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-slate-700 to-[#0B1220] font-bold text-lime-300', className)}
    >
      {initials(name)}
    </span>
  );
}

/* ---------------- Progress ---------------- */

export function Progress({ value, color, className }: { value: number; color?: string; className?: string }) {
  const v = Math.max(0, Math.min(100, Number.isFinite(value) ? value : 0));
  return (
    <div className={cx('h-1.5 w-full overflow-hidden rounded-full bg-slate-100', className)}>
      <div className="h-full rounded-full transition-all duration-500" style={{ width: `${v}%`, background: color || 'var(--gym-primary, #6FCF3F)' }} />
    </div>
  );
}

/* ---------------- Modal ---------------- */

export function Modal({
  open,
  onClose,
  title,
  subtitle,
  children,
  footer,
  size = 'md',
}: {
  open: boolean;
  onClose: () => void;
  title?: React.ReactNode;
  subtitle?: React.ReactNode;
  children: React.ReactNode;
  footer?: React.ReactNode;
  size?: 'sm' | 'md' | 'lg' | 'xl';
}) {
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    document.addEventListener('keydown', onKey);
    document.body.style.overflow = 'hidden';
    return () => {
      document.removeEventListener('keydown', onKey);
      document.body.style.overflow = '';
    };
  }, [open, onClose]);
  if (!open) return null;
  const widths = { sm: 'max-w-md', md: 'max-w-xl', lg: 'max-w-3xl', xl: 'max-w-5xl' };
  return (
    <div className="fixed inset-0 z-[100] flex items-end justify-center sm:items-center">
      <div className="absolute inset-0 bg-slate-950/50 backdrop-blur-[2px]" onClick={onClose} />
      <div className={cx('relative flex max-h-[92vh] w-full flex-col overflow-hidden rounded-t-3xl bg-white shadow-2xl animate-fade-up sm:rounded-3xl', widths[size])}>
        <div className="flex items-start justify-between gap-4 border-b border-slate-100 px-5 py-4 sm:px-6">
          <div className="min-w-0">
            {title && <h3 className="text-lg font-bold tracking-tight text-slate-900">{title}</h3>}
            {subtitle && <p className="mt-0.5 text-sm text-slate-500">{subtitle}</p>}
          </div>
          <button type="button" onClick={onClose} className="rounded-lg p-1.5 text-slate-400 transition hover:bg-slate-100 hover:text-slate-700" aria-label="Close">
            <X size={18} />
          </button>
        </div>
        <div className="overflow-y-auto px-5 py-5 sm:px-6">{children}</div>
        {footer && <div className="flex flex-wrap items-center justify-end gap-2 border-t border-slate-100 bg-slate-50/60 px-5 py-4 sm:px-6">{footer}</div>}
      </div>
    </div>
  );
}

/* ---------------- States ---------------- */

export function Spinner({ className }: { className?: string }) {
  return <Loader2 className={cx('animate-spin text-slate-400', className)} size={20} />;
}

export function PageLoader({ label = 'Loading…' }: { label?: string }) {
  return (
    <div className="flex min-h-[320px] flex-col items-center justify-center gap-3 text-sm text-slate-500">
      <span className="flex h-11 w-11 items-center justify-center rounded-2xl bg-white shadow-soft">
        <Loader2 size={20} className="animate-spin text-lime-600" />
      </span>
      {label}
    </div>
  );
}

export function EmptyState({ icon, title, text, action, className }: { icon?: React.ReactNode; title: string; text?: string; action?: React.ReactNode; className?: string }) {
  return (
    <div className={cx('flex flex-col items-center justify-center rounded-2xl border border-dashed border-slate-200 bg-slate-50/50 px-6 py-10 text-center', className)}>
      <div className="mb-3 flex h-11 w-11 items-center justify-center rounded-2xl bg-white text-slate-500 shadow-sm">{icon || <Inbox size={20} />}</div>
      <p className="text-sm font-semibold text-slate-800">{title}</p>
      {text && <p className="mt-1 max-w-sm text-[13px] leading-relaxed text-slate-500">{text}</p>}
      {action && <div className="mt-4">{action}</div>}
    </div>
  );
}

export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <div className="flex flex-col items-center justify-center rounded-2xl border border-red-100 bg-red-50/60 px-6 py-10 text-center">
      <AlertCircle className="mb-2 text-red-500" size={24} />
      <p className="text-sm font-semibold text-red-800">Could not load this view</p>
      <p className="mt-1 max-w-md text-[13px] text-red-700">{message}</p>
      {onRetry && (
        <button onClick={onRetry} className="btn-outline btn-sm mt-4">
          Try again
        </button>
      )}
    </div>
  );
}

/* ---------------- Headings ---------------- */

export function PageHeader({
  title,
  subtitle,
  actions,
  eyebrow,
}: {
  title: string;
  subtitle?: string;
  actions?: React.ReactNode;
  eyebrow?: string;
}) {
  return (
    <div className="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div className="min-w-0">
        {eyebrow && <p className="eyebrow mb-1.5 text-lime-600">{eyebrow}</p>}
        <h1 className="font-display text-[26px] font-extrabold text-slate-900 sm:text-[30px]">{title}</h1>
        {subtitle && <p className="mt-1 max-w-2xl text-sm leading-relaxed text-slate-500">{subtitle}</p>}
      </div>
      {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
    </div>
  );
}

export function Segmented<T extends string>({
  options,
  value,
  onChange,
  className,
}: {
  options: { value: T; label: string }[];
  value: T;
  onChange: (v: T) => void;
  className?: string;
}) {
  return (
    <div className={cx('inline-flex rounded-xl border border-slate-200 bg-slate-50 p-1', className)}>
      {options.map((o) => (
        <button
          key={o.value}
          type="button"
          onClick={() => onChange(o.value)}
          className={cx(
            'rounded-lg px-3 py-1.5 text-[13px] font-semibold transition',
            value === o.value ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-800',
          )}
        >
          {o.label}
        </button>
      ))}
    </div>
  );
}
