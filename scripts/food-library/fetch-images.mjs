// Finds a real, correctly-matched food photo on Wikimedia Commons for every
// food record, downloads an optimised 960 px version, uploads it to Cloudinary
// (falls back to web/public/foods), and stores licence + attribution metadata.
// Run: node scripts/food-library/fetch-images.mjs
import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import { execSync } from 'node:child_process';

const ROOT = path.resolve(import.meta.dirname, '..', '..');
const DATA = path.join(ROOT, 'api', 'internal', 'foodlib', 'food_library.json');
const CACHE = path.join(ROOT, 'scripts', 'food-library', '.image-cache.json');
const LOCAL_DIR = path.join(ROOT, 'web', 'public', 'foods');
const UA = 'JourneyFitDailyFoodLibrary/1.0 (https://journeyfitdaily.com; seed-data-build@journeyfitdaily.com)';
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

let env = { ...process.env };
if (!env.CLOUDINARY_API_SECRET) {
  try {
    const svc = JSON.parse(execSync('nf get service --service journeyfit-api -o json', { encoding: 'utf8', timeout: 60000 }));
    env = { ...env, ...(svc.runtimeEnvironment || {}) };
  } catch (e) { console.error('Could not read Cloudinary env:', e.message); }
}
const CLOUD = env.CLOUDINARY_CLOUD_NAME, KEY = env.CLOUDINARY_API_KEY, SECRET = env.CLOUDINARY_API_SECRET;

const QUERY = {
  'Apple': 'apple fruit', 'Banana': 'banana fruit', 'Orange': 'orange fruit', 'Mango': 'mango fruit',
  'Papaya': 'papaya fruit', 'Guava': 'guava', 'Jackfruit': 'jackfruit', 'Orange': 'orange citrus', 'Sapota': 'sapodilla', 'Barley': 'barley', 'Red Rice': 'red rice grain', 'Sorghum': 'sorghum', 'Oats Bowl': 'oatmeal', 'Vegetable Salad': 'salad vegetables', 'Sambar': 'sambar curry', 'Amla Juice': 'amla drink', 'Buffalo Milk': 'milk glass', 'Buttermilk': 'buttermilk', 'Ghee': 'ghee', 'Greek Yogurt': 'greek yogurt', 'Soy Milk': 'soymilk', 'Raisins': 'raisins', 'Walnuts': 'walnut', 'Mustard Oil': 'mustard oil', 'Pomegranate': 'pomegranate fruit', 'Watermelon': 'watermelon fruit',
  'Muskmelon': 'muskmelon fruit', 'Pineapple': 'pineapple fruit', 'Grapes': 'grapes fruit', 'Kiwi': 'kiwi fruit',
  'Strawberry': 'strawberry fruit', 'Blueberry': 'blueberries fruit', 'Avocado': 'avocado fruit', 'Dragon Fruit': 'dragon fruit pitaya',
  'Jackfruit': 'jackfruit fruit', 'Sapota': 'sapodilla fruit', 'Custard Apple': 'custard apple fruit', 'Coconut (fresh)': 'coconut fruit',
  'Sweet Lime': 'sweet lime mosambi', 'Pear': 'pear fruit', 'Peach': 'peach fruit', 'Dates (dried)': 'dates fruit',
  'Spinach': 'spinach leaves', 'Broccoli': 'broccoli vegetable', 'Carrot': 'carrot vegetable', 'Beetroot': 'beetroot vegetable',
  'Tomato': 'tomato vegetable', 'Cucumber': 'cucumber vegetable', 'Cauliflower': 'cauliflower vegetable', 'Cabbage': 'cabbage vegetable',
  'Beans': 'green beans vegetable', 'Green Peas': 'green peas vegetable', 'Sweet Potato': 'sweet potato', 'Potato': 'potato vegetable',
  'Onion': 'onion vegetable', 'Garlic': 'garlic vegetable', 'Pumpkin': 'pumpkin vegetable', 'Bitter Gourd': 'bitter gourd',
  'Bottle Gourd': 'bottle gourd', 'Drumstick': 'moringa drumstick', 'Ladies Finger': 'okra vegetable', 'Mushroom': 'mushroom food',
  'Capsicum': 'bell pepper vegetable', 'Radish': 'radish vegetable', 'Brinjal': 'eggplant vegetable',
  'Cow Milk': 'glass of milk', 'Buffalo Milk': 'milk glass', 'Toned Milk': 'milk glass', 'Double Toned Milk': 'milk glass',
  'Skimmed Milk': 'milk glass', 'Full Cream Milk': 'milk glass', 'Goat Milk': 'goat milk', 'A2 Milk': 'milk bottle',
  'Curd': 'yogurt bowl', 'Greek Yogurt': 'greek yogurt bowl', 'Plain Yogurt': 'yogurt bowl', 'Buttermilk': 'buttermilk glass',
  'Paneer': 'paneer cubes', 'Low-Fat Paneer': 'paneer', 'Cheese': 'cheddar cheese', 'Butter': 'butter food',
  'Ghee': 'ghee', 'Whey': 'whey', 'Milk Powder': 'milk powder', 'Soy Milk': 'soy milk', 'Almond Milk': 'almond milk', 'Oat Milk': 'oat milk',
  'Orange Juice (fresh)': 'orange juice', 'Orange Juice (packaged, no added sugar)': 'orange juice bottle', 'Orange Juice (with added sugar)': 'orange juice glass',
  'Apple Juice (fresh)': 'apple juice', 'Watermelon Juice (fresh)': 'watermelon juice', 'Pomegranate Juice (fresh)': 'pomegranate juice',
  'Mosambi Juice (fresh)': 'mosambi juice', 'Carrot Juice (fresh)': 'carrot juice', 'Beetroot Juice (fresh)': 'beetroot juice',
  'Pineapple Juice (fresh)': 'pineapple juice', 'Sugarcane Juice': 'sugarcane juice', 'Grape Juice (fresh)': 'grape juice',
  'Amla Juice': 'amla juice', 'Lemon Juice (fresh)': 'lemon juice', 'Tender Coconut Water': 'coconut water', 'Mixed Fruit Juice (fresh)': 'mixed fruit juice',
  'Banana Smoothie': 'banana smoothie', 'Mango Smoothie': 'mango smoothie', 'Strawberry Smoothie': 'strawberry smoothie', 'Protein Smoothie': 'smoothie glass',
  'Green Smoothie': 'green smoothie', 'Oats Smoothie': 'smoothie glass', 'Peanut Butter Smoothie': 'peanut butter smoothie', 'Milkshake': 'milkshake',
  'Ragi Malt': 'ragi malt', 'Sattu Drink': 'sattu drink', 'Herbal Drink': 'herbal tea',
  'Almonds': 'almonds nuts', 'Cashews': 'cashew nuts', 'Walnuts': 'walnuts nuts', 'Pistachios': 'pistachios nuts', 'Peanuts': 'peanuts nuts',
  'Brazil Nuts': 'brazil nuts', 'Hazelnuts': 'hazelnuts', 'Raisins': 'raisins', 'Chia Seeds': 'chia seeds', 'Flax Seeds': 'flax seeds',
  'Pumpkin Seeds': 'pumpkin seeds', 'Sunflower Seeds': 'sunflower seeds', 'Sesame Seeds': 'sesame seeds', 'Watermelon Seeds': 'watermelon seeds',
  'Whole Egg': 'chicken eggs', 'Egg White': 'egg white', 'Chicken Breast': 'chicken breast', 'Chicken': 'chicken meat raw',
  'Fish (Rohu)': 'rohu fish', 'Tuna': 'tuna fish', 'Salmon': 'salmon fillet', 'Prawns': 'prawns', 'Soybeans': 'soybeans',
  'Tofu': 'tofu', 'Tempeh': 'tempeh', 'Chickpeas': 'chickpeas', 'Green Gram': 'mung beans', 'Black Gram': 'urad dal', 'Green Gram': 'moong dal', 'Soybeans': 'soybean', 'Tuna': 'tuna', 'Beetroot': 'beetroot', 'Bitter Gourd': 'bitter melon', 'Capsicum': 'capsicum', 'Green Peas': 'peas', 'Ladies Finger': 'okra', 'Mushroom': 'mushroom',
  'Kidney Beans': 'kidney beans', 'Lentils': 'lentils', 'Soya Chunks': 'soya chunks',
  'White Rice': 'white rice grains', 'Brown Rice': 'brown rice', 'Red Rice': 'red rice', 'Oats': 'rolled oats', 'Wheat': 'wheat grains',
  'Ragi': 'finger millet', 'Foxtail Millet': 'foxtail millet', 'Little Millet': 'little millet', 'Kodo Millet': 'kodo millet',
  'Barnyard Millet': 'barnyard millet', 'Pearl Millet': 'pearl millet bajra', 'Sorghum': 'sorghum jowar', 'Quinoa': 'quinoa',
  'Barley': 'barley grains', 'Corn': 'sweet corn', 'Whole Wheat Flour': 'whole wheat flour',
  'Idli': 'idli', 'Dosa': 'dosa', 'Ragi Dosa': 'ragi dosa', 'Masala Dosa': 'masala dosa', 'Pongal': 'ven pongal', 'Ven Pongal': 'ven pongal',
  'Upma': 'upma', 'Chapati': 'chapati roti', 'Parotta': 'parotta', 'Sambar': 'sambar', 'Rasam': 'rasam', 'Curd Rice': 'curd rice',
  'Lemon Rice': 'lemon rice', 'Tomato Rice': 'tomato rice', 'Vegetable Biryani': 'vegetable biryani', 'Chicken Biryani': 'chicken biryani',
  'Vegetable Kichadi': 'khichdi', 'Dal': 'dal lentil curry', 'Chole': 'chole chickpea curry', 'Sundal': 'sundal', 'Puttu': 'puttu',
  'Appam': 'appam', 'Adai': 'adai', 'Paniyaram': 'paniyaram',
  'Roasted Chickpeas': 'roasted chickpeas', 'Sprouts': 'bean sprouts', 'Peanut Sundal': 'peanut sundal', 'Vegetable Salad': 'vegetable salad',
  'Fruit Salad': 'fruit salad', 'Roasted Makhana': 'makhana fox nuts', 'Boiled Eggs': 'boiled eggs', 'Greek Yogurt Bowl': 'yogurt bowl',
  'Oats Bowl': 'oatmeal bowl', 'Olive Oil': 'olive oil', 'Coconut Oil': 'coconut oil', 'Groundnut Oil': 'peanut oil', 'Sunflower Oil': 'sunflower oil',
  'Sesame Oil': 'sesame oil', 'Mustard Oil': 'mustard oil', 'Rice Bran Oil': 'rice bran oil',
  'Dark Chocolate': 'dark chocolate', 'Honey': 'honey jar', 'Jaggery': 'jaggery', 'Sugar': 'sugar bowl', 'Peanut Butter': 'peanut butter',
  'Jam': 'fruit jam', 'Tomato Sauce': 'tomato ketchup', 'Packaged Cereals': 'corn flakes', 'Breakfast Products (Muesli)': 'muesli', 'Jam': 'jam jar', 'Packaged Cereals': 'breakfast cereal',
  'Protein Powders': 'whey protein powder', 'Soy Protein Isolate': 'soy protein powder',
};
const STOP = new Set(['fresh', 'dried', 'cooked', 'raw', 'boiled', 'whole', 'powder', 'powders', 'products', 'product', 'the', 'of', 'and', 'with', 'in', 'a', 'glass', 'bowl', 'cup', 'bottle', 'plate', 'dish', 'fruit', 'vegetable', 'food']);
const BAD = /(cake|cupcake|cookie|pizza|burger|ice cream|smoothie bowl|logo|poster|drawing|illustration|cartoon|chart|diagram|label|map|coat of arms|flag|stamp)/i;

function keyTokens(name) {
  return name.toLowerCase().replace(/\([^)]*\)/g, ' ').split(/[^a-z]+/).filter((w) => w.length > 2 && !STOP.has(w)).map((w) => (w.length > 3 && w.endsWith('s') ? w.slice(0, -1) : w));
}
function hash(s) { let h = 0; for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) >>> 0; return h; }

async function getJson(url) {
  for (let attempt = 0; attempt < 4; attempt++) {
    try {
      const r = await fetch(url, { headers: { 'User-Agent': UA, Accept: 'application/json' } });
      if (r.status === 429 || r.status === 503) { await sleep(5000 * (attempt + 1)); continue; }
      if (!r.ok) throw new Error(`status ${r.status}`);
      return await r.json();
    } catch (e) {
      if (attempt === 3) throw e;
      await sleep(2500 * (attempt + 1));
    }
  }
  throw new Error('request failed');
}
function stripHtml(s) { return (s || '').replace(/<[^>]+>/g, '').replace(/\s+/g, ' ').trim(); }

function scoreTitle(title, food, tokens) {
  const t = title.replace(/^File:/i, '').toLowerCase().replace(/[_\-]+/g, ' ');
  if (BAD.test(t)) return -1;
  const main = tokens[0] || food.name.toLowerCase();
  let score = 0;
  for (const tok of tokens) if (t.includes(tok)) score += 2;
  if (t.includes(main)) score += 3;
  if (t.split(/\s+/).length <= 5) score += 1;
  if (/\.(jpe?g|png|webp)$/i.test(t)) score += 1;
  return score;
}

async function searchCommons(food) {
  const tokens = keyTokens(food.name);
  const main = tokens[0] || food.name.toLowerCase();
  const queries = [QUERY[food.name] || `${food.name.replace(/\([^)]*\)/g, '').trim()} food`, main, food.name.replace(/\([^)]*\)/g, '').trim()];
  const candidates = [];
  const seen = new Set();
  for (const q of queries) {
    const u = `https://commons.wikimedia.org/w/api.php?action=query&format=json&generator=search&gsrnamespace=6&gsrsearch=${encodeURIComponent(q)}&gsrlimit=12&prop=imageinfo&iiprop=url%7Cextmetadata&iiurlwidth=960`;
    let j;
    try { j = await getJson(u); } catch (e) { console.log('search err', food.name, e.message); await sleep(800); continue; }
    for (const p of Object.values(j.query?.pages || {})) {
      const title = p.title || '';
      if (seen.has(title)) continue;
      seen.add(title);
      const info = p.imageinfo?.[0];
      if (!info || !info.thumburl) continue;
      if (!/\.(jpe?g|png|webp)$/i.test(title)) continue;
      const score = scoreTitle(title, food, tokens);
      if (score < 2) continue;
      candidates.push({ title, score, thumburl: info.thumburl, descriptionurl: info.descriptionurl, extmetadata: info.extmetadata || {} });
    }
    await sleep(600);
    if (candidates.length >= 4) break;
  }
  candidates.sort((a, b) => b.score - a.score);
  if (!candidates.length) return null;
  const top = candidates.slice(0, 3);
  return top[hash(food.slug) % top.length];
}

async function download(url) {
  for (let attempt = 0; attempt < 3; attempt++) {
    try {
      const r = await fetch(url, { headers: { 'User-Agent': UA, Accept: 'image/*' } });
      if (r.status === 429) { await sleep(4000 * (attempt + 1)); continue; }
      if (!r.ok) throw new Error(`status ${r.status}`);
      const buf = Buffer.from(await r.arrayBuffer());
      if (buf.length < 2000) throw new Error('image too small');
      return buf;
    } catch (e) {
      if (attempt === 2) throw e;
      await sleep(2000 * (attempt + 1));
    }
  }
  throw new Error('download failed');
}

async function uploadToCloudinary(buf, slug) {
  if (!CLOUD || !KEY || !SECRET) throw new Error('cloudinary not configured');
  const ts = Math.floor(Date.now() / 1000).toString();
  const folder = 'journeyfitdaily/foods';
  const params = `folder=${folder}&overwrite=true&public_id=${slug}&timestamp=${ts}`;
  const signature = crypto.createHash('sha1').update(params + SECRET).digest('hex');
  const form = new FormData();
  form.append('api_key', KEY);
  form.append('timestamp', ts);
  form.append('folder', folder);
  form.append('overwrite', 'true');
  form.append('public_id', slug);
  form.append('signature', signature);
  form.append('file', new Blob([buf], { type: 'image/jpeg' }), `${slug}.jpg`);
  const r = await fetch(`https://api.cloudinary.com/v1_1/${CLOUD}/image/upload`, { method: 'POST', body: form });
  const j = await r.json();
  if (!r.ok || !j.secure_url) throw new Error(`cloudinary ${r.status}: ${JSON.stringify(j).slice(0, 160)}`);
  return j.secure_url.replace('/upload/', '/upload/f_auto,q_auto,w_900/');
}

const data = JSON.parse(fs.readFileSync(DATA, 'utf8'));
const cache = fs.existsSync(CACHE) ? JSON.parse(fs.readFileSync(CACHE, 'utf8')) : {};
// drop old failures so they are retried
for (const k of Object.keys(cache)) if (cache[k]?.bad) delete cache[k];
fs.mkdirSync(LOCAL_DIR, { recursive: true });
let ok = 0, fail = [];
for (let idx = 0; idx < data.foods.length; idx++) {
  const food = data.foods[idx];
  if (cache[food.slug]?.image_url && !cache[food.slug].image_url.includes('upload.wikimedia.org')) { ok++; continue; }
  let chosen;
  try { chosen = await searchCommons(food); } catch (e) { chosen = null; }
  if (!chosen) { console.log(`NO IMAGE ${food.slug}`); fail.push(food.name); cache[food.slug] = { bad: true }; await sleep(500); continue; }
  let url;
  try {
    const buf = await download(chosen.thumburl);
    try {
      url = await uploadToCloudinary(buf, food.slug);
    } catch (ce) {
      console.log(`cloudinary fallback for ${food.slug}: ${ce.message}`);
      const ext = chosen.thumburl.match(/\.(jpe?g|png|webp)/i)?.[0]?.toLowerCase() || '.jpg';
      fs.writeFileSync(path.join(LOCAL_DIR, food.slug + ext), buf);
      url = `/foods/${food.slug}${ext}`;
      await sleep(150);
    }
    const m = chosen.extmetadata || {};
    const meta = {
      image_url: url,
      image_source: `Wikimedia Commons: ${chosen.title}`,
      image_attribution: stripHtml(m.Artist?.value) || 'Wikimedia Commons contributors',
      image_license: stripHtml(m.LicenseShortName?.value) || 'See Wikimedia Commons file page',
      image_source_url: chosen.descriptionurl || '',
    };
    Object.assign(food, meta);
    cache[food.slug] = meta;
    ok++;
    if (ok % 10 === 0) {
      console.log(`OK ${ok} ${food.slug}`);
      fs.writeFileSync(CACHE, JSON.stringify(cache, null, 2));
    }
  } catch (e) {
    console.log(`FAIL ${food.slug}: ${e.message}`);
    fail.push(food.name);
    cache[food.slug] = { bad: true };
  }
  await sleep(450);
}
data.foods = data.foods.map((f) => (cache[f.slug] && !cache[f.slug].bad ? { ...f, ...cache[f.slug] } : f));
fs.writeFileSync(CACHE, JSON.stringify(cache, null, 2));
fs.writeFileSync(DATA, JSON.stringify(data, null, 2));
const withImg = data.foods.filter((f) => f.image_url).length;
console.log(`DONE images ${withImg}/${data.foods.length}; failed(${fail.length}): ${fail.slice(0, 40).join(', ')}`);
