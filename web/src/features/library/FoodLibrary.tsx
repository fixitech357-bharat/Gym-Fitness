'use client';

import { useEffect, useMemo, useState } from 'react';
import {
  Apple, BookOpen, Calculator, CheckCircle2, ChevronRight, ImageOff, Plus, Search,
  ShieldCheck, Sparkles, Trash2, Upload, UtensilsCrossed, X,
} from 'lucide-react';
import { Badge, Button, Card, EmptyState, ErrorState, Field, Input, Modal, PageHeader, PageLoader, Select, StatCard, Textarea } from '@/components/ui';
import { useToast } from '@/components/Toast';
import { api } from '@/lib/api';
import { cx, titleCase } from '@/lib/format';

const CATEGORY_GRADIENTS = [
  'from-rose-100 to-amber-50', 'from-lime-100 to-emerald-50', 'from-sky-100 to-indigo-50', 'from-orange-100 to-yellow-50',
  'from-fuchsia-100 to-pink-50', 'from-amber-100 to-stone-50', 'from-teal-100 to-cyan-50', 'from-yellow-100 to-lime-50',
];

function useFetch<T = any>(fetcher: () => Promise<T>, deps: any[]) {
  const [data, setData] = useState<T | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const load = () => {
    setLoading(true);
    setError('');
    fetcher().then(setData).catch((e) => setError(e.message || 'Could not load this data.')).finally(() => setLoading(false));
  };
  // eslint-disable-next-line react-hooks/exhaustive-deps
  useEffect(() => { load(); }, deps);
  return { data, loading, error, load, setData };
}

function dietBadge(diet: string) {
  if (diet === 'vegan') return <Badge tone="green">Vegan</Badge>;
  if (diet === 'non_vegetarian') return <Badge tone="red">Non-veg</Badge>;
  return <Badge tone="lime">Vegetarian</Badge>;
}

function foodFallbackIcon(category?: string) {
  return <UtensilsCrossed size={26} className="text-slate-400" />;
}

export function FoodImage({ src, alt, category, className }: { src?: string | null; alt: string; category?: string; className?: string }) {
  const [broken, setBroken] = useState(false);
  if (!src || broken) {
    return (
      <div className={cx('flex items-center justify-center bg-gradient-to-br', CATEGORY_GRADIENTS[(category || 'a').charCodeAt(0) % CATEGORY_GRADIENTS.length], className)}>
        {foodFallbackIcon(category)}
      </div>
    );
  }
  return (
    // eslint-disable-next-line @next/next/no-img-element
    <img src={src} alt={alt} loading="lazy" onError={() => setBroken(true)} className={cx('object-cover', className)} />
  );
}

/* ==================== Member Food Library ==================== */

export function FoodLibrarySection({ call }: { call: any }) {
  const meta = useFetch(() => call('/food-library/meta'), [call]);
  const highlights = useFetch(() => call('/food-library/highlights'), [call]);
  const [q, setQ] = useState('');
  const [debouncedQ, setDebouncedQ] = useState('');
  const [category, setCategory] = useState('');
  const [diet, setDiet] = useState('');
  const [tag, setTag] = useState('');
  const [sort, setSort] = useState('popularity');
  const [minCal, setMinCal] = useState('');
  const [maxCal, setMaxCal] = useState('');
  const [minProtein, setMinProtein] = useState('');
  const [page, setPage] = useState(1);
  const [detailSlug, setDetailSlug] = useState<string | null>(null);

  useEffect(() => {
    const t = setTimeout(() => { setDebouncedQ(q.trim()); setPage(1); }, 300);
    return () => clearTimeout(t);
  }, [q]);

  const filtersActive = !!(debouncedQ || category || diet || tag || minCal || maxCal || minProtein);
  const list = useFetch(() => {
    const p = new URLSearchParams();
    if (debouncedQ) p.set('q', debouncedQ);
    if (category) p.set('category', category);
    if (diet) p.set('diet', diet);
    if (tag) p.set('tag', tag);
    if (sort) p.set('sort', sort);
    if (minCal) p.set('min_cal', minCal);
    if (maxCal) p.set('max_cal', maxCal);
    if (minProtein) p.set('min_protein', minProtein);
    p.set('page', String(page));
    p.set('limit', '24');
    return call(`/food-library/foods?${p.toString()}`);
  }, [call, debouncedQ, category, diet, tag, sort, minCal, maxCal, minProtein, page]);

  if (meta.loading && !meta.data) return <PageLoader label="Opening the Nutrition & Food Knowledge Center…" />;
  if (meta.error && !meta.data) return <ErrorState message={meta.error} onRetry={meta.load} />;
  const categories: any[] = meta.data?.categories || [];
  const stats = meta.data?.stats || {};
  const tags: any[] = meta.data?.tags || [];
  const foods: any[] = list.data?.foods || [];
  const total = list.data?.total ?? 0;
  const totalPages = list.data?.total_pages ?? 1;

  const resetFilters = () => { setQ(''); setDebouncedQ(''); setCategory(''); setDiet(''); setTag(''); setMinCal(''); setMaxCal(''); setMinProtein(''); setSort('popularity'); setPage(1); };

  const pickCategory = (slug: string) => { setCategory(slug === category ? '' : slug); setPage(1); window.scrollTo({ top: 220, behavior: 'smooth' }); };

  return (
    <div>
      <PageHeader
        eyebrow="Food & Nutrition Knowledge Library"
        title="Nutrition & Food Knowledge Center"
        subtitle="Browse real foods, compare nutrition per serving and learn how each food fits a balanced plate."
        actions={<Badge tone="navy">{stats.foods ?? 0} foods · {stats.categories ?? 0} categories</Badge>}
      />

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Food library" value={stats.foods ?? 0} hint={`${stats.categories ?? 0} categories`} icon={<Apple size={19} />} tone="green" />
        <StatCard label="With food photos" value={stats.with_image ?? 0} hint="Real photographs with licence details" icon={<ImageOff size={19} />} tone="navy" />
        <StatCard label="Source checked" value={stats.verified ?? 0} hint="USDA / IFCT reference values" icon={<CheckCircle2 size={19} />} tone="blue" />
        <StatCard label="Reviewed by admin" value={Math.max(0, (stats.foods ?? 0) - (stats.verified ?? 0))} hint="Composite dishes pending review" icon={<ShieldCheck size={19} />} tone="amber" />
      </div>

      <Card className="mt-5" title="Browse categories" subtitle="Tap a category to filter the food cards">
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-6">
          {categories.map((c) => (
            <button
              key={c.slug}
              type="button"
              onClick={() => pickCategory(c.slug)}
              className={cx('group flex items-center gap-3 rounded-2xl border px-3.5 py-3 text-left transition',
                category === c.slug ? 'border-lime-500 bg-lime-50 shadow-sm' : 'border-slate-200 bg-white hover:border-slate-300 hover:bg-slate-50')}
            >
              <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-slate-100 text-[20px]">{c.icon || '🥗'}</span>
              <span className="min-w-0">
                <span className="block truncate text-[12.5px] font-bold text-slate-800">{c.name}</span>
                <span className="block text-[11px] text-slate-400">{c.food_count} foods</span>
              </span>
            </button>
          ))}
        </div>
      </Card>

      <div className="mt-5 grid gap-5 xl:grid-cols-[1fr_320px]">
        <div className="space-y-5">
          <Card padded={false}>
            <div className="space-y-3 p-4 sm:p-5">
              <div className="flex flex-col gap-2.5 sm:flex-row">
                <div className="relative flex-1">
                  <Search size={16} className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
                  <Input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Search foods by name, e.g. paneer, banana, oats…" className="pl-9" aria-label="Search foods" />
                </div>
                <Select value={sort} onChange={(e) => { setSort(e.target.value); setPage(1); }} className="sm:w-48" aria-label="Sort foods">
                  <option value="popularity">Most popular</option>
                  <option value="name">Name (A–Z)</option>
                  <option value="calories">Calories (low to high)</option>
                  <option value="protein">Protein (high to low)</option>
                  <option value="recent">Recently added</option>
                </Select>
              </div>
              <div className="flex flex-wrap gap-1.5">
                {[{ k: '', l: 'All diets' }, { k: 'vegetarian', l: 'Vegetarian' }, { k: 'vegan', l: 'Vegan' }, { k: 'non_vegetarian', l: 'Non-vegetarian' }].map((d) => (
                  <button key={d.k} type="button" onClick={() => { setDiet(d.k); setPage(1); }}
                    className={cx('rounded-full px-3 py-1.5 text-[12px] font-semibold transition', diet === d.k ? 'bg-[#0B1220] text-white' : 'bg-slate-100 text-slate-600 hover:bg-slate-200')}>{d.l}</button>
                ))}
                <span className="mx-1 hidden w-px bg-slate-200 sm:block" />
                {tags.map((t) => (
                  <button key={t.key} type="button" title={t.hint} onClick={() => { setTag(tag === t.key ? '' : t.key); setPage(1); }}
                    className={cx('rounded-full px-3 py-1.5 text-[12px] font-semibold transition', tag === t.key ? 'bg-lime-500 text-[#08130A]' : 'bg-lime-50 text-lime-800 hover:bg-lime-100')}>{t.label}</button>
                ))}
              </div>
              <div className="flex flex-wrap items-end gap-2 border-t border-slate-100 pt-3">
                <Field label="Calories (kcal / 100)"><div className="flex items-center gap-1.5"><Input type="number" min={0} value={minCal} onChange={(e) => { setMinCal(e.target.value); setPage(1); }} placeholder="Min" className="w-20 py-1.5 text-[12px]" /><span className="text-slate-400">–</span><Input type="number" min={0} value={maxCal} onChange={(e) => { setMaxCal(e.target.value); setPage(1); }} placeholder="Max" className="w-20 py-1.5 text-[12px]" /></div></Field>
                <Field label="Minimum protein (g)"><Input type="number" min={0} value={minProtein} onChange={(e) => { setMinProtein(e.target.value); setPage(1); }} placeholder="e.g. 10" className="w-24 py-1.5 text-[12px]" /></Field>
                {filtersActive && <Button variant="ghost" size="sm" onClick={resetFilters} icon={<X size={13} />}>Clear filters</Button>}
                <span className="ml-auto text-[12px] text-slate-500">{list.data ? `${total} food${total === 1 ? '' : 's'}` : 'Loading…'}</span>
              </div>
            </div>
          </Card>

          {list.error && !list.data ? <ErrorState message={list.error} onRetry={list.load} /> : list.loading && !list.data ? <PageLoader label="Loading foods…" /> : foods.length === 0 ? (
            <EmptyState icon={<Search size={20} />} title="No foods match these filters" text="Try another name, clear a filter or browse a category." action={<Button variant="outline" size="sm" onClick={resetFilters}>Clear filters</Button>} />
          ) : (
            <>
              <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                {foods.map((f) => (
                  <article key={f.id} className="group flex flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm transition hover:-translate-y-0.5 hover:shadow-md">
                    <button type="button" onClick={() => setDetailSlug(f.slug)} className="relative block h-40 w-full overflow-hidden bg-slate-100 text-left">
                      <FoodImage src={f.image_url} alt={f.name} category={f.category_slug} className="h-40 w-full transition duration-300 group-hover:scale-[1.03]" />
                      <span className="absolute left-3 top-3 rounded-full bg-white/90 px-2.5 py-1 text-[10.5px] font-bold text-slate-700 shadow-sm backdrop-blur">{f.category_name}</span>
                      {f.is_verified && <span className="absolute right-3 top-3 rounded-full bg-lime-500/95 px-2 py-0.5 text-[10px] font-bold text-[#08130A]">Verified data</span>}
                    </button>
                    <div className="flex flex-1 flex-col p-4">
                      <div className="flex items-start justify-between gap-2">
                        <h3 className="text-[14.5px] font-extrabold leading-tight text-slate-900">{f.name}</h3>
                        <span className="shrink-0 rounded-lg bg-amber-50 px-2 py-1 text-[11px] font-bold text-amber-700">{f.calories != null ? `${Math.round(f.calories)} kcal` : '—'}</span>
                      </div>
                      <p className="mt-1.5 line-clamp-2 text-[12px] leading-relaxed text-slate-500">{f.description}</p>
                      <div className="mt-2.5 flex flex-wrap items-center gap-1.5">
                        {dietBadge(f.dietary_type)}
                        <Badge tone="slate">P {f.protein != null ? `${Math.round(f.protein)} g` : '—'}</Badge>
                        <Badge tone="slate">per {f.per_unit}</Badge>
                      </div>
                      <button type="button" onClick={() => setDetailSlug(f.slug)} className="mt-3 inline-flex items-center gap-1 text-[12.5px] font-bold text-lime-700 hover:text-lime-800">
                        View nutrition details <ChevronRight size={14} />
                      </button>
                    </div>
                  </article>
                ))}
              </div>
              {totalPages > 1 && (
                <div className="flex items-center justify-center gap-2">
                  <Button variant="outline" size="sm" disabled={page <= 1} onClick={() => setPage((p) => Math.max(1, p - 1))}>Previous</Button>
                  <span className="text-[12.5px] font-semibold text-slate-600">Page {page} of {totalPages}</span>
                  <Button variant="outline" size="sm" disabled={page >= totalPages} onClick={() => setPage((p) => Math.min(totalPages, p + 1))}>Next</Button>
                </div>
              )}
            </>
          )}
        </div>

        <div className="space-y-5">
          <BmiCalculator />
          {!filtersActive && highlights.data && (
            <>
              <FoodRail title="Recently added" subtitle="New foods in the library" items={highlights.data.recent || []} onPick={setDetailSlug} />
              <FoodRail title="Popular foods" subtitle="Most viewed by members" items={highlights.data.popular || []} onPick={setDetailSlug} />
              <FoodRail title="Recommended" subtitle="Protein, fibre or vitamin C rich picks" items={highlights.data.recommended || []} onPick={setDetailSlug} />
            </>
          )}
          {!filtersActive && (highlights.data?.articles || []).length > 0 && (
            <Card title="Featured nutrition articles" subtitle="From the JourneyFitDaily library" padded={false}>
              <ul className="divide-y divide-slate-50">
                {(highlights.data.articles || []).map((a: any) => (
                  <li key={a.id} className="px-5 py-3">
                    <p className="text-[12.5px] font-bold text-slate-800">{a.title}</p>
                    <p className="mt-0.5 text-[11.5px] text-slate-500">{a.excerpt}</p>
                    <p className="mt-1 text-[11px] text-slate-400">{a.author_name} · {a.read_minutes} min read</p>
                  </li>
                ))}
              </ul>
            </Card>
          )}
        </div>
      </div>

      {detailSlug && <FoodDetailModal slug={detailSlug} call={call} onClose={() => setDetailSlug(null)} onPick={setDetailSlug} />}
    </div>
  );
}

function FoodRail({ title, subtitle, items, onPick }: { title: string; subtitle: string; items: any[]; onPick: (slug: string) => void }) {
  if (!items.length) return null;
  return (
    <Card title={title} subtitle={subtitle} padded={false}>
      <div className="divide-y divide-slate-50">
        {items.map((f) => (
          <button key={f.id} type="button" onClick={() => onPick(f.slug)} className="flex w-full items-center gap-3 px-4 py-2.5 text-left hover:bg-slate-50">
            <FoodImage src={f.image_url} alt={f.name} category={f.category_slug} className="h-12 w-12 shrink-0 rounded-xl" />
            <span className="min-w-0 flex-1">
              <span className="block truncate text-[12.5px] font-bold text-slate-800">{f.name}</span>
              <span className="block text-[11px] text-slate-500">{f.calories != null ? `${Math.round(f.calories)} kcal` : '—'} · P {f.protein != null ? `${Math.round(f.protein)} g` : '—'} · {f.category_name}</span>
            </span>
            <ChevronRight size={14} className="shrink-0 text-slate-300" />
          </button>
        ))}
      </div>
    </Card>
  );
}

const NUTRIENT_FIELDS: { key: string; label: string; unit: string; group: string }[] = [
  { key: 'calories', label: 'Calories', unit: 'kcal', group: 'Key nutrients' },
  { key: 'protein', label: 'Protein', unit: 'g', group: 'Key nutrients' },
  { key: 'carbohydrates', label: 'Total carbohydrates', unit: 'g', group: 'Key nutrients' },
  { key: 'dietary_fiber', label: 'Dietary fibre', unit: 'g', group: 'Key nutrients' },
  { key: 'total_sugars', label: 'Total sugars', unit: 'g', group: 'Key nutrients' },
  { key: 'added_sugars', label: 'Added sugars', unit: 'g', group: 'Key nutrients' },
  { key: 'total_fat', label: 'Total fat', unit: 'g', group: 'Key nutrients' },
  { key: 'saturated_fat', label: 'Saturated fat', unit: 'g', group: 'Fats' },
  { key: 'monounsaturated_fat', label: 'Monounsaturated fat', unit: 'g', group: 'Fats' },
  { key: 'polyunsaturated_fat', label: 'Polyunsaturated fat', unit: 'g', group: 'Fats' },
  { key: 'cholesterol', label: 'Cholesterol', unit: 'mg', group: 'Fats' },
  { key: 'sodium', label: 'Sodium', unit: 'mg', group: 'Minerals' },
  { key: 'potassium', label: 'Potassium', unit: 'mg', group: 'Minerals' },
  { key: 'calcium', label: 'Calcium', unit: 'mg', group: 'Minerals' },
  { key: 'iron', label: 'Iron', unit: 'mg', group: 'Minerals' },
  { key: 'magnesium', label: 'Magnesium', unit: 'mg', group: 'Minerals' },
  { key: 'vitamin_a', label: 'Vitamin A', unit: 'µg', group: 'Vitamins' },
  { key: 'vitamin_b1', label: 'Vitamin B1', unit: 'mg', group: 'Vitamins' },
  { key: 'vitamin_b2', label: 'Vitamin B2', unit: 'mg', group: 'Vitamins' },
  { key: 'vitamin_b6', label: 'Vitamin B6', unit: 'mg', group: 'Vitamins' },
  { key: 'vitamin_b12', label: 'Vitamin B12', unit: 'µg', group: 'Vitamins' },
  { key: 'vitamin_c', label: 'Vitamin C', unit: 'mg', group: 'Vitamins' },
  { key: 'vitamin_d', label: 'Vitamin D', unit: 'µg', group: 'Vitamins' },
  { key: 'vitamin_e', label: 'Vitamin E', unit: 'mg', group: 'Vitamins' },
  { key: 'vitamin_k', label: 'Vitamin K', unit: 'µg', group: 'Vitamins' },
];

function fmtNutrient(v: number | null | undefined, unit: string) {
  if (v === null || v === undefined || Number.isNaN(Number(v))) return 'Not available';
  const n = Number(v);
  return `${n >= 100 ? Math.round(n) : n >= 10 ? n.toFixed(1) : n.toFixed(2).replace(/\.?0+$/, '')} ${unit}`;
}

function insightSections(food: any) {
  const diet = food.dietary_type;
  const considerations: string[] = [];
  if ((food.added_sugars || 0) > 0) considerations.push('Contains added sugars. Keep the portion small, especially if you manage blood sugar.');
  if ((food.sodium || 0) > 400) considerations.push('High in sodium. Balance it with fresh, low-salt foods during the day.');
  if ((food.saturated_fat || 0) > 10) considerations.push('High in saturated fat. Enjoy in small portions as part of a varied diet.');
  if (diet === 'non_vegetarian') considerations.push('Contains animal protein. Not suitable for vegetarian or vegan diets.');
  if (diet === 'vegetarian') considerations.push('Contains dairy or eggs. Not suitable for a vegan diet.');
  if ((food.calories || 0) > 350) considerations.push('Energy dense. Measure the serving if you are working toward a calorie target.');
  if (!considerations.length) considerations.push('No special dietary limits are flagged. Portion size still matters for your daily energy needs.');
  return {
    considerations,
    howToConsume: food.category_slug === 'oils-fats'
      ? ['Use as a cooking or dressing oil in measured amounts. One teaspoon is about 4.5 g.', 'Prefer a mix of oils across the week instead of only one type.']
      : food.category_slug === 'juices' || food.category_slug === 'smoothies-drinks'
        ? ['Drink fresh without adding extra sugar where possible.', 'Whole fruit is more filling than juice because it keeps the fibre. Prefer whole fruit most days.']
        : food.category_slug === 'indian-foods'
          ? ['Serve with a protein source and vegetables to balance the plate.', 'Oil and portion size change the final values. These figures are for a typical home recipe.']
          : ['Wash and prepare the edible portion before you weigh or measure it.', 'Pair with other food groups to build a balanced meal.'],
    storage: food.preparation_state === 'dried'
      ? ['Store in an airtight container in a cool, dry place away from sunlight.', 'Check for moisture or insects before use.']
      : ['Store per the label or market guidance. Keep refrigerated where required.', 'Use within a few days for fresh items, or freeze for longer storage.'],
    preparation: (food.calories || 0) > 0
      ? [`Values are for the ${String(food.preparation_state || 'raw').replace(/_/g, ' ')} state shown on this record.`, 'Cooking, peeling or draining can change water content and nutrient density per 100 g. Do not mix raw and cooked values.']
      : ['Preparation can change water content and nutrient density.'],
    suitable: diet === 'vegan' ? ['Vegan', 'Vegetarian', 'Plant-based'] : diet === 'vegetarian' ? ['Vegetarian', 'Eggetarian (if eggs are used)'] : ['Non-vegetarian', 'High-protein diets'],
    faqs: [
      { q: `Is ${food.name} good for weight loss?`, a: 'No single food controls weight. Weight depends on total energy, protein, fibre and activity. Use the values here to plan your portion within your daily target.' },
      { q: 'Are these nutrient values exact for every piece?', a: 'No. Natural foods vary by variety, soil, season and preparation. These are reference values per 100 g or 100 ml from the stated source.' },
      { q: 'Who should check with a doctor before eating this?', a: 'People with medical conditions, allergies, or special diets (for example kidney, heart or blood-sugar conditions) should ask a qualified health professional.' },
    ],
  };
}

function FoodDetailModal({ slug, call, onClose, onPick }: { slug: string; call: any; onClose: () => void; onPick: (s: string) => void }) {
  const { data, loading, error, load } = useFetch(() => call(`/food-library/foods/${slug}`), [call, slug]);
  const [servingIdx, setServingIdx] = useState(0);
  const [amount, setAmount] = useState(1);
  useEffect(() => { setServingIdx(0); setAmount(1); }, [slug]);
  const food = data?.food;
  const servings: any[] = food?.serving_sizes || [];
  const serving = servings[servingIdx] || { serving_name: `100 g`, equivalent_grams: 100, equivalent_ml: null };
  const base = Number(serving.equivalent_grams || serving.equivalent_ml || 100);
  const factor = (base * (Number(amount) || 0)) / 100;
  const ins = useMemo(() => (food ? insightSections(food) : null), [food]);
  const groups = Array.from(new Set(NUTRIENT_FIELDS.map((n) => n.group)));

  return (
    <Modal open onClose={onClose} size="xl" title={food ? `${food.name} – Complete Nutrition Profile` : 'Food details'} subtitle={food ? `${food.category_name} · per ${food.per_unit}` : undefined}>
      {loading && !data ? <PageLoader label="Loading nutrition profile…" /> : error && !data ? <ErrorState message={error} onRetry={load} /> : food && ins ? (
        <div className="space-y-6">
          <div className="grid gap-5 md:grid-cols-[280px_1fr]">
            <div className="overflow-hidden rounded-2xl border border-slate-200 bg-slate-100">
              <FoodImage src={food.image_url} alt={food.name} category={food.category_slug} className="h-56 w-full" />
              {(food.image_source || food.image_attribution) && (
                <p className="px-3 py-2 text-[10.5px] leading-snug text-slate-500">
                  Photo: {food.image_attribution || 'see source'}. {food.image_source}. Licence: {food.image_license || 'see source'}.
                </p>
              )}
            </div>
            <div>
              <div className="flex flex-wrap items-center gap-2">
                {dietBadge(food.dietary_type)}
                <Badge tone="slate">{titleCase(String(food.preparation_state || '').replace(/_/g, ' '))}</Badge>
                {food.is_verified ? <Badge tone="green">Source checked</Badge> : <Badge tone="amber">Admin review pending</Badge>}
              </div>
              {food.scientific_name && <p className="mt-2 text-[12.5px] italic text-slate-500">{food.scientific_name}</p>}
              <p className="mt-2 text-[13px] leading-relaxed text-slate-600">{food.description}</p>
              <div className="mt-4 grid grid-cols-2 gap-2.5 sm:grid-cols-4">
                {[['Calories', food.calories, 'kcal'], ['Protein', food.protein, 'g'], ['Carbs', food.carbohydrates, 'g'], ['Fat', food.total_fat, 'g']].map(([l, v, u]: any) => (
                  <div key={l} className="rounded-xl bg-slate-50 px-3 py-2.5">
                    <p className="text-[10.5px] font-bold uppercase tracking-wide text-slate-400">{l}</p>
                    <p className="mt-0.5 text-[15px] font-extrabold text-slate-900">{fmtNutrient(v, u)}</p>
                  </div>
                ))}
              </div>
              <div className="mt-4 rounded-2xl border border-lime-200 bg-lime-50/60 p-3.5">
                <p className="flex items-center gap-1.5 text-[12px] font-bold uppercase tracking-wide text-lime-800"><Calculator size={14} /> Serving calculator</p>
                <div className="mt-2.5 grid gap-2.5 sm:grid-cols-[1fr_110px]">
                  <Field label="Serving size">
                    <Select value={servingIdx} onChange={(e) => setServingIdx(Number(e.target.value))}>
                      {servings.length === 0 && <option value={0}>100 g</option>}
                      {servings.map((s, i) => (
                        <option key={s.id || i} value={i}>{s.serving_name}{s.equivalent_grams ? ` (${s.equivalent_grams} g)` : s.equivalent_ml ? ` (${s.equivalent_ml} ml)` : ''}</option>
                      ))}
                    </Select>
                  </Field>
                  <Field label="Number of servings">
                    <Input type="number" min={0.25} step="0.25" value={amount} onChange={(e) => setAmount(Number(e.target.value))} />
                  </Field>
                </div>
                <p className="mt-2 text-[12px] text-slate-600">Showing values for <strong>{Number(amount) || 0} × {serving.serving_name}</strong> ({Math.round(base * (Number(amount) || 0))} {serving.equivalent_ml ? 'ml' : 'g'}).</p>
              </div>
            </div>
          </div>

          <div>
            <h4 className="mb-2.5 text-[13px] font-bold uppercase tracking-wide text-slate-500">Key nutrients</h4>
            <div className="grid gap-4 md:grid-cols-2">
              {groups.map((g) => (
                <div key={g} className="rounded-2xl border border-slate-200">
                  <p className="border-b border-slate-100 px-4 py-2 text-[11.5px] font-bold uppercase tracking-wide text-slate-400">{g}</p>
                  <dl className="divide-y divide-slate-50">
                    {NUTRIENT_FIELDS.filter((n) => n.group === g).map((n) => {
                      const raw = food[n.key];
                      const scaled = raw == null ? null : Number(raw) * factor;
                      return (
                        <div key={n.key} className="flex items-center justify-between gap-3 px-4 py-2 text-[12.5px]">
                          <dt className="text-slate-600">{n.label}</dt>
                          <dd className={cx('font-semibold', raw == null ? 'text-slate-400' : 'text-slate-900')}>{fmtNutrient(scaled, n.unit)}</dd>
                        </div>
                      );
                    })}
                  </dl>
                </div>
              ))}
            </div>
          </div>

          <div className="grid gap-4 md:grid-cols-2">
            <div className="rounded-2xl border border-slate-200 p-4">
              <h4 className="text-[13px] font-bold text-slate-900">Nutritional benefits</h4>
              <ul className="mt-2 space-y-2">
                {(food.benefits || []).map((b: any, i: number) => (
                  <li key={i} className="text-[12.5px] leading-relaxed text-slate-600"><strong className="text-slate-800">{b.title}:</strong> {b.description}</li>
                ))}
              </ul>
            </div>
            <div className="rounded-2xl border border-slate-200 p-4">
              <h4 className="text-[13px] font-bold text-slate-900">Dietary considerations</h4>
              <ul className="mt-2 list-disc space-y-1.5 pl-4 text-[12.5px] leading-relaxed text-slate-600">
                {ins.considerations.map((c, i) => <li key={i}>{c}</li>)}
              </ul>
              <p className="mt-3 text-[12px] text-slate-500"><strong className="text-slate-700">Suitable diet types:</strong> {ins.suitable.join(', ')}</p>
            </div>
            <div className="rounded-2xl border border-slate-200 p-4">
              <h4 className="text-[13px] font-bold text-slate-900">How to consume</h4>
              <ul className="mt-2 list-disc space-y-1.5 pl-4 text-[12.5px] leading-relaxed text-slate-600">
                {ins.howToConsume.map((c, i) => <li key={i}>{c}</li>)}
              </ul>
              <h4 className="mt-4 text-[13px] font-bold text-slate-900">Storage information</h4>
              <ul className="mt-2 list-disc space-y-1.5 pl-4 text-[12.5px] leading-relaxed text-slate-600">
                {ins.storage.map((c, i) => <li key={i}>{c}</li>)}
              </ul>
            </div>
            <div className="rounded-2xl border border-slate-200 p-4">
              <h4 className="text-[13px] font-bold text-slate-900">Food preparation impact</h4>
              <ul className="mt-2 list-disc space-y-1.5 pl-4 text-[12.5px] leading-relaxed text-slate-600">
                {ins.preparation.map((c, i) => <li key={i}>{c}</li>)}
              </ul>
              <h4 className="mt-4 text-[13px] font-bold text-slate-900">Common serving sizes</h4>
              <div className="mt-2 flex flex-wrap gap-1.5">
                {servings.map((s, i) => <Badge key={s.id || i} tone="slate">{s.serving_name}{s.equivalent_grams ? ` · ${s.equivalent_grams} g` : s.equivalent_ml ? ` · ${s.equivalent_ml} ml` : ''}</Badge>)}
              </div>
            </div>
          </div>

          <div className="rounded-2xl border border-slate-200 p-4">
            <h4 className="text-[13px] font-bold text-slate-900">Frequently asked questions</h4>
            <div className="mt-2 grid gap-3 md:grid-cols-3">
              {ins.faqs.map((f, i) => (
                <div key={i}><p className="text-[12.5px] font-bold text-slate-800">{f.q}</p><p className="mt-1 text-[12px] leading-relaxed text-slate-500">{f.a}</p></div>
              ))}
            </div>
          </div>

          <div className="rounded-2xl bg-slate-50 p-4 text-[12px] leading-relaxed text-slate-600">
            <strong className="text-slate-800">Nutritional data source:</strong> {food.data_source || 'Not stated'}{food.data_updated_at ? ` · retrieved ${food.data_updated_at}` : ''}.
            {food.source_reference && <> Reference: <a href={food.source_reference} target="_blank" rel="noreferrer" className="font-semibold text-lime-700 underline">{food.source_reference}</a>.</>}
            {food.image_source && <> Image: {food.image_source} ({food.image_license || 'see source'}), credit {food.image_attribution || 'unknown'}.</>}
            <span className="block pt-1 text-[11px] text-slate-400">Reference information only. It is not medical advice. Values can vary by variety, recipe and preparation.</span>
          </div>

          {(food.related || []).length > 0 && (
            <div>
              <h4 className="mb-2.5 text-[13px] font-bold uppercase tracking-wide text-slate-500">Related foods</h4>
              <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                {(food.related || []).map((r: any) => (
                  <button key={r.id} type="button" onClick={() => onPick(r.slug)} className="flex items-center gap-2.5 rounded-xl border border-slate-200 p-2 text-left hover:bg-slate-50">
                    <FoodImage src={r.image_url} alt={r.name} category={r.category_slug} className="h-11 w-11 shrink-0 rounded-lg" />
                    <span className="min-w-0"><span className="block truncate text-[12px] font-bold text-slate-800">{r.name}</span><span className="block text-[10.5px] text-slate-500">{r.calories != null ? `${Math.round(r.calories)} kcal` : '—'} / 100 {r.per_unit === '100ml' ? 'ml' : 'g'}</span></span>
                  </button>
                ))}
              </div>
            </div>
          )}
        </div>
      ) : null}
    </Modal>
  );
}

/* ==================== BMI calculator ==================== */

export function BmiCalculator() {
  const [height, setHeight] = useState('');
  const [weight, setWeight] = useState('');
  const h = Number(height), w = Number(weight);
  const bmi = h > 0 && w > 0 ? w / Math.pow(h / 100, 2) : null;
  const category = bmi == null ? '' : bmi < 18.5 ? 'Underweight' : bmi < 25 ? 'Healthy range' : bmi < 30 ? 'Overweight' : 'Obesity range';
  const tone = bmi == null ? '' : bmi < 18.5 ? 'text-amber-600' : bmi < 25 ? 'text-emerald-600' : bmi < 30 ? 'text-orange-600' : 'text-red-600';
  return (
    <Card title="BMI calculator" subtitle="Body Mass Index is a quick screening number, not a full health check.">
      <div className="grid grid-cols-2 gap-3">
        <Field label="Height (cm)"><Input type="number" min={80} max={250} value={height} onChange={(e) => setHeight(e.target.value)} placeholder="e.g. 170" /></Field>
        <Field label="Weight (kg)"><Input type="number" min={20} max={400} step="0.1" value={weight} onChange={(e) => setWeight(e.target.value)} placeholder="e.g. 68" /></Field>
      </div>
      {bmi != null && (
        <div className="mt-3 rounded-xl bg-slate-50 px-3.5 py-3">
          <p className="text-[11px] font-bold uppercase tracking-wide text-slate-400">Your BMI</p>
          <p className="mt-0.5 text-[24px] font-extrabold text-slate-900">{bmi.toFixed(1)} <span className={cx('text-[13px] font-bold', tone)}>{category}</span></p>
          <p className="mt-1 text-[11.5px] text-slate-500">Healthy range for most adults: 18.5 to 24.9. Athletes, pregnant people and older adults may need other checks.</p>
        </div>
      )}
      <p className="mt-2.5 text-[11px] leading-relaxed text-slate-400">BMI does not measure body fat or muscle directly. Ask a qualified health professional before big changes.</p>
    </Card>
  );
}

/* ==================== Workout & Machine Guide ==================== */

export function WorkoutGuideSection({ call }: { call: any }) {
  const [q, setQ] = useState('');
  const [category, setCategory] = useState('all');
  const [equipment, setEquipment] = useState('all');
  const list = useFetch(() => {
    const p = new URLSearchParams();
    if (q.trim()) p.set('q', q.trim());
    if (category !== 'all') p.set('group', category);
    if (equipment !== 'all') p.set('equipment', equipment);
    return call(`/workout-guide?${p.toString()}`);
  }, [call, q, category, equipment]);
  const items: any[] = list.data?.items || [];

  return (
    <div>
      <PageHeader title="Workout & Machine Guide" subtitle="Exercise names, gym machines and safety guards for every level. Available to all members, owners and admins." />
      <div className="grid gap-5 xl:grid-cols-[1fr_320px]">
        <div className="space-y-4">
          <Card>
            <div className="flex flex-col gap-2.5 sm:flex-row">
              <div className="relative flex-1">
                <Search size={16} className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
                <Input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Search workout or machine name…" className="pl-9" />
              </div>
              <Select value={category} onChange={(e) => setCategory(e.target.value)} className="sm:w-44">
                <option value="all">All types</option>
                <option value="machine">Machines</option>
                <option value="free_weight">Free weights</option>
                <option value="bodyweight">Bodyweight</option>
                <option value="cardio">Cardio</option>
              </Select>
              <Select value={equipment} onChange={(e) => setEquipment(e.target.value)} className="sm:w-44">
                <option value="all">All equipment</option>
                {['Machine', 'Cable', 'Barbell', 'Dumbbell', 'Kettlebell', 'Bodyweight', 'Equipment'].map((e) => <option key={e} value={e}>{e}</option>)}
              </Select>
            </div>
          </Card>
          {list.loading && !list.data ? <PageLoader label="Loading workout guide…" /> : list.error && !list.data ? <ErrorState message={list.error} onRetry={list.load} /> : items.length === 0 ? (
            <EmptyState icon={<BookOpen size={20} />} title="No workouts match" text="Try another search or filter." />
          ) : (
            <div className="grid gap-4 sm:grid-cols-2">
              {items.map((it) => (
                <Card key={it.id} className="h-full">
                  <div className="flex items-start justify-between gap-2">
                    <div>
                      <h3 className="text-[14.5px] font-extrabold text-slate-900">{it.name}</h3>
                      <p className="mt-0.5 text-[11.5px] font-semibold text-slate-500">{it.muscle_group}{it.equipment ? ` · ${it.equipment}` : ''}</p>
                    </div>
                    <Badge tone={it.difficulty === 'beginner' ? 'green' : it.difficulty === 'intermediate' ? 'amber' : 'red'}>{it.difficulty}</Badge>
                  </div>
                  <p className="mt-2.5 text-[12.5px] leading-relaxed text-slate-600"><strong className="text-slate-800">How to do it:</strong> {it.instructions}</p>
                  {it.safety_notes && (
                    <p className="mt-2.5 rounded-xl border border-amber-100 bg-amber-50 px-3 py-2 text-[12px] leading-relaxed text-amber-800"><strong>Safety guard:</strong> {it.safety_notes}</p>
                  )}
                </Card>
              ))}
            </div>
          )}
        </div>
        <div className="space-y-5">
          <Card title="Gym safety basics" subtitle="Read before you train">
            <ul className="list-disc space-y-1.5 pl-4 text-[12.5px] leading-relaxed text-slate-600">
              <li>Warm up for 5 to 10 minutes before heavy work.</li>
              <li>Check machine pins, cables and collars before every set.</li>
              <li>Use a spotter or safety bars for heavy barbell lifts.</li>
              <li>Start with light weight to learn the movement path.</li>
              <li>Stop and ask staff if you feel sharp pain, dizziness or chest discomfort.</li>
            </ul>
          </Card>
          <Card title="All workout names" subtitle="Quick index">
            <div className="flex flex-wrap gap-1.5">
              {items.map((it) => <Badge key={it.id} tone="slate">{it.name}</Badge>)}
            </div>
          </Card>
        </div>
      </div>
    </div>
  );
}

/* ==================== Admin Food Library ==================== */

const EMPTY_FOOD: any = {
  name: '', category_slug: '', description: '', scientific_name: '', dietary_type: 'vegetarian', food_type: 'generic',
  preparation_state: 'raw', per_unit: '100g', image_url: '', calories: '', protein: '', carbohydrates: '', dietary_fiber: '',
  total_sugars: '', added_sugars: '', total_fat: '', saturated_fat: '', monounsaturated_fat: '', polyunsaturated_fat: '',
  cholesterol: '', sodium: '', potassium: '', calcium: '', iron: '', magnesium: '', vitamin_a: '', vitamin_b1: '', vitamin_b2: '',
  vitamin_b6: '', vitamin_b12: '', vitamin_c: '', vitamin_d: '', vitamin_e: '', vitamin_k: '', data_source: '', source_reference: '',
  is_verified: false, is_active: true, popularity: 50,
};
const NUMERIC_KEYS = ['calories', 'protein', 'carbohydrates', 'dietary_fiber', 'total_sugars', 'added_sugars', 'total_fat', 'saturated_fat',
  'monounsaturated_fat', 'polyunsaturated_fat', 'cholesterol', 'sodium', 'potassium', 'calcium', 'iron', 'magnesium', 'vitamin_a',
  'vitamin_b1', 'vitamin_b2', 'vitamin_b6', 'vitamin_b12', 'vitamin_c', 'vitamin_d', 'vitamin_e', 'vitamin_k'];

export function AdminFoodLibrary() {
  const { toast } = useToast();
  const [q, setQ] = useState('');
  const [category, setCategory] = useState('');
  const [flag, setFlag] = useState('');
  const [page, setPage] = useState(1);
  const list = useFetch(() => {
    const p = new URLSearchParams();
    if (q.trim()) p.set('q', q.trim());
    if (category) p.set('category', category);
    if (flag) p.set('flag', flag);
    return api(`/admin/food-library/items?${p.toString()}`);
  }, [q, category, flag]);
  const [edit, setEdit] = useState<any>(null);
  const [editDetail, setEditDetail] = useState<any>(null);
  const [servings, setServings] = useState<any[]>([]);
  const [busy, setBusy] = useState(false);
  const [newServing, setNewServing] = useState<any>({ serving_name: '', quantity: 1, unit: 'serving', equivalent_grams: '', equivalent_ml: '' });
  const [catOpen, setCatOpen] = useState(false);
  const [newCat, setNewCat] = useState<any>({ name: '', icon: '🥗', description: '', display_order: 99 });
  const [importOpen, setImportOpen] = useState(false);
  const [importText, setImportText] = useState('');
  const [importFormat, setImportFormat] = useState<'json' | 'csv'>('csv');
  const [importResult, setImportResult] = useState<any>(null);

  const foods: any[] = list.data?.foods || [];
  const categories: any[] = list.data?.categories || [];
  const stats = list.data?.stats || {};
  const perPage = 50;
  const pages = Math.max(1, Math.ceil(foods.length / perPage));
  const shown = foods.slice((page - 1) * perPage, page * perPage);

  const openEdit = async (f: any) => {
    setEdit({ ...EMPTY_FOOD, ...f });
    setEditDetail(f);
    setServings([]);
    try {
      const r = await api(`/food-library/foods/${f.slug}`);
      setServings(r.food?.serving_sizes || []);
    } catch { /* keep empty */ }
  };
  const openNew = () => { setEdit({ ...EMPTY_FOOD, category_slug: categories[0]?.slug || '' }); setEditDetail(null); setServings([]); };

  const saveFood = async () => {
    if (!edit.name || edit.name.trim().length < 2) { toast('Enter a food name.', 'error'); return; }
    if (!edit.category_slug) { toast('Choose a category.', 'error'); return; }
    setBusy(true);
    try {
      const body: any = { ...edit };
      NUMERIC_KEYS.forEach((k) => { if (body[k] === '' || body[k] === null || body[k] === undefined) body[k] = null; else body[k] = Number(body[k]); });
      delete body.category_name; delete body.category; delete body.id; delete body.slug; delete body.created_at; delete body.updated_at;
      delete body.images; delete body.benefits; delete body.related; delete body.serving_sizes;
      if (editDetail?.id) await api(`/admin/food-library/foods/${editDetail.id}`, { method: 'PATCH', body });
      else await api('/admin/food-library/foods', { method: 'POST', body });
      toast(editDetail?.id ? 'Food updated.' : 'Food created.');
      setEdit(null);
      list.load();
    } catch (e: any) { toast(e.message || 'Could not save food.', 'error'); } finally { setBusy(false); }
  };

  const toggleField = async (f: any, field: 'is_verified' | 'is_active') => {
    try {
      await api(`/admin/food-library/foods/${f.id}`, { method: 'PATCH', body: { [field]: !f[field] } });
      list.load();
    } catch (e: any) { toast(e.message || 'Could not update food.', 'error'); }
  };

  const delFood = async (f: any) => {
    if (!window.confirm(`Delete "${f.name}" from the library?`)) return;
    try { await api(`/admin/food-library/foods/${f.id}`, { method: 'DELETE' }); toast('Food deleted.'); list.load(); } catch (e: any) { toast(e.message || 'Could not delete food.', 'error'); }
  };

  const uploadImage = async (file: File) => {
    if (!editDetail?.id) { toast('Save the food first, then upload an image.', 'error'); return; }
    setBusy(true);
    try {
      const fd = new FormData(); fd.append('image', file);
      const r = await api(`/admin/food-library/foods/${editDetail.id}/image`, { method: 'POST', formData: fd });
      setEdit((prev: any) => ({ ...prev, image_url: r.image_url }));
      toast('Food image uploaded.');
      list.load();
    } catch (e: any) { toast(e.message || 'Could not upload image.', 'error'); } finally { setBusy(false); }
  };

  const addServing = async () => {
    if (!editDetail?.id) { toast('Save the food first to add servings.', 'error'); return; }
    if (!newServing.serving_name || (!newServing.equivalent_grams && !newServing.equivalent_ml)) { toast('Enter a serving name and grams or ml.', 'error'); return; }
    setBusy(true);
    try {
      const body: any = { serving_name: newServing.serving_name, quantity: Number(newServing.quantity || 1), unit: newServing.unit || 'serving' };
      if (newServing.equivalent_grams !== '') body.equivalent_grams = Number(newServing.equivalent_grams);
      if (newServing.equivalent_ml !== '') body.equivalent_ml = Number(newServing.equivalent_ml);
      await api(`/admin/food-library/foods/${editDetail.id}/servings`, { method: 'POST', body });
      const r = await api(`/food-library/foods/${editDetail.slug}`);
      setServings(r.food?.serving_sizes || []);
      setNewServing({ serving_name: '', quantity: 1, unit: 'serving', equivalent_grams: '', equivalent_ml: '' });
      toast('Serving size added.');
    } catch (e: any) { toast(e.message || 'Could not add serving.', 'error'); } finally { setBusy(false); }
  };
  const delServing = async (sid: string) => {
    try { await api(`/admin/food-library/servings/${sid}`, { method: 'DELETE' }); setServings((s) => s.filter((x) => x.id !== sid)); } catch (e: any) { toast(e.message || 'Could not remove serving.', 'error'); }
  };

  const saveCategory = async () => {
    if (!newCat.name || newCat.name.trim().length < 2) { toast('Enter a category name.', 'error'); return; }
    setBusy(true);
    try {
      await api('/admin/food-library/categories', { method: 'POST', body: { ...newCat, display_order: Number(newCat.display_order || 99) } });
      toast('Category added.');
      setNewCat({ name: '', icon: '🥗', description: '', display_order: 99 });
      setCatOpen(false);
      list.load();
    } catch (e: any) { toast(e.message || 'Could not add category.', 'error'); } finally { setBusy(false); }
  };
  const toggleCategory = async (c: any) => {
    try { await api(`/admin/food-library/categories/${c.id}`, { method: 'PATCH', body: { is_active: !c.is_active } }); list.load(); } catch (e: any) { toast(e.message || 'Could not update category.', 'error'); }
  };
  const delCategory = async (c: any) => {
    if (!window.confirm(`Delete category "${c.name}"?`)) return;
    try { await api(`/admin/food-library/categories/${c.id}`, { method: 'DELETE' }); toast('Category deleted.'); list.load(); } catch (e: any) { toast(e.message || 'Could not delete category.', 'error'); }
  };

  const runImport = async () => {
    if (!importText.trim()) { toast('Paste CSV or JSON data first.', 'error'); return; }
    setBusy(true);
    setImportResult(null);
    try {
      let body: any;
      if (importFormat === 'csv') body = { format: 'csv', csv: importText };
      else {
        const parsed = JSON.parse(importText);
        body = { format: 'json', items: Array.isArray(parsed) ? parsed : parsed.foods || parsed.items || [] };
      }
      const r = await api('/admin/food-library/import', { method: 'POST', body });
      setImportResult(r);
      toast(`Import finished: ${r.created} created, ${r.updated} updated.`);
      list.load();
    } catch (e: any) { toast(e.message || 'Import failed. Check the file format.', 'error'); } finally { setBusy(false); }
  };

  return (
    <div>
      <PageHeader
        eyebrow="Content management"
        title="Food & Nutrition Library"
        subtitle="Add categories and foods, edit nutrition, upload photos, manage serving sizes, verify records and import CSV or JSON."
        actions={<>
          <Button variant="outline" onClick={() => setCatOpen(true)} icon={<Sparkles size={15} />}>New category</Button>
          <Button variant="outline" onClick={() => { setImportResult(null); setImportOpen(true); }} icon={<Upload size={15} />}>Import CSV / JSON</Button>
          <Button variant="primary" onClick={openNew} icon={<Plus size={15} />}>Add food</Button>
        </>}
      />
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Total foods" value={stats.total ?? 0} hint={`${categories.length} categories`} icon={<Apple size={19} />} tone="green" />
        <StatCard label="Missing images" value={stats.missing_images ?? 0} hint="Need a photo" icon={<ImageOff size={19} />} tone="red" />
        <StatCard label="Incomplete records" value={stats.incomplete ?? 0} hint="Missing macro or image data" icon={<ShieldCheck size={19} />} tone="amber" />
        <StatCard label="Unverified foods" value={stats.unverified ?? 0} hint="Admin review pending" icon={<CheckCircle2 size={19} />} tone="blue" />
      </div>

      <Card className="mt-5" padded={false}>
        <div className="flex flex-col gap-2.5 border-b border-slate-100 p-4 sm:flex-row sm:items-center">
          <div className="relative flex-1">
            <Search size={15} className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
            <Input value={q} onChange={(e) => { setQ(e.target.value); setPage(1); }} placeholder="Search foods…" className="pl-9 py-1.5 text-[12.5px]" />
          </div>
          <Select value={category} onChange={(e) => { setCategory(e.target.value); setPage(1); }} className="sm:w-48 py-1.5 text-[12.5px]">
            <option value="">All categories</option>
            {categories.map((c) => <option key={c.id} value={c.slug}>{c.name} ({c.food_count})</option>)}
          </Select>
          <Select value={flag} onChange={(e) => { setFlag(e.target.value); setPage(1); }} className="sm:w-52 py-1.5 text-[12.5px]">
            <option value="">All records</option>
            <option value="missing_image">Missing image</option>
            <option value="incomplete">Incomplete nutrition</option>
            <option value="unverified">Unverified</option>
            <option value="inactive">Unpublished</option>
          </Select>
          <span className="text-[12px] text-slate-500">{foods.length} shown</span>
        </div>
        {list.loading && !list.data ? <div className="p-6"><PageLoader label="Loading library records…" /></div> : list.error && !list.data ? <div className="p-6"><ErrorState message={list.error} onRetry={list.load} /></div> : shown.length === 0 ? (
          <div className="p-6"><EmptyState icon={<Apple size={20} />} title="No food records match" text="Change the filters or add a new food." /></div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[880px] text-left text-[12.5px]">
              <thead className="border-b border-slate-100 bg-slate-50/60 text-[10.5px] uppercase tracking-wide text-slate-400">
                <tr><th className="px-4 py-2.5">Food</th><th className="px-3 py-2.5">Category</th><th className="px-3 py-2.5">Calories</th><th className="px-3 py-2.5">Protein</th><th className="px-3 py-2.5">Verified</th><th className="px-3 py-2.5">Published</th><th className="px-4 py-2.5 text-right">Actions</th></tr>
              </thead>
              <tbody className="divide-y divide-slate-50">
                {shown.map((f) => (
                  <tr key={f.id} className="hover:bg-slate-50/60">
                    <td className="px-4 py-2.5">
                      <div className="flex items-center gap-2.5">
                        <FoodImage src={f.image_url} alt={f.name} category={f.category_slug} className="h-10 w-10 shrink-0 rounded-lg" />
                        <div className="min-w-0"><p className="truncate font-bold text-slate-800">{f.name}</p><p className="truncate text-[11px] text-slate-400">{f.slug}</p></div>
                      </div>
                    </td>
                    <td className="px-3 py-2.5 text-slate-600">{f.category_name}</td>
                    <td className="px-3 py-2.5 text-slate-600">{f.calories != null ? `${Math.round(f.calories)} kcal` : '—'}</td>
                    <td className="px-3 py-2.5 text-slate-600">{f.protein != null ? `${Math.round(f.protein)} g` : '—'}</td>
                    <td className="px-3 py-2.5"><button type="button" onClick={() => toggleField(f, 'is_verified')} className="text-left">{f.is_verified ? <Badge tone="green">Verified</Badge> : <Badge tone="amber">Pending</Badge>}</button></td>
                    <td className="px-3 py-2.5"><button type="button" onClick={() => toggleField(f, 'is_active')} className="text-left">{f.is_active ? <Badge tone="navy">Live</Badge> : <Badge tone="slate">Hidden</Badge>}</button></td>
                    <td className="px-4 py-2.5">
                      <div className="flex items-center justify-end gap-1.5">
                        <Button variant="outline" size="sm" onClick={() => openEdit(f)}>Edit</Button>
                        <button type="button" onClick={() => delFood(f)} className="rounded-lg p-1.5 text-slate-400 hover:bg-red-50 hover:text-red-600" aria-label={`Delete ${f.name}`}><Trash2 size={14} /></button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        {pages > 1 && (
          <div className="flex items-center justify-center gap-2 border-t border-slate-100 p-3">
            <Button variant="outline" size="sm" disabled={page <= 1} onClick={() => setPage((p) => p - 1)}>Previous</Button>
            <span className="text-[12px] text-slate-500">Page {page} of {pages}</span>
            <Button variant="outline" size="sm" disabled={page >= pages} onClick={() => setPage((p) => p + 1)}>Next</Button>
          </div>
        )}
      </Card>

      {edit && (
        <Modal open onClose={() => setEdit(null)} size="xl" title={editDetail ? `Edit ${editDetail.name}` : 'Add food'}
          subtitle="Enter nutrition values per 100 g or 100 ml. Leave unknown values empty."
          footer={<><Button variant="outline" onClick={() => setEdit(null)}>Cancel</Button><Button variant="primary" loading={busy} onClick={saveFood}>{editDetail ? 'Save changes' : 'Create food'}</Button></>}>
          <div className="space-y-5">
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
              <Field label="Name" required><Input value={edit.name} onChange={(e) => setEdit({ ...edit, name: e.target.value })} /></Field>
              <Field label="Category" required>
                <Select value={edit.category_slug} onChange={(e) => setEdit({ ...edit, category_slug: e.target.value })}>
                  <option value="">Choose category</option>
                  {categories.map((c) => <option key={c.id} value={c.slug}>{c.name}</option>)}
                </Select>
              </Field>
              <Field label="Scientific name"><Input value={edit.scientific_name || ''} onChange={(e) => setEdit({ ...edit, scientific_name: e.target.value })} /></Field>
              <Field label="Dietary type"><Select value={edit.dietary_type} onChange={(e) => setEdit({ ...edit, dietary_type: e.target.value })}><option value="vegan">Vegan</option><option value="vegetarian">Vegetarian</option><option value="non_vegetarian">Non-vegetarian</option></Select></Field>
              <Field label="Food type"><Select value={edit.food_type} onChange={(e) => setEdit({ ...edit, food_type: e.target.value })}><option value="generic">Generic</option><option value="composite">Composite dish</option><option value="processed">Processed / packaged</option><option value="beverage">Beverage</option></Select></Field>
              <Field label="Preparation state"><Select value={edit.preparation_state} onChange={(e) => setEdit({ ...edit, preparation_state: e.target.value })}>{['raw', 'cooked', 'boiled', 'roasted', 'dried', 'peeled', 'liquid', 'processed', 'ready_to_eat', 'pasteurised', 'frozen'].map((s) => <option key={s} value={s}>{titleCase(s.replace(/_/g, ' '))}</option>)}</Select></Field>
              <Field label="Per unit"><Select value={edit.per_unit} onChange={(e) => setEdit({ ...edit, per_unit: e.target.value })}><option value="100g">100 g</option><option value="100ml">100 ml</option></Select></Field>
              <Field label="Popularity score"><Input type="number" value={edit.popularity ?? 50} onChange={(e) => setEdit({ ...edit, popularity: Number(e.target.value) })} /></Field>
              <Field label="Data updated date"><Input type="date" value={edit.data_updated_at || ''} onChange={(e) => setEdit({ ...edit, data_updated_at: e.target.value })} /></Field>
            </div>
            <Field label="Description"><Textarea rows={2} value={edit.description || ''} onChange={(e) => setEdit({ ...edit, description: e.target.value })} /></Field>
            <div className="grid gap-3 sm:grid-cols-2">
              <Field label="Data source"><Input value={edit.data_source || ''} onChange={(e) => setEdit({ ...edit, data_source: e.target.value })} placeholder="USDA FoodData Central / ICMR-NIN IFCT 2017" /></Field>
              <Field label="Source reference URL"><Input value={edit.source_reference || ''} onChange={(e) => setEdit({ ...edit, source_reference: e.target.value })} placeholder="https://fdc.nal.usda.gov/" /></Field>
            </div>
            <div>
              <p className="label">Nutrition per {edit.per_unit === '100ml' ? '100 ml' : '100 g'}</p>
              <div className="grid grid-cols-2 gap-2.5 sm:grid-cols-4 lg:grid-cols-5">
                {NUTRIENT_FIELDS.map((n) => (
                  <Field key={n.key} label={`${n.label} (${n.unit})`}>
                    <Input type="number" min={0} step="any" value={edit[n.key] ?? ''} onChange={(e) => setEdit({ ...edit, [n.key]: e.target.value })} placeholder="—" className="py-1.5 text-[12px]" />
                  </Field>
                ))}
              </div>
            </div>
            <div className="grid gap-3 sm:grid-cols-2">
              <div className="rounded-2xl border border-slate-200 p-3.5">
                <p className="label">Food image</p>
                <div className="flex items-center gap-3">
                  <FoodImage src={edit.image_url} alt={edit.name || 'Food'} category={edit.category_slug} className="h-20 w-20 shrink-0 rounded-xl" />
                  <div className="min-w-0 flex-1 space-y-2">
                    <Input value={edit.image_url || ''} onChange={(e) => setEdit({ ...edit, image_url: e.target.value })} placeholder="Image URL" className="py-1.5 text-[12px]" />
                    <label className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg border border-slate-200 px-3 py-1.5 text-[12px] font-semibold text-slate-600 hover:bg-slate-50">
                      <Upload size={13} /> Upload image
                      <input type="file" accept="image/png,image/jpeg,image/webp" className="hidden" onChange={(e) => { const f = e.target.files?.[0]; if (f) uploadImage(f); }} />
                    </label>
                    {editDetail?.image_attribution && <p className="text-[10.5px] leading-snug text-slate-400">Credit: {edit.image_attribution} · {edit.image_license}</p>}
                  </div>
                </div>
              </div>
              <div className="rounded-2xl border border-slate-200 p-3.5">
                <p className="label">Serving sizes</p>
                {servings.length === 0 ? <p className="text-[12px] text-slate-500">No serving sizes yet.</p> : (
                  <ul className="mb-2 max-h-28 space-y-1 overflow-y-auto">
                    {servings.map((s) => (
                      <li key={s.id} className="flex items-center justify-between gap-2 text-[12px] text-slate-600">
                        <span>{s.serving_name}{s.equivalent_grams ? ` · ${s.equivalent_grams} g` : s.equivalent_ml ? ` · ${s.equivalent_ml} ml` : ''}</span>
                        <button type="button" onClick={() => delServing(s.id)} className="text-slate-400 hover:text-red-600"><Trash2 size={12} /></button>
                      </li>
                    ))}
                  </ul>
                )}
                <div className="grid grid-cols-2 gap-2">
                  <Input value={newServing.serving_name} onChange={(e) => setNewServing({ ...newServing, serving_name: e.target.value })} placeholder="e.g. 1 katori" className="py-1.5 text-[12px]" />
                  <Input type="number" min={0} value={newServing.equivalent_grams} onChange={(e) => setNewServing({ ...newServing, equivalent_grams: e.target.value })} placeholder="grams" className="py-1.5 text-[12px]" />
                </div>
                <Button variant="outline" size="sm" className="mt-2" loading={busy} onClick={addServing} icon={<Plus size={13} />}>{editDetail ? 'Add serving' : 'Save food first to add servings'}</Button>
              </div>
            </div>
            <div className="flex flex-wrap gap-4">
              <label className="flex items-center gap-2 text-[12.5px] font-semibold text-slate-700"><input type="checkbox" checked={!!edit.is_verified} onChange={(e) => setEdit({ ...edit, is_verified: e.target.checked })} /> Verified against source</label>
              <label className="flex items-center gap-2 text-[12.5px] font-semibold text-slate-700"><input type="checkbox" checked={!!edit.is_active} onChange={(e) => setEdit({ ...edit, is_active: e.target.checked })} /> Published (visible to all users)</label>
            </div>
          </div>
        </Modal>
      )}

      {catOpen && (
        <Modal open onClose={() => setCatOpen(false)} size="lg" title="Food categories" subtitle="Admins can add, hide or remove categories. Active categories appear in the food library."
          footer={<><Button variant="outline" onClick={() => setCatOpen(false)}>Close</Button></>}>
          <div className="space-y-4">
            <ul className="divide-y divide-slate-100 rounded-2xl border border-slate-200">
              {categories.map((c) => (
                <li key={c.id} className="flex items-center justify-between gap-3 px-3.5 py-2.5">
                  <div className="flex min-w-0 items-center gap-2.5">
                    <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-slate-100 text-[16px]">{c.icon || '🥗'}</span>
                    <div className="min-w-0"><p className="truncate text-[13px] font-bold text-slate-800">{c.name}</p><p className="truncate text-[11px] text-slate-400">{c.slug} · {c.food_count} foods</p></div>
                  </div>
                  <div className="flex shrink-0 items-center gap-1.5">
                    <button type="button" onClick={() => toggleCategory(c)}>{c.is_active ? <Badge tone="green">Active</Badge> : <Badge tone="slate">Hidden</Badge>}</button>
                    <button type="button" onClick={() => delCategory(c)} className="rounded-lg p-1.5 text-slate-400 hover:bg-red-50 hover:text-red-600" aria-label={`Delete ${c.name}`}><Trash2 size={13} /></button>
                  </div>
                </li>
              ))}
            </ul>
            <div className="rounded-2xl border border-slate-200 p-4">
              <p className="mb-2.5 text-[13px] font-bold text-slate-800">Add a new category</p>
              <div className="grid gap-3 sm:grid-cols-[1fr_90px_110px]">
                <Field label="Name" required><Input value={newCat.name} onChange={(e) => setNewCat({ ...newCat, name: e.target.value })} placeholder="e.g. Fermented Foods" /></Field>
                <Field label="Icon"><Input value={newCat.icon} onChange={(e) => setNewCat({ ...newCat, icon: e.target.value })} /></Field>
                <Field label="Order"><Input type="number" value={newCat.display_order} onChange={(e) => setNewCat({ ...newCat, display_order: e.target.value })} /></Field>
              </div>
              <Field label="Description" className="mt-3"><Input value={newCat.description} onChange={(e) => setNewCat({ ...newCat, description: e.target.value })} /></Field>
              <Button variant="primary" className="mt-3" loading={busy} onClick={saveCategory} icon={<Plus size={14} />}>Add category</Button>
            </div>
          </div>
        </Modal>
      )}

      {importOpen && (
        <Modal open onClose={() => setImportOpen(false)} size="lg" title="Import food records" subtitle="CSV or JSON. Existing slugs are updated; new slugs are created. Duplicate names are blocked by slug."
          footer={<><Button variant="outline" onClick={() => setImportOpen(false)}>Close</Button><Button variant="primary" loading={busy} onClick={runImport} icon={<Upload size={14} />}>Run import</Button></>}>
          <div className="space-y-3">
            <div className="flex gap-2">
              {(['csv', 'json'] as const).map((f) => (
                <button key={f} type="button" onClick={() => setImportFormat(f)} className={cx('rounded-lg px-3 py-1.5 text-[12px] font-bold uppercase', importFormat === f ? 'bg-[#0B1220] text-white' : 'bg-slate-100 text-slate-600')}>{f}</button>
              ))}
              <label className="ml-auto inline-flex cursor-pointer items-center gap-1.5 rounded-lg border border-slate-200 px-3 py-1.5 text-[12px] font-semibold text-slate-600 hover:bg-slate-50">
                <Upload size={13} /> Choose file
                <input type="file" accept={importFormat === 'csv' ? '.csv,text/csv' : '.json,application/json'} className="hidden" onChange={async (e) => { const f = e.target.files?.[0]; if (f) setImportText(await f.text()); }} />
              </label>
            </div>
            <Textarea rows={9} value={importText} onChange={(e) => setImportText(e.target.value)} placeholder={importFormat === 'csv' ? 'name,category,calories,protein,carbohydrates,total_fat\nPoha,indian-foods,130,3,25,3' : '[{"name":"Poha","category_slug":"indian-foods","calories":130,"protein":3}]'} className="font-mono text-[11.5px]" />
            <p className="text-[11.5px] text-slate-500">{importFormat === 'csv' ? 'Required columns: name and category (category slug). Optional columns use the same field names as the food record: slug, description, dietary_type, per_unit, calories, protein, carbohydrates, dietary_fiber, total_fat and so on.' : 'Send an array of food objects. Required: name and category_slug. Optional: slug, all nutrient fields, serving_sizes.'}</p>
            {importResult && (
              <div className="rounded-xl border border-slate-200 bg-slate-50 p-3 text-[12px]">
                <p className="font-bold text-slate-800">Created {importResult.created} · Updated {importResult.updated} · Failed {(importResult.failed || []).length}</p>
                {(importResult.failed || []).length > 0 && <ul className="mt-1.5 list-disc space-y-1 pl-4 text-red-600">{(importResult.failed || []).map((f: string, i: number) => <li key={i}>{f}</li>)}</ul>}
              </div>
            )}
          </div>
        </Modal>
      )}
    </div>
  );
}
