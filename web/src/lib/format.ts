export function cx(...parts: Array<string | false | null | undefined>) {
  return parts.filter(Boolean).join(' ');
}

export function inr(n: number | null | undefined, compact = false) {
  const v = Number(n || 0);
  if (compact) {
    if (Math.abs(v) >= 10000000) return `₹${(v / 10000000).toFixed(2)} Cr`;
    if (Math.abs(v) >= 100000) return `₹${(v / 100000).toFixed(2)} L`;
    if (Math.abs(v) >= 1000) return `₹${(v / 1000).toFixed(1)}k`;
  }
  return '₹' + Math.round(v).toLocaleString('en-IN');
}

export function num(n: number | null | undefined, fallback = 0) {
  return Number.isFinite(Number(n)) ? Number(n) : fallback;
}

export function formatDate(d?: string | null) {
  if (!d) return '—';
  const dt = new Date(d);
  if (Number.isNaN(dt.getTime())) return '—';
  return dt.toLocaleDateString('en-IN', { day: '2-digit', month: 'short', year: 'numeric' });
}

export function formatDateShort(d?: string | null) {
  if (!d) return '—';
  const dt = new Date(d);
  if (Number.isNaN(dt.getTime())) return '—';
  return dt.toLocaleDateString('en-IN', { day: 'numeric', month: 'short' });
}

export function formatDateTime(d?: string | null) {
  if (!d) return '—';
  const dt = new Date(d);
  if (Number.isNaN(dt.getTime())) return '—';
  return dt.toLocaleString('en-IN', { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit' });
}

export function timeAgo(d?: string | null) {
  if (!d) return '—';
  const dt = new Date(d);
  if (Number.isNaN(dt.getTime())) return '—';
  const sec = Math.max(1, Math.floor((Date.now() - dt.getTime()) / 1000));
  if (sec < 60) return 'just now';
  const min = Math.floor(sec / 60);
  if (min < 60) return `${min}m ago`;
  const hr = Math.floor(min / 60);
  if (hr < 24) return `${hr}h ago`;
  const days = Math.floor(hr / 24);
  if (days < 30) return `${days}d ago`;
  const months = Math.floor(days / 30);
  if (months < 12) return `${months}mo ago`;
  return `${Math.floor(months / 12)}y ago`;
}

export function initials(name?: string | null) {
  if (!name) return '?';
  return name
    .split(' ')
    .filter(Boolean)
    .slice(0, 2)
    .map((p) => p[0]?.toUpperCase())
    .join('');
}

export function titleCase(s?: string | null) {
  if (!s) return '';
  return s
    .replace(/_/g, ' ')
    .replace(/\b\w/g, (c) => c.toUpperCase());
}

export function goalLabel(goal?: string | null) {
  const map: Record<string, string> = {
    fat_loss: 'Fat loss',
    weight_loss: 'Weight loss',
    muscle_gain: 'Muscle gain',
    strength: 'Strength',
    endurance: 'Endurance',
    general_fitness: 'General fitness',
    maintenance: 'Maintenance',
    consistency: 'Consistency',
    habit: 'Habit',
    custom: 'Custom',
  };
  return map[goal || ''] || titleCase(goal || '—');
}

export function todayISO(offsetDays = 0) {
  const d = new Date();
  d.setDate(d.getDate() + offsetDays);
  return d.toISOString().slice(0, 10);
}

export function localDateISO(d = new Date()) {
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${y}-${m}-${day}`;
}

export function compactNumber(n: number | null | undefined) {
  const v = Number(n || 0);
  if (v >= 10000000) return (v / 10000000).toFixed(1) + 'Cr';
  if (v >= 100000) return (v / 100000).toFixed(1) + 'L';
  if (v >= 1000) return (v / 1000).toFixed(1) + 'k';
  return String(Math.round(v));
}

export function statusTone(status?: string | null): 'green' | 'amber' | 'red' | 'blue' | 'slate' | 'purple' {
  const s = (status || '').toLowerCase();
  if (['active', 'paid', 'sent', 'completed', 'verified', 'ok', 'in_app'].includes(s)) return 'green';
  if (['trialing', 'pending', 'queued', 'past_due', 'in_progress', 'frozen', 'draft'].includes(s)) return 'amber';
  if (['failed', 'suspended', 'cancelled', 'expired', 'inactive', 'deleted', 'urgent', 'open'].includes(s)) return 'red';
  if (['scheduled', 'upcoming', 'delivered'].includes(s)) return 'blue';
  return 'slate';
}

export function cycleLabel(c?: string | null) {
  return c === 'yearly' ? 'Yearly' : c === 'quarterly' ? 'Quarterly' : 'Monthly';
}

export function mrrOf(amount: number, cycle: string) {
  const m = cycle === 'yearly' ? 12 : cycle === 'quarterly' ? 3 : 1;
  return Number(amount || 0) / m;
}

export function daysUntil(d?: string | null) {
  if (!d) return null;
  const diff = new Date(d).getTime() - Date.now();
  return Math.ceil(diff / 86400000);
}
