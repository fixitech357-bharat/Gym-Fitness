'use client';

import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Pie,
  PieChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { inr } from '@/lib/format';

type Series = { key: string; label?: string; color?: string };

function TipBox({ active, payload, label, money }: any) {
  if (!active || !payload?.length) return null;
  return (
    <div className="rounded-xl border border-slate-200 bg-white/95 px-3.5 py-2.5 text-xs shadow-lg backdrop-blur">
      <p className="mb-1.5 font-bold text-slate-900">{label}</p>
      {payload.map((p: any, i: number) => (
        <div key={i} className="flex items-center justify-between gap-4 py-0.5">
          <span className="flex items-center gap-1.5 text-slate-500">
            <span className="h-2 w-2 rounded-full" style={{ background: p.color || p.fill }} />
            {p.name}
          </span>
          <span className="font-semibold text-slate-900">{money ? inr(p.value) : Number(p.value).toLocaleString('en-IN')}</span>
        </div>
      ))}
    </div>
  );
}

export function TrendChart({
  data,
  xKey = 'month',
  series,
  height = 240,
  type = 'area',
  money = false,
}: {
  data: any[];
  xKey?: string;
  series: Series[];
  height?: number;
  type?: 'area' | 'bar';
  money?: boolean;
}) {
  const colors = ['#6FCF3F', '#0B1220', '#F97316', '#3B82F6', '#A855F7'];
  if (!data?.length) return <div className="flex h-[200px] items-center justify-center text-sm text-slate-400">No data yet</div>;
  const common = (
    <>
      <CartesianGrid strokeDasharray="3 6" stroke="#E8EDE8" vertical={false} />
      <XAxis dataKey={xKey} tick={{ fontSize: 11, fill: '#64748B' }} axisLine={false} tickLine={false} dy={8} />
      <YAxis tick={{ fontSize: 11, fill: '#64748B' }} axisLine={false} tickLine={false} width={48} tickFormatter={(v) => (money ? inr(Number(v), true).replace('₹', '₹') : Number(v) >= 1000 ? `${Number(v) / 1000}k` : String(v))} />
      <Tooltip content={<TipBox money={money} />} cursor={{ stroke: '#CBD5E1', strokeDasharray: '4 4' }} />
    </>
  );
  return (
    <ResponsiveContainer width="100%" height={height}>
      {type === 'bar' ? (
        <BarChart data={data} margin={{ top: 8, right: 6, left: -10, bottom: 0 }}>
          {common}
          {series.map((s, i) => (
            <Bar key={s.key} dataKey={s.key} name={s.label || s.key} fill={s.color || colors[i % colors.length]} radius={[6, 6, 0, 0]} maxBarSize={34} />
          ))}
        </BarChart>
      ) : (
        <AreaChart data={data} margin={{ top: 8, right: 6, left: -10, bottom: 0 }}>
          <defs>
            {series.map((s, i) => (
              <linearGradient key={s.key} id={`grad-${s.key}`} x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor={s.color || colors[i % colors.length]} stopOpacity={0.28} />
                <stop offset="100%" stopColor={s.color || colors[i % colors.length]} stopOpacity={0.02} />
              </linearGradient>
            ))}
          </defs>
          {common}
          {series.map((s, i) => (
            <Area
              key={s.key}
              type="monotone"
              dataKey={s.key}
              name={s.label || s.key}
              stroke={s.color || colors[i % colors.length]}
              strokeWidth={2.4}
              fill={`url(#grad-${s.key})`}
              dot={false}
              activeDot={{ r: 4 }}
            />
          ))}
        </AreaChart>
      )}
    </ResponsiveContainer>
  );
}

export function DonutChart({ data, height = 200, centerLabel }: { data: { name: string; value: number; color?: string }[]; height?: number; centerLabel?: string }) {
  const colors = ['#6FCF3F', '#0B1220', '#F97316', '#3B82F6', '#A855F7', '#14B8A6', '#EF4444'];
  const total = data.reduce((a, b) => a + b.value, 0);
  if (!total) return <div className="flex h-[180px] items-center justify-center text-sm text-slate-400">No data yet</div>;
  return (
    <div className="relative" style={{ height }}>
      <ResponsiveContainer width="100%" height="100%">
        <PieChart>
          <Pie data={data} dataKey="value" nameKey="name" innerRadius="62%" outerRadius="88%" paddingAngle={3} strokeWidth={0}>
            {data.map((d, i) => (
              <Cell key={i} fill={d.color || colors[i % colors.length]} />
            ))}
          </Pie>
          <Tooltip content={<TipBox />} />
        </PieChart>
      </ResponsiveContainer>
      {centerLabel && (
        <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center">
          <span className="text-2xl font-extrabold tracking-tight text-slate-900">{total.toLocaleString('en-IN')}</span>
          <span className="text-[11px] font-medium uppercase tracking-wide text-slate-500">{centerLabel}</span>
        </div>
      )}
    </div>
  );
}

export function WeeklyBars({ data, dataKey = 'calories', color = '#6FCF3F', height = 120 }: { data: any[]; dataKey?: string; color?: string; height?: number }) {
  if (!data?.length) return null;
  return (
    <ResponsiveContainer width="100%" height={height}>
      <BarChart data={data} margin={{ top: 4, right: 0, left: 0, bottom: 0 }}>
        <Tooltip content={<TipBox />} cursor={{ fill: 'rgba(15,23,42,.04)' }} />
        <XAxis dataKey="label" tick={{ fontSize: 10, fill: '#64748B' }} axisLine={false} tickLine={false} />
        <Bar dataKey={dataKey} fill={color} radius={[5, 5, 5, 5]} maxBarSize={22} />
      </BarChart>
    </ResponsiveContainer>
  );
}
