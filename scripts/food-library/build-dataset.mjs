// Builds api/internal/foodlib/food_library.json
// Nutrition values are compiled per 100 g (or 100 ml) from USDA FoodData Central
// and ICMR-NIN Indian Food Composition Tables (IFCT 2017) reference values.
// Images + licence metadata come from Wikimedia Commons (via Wikipedia page images).
import fs from 'node:fs';
import path from 'node:path';

const ROOT = path.resolve(import.meta.dirname, '..', '..');
const OUT = path.join(ROOT, 'api', 'internal', 'foodlib', 'food_library.json');

const categories = [
  { name: 'Fruits', slug: 'fruits', icon: '🍎', description: 'Fresh whole fruits. Values are for the edible portion per 100 g.' },
  { name: 'Vegetables', slug: 'vegetables', icon: '🥦', description: 'Fresh vegetables, raw unless the preparation state says cooked.' },
  { name: 'Milk & Dairy Products', slug: 'milk-dairy', icon: '🥛', description: 'Dairy milk, curd, paneer and plant-based milk alternatives. Plant-based drinks are marked vegan.' },
  { name: 'Fresh Juices', slug: 'juices', icon: '🧃', description: 'Freshly squeezed and packaged juices per 100 ml. Whole fruit and juice are separate records.' },
  { name: 'Smoothies & Healthy Drinks', slug: 'smoothies-drinks', icon: '🥤', description: 'Blended drinks and traditional Indian health drinks per 100 ml.' },
  { name: 'Nuts & Seeds', slug: 'nuts-seeds', icon: '🥜', description: 'Nuts, seeds and dried fruit per 100 g.' },
  { name: 'Protein-Rich Foods', slug: 'protein-foods', icon: '🍗', description: 'Eggs, meat, fish, legumes, soy and tofu per 100 g.' },
  { name: 'Grains & Millets', slug: 'grains-millets', icon: '🌾', description: 'Cereals, millets and flours. Raw values unless marked cooked.' },
  { name: 'Indian & South Indian Foods', slug: 'indian-foods', icon: '🍛', description: 'Common Indian dishes per 100 g prepared dish. Recipes and oil use vary, so these are marked for review.' },
  { name: 'Healthy Snacks', slug: 'healthy-snacks', icon: '🥗', description: 'Light snacks, salads and bowls per 100 g.' },
  { name: 'Oils & Fats', slug: 'oils-fats', icon: '🫒', description: 'Cooking oils and fats per 100 g.' },
  { name: 'Other Food Products', slug: 'other-products', icon: '🍫', description: 'Sweeteners, spreads, sauces, packaged foods and supplements per 100 g.' },
];

// m = milk/dairy, v = vegetable, f = fruit, p = protein, g = grain, i = indian, s = snack, o = oil/fat, x = other
// Compact nutrition object: k=calories, pr=protein, cb=carbs, fb=fibre, su=sugar, as=added sugar, ft=fat, sf=sat fat,
// mf=mono, pf=poly, ch=cholesterol(mg), na=sodium(mg), ka=potassium(mg), ca=calcium(mg), fe=iron(mg), mg=magnesium(mg),
// va=vit A (ug RAE), b1/b2/b6/b12 (mg), vc=vit C (mg), vd/vе=vit D/E (ug), vk=vit K (ug)
const L = 'liquid';
const USDA = 'USDA FoodData Central';
const USDA_REF = 'https://fdc.nal.usda.gov/';
const IFCT = 'ICMR-NIN Indian Food Composition Tables (IFCT 2017)';
const IFCT_REF = 'https://www.nin.res.in/';
const EST = 'Recipe-based estimate - pending admin verification';
const EST_REF = 'https://www.fssai.gov.in/';

const d = [];
const add = (category, g, items) => items.forEach((x) => d.push({ category, g, ...x }));

/* A. FRUITS */
add('fruits', 'vegan', [
  { n: 'Apple', w: 'Apple', sci: 'Malus domestica', st: 'raw', pop: 96, k: 52, pr: 0.3, cb: 13.8, fb: 2.4, su: 10.4, ft: 0.2, sf: 0, na: 1, ka: 107, ca: 6, fe: 0.1, mg: 5, va: 3, vc: 4.6 },
  { n: 'Banana', w: 'Banana', sci: 'Musa paradisiaca', st: 'raw', pop: 99, k: 89, pr: 1.1, cb: 22.8, fb: 2.6, su: 12.2, ft: 0.3, sf: 0.1, na: 1, ka: 358, ca: 5, fe: 0.3, mg: 27, va: 3, vc: 8.7, b6: 0.37, sv: [['1 medium', 118], ['1 small', 101], ['1 cup sliced', 150]] },
  { n: 'Orange', w: 'Orange (fruit)', sci: 'Citrus sinensis', st: 'raw', pop: 93, k: 47, pr: 0.9, cb: 11.8, fb: 2.4, su: 9.4, ft: 0.1, sf: 0, na: 0, ka: 181, ca: 40, fe: 0.1, mg: 10, va: 11, vc: 53.2, b1: 0.09, sv: [['1 medium', 140], ['1 cup sections', 180]] },
  { n: 'Mango', w: 'Mango', sci: 'Mangifera indica', st: 'raw', pop: 94, k: 60, pr: 0.8, cb: 15, fb: 1.6, su: 13.7, ft: 0.4, sf: 0.1, na: 1, ka: 168, ca: 11, fe: 0.2, mg: 10, va: 54, vc: 36.4, sv: [['1 cup sliced', 165]] },
  { n: 'Papaya', w: 'Papaya', sci: 'Carica papaya', st: 'raw', pop: 82, k: 43, pr: 0.5, cb: 10.8, fb: 1.7, su: 7.8, ft: 0.3, sf: 0.1, na: 8, ka: 182, ca: 20, fe: 0.3, mg: 21, va: 47, vc: 60.9, sv: [['1 cup cubes', 145]] },
  { n: 'Guava', w: 'Guava', sci: 'Psidium guajava', st: 'raw', pop: 80, k: 68, pr: 2.6, cb: 14.3, fb: 5.4, su: 8.9, ft: 1, sf: 0.3, na: 2, ka: 417, ca: 18, fe: 0.3, mg: 22, va: 31, vc: 228, sv: [['1 medium', 55]] },
  { n: 'Pomegranate', w: 'Pomegranate', sci: 'Punica granatum', st: 'raw', pop: 83, k: 83, pr: 1.7, cb: 18.7, fb: 4, su: 13.7, ft: 1.2, sf: 0.1, na: 3, ka: 236, ca: 10, fe: 0.3, mg: 12, va: 0, vc: 10.2 },
  { n: 'Watermelon', w: 'Watermelon', sci: 'Citrullus lanatus', st: 'raw', pop: 88, k: 30, pr: 0.6, cb: 7.6, fb: 0.4, su: 6.2, ft: 0.2, sf: 0, na: 1, ka: 112, ca: 7, fe: 0.2, mg: 10, va: 28, vc: 8.1, sv: [['1 cup diced', 152]] },
  { n: 'Muskmelon', w: 'Cantaloupe', sci: 'Cucumis melo', st: 'raw', pop: 72, k: 34, pr: 0.8, cb: 8.2, fb: 0.9, su: 7.9, ft: 0.2, sf: 0.1, na: 16, ka: 267, ca: 9, fe: 0.2, mg: 12, va: 169, vc: 36.7 },
  { n: 'Pineapple', w: 'Pineapple', sci: 'Ananas comosus', st: 'raw', pop: 85, k: 50, pr: 0.5, cb: 13.1, fb: 1.4, su: 9.9, ft: 0.1, sf: 0, na: 1, ka: 109, ca: 13, fe: 0.3, mg: 12, va: 3, vc: 47.8, sv: [['1 cup chunks', 165]] },
  { n: 'Grapes', w: 'Grape', sci: 'Vitis vinifera', st: 'raw', pop: 86, k: 69, pr: 0.7, cb: 18.1, fb: 0.9, su: 15.5, ft: 0.2, sf: 0.1, na: 2, ka: 191, ca: 10, fe: 0.4, mg: 7, va: 3, vc: 3.2, sv: [['1 cup', 151]] },
  { n: 'Kiwi', w: 'Kiwifruit', sci: 'Actinidia deliciosa', st: 'peeled', pop: 70, k: 61, pr: 1.1, cb: 14.7, fb: 3, su: 9, ft: 0.5, sf: 0.1, na: 3, ka: 312, ca: 34, fe: 0.3, mg: 17, va: 4, vc: 92.7, sv: [['1 medium', 69]] },
  { n: 'Strawberry', w: 'Strawberry', sci: 'Fragaria ananassa', st: 'raw', pop: 76, k: 32, pr: 0.7, cb: 7.7, fb: 2, su: 4.9, ft: 0.3, sf: 0, na: 1, ka: 153, ca: 16, fe: 0.4, mg: 13, va: 1, vc: 58.8 },
  { n: 'Blueberry', w: 'Blueberry', sci: 'Vaccinium sect. Cyanococcus', st: 'raw', pop: 68, k: 57, pr: 0.7, cb: 14.5, fb: 2.4, su: 10, ft: 0.3, sf: 0, na: 1, ka: 77, ca: 6, fe: 0.3, mg: 6, va: 3, vc: 9.7 },
  { n: 'Avocado', w: 'Avocado', sci: 'Persea americana', st: 'raw', pop: 79, k: 160, pr: 2, cb: 8.5, fb: 6.7, su: 0.7, ft: 14.7, sf: 2.1, mf: 9.8, pf: 1.8, na: 7, ka: 485, ca: 12, fe: 0.6, mg: 29, va: 7, vc: 10, ve: 2.1, vk: 21, sv: [['1/2 medium', 100]] },
  { n: 'Dragon Fruit', w: 'Pitaya', sci: 'Selenicereus undatus', st: 'peeled', pop: 62, k: 60, pr: 1.2, cb: 13, fb: 3, su: 8, ft: 0.4, sf: 0.1, na: 0, ka: 268, ca: 9, fe: 0.7, mg: 30, va: 0, vc: 3 },
  { n: 'Jackfruit', w: 'Jackfruit', sci: 'Artocarpus heterophyllus', st: 'raw', pop: 59, k: 95, pr: 1.7, cb: 23.2, fb: 1.5, su: 19.1, ft: 0.6, sf: 0.2, na: 2, ka: 448, ca: 24, fe: 0.2, mg: 29, va: 5, vc: 13.7 },
  { n: 'Sapota', w: 'Sapodilla', sci: 'Manilkara zapota', st: 'raw', pop: 64, k: 83, pr: 0.4, cb: 20, fb: 5.3, su: 15, ft: 1.1, sf: 0.2, na: 12, ka: 193, ca: 21, fe: 0.8, mg: 12, va: 3, vc: 14.7 },
  { n: 'Custard Apple', w: 'Annona squamosa', sci: 'Annona squamosa', st: 'raw', pop: 58, k: 94, pr: 2.1, cb: 23.6, fb: 4.4, su: 17, ft: 0.3, sf: 0.1, na: 9, ka: 382, ca: 24, fe: 0.7, mg: 21, va: 0, vc: 19.2 },
  { n: 'Coconut (fresh)', w: 'Coconut', sci: 'Cocos nucifera', st: 'raw', pop: 75, k: 354, pr: 3.3, cb: 15.2, fb: 9, su: 6.2, ft: 33.5, sf: 29.7, na: 20, ka: 356, ca: 14, fe: 2.4, mg: 32, va: 0, vc: 3.3, ve: 0.2 },
  { n: 'Sweet Lime', w: 'Mosambi', sci: 'Citrus limetta', st: 'raw', pop: 61, k: 43, pr: 0.8, cb: 9.3, fb: 0.5, su: 8, ft: 0.2, sf: 0, na: 2, ka: 177, ca: 14, fe: 0.1, mg: 8, va: 0, vc: 36.5 },
  { n: 'Pear', w: 'Pear', sci: 'Pyrus communis', st: 'raw', pop: 66, k: 57, pr: 0.4, cb: 15.2, fb: 3.1, su: 9.8, ft: 0.1, sf: 0, na: 1, ka: 116, ca: 9, fe: 0.2, mg: 7, va: 1, vc: 4.3 },
  { n: 'Peach', w: 'Peach', sci: 'Prunus persica', st: 'raw', pop: 63, k: 39, pr: 0.9, cb: 9.5, fb: 1.5, su: 8.4, ft: 0.3, sf: 0, na: 0, ka: 190, ca: 6, fe: 0.3, mg: 9, va: 16, vc: 6.6 },
  { n: 'Dates (dried)', w: 'Date palm', w2: 'Date palm fruit', sci: 'Phoenix dactylifera', st: 'dried', pop: 74, k: 282, pr: 2.5, cb: 75, fb: 8, su: 63, ft: 0.4, sf: 0, na: 2, ka: 656, ca: 39, fe: 1, mg: 54, va: 0, vc: 0.4, sv: [['1 date', 8]] },
]);

/* B. VEGETABLES */
add('vegetables', 'vegan', [
  { n: 'Spinach', w: 'Spinach', sci: 'Spinacia oleracea', st: 'raw', pop: 90, k: 23, pr: 2.9, cb: 3.6, fb: 2.2, su: 0.4, ft: 0.4, sf: 0.1, na: 79, ka: 558, ca: 99, fe: 2.7, mg: 79, va: 469, vc: 28.1, ve: 2, vk: 483 },
  { n: 'Broccoli', w: 'Broccoli', sci: 'Brassica oleracea var. italica', st: 'raw', pop: 84, k: 34, pr: 2.8, cb: 6.6, fb: 2.6, su: 1.7, ft: 0.4, sf: 0.1, na: 33, ka: 316, ca: 47, fe: 0.7, mg: 21, va: 31, vc: 89.2, vk: 101.6 },
  { n: 'Carrot', w: 'Carrot', sci: 'Daucus carota', st: 'raw', pop: 88, k: 41, pr: 0.9, cb: 9.6, fb: 2.8, su: 4.7, ft: 0.2, sf: 0, na: 69, ka: 320, ca: 33, fe: 0.3, mg: 12, va: 835, vc: 5.9, vk: 13.2 },
  { n: 'Beetroot', w: 'Beetroot', sci: 'Beta vulgaris', st: 'raw', pop: 81, k: 43, pr: 1.6, cb: 9.6, fb: 2.8, su: 6.8, ft: 0.2, sf: 0, na: 78, ka: 325, ca: 16, fe: 0.8, mg: 23, va: 2, vc: 4.9 },
  { n: 'Tomato', w: 'Tomato', sci: 'Solanum lycopersicum', st: 'raw', pop: 95, k: 18, pr: 0.9, cb: 3.9, fb: 1.2, su: 2.6, ft: 0.2, sf: 0, na: 5, ka: 237, ca: 10, fe: 0.3, mg: 11, va: 42, vc: 13.7, sv: [['1 medium', 123]] },
  { n: 'Cucumber', w: 'Cucumber', sci: 'Cucumis sativus', st: 'raw', pop: 87, k: 15, pr: 0.7, cb: 3.6, fb: 0.5, su: 1.7, ft: 0.1, sf: 0, na: 2, ka: 147, ca: 16, fe: 0.3, mg: 13, va: 5, vc: 2.8, vk: 16.4 },
  { n: 'Cauliflower', w: 'Cauliflower', sci: 'Brassica oleracea var. botrytis', st: 'raw', pop: 73, k: 25, pr: 1.9, cb: 5, fb: 2, su: 1.9, ft: 0.3, sf: 0.1, na: 30, ka: 299, ca: 22, fe: 0.4, mg: 15, va: 0, vc: 48.2, vk: 15.5 },
  { n: 'Cabbage', w: 'Cabbage', sci: 'Brassica oleracea var. capitata', st: 'raw', pop: 71, k: 25, pr: 1.3, cb: 5.8, fb: 2.5, su: 3.2, ft: 0.1, sf: 0, na: 18, ka: 170, ca: 40, fe: 0.5, mg: 12, va: 5, vc: 36.6, vk: 76 },
  { n: 'Beans', w: 'Green bean', sci: 'Phaseolus vulgaris', st: 'raw', pop: 69, k: 31, pr: 1.8, cb: 6.9, fb: 2.7, su: 3.3, ft: 0.2, sf: 0.1, na: 6, ka: 211, ca: 37, fe: 1, mg: 25, va: 35, vc: 16.3, vk: 43 },
  { n: 'Green Peas', w: 'Pea', sci: 'Pisum sativum', st: 'cooked', pop: 77, k: 84, pr: 5.4, cb: 15.6, fb: 5.5, su: 5.9, ft: 0.2, sf: 0, na: 3, ka: 271, ca: 27, fe: 1.5, mg: 39, va: 43, vc: 14.2, vk: 25.9 },
  { n: 'Sweet Potato', w: 'Sweet potato', sci: 'Ipomoea batatas', st: 'cooked', pop: 83, k: 76, pr: 1.4, cb: 17.7, fb: 2.5, su: 5.7, ft: 0.1, sf: 0, na: 27, ka: 230, ca: 27, fe: 0.6, mg: 18, va: 787, vc: 13, ve: 0.7 },
  { n: 'Potato', w: 'Potato', sci: 'Solanum tuberosum', st: 'cooked', pop: 89, k: 87, pr: 1.9, cb: 20.1, fb: 1.8, su: 0.9, ft: 0.1, sf: 0, na: 4, ka: 379, ca: 5, fe: 0.3, mg: 22, va: 0, vc: 7.4, b6: 0.3, sv: [['1 medium', 173]] },
  { n: 'Onion', w: 'Onion', sci: 'Allium cepa', st: 'raw', pop: 91, k: 40, pr: 1.1, cb: 9.3, fb: 1.7, su: 4.2, ft: 0.1, sf: 0, na: 4, ka: 146, ca: 23, fe: 0.2, mg: 10, va: 0, vc: 7.4, sv: [['1 medium', 110]] },
  { n: 'Garlic', w: 'Garlic', sci: 'Allium sativum', st: 'raw', pop: 78, k: 149, pr: 6.4, cb: 33.1, fb: 2.1, su: 1, ft: 0.5, sf: 0.1, na: 17, ka: 401, ca: 181, fe: 1.7, mg: 25, va: 0, vc: 31.2, b6: 1.24, sv: [['1 clove', 3]] },
  { n: 'Pumpkin', w: 'Pumpkin', sci: 'Cucurbita pepo', st: 'cooked', pop: 65, k: 26, pr: 1, cb: 6.5, fb: 0.5, su: 2.8, ft: 0.1, sf: 0, na: 1, ka: 230, ca: 15, fe: 0.6, mg: 9, va: 426, vc: 4.7 },
  { n: 'Bitter Gourd', w: 'Bitter melon', sci: 'Momordica charantia', st: 'raw', pop: 60, k: 17, pr: 1, cb: 3.7, fb: 2.8, su: 1.9, ft: 0.2, sf: 0, na: 5, ka: 296, ca: 19, fe: 0.4, mg: 18, va: 24, vc: 84 },
  { n: 'Bottle Gourd', w: 'Calabash', sci: 'Lagenaria siceraria', st: 'raw', pop: 57, k: 14, pr: 0.6, cb: 3.4, fb: 1.2, su: 2, ft: 0.1, sf: 0, na: 2, ka: 150, ca: 26, fe: 0.2, mg: 11, va: 0, vc: 10.1 },
  { n: 'Drumstick', w: 'Moringa oleifera', sci: 'Moringa oleifera', st: 'cooked', pop: 62, k: 42, pr: 2.1, cb: 8.5, fb: 2.5, su: 3, ft: 0.2, sf: 0, na: 42, ka: 461, ca: 177, fe: 0.5, mg: 42, va: 74, vc: 15.7 },
  { n: 'Ladies Finger', w: 'Okra', sci: 'Abelmoschus esculentus', st: 'raw', pop: 65, k: 33, pr: 1.9, cb: 7.5, fb: 3.2, su: 1.5, ft: 0.2, sf: 0, na: 7, ka: 299, ca: 82, fe: 0.6, mg: 57, va: 36, vc: 23, vk: 31.3 },
  { n: 'Mushroom', w: 'Agaricus bisporus', w2: 'Mushroom', sci: 'Agaricus bisporus', st: 'raw', pop: 76, k: 22, pr: 3.1, cb: 3.3, fb: 1, su: 2, ft: 0.3, sf: 0.1, na: 5, ka: 318, ca: 3, fe: 0.5, mg: 9, va: 0, vc: 2.1, b2: 0.4, vd: 0.2 },
  { n: 'Capsicum', w: 'Bell pepper', sci: 'Capsicum annuum', st: 'raw', pop: 80, k: 26, pr: 1, cb: 6, fb: 2.1, su: 4.2, ft: 0.3, sf: 0, na: 4, ka: 322, ca: 10, fe: 0.4, mg: 12, va: 157, vc: 127.7, b6: 0.29 },
  { n: 'Radish', w: 'Radish', sci: 'Raphanus sativus', st: 'raw', pop: 54, k: 16, pr: 0.7, cb: 3.4, fb: 1.6, su: 1.9, ft: 0.1, sf: 0, na: 39, ka: 233, ca: 25, fe: 0.3, mg: 10, va: 1, vc: 14.8 },
  { n: 'Brinjal', w: 'Eggplant', sci: 'Solanum melongena', st: 'raw', pop: 58, k: 25, pr: 1, cb: 5.9, fb: 3, su: 3.5, ft: 0.2, sf: 0, na: 2, ka: 229, ca: 9, fe: 0.2, mg: 14, va: 1, vc: 2.2 },
]);

/* C. MILK & DAIRY (liquids per 100 ml) */
const dairyV = 'vegetarian';
add('milk-dairy', dairyV, [
  { n: 'Cow Milk', w: 'Milk', sci: 'Bos taurus', st: 'pasteurised', u: L, pop: 90, k: 61, pr: 3.2, cb: 4.8, fb: 0, su: 5.1, ft: 3.3, sf: 1.9, ch: 14, na: 43, ka: 150, ca: 113, fe: 0.03, mg: 10, va: 30, b2: 0.17, b12: 0.42, vc: 0, vd: 1.2, sv: [['1 glass', 250], ['1 cup', 240]] },
  { n: 'Buffalo Milk', w: 'Water buffalo', w2: 'Buffalo milk', sci: 'Bubalus bubalis', st: 'pasteurised', u: L, pop: 76, k: 97, pr: 3.8, cb: 5.2, fb: 0, su: 5.2, ft: 6.9, sf: 4.2, ch: 19, na: 52, ka: 178, ca: 169, fe: 0.1, mg: 19, va: 45, vc: 0, sv: [['1 glass', 250]] },
  { n: 'Toned Milk', w: 'Milk', st: 'pasteurised', u: L, pop: 82, k: 47, pr: 3.1, cb: 4.8, fb: 0, su: 4.8, ft: 2.1, sf: 1.2, ch: 8, na: 44, ka: 150, ca: 120, fe: 0.03, mg: 10, va: 20, sv: [['1 glass', 250]] },
  { n: 'Double Toned Milk', w: 'Milk', st: 'pasteurised', u: L, pop: 70, k: 35, pr: 3.2, cb: 5, fb: 0, su: 5, ft: 1, sf: 0.6, ch: 4, na: 44, ka: 150, ca: 125, va: 15, sv: [['1 glass', 250]] },
  { n: 'Skimmed Milk', w: 'Skimmed milk', st: 'pasteurised', u: L, pop: 72, k: 34, pr: 3.4, cb: 5, fb: 0, su: 5.1, ft: 0.1, sf: 0.1, ch: 2, na: 42, ka: 156, ca: 122, fe: 0.03, mg: 11, va: 0, sv: [['1 glass', 250]] },
  { n: 'Full Cream Milk', w: 'Milk', st: 'pasteurised', u: L, pop: 84, k: 67, pr: 3.2, cb: 4.7, fb: 0, su: 4.7, ft: 3.9, sf: 2.3, ch: 16, na: 43, ka: 150, ca: 113, va: 33, sv: [['1 glass', 250]] },
  { n: 'Goat Milk', w: 'Goat milk', w2: 'Goat', sci: 'Capra hircus', st: 'pasteurised', u: L, pop: 52, k: 69, pr: 3.6, cb: 4.5, fb: 0, su: 4.5, ft: 4.1, sf: 2.7, ch: 13, na: 50, ka: 204, ca: 134, fe: 0.05, mg: 14, va: 57, sv: [['1 glass', 250]] },
  { n: 'A2 Milk', w: 'Milk', st: 'pasteurised', u: L, pop: 66, k: 64, pr: 3.3, cb: 4.9, fb: 0, su: 4.9, ft: 3.5, sf: 2.1, ch: 14, na: 43, ka: 150, ca: 120, va: 30, sv: [['1 glass', 250]] },
  { n: 'Curd', w: 'Curd', w2: 'Yogurt', st: 'ready_to_eat', pop: 92, k: 61, pr: 3.5, cb: 4.7, fb: 0, su: 4.7, ft: 3.3, sf: 2, ch: 13, na: 46, ka: 155, ca: 121, fe: 0.05, mg: 12, va: 27, b12: 0.37, sv: [['1 katori', 150], ['1 cup', 245]] },
  { n: 'Greek Yogurt', w: 'Strained yogurt', st: 'ready_to_eat', pop: 89, k: 97, pr: 9, cb: 3.9, fb: 0, su: 4, ft: 5, sf: 2.5, ch: 18, na: 35, ka: 141, ca: 100, fe: 0.1, mg: 11, va: 40, b12: 0.52, sv: [['1 cup', 200]] },
  { n: 'Plain Yogurt', w: 'Yogurt', st: 'ready_to_eat', pop: 79, k: 63, pr: 5.7, cb: 7, fb: 0, su: 7, ft: 0.8, sf: 0.5, ch: 4, na: 47, ka: 161, ca: 130, b12: 0.4, sv: [['1 cup', 245]] },
  { n: 'Buttermilk', w: 'Chaas', w2: 'Buttermilk', st: 'ready_to_eat', u: L, pop: 74, k: 40, pr: 3.3, cb: 4.8, fb: 0, su: 4.8, ft: 0.9, sf: 0.5, ch: 4, na: 50, ka: 150, ca: 115, sv: [['1 glass', 250]] },
  { n: 'Paneer', w: 'Paneer', st: 'ready_to_eat', pop: 91, k: 265, pr: 18.3, cb: 3.6, fb: 0, su: 3.6, ft: 20.8, sf: 13, ch: 60, na: 22, ka: 138, ca: 480, fe: 0.2, mg: 26, va: 80, b12: 0.6, sv: [['1 cube', 15], ['1 katori', 100]] },
  { n: 'Low-Fat Paneer', w: 'Paneer', st: 'ready_to_eat', pop: 67, k: 180, pr: 20, cb: 4, fb: 0, su: 4, ft: 9, sf: 5.5, ch: 25, na: 25, ka: 140, ca: 440, b12: 0.5, sv: [['1 cube', 15]] },
  { n: 'Cheese', w: 'Cheddar cheese', sci: 'Bos taurus', st: 'ready_to_eat', pop: 73, k: 403, pr: 24.9, cb: 1.3, fb: 0, su: 0.5, ft: 33.1, sf: 21, ch: 105, na: 621, ka: 98, ca: 721, fe: 0.7, mg: 28, va: 265, b12: 1.1 },
  { n: 'Butter', w: 'Butter', st: 'ready_to_eat', pop: 78, k: 717, pr: 0.9, cb: 0.1, fb: 0, su: 0.1, ft: 81.1, sf: 51.4, ch: 215, na: 11, ka: 24, ca: 24, va: 684, b12: 0.17, sv: [['1 tbsp', 14], ['1 tsp', 5]] },
  { n: 'Ghee', w: 'Ghee', st: 'ready_to_eat', pop: 85, k: 900, pr: 0, cb: 0, fb: 0, su: 0, ft: 100, sf: 62, ch: 256, na: 2, ka: 5, ca: 4, va: 840, sv: [['1 tsp', 4.5], ['1 tbsp', 13.5]] },
  { n: 'Whey', w: 'Whey', st: 'liquid', u: L, pop: 48, k: 27, pr: 0.9, cb: 5.1, fb: 0, su: 5.1, ft: 0.4, na: 54, ka: 161, ca: 47, b12: 0.4, sv: [['1 glass', 250]] },
  { n: 'Milk Powder', w: 'Powdered milk', st: 'dried', pop: 63, k: 496, pr: 26.3, cb: 38.4, fb: 0, su: 38.4, ft: 26.7, sf: 16.7, ch: 97, na: 371, ka: 1330, ca: 912, fe: 0.5, mg: 85, va: 258, b12: 3.3, sv: [['1 tbsp', 8]] },
  { n: 'Soy Milk', w: 'Soy milk', sci: 'Glycine max', st: 'liquid', u: L, diet: 'vegan', pop: 69, k: 33, pr: 3.3, cb: 1.8, fb: 0.6, su: 0.4, ft: 1.8, sf: 0.2, na: 51, ka: 123, ca: 16, fe: 0.4, mg: 15, b12: 0.5, sv: [['1 glass', 250]] },
  { n: 'Almond Milk', w: 'Almond milk', st: 'liquid', u: L, diet: 'vegan', pop: 64, k: 15, pr: 0.6, cb: 0.6, fb: 0.3, su: 0.2, ft: 1.2, sf: 0.1, na: 72, ka: 67, ca: 120, fe: 0.3, mg: 7, ve: 2.8, vd: 1.2, sv: [['1 glass', 250]] },
  { n: 'Oat Milk', w: 'Oat milk', st: 'liquid', u: L, diet: 'vegan', pop: 61, k: 47, pr: 1, cb: 7.5, fb: 0.8, su: 3.3, ft: 1.5, sf: 0.3, na: 42, ka: 66, ca: 12, mg: 7, sv: [['1 glass', 250]] },
]);

/* D. JUICES (per 100 ml) + whole-fruit comparisons */
add('juices', 'vegan', [
  { n: 'Orange Juice (fresh)', w: 'Orange juice', st: 'liquid', u: L, pop: 88, k: 45, pr: 0.7, cb: 10.4, fb: 0.2, su: 8.4, ft: 0.2, sf: 0, na: 1, ka: 200, ca: 11, fe: 0.2, mg: 11, va: 1, vc: 50, sv: [['1 glass', 250]] },
  { n: 'Orange Juice (packaged, no added sugar)', w: 'Orange juice', st: 'processed', u: L, pop: 70, k: 45, pr: 0.7, cb: 10.4, fb: 0.2, su: 8.4, ft: 0.2, na: 1, ka: 180, vc: 30, sv: [['1 glass', 250]], v: false, src: EST, ref: EST_REF },
  { n: 'Orange Juice (with added sugar)', w: 'Orange juice', st: 'liquid', u: L, pop: 64, k: 55, pr: 0.5, cb: 13.5, fb: 0.1, su: 12.5, as: 5, ft: 0.1, na: 2, ka: 170, vc: 24, sv: [['1 glass', 250]], v: false, src: EST, ref: EST_REF },
  { n: 'Apple Juice (fresh)', w: 'Apple juice', st: 'liquid', u: L, pop: 80, k: 46, pr: 0.1, cb: 11.3, fb: 0.2, su: 9.7, ft: 0.1, na: 4, ka: 101, ca: 8, vc: 0.9, sv: [['1 glass', 250]] },
  { n: 'Watermelon Juice (fresh)', w: 'Watermelon', st: 'liquid', u: L, pop: 76, k: 30, pr: 0.5, cb: 7.6, fb: 0.1, su: 6.2, ft: 0.1, na: 1, ka: 112, va: 28, vc: 8, sv: [['1 glass', 250]] },
  { n: 'Pomegranate Juice (fresh)', w: 'Pomegranate juice', st: 'liquid', u: L, pop: 79, k: 54, pr: 0.2, cb: 13, fb: 0.1, su: 12.7, ft: 0.3, sf: 0, na: 5, ka: 236, vc: 0.1, sv: [['1 glass', 250]] },
  { n: 'Mosambi Juice (fresh)', w: 'Mosambi', st: 'liquid', u: L, pop: 72, k: 43, pr: 0.6, cb: 9.5, fb: 0.1, su: 8.3, ft: 0.2, na: 3, ka: 180, vc: 30, sv: [['1 glass', 250]] },
  { n: 'Carrot Juice (fresh)', w: 'Carrot juice', st: 'liquid', u: L, pop: 71, k: 40, pr: 0.9, cb: 9.3, fb: 0.8, su: 3.9, ft: 0.2, na: 66, ka: 292, ca: 24, fe: 0.4, va: 956, vc: 4.2, sv: [['1 glass', 250]] },
  { n: 'Beetroot Juice (fresh)', w: 'Beetroot', st: 'liquid', u: L, pop: 68, k: 40, pr: 1.4, cb: 8.5, fb: 0.5, su: 6.8, ft: 0.1, na: 60, ka: 300, ca: 15, fe: 0.6, vc: 3, sv: [['1 glass', 250]] },
  { n: 'Pineapple Juice (fresh)', w: 'Pineapple juice', st: 'liquid', u: L, pop: 74, k: 53, pr: 0.4, cb: 12.9, fb: 0.2, su: 9.9, ft: 0.1, na: 2, ka: 130, ca: 13, vc: 45, sv: [['1 glass', 250]] },
  { n: 'Sugarcane Juice', w: 'Sugarcane juice', st: 'liquid', u: L, pop: 82, k: 58, pr: 0.2, cb: 14.5, fb: 0, su: 14, ft: 0.1, na: 15, ka: 100, ca: 10, sv: [['1 glass', 250]], v: false, src: EST, ref: EST_REF },
  { n: 'Grape Juice (fresh)', w: 'Grape juice', st: 'liquid', u: L, pop: 66, k: 60, pr: 0.4, cb: 15.5, fb: 0.2, su: 14.5, ft: 0.1, na: 3, ka: 180, vc: 2, sv: [['1 glass', 250]] },
  { n: 'Amla Juice', w: 'Indian gooseberry', st: 'liquid', u: L, pop: 63, k: 20, pr: 0.3, cb: 4.5, fb: 0.6, su: 2.5, ft: 0.1, na: 5, ka: 150, ca: 20, vc: 120, sv: [['1 glass', 250]], v: false, src: EST, ref: EST_REF },
  { n: 'Lemon Juice (fresh)', w: 'Lemon', st: 'liquid', u: L, pop: 75, k: 22, pr: 0.4, cb: 6.9, fb: 0.3, su: 2.5, ft: 0.2, na: 1, ka: 103, ca: 6, fe: 0.1, vc: 38.7, sv: [['1 tbsp', 15], ['1 glass', 250]] },
  { n: 'Tender Coconut Water', w: 'Coconut water', st: 'liquid', u: L, pop: 86, k: 19, pr: 0.7, cb: 3.7, fb: 1.1, su: 2.6, ft: 0.2, na: 105, ka: 250, ca: 24, fe: 0.1, mg: 25, vc: 2.4, sv: [['1 glass', 250]] },
  { n: 'Mixed Fruit Juice (fresh)', w: 'Fruit juice', st: 'liquid', u: L, pop: 73, k: 50, pr: 0.5, cb: 12, fb: 0.4, su: 10, ft: 0.2, na: 5, ka: 170, vc: 25, sv: [['1 glass', 250]], v: false, src: EST, ref: EST_REF },
]);

/* E. SMOOTHIES & HEALTHY DRINKS (per 100 ml) */
add('smoothies-drinks', 'vegetarian', [
  { n: 'Banana Smoothie', w: 'Banana', st: 'liquid', u: L, diet: 'vegan', pop: 83, k: 70, pr: 2.2, cb: 12, fb: 0.8, su: 9, ft: 1.8, sf: 0.4, na: 25, ka: 250, ca: 80, sv: [['1 glass', 250]], v: false, src: EST, ref: EST_REF },
  { n: 'Mango Smoothie', w: 'Mango', st: 'liquid', u: L, diet: 'vegan', pop: 79, k: 75, pr: 1.5, cb: 13, fb: 0.6, su: 11, ft: 2, sf: 0.5, na: 20, ka: 190, ca: 70, va: 40, vc: 25, sv: [['1 glass', 250]], v: false, src: EST, ref: EST_REF },
  { n: 'Strawberry Smoothie', w: 'Strawberry', st: 'liquid', u: L, diet: 'vegan', pop: 74, k: 60, pr: 1.8, cb: 9, fb: 0.5, su: 8, ft: 1.8, sf: 0.4, na: 22, ka: 160, ca: 90, vc: 30, sv: [['1 glass', 250]], v: false, src: EST, ref: EST_REF },
  { n: 'Protein Smoothie', w: 'Milkshake', st: 'liquid', u: L, pop: 81, k: 85, pr: 8, cb: 8, fb: 0.5, su: 6, ft: 2, sf: 0.8, ch: 8, na: 60, ka: 190, ca: 100, sv: [['1 glass', 250]], v: false, src: EST, ref: EST_REF },
  { n: 'Green Smoothie', w: 'Smoothie', st: 'liquid', u: L, diet: 'vegan', pop: 70, k: 40, pr: 1.5, cb: 6, fb: 1.2, su: 3, ft: 1, na: 30, ka: 260, ca: 70, va: 120, vc: 35, sv: [['1 glass', 250]], v: false, src: EST, ref: EST_REF },
  { n: 'Oats Smoothie', w: 'Smoothie', st: 'liquid', u: L, pop: 72, k: 80, pr: 2.8, cb: 12, fb: 1.1, su: 6, ft: 2.2, sf: 0.6, na: 30, ka: 180, ca: 85, sv: [['1 glass', 250]], v: false, src: EST, ref: EST_REF },
  { n: 'Peanut Butter Smoothie', w: 'Peanut butter', st: 'liquid', u: L, pop: 77, k: 110, pr: 4.2, cb: 9, fb: 1, su: 5, ft: 6, sf: 1.3, na: 60, ka: 220, ca: 70, sv: [['1 glass', 250]], v: false, src: EST, ref: EST_REF },
  { n: 'Milkshake', w: 'Milkshake', st: 'liquid', u: L, pop: 84, k: 112, pr: 3.2, cb: 15, fb: 0, su: 14, ft: 4.2, sf: 2.6, ch: 15, na: 55, ka: 150, ca: 115, va: 30, sv: [['1 glass', 250]], v: false, src: EST, ref: EST_REF },
  { n: 'Ragi Malt', w: 'Finger millet', st: 'liquid', u: L, diet: 'vegan', pop: 75, k: 85, pr: 2.5, cb: 16, fb: 1.5, su: 8, ft: 1.5, sf: 0.3, na: 35, ka: 150, ca: 120, fe: 1.2, sv: [['1 glass', 250]], v: false, src: EST, ref: EST_REF },
  { n: 'Sattu Drink', w: 'Sattu', st: 'liquid', u: L, diet: 'vegan', pop: 73, k: 45, pr: 2.5, cb: 7, fb: 1.2, su: 1, ft: 0.6, na: 40, ka: 130, ca: 20, fe: 0.8, sv: [['1 glass', 250]], v: false, src: EST, ref: EST_REF },
  { n: 'Herbal Drink', w: 'Herbal tea', st: 'liquid', u: L, diet: 'vegan', pop: 60, k: 2, pr: 0, cb: 0.3, fb: 0, su: 0, ft: 0, na: 2, ka: 20, sv: [['1 cup', 240]], v: false, src: EST, ref: EST_REF },
]);

/* F. NUTS & SEEDS */
add('nuts-seeds', 'vegan', [
  { n: 'Almonds', w: 'Almond', sci: 'Prunus dulcis', st: 'raw', pop: 97, k: 579, pr: 21.2, cb: 21.6, fb: 12.5, su: 4.4, ft: 49.9, sf: 3.8, mf: 31.6, pf: 12.3, na: 1, ka: 733, ca: 269, fe: 3.7, mg: 270, ve: 25.6, b2: 1.1, sv: [['10 almonds', 12], ['1 handful', 28]] },
  { n: 'Cashews', w: 'Cashew', sci: 'Anacardium occidentale', st: 'raw', pop: 85, k: 553, pr: 18.2, cb: 30.2, fb: 3.3, su: 5.9, ft: 43.8, sf: 7.8, na: 12, ka: 660, ca: 37, fe: 6.7, mg: 292, ve: 0.9, b1: 0.42, sv: [['1 handful', 28]] },
  { n: 'Walnuts', w: 'Walnut', sci: 'Juglans regia', st: 'raw', pop: 86, k: 654, pr: 15.2, cb: 13.7, fb: 6.7, su: 2.6, ft: 65.2, sf: 6.1, mf: 8.9, pf: 47.2, na: 2, ka: 441, ca: 98, fe: 2.9, mg: 158, va: 1, ve: 0.7, sv: [['1 handful', 28]] },
  { n: 'Pistachios', w: 'Pistachio', sci: 'Pistacia vera', st: 'raw', pop: 82, k: 560, pr: 20.2, cb: 27.2, fb: 10.6, su: 7.7, ft: 45.3, sf: 5.9, na: 1, ka: 1025, ca: 105, fe: 3.9, mg: 121, b1: 0.87, b6: 0.5, sv: [['1 handful', 28]] },
  { n: 'Peanuts', w: 'Peanut', sci: 'Arachis hypogaea', st: 'raw', pop: 88, k: 567, pr: 25.8, cb: 16.1, fb: 8.5, su: 4.7, ft: 49.2, sf: 6.9, mf: 24.4, pf: 15.6, na: 18, ka: 705, ca: 92, fe: 4.6, mg: 168, ve: 8.3, b1: 0.64, sv: [['1 handful', 28]] },
  { n: 'Brazil Nuts', w: 'Brazil nut', sci: 'Bertholletia excelsa', st: 'raw', pop: 55, k: 659, pr: 14.3, cb: 11.7, fb: 7.5, su: 2.3, ft: 67.1, sf: 16.1, na: 3, ka: 659, ca: 160, fe: 2.4, mg: 376, sv: [['2 nuts', 10]] },
  { n: 'Hazelnuts', w: 'Hazelnut', sci: 'Corylus avellana', st: 'raw', pop: 60, k: 628, pr: 15, cb: 16.7, fb: 9.7, su: 4.3, ft: 60.8, sf: 4.5, na: 0, ka: 680, ca: 114, fe: 4.7, mg: 163, ve: 15, sv: [['1 handful', 28]] },
  { n: 'Raisins', w: 'Raisin', sci: 'Vitis vinifera', st: 'dried', pop: 78, k: 299, pr: 3.1, cb: 79.2, fb: 3.7, su: 59.2, ft: 0.5, sf: 0.1, na: 11, ka: 749, ca: 50, fe: 1.9, mg: 32, sv: [['1 tbsp', 15], ['1 handful', 28]] },
  { n: 'Chia Seeds', w: 'Chia seed', sci: 'Salvia hispanica', st: 'dried', pop: 84, k: 486, pr: 16.5, cb: 42.1, fb: 34.4, su: 0, ft: 30.7, sf: 3.3, pf: 23.7, na: 16, ka: 407, ca: 631, fe: 7.7, mg: 335, sv: [['1 tbsp', 12]] },
  { n: 'Flax Seeds', w: 'Flax', sci: 'Linum usitatissimum', st: 'dried', pop: 79, k: 534, pr: 18.3, cb: 28.9, fb: 27.3, su: 1.6, ft: 42.2, sf: 3.7, pf: 28.7, na: 30, ka: 813, ca: 255, fe: 5.7, mg: 392, b1: 1.6, ve: 0.3, sv: [['1 tbsp', 7]] },
  { n: 'Pumpkin Seeds', w: 'Pumpkin seed', sci: 'Cucurbita pepo', st: 'dried', pop: 80, k: 559, pr: 30.2, cb: 10.7, fb: 6, su: 1.4, ft: 49.1, sf: 8.7, na: 7, ka: 809, ca: 46, fe: 8.8, mg: 592, ve: 2.2, sv: [['1 tbsp', 10]] },
  { n: 'Sunflower Seeds', w: 'Sunflower seed', sci: 'Helianthus annuus', st: 'dried', pop: 76, k: 584, pr: 20.8, cb: 20, fb: 8.6, su: 2.6, ft: 51.5, sf: 4.5, na: 9, ka: 645, ca: 78, fe: 5.3, mg: 325, ve: 35.2, b1: 1.5, sv: [['1 tbsp', 10]] },
  { n: 'Sesame Seeds', w: 'Sesame', sci: 'Sesamum indicum', st: 'dried', pop: 74, k: 573, pr: 17.7, cb: 23.4, fb: 11.8, su: 0.3, ft: 49.7, sf: 7, na: 11, ka: 468, ca: 975, fe: 14.6, mg: 351, b1: 0.79, sv: [['1 tbsp', 9]] },
  { n: 'Watermelon Seeds', w: 'Watermelon seed', w2: 'Egusi', sci: 'Citrullus lanatus', st: 'dried', pop: 57, k: 557, pr: 28.3, cb: 15.3, fb: 1.9, su: 0, ft: 47.4, sf: 9.8, na: 99, ka: 648, ca: 54, fe: 15.1, mg: 515, sv: [['1 tbsp', 10]] },
]);

/* G. PROTEIN-RICH FOODS (non-veg) */
const nonveg = [
  { n: 'Whole Egg', w: 'Egg', st: 'raw', pop: 96, k: 143, pr: 12.6, cb: 0.7, fb: 0, su: 0.4, ft: 9.5, sf: 3.1, ch: 372, na: 142, ka: 126, ca: 56, fe: 1.8, mg: 12, va: 160, b2: 0.46, b12: 1.1, vd: 2, sv: [['1 large egg', 50]] },
  { n: 'Egg White', w: 'Egg white', st: 'raw', pop: 82, k: 52, pr: 10.9, cb: 0.7, fb: 0, su: 0.7, ft: 0.2, sf: 0, ch: 0, na: 166, ka: 163, ca: 7, fe: 0.1, mg: 11, b2: 0.44, b12: 0.1, sv: [['1 white', 33]] },
  { n: 'Chicken Breast', w: 'Chicken breast', w2: 'Chicken as food', st: 'cooked', pop: 98, k: 165, pr: 31, cb: 0, fb: 0, su: 0, ft: 3.6, sf: 1, mf: 1.2, pf: 0.8, ch: 85, na: 74, ka: 256, ca: 15, fe: 0.7, mg: 29, b6: 0.6, b12: 0.3, sv: [['100 g cooked', 100]] },
  { n: 'Chicken', w: 'Chicken as food', w2: 'Chicken', st: 'raw', pop: 90, k: 145, pr: 20, cb: 0, fb: 0, su: 0, ft: 7, sf: 2, ch: 75, na: 65, ka: 220, fe: 0.8, mg: 22, b6: 0.4, b12: 0.3 },
  { n: 'Fish (Rohu)', w: 'Rohu', sci: 'Labeo rohita', st: 'raw', pop: 86, k: 97, pr: 16.6, cb: 0, fb: 0, su: 0, ft: 3, sf: 0.7, ch: 53, na: 45, ka: 280, ca: 300, fe: 1, mg: 25, b12: 2, vd: 8 },
  { n: 'Tuna', w: 'Tuna', st: 'cooked', pop: 84, k: 116, pr: 25.5, cb: 0, fb: 0, su: 0, ft: 0.8, sf: 0.2, ch: 30, na: 247, ka: 237, ca: 17, fe: 1, mg: 27, b12: 2.2, vd: 1.7 },
  { n: 'Salmon', w: 'Salmon as food', w2: 'Salmon', sci: 'Salmo salar', st: 'raw', pop: 89, k: 208, pr: 20.4, cb: 0, fb: 0, su: 0, ft: 13.4, sf: 3.1, mf: 4.2, pf: 3.9, ch: 55, na: 59, ka: 363, ca: 12, fe: 0.3, mg: 27, b12: 3.2, vd: 11, ve: 3.6 },
  { n: 'Prawns', w: 'Shrimp', st: 'cooked', pop: 81, k: 99, pr: 24, cb: 0.2, fb: 0, su: 0, ft: 0.3, sf: 0.1, ch: 189, na: 111, ka: 259, ca: 70, fe: 0.5, mg: 39, b12: 1.4, vd: 0.1 },
];
add('protein-foods', 'non_vegetarian', nonveg);
add('protein-foods', 'vegan', [
  { n: 'Soybeans', w: 'Soybean', sci: 'Glycine max', st: 'cooked', pop: 79, k: 172, pr: 18.2, cb: 8.4, fb: 6, su: 3, ft: 9, sf: 1.3, na: 1, ka: 515, ca: 102, fe: 5.1, mg: 86, vk: 47, sv: [['1 cup', 172]] },
  { n: 'Tofu', w: 'Tofu', st: 'raw', pop: 80, k: 144, pr: 17.3, cb: 2.8, fb: 2.3, su: 0.6, ft: 8.7, sf: 1.3, na: 14, ka: 237, ca: 683, fe: 2.4, mg: 58 },
  { n: 'Tempeh', w: 'Tempeh', st: 'cooked', pop: 62, k: 192, pr: 20.3, cb: 7.6, fb: 0, su: 0, ft: 10.8, sf: 2.2, na: 9, ka: 412, ca: 111, fe: 2.7, mg: 81 },
  { n: 'Chickpeas', w: 'Chickpea', sci: 'Cicer arietinum', st: 'cooked', pop: 87, k: 164, pr: 8.9, cb: 27.4, fb: 7.6, su: 4.8, ft: 2.6, sf: 0.3, na: 7, ka: 291, ca: 49, fe: 2.9, mg: 48, b6: 0.14, vc: 1.3, sv: [['1 cup', 164]] },
  { n: 'Green Gram', w: 'Mung bean', sci: 'Vigna radiata', st: 'cooked', pop: 83, k: 105, pr: 7, cb: 19, fb: 7.6, su: 2, ft: 0.4, sf: 0.1, na: 2, ka: 266, ca: 27, fe: 1.4, mg: 48, vc: 1, sv: [['1 cup', 202]] },
  { n: 'Black Gram', w: 'Vigna mungo', sci: 'Vigna mungo', st: 'cooked', pop: 68, k: 127, pr: 8.9, cb: 22, fb: 8.3, su: 2, ft: 0.4, sf: 0.1, na: 7, ka: 350, ca: 46, fe: 2.1, mg: 63 },
  { n: 'Kidney Beans', w: 'Kidney bean', sci: 'Phaseolus vulgaris', st: 'cooked', pop: 84, k: 140, pr: 8.7, cb: 25.1, fb: 6.4, su: 0.3, ft: 0.6, sf: 0.1, na: 1, ka: 405, ca: 30, fe: 2.9, mg: 42, b1: 0.16 },
  { n: 'Lentils', w: 'Lentil', sci: 'Lens culinaris', st: 'cooked', pop: 88, k: 116, pr: 9, cb: 20.1, fb: 7.9, su: 1.8, ft: 0.4, sf: 0.1, na: 2, ka: 369, ca: 19, fe: 3.3, mg: 36, b1: 0.17, vc: 1.5 },
  { n: 'Soya Chunks', w: 'Textured vegetable protein', w2: 'Soy protein', st: 'dried', pop: 82, k: 345, pr: 52, cb: 33, fb: 13, su: 8, ft: 0.5, sf: 0.1, na: 5, ca: 241, fe: 9, mg: 290 },
]);

/* H. GRAINS & MILLETS */
add('grains-millets', 'vegan', [
  { n: 'White Rice', w: 'White rice', w2: 'Rice', sci: 'Oryza sativa', st: 'raw', pop: 95, k: 365, pr: 7.1, cb: 80, fb: 1.3, su: 0.1, ft: 0.7, sf: 0.2, na: 1, ka: 115, ca: 28, fe: 0.8, mg: 25, b1: 0.07 },
  { n: 'Brown Rice', w: 'Brown rice', sci: 'Oryza sativa', st: 'cooked', pop: 86, k: 123, pr: 2.7, cb: 25.6, fb: 1.6, su: 0.2, ft: 1, sf: 0.2, na: 4, ka: 86, ca: 3, fe: 0.6, mg: 39, b1: 0.1, sv: [['1 cup cooked', 195]] },
  { n: 'Red Rice', w: 'Red rice', st: 'raw', pop: 68, k: 356, pr: 7.5, cb: 76, fb: 3.5, su: 0.7, ft: 2.5, sf: 0.5, na: 5, ka: 200, ca: 15, fe: 1.5, mg: 110, v: false, src: IFCT, ref: IFCT_REF },
  { n: 'Oats', w: 'Oat', sci: 'Avena sativa', st: 'raw', pop: 91, k: 389, pr: 16.9, cb: 66.3, fb: 10.6, su: 0, ft: 6.9, sf: 1.2, na: 2, ka: 429, ca: 54, fe: 4.7, mg: 177, b1: 0.76, sv: [['1/2 cup dry', 40]] },
  { n: 'Wheat', w: 'Wheat', sci: 'Triticum aestivum', st: 'raw', pop: 78, k: 327, pr: 12.6, cb: 71.2, fb: 12.2, su: 0.4, ft: 1.5, sf: 0.3, na: 2, ka: 363, ca: 29, fe: 3.2, mg: 126 },
  { n: 'Ragi', w: 'Finger millet', sci: 'Eleusine coracana', st: 'raw', pop: 85, k: 328, pr: 7.3, cb: 72, fb: 11.5, su: 2.5, ft: 1.3, sf: 0.3, na: 11, ka: 408, ca: 344, fe: 3.9, mg: 137 },
  { n: 'Foxtail Millet', w: 'Foxtail millet', sci: 'Setaria italica', st: 'raw', pop: 70, k: 331, pr: 12.3, cb: 60.9, fb: 8, su: 0, ft: 4.3, sf: 0.7, na: 5, ka: 250, ca: 31, fe: 2.8, mg: 81 },
  { n: 'Little Millet', w: 'Little millet', w2: 'Panicum sumatrense', sci: 'Panicum sumatrense', st: 'raw', pop: 62, k: 341, pr: 9.7, cb: 67, fb: 7.6, su: 0, ft: 5.2, sf: 0.8, na: 8, ka: 230, ca: 32, fe: 3.5, mg: 95 },
  { n: 'Kodo Millet', w: 'Kodo millet', sci: 'Paspalum scrobiculatum', st: 'raw', pop: 58, k: 353, pr: 8.3, cb: 66.2, fb: 9, su: 0, ft: 4.2, sf: 0.7, na: 5, ka: 240, ca: 27, fe: 2.5, mg: 90 },
  { n: 'Barnyard Millet', w: 'Barnyard millet', w2: 'Echinochloa frumentacea', sci: 'Echinochloa frumentacea', st: 'raw', pop: 60, k: 342, pr: 11.2, cb: 65.5, fb: 10.1, su: 0, ft: 4.2, sf: 0.6, na: 5, ka: 280, ca: 20, fe: 2.8, mg: 110 },
  { n: 'Pearl Millet', w: 'Pearl millet', sci: 'Pennisetum glaucum', st: 'raw', pop: 77, k: 361, pr: 11.6, cb: 67.5, fb: 11.3, su: 0, ft: 5, sf: 0.9, na: 10, ka: 307, ca: 42, fe: 8, mg: 137 },
  { n: 'Sorghum', w: 'Sorghum', w2: 'Sorghum bicolor', sci: 'Sorghum bicolor', st: 'raw', pop: 72, k: 329, pr: 10.4, cb: 72.6, fb: 6.7, su: 0, ft: 3.5, sf: 0.5, na: 5, ka: 350, ca: 13, fe: 3.4, mg: 123 },
  { n: 'Quinoa', w: 'Quinoa', sci: 'Chenopodium quinoa', st: 'cooked', pop: 81, k: 120, pr: 4.4, cb: 21.3, fb: 2.8, su: 0.9, ft: 1.9, sf: 0.2, na: 7, ka: 172, ca: 17, fe: 1.5, mg: 64, b1: 0.1, sv: [['1 cup cooked', 185]] },
  { n: 'Barley', w: 'Barley', sci: 'Hordeum vulgare', st: 'raw', pop: 64, k: 352, pr: 9.9, cb: 77.7, fb: 15.6, su: 0.8, ft: 1.2, sf: 0.2, na: 9, ka: 280, ca: 29, fe: 2.5, mg: 79 },
  { n: 'Corn', w: 'Sweet corn', sci: 'Zea mays', st: 'cooked', pop: 83, k: 96, pr: 3.4, cb: 21, fb: 2.4, su: 4.5, ft: 1.5, sf: 0.2, na: 1, ka: 218, ca: 2, fe: 0.5, mg: 37, sv: [['1 cup kernels', 164]] },
  { n: 'Whole Wheat Flour', w: 'Whole-wheat flour', w2: 'Atta', st: 'raw', pop: 87, k: 340, pr: 13.2, cb: 71.6, fb: 10.7, su: 0.4, ft: 2.5, sf: 0.4, na: 2, ka: 390, ca: 34, fe: 4.1, mg: 137 },
]);

/* I. INDIAN & SOUTH INDIAN FOODS (composite dishes) */
const dish = (n, w, pop, nut, extra = {}, w2) => ({ n, w, w2, st: 'cooked', pop, v: false, src: EST, ref: EST_REF, ...nut, ...extra });
add('indian-foods', 'vegetarian', [
  dish('Idli', 'Idli', 94, { k: 130, pr: 4.4, cb: 25.6, fb: 2.2, su: 0.4, ft: 0.9, sf: 0.2, na: 210, ka: 120, ca: 20, fe: 1.2 }, { sv: [['2 idlis', 80]] }),
  dish('Dosa', 'Dosa (food)', 92, { k: 168, pr: 4.6, cb: 28.5, fb: 1.8, su: 0.5, ft: 3.7, sf: 0.9, na: 230, ka: 130, ca: 18, fe: 1.1 }, { sv: [['1 dosa', 80]] }, 'Dosa'),
  dish('Ragi Dosa', 'Dosa (food)', 75, { k: 160, pr: 4.8, cb: 27, fb: 3, su: 0.5, ft: 3.2, sf: 0.8, na: 220, ka: 180, ca: 60, fe: 1.8 }, { sv: [['1 dosa', 80]] }),
  dish('Masala Dosa', 'Masala dosa', 90, { k: 215, pr: 5.2, cb: 31, fb: 2.5, su: 1.2, ft: 7.8, sf: 1.8, na: 340, ka: 210, ca: 35, fe: 1.6 }, { sv: [['1 dosa', 150]] }),
  dish('Pongal', 'Ven pongal', 80, { k: 180, pr: 4.2, cb: 28, fb: 2, su: 0.5, ft: 6, sf: 1.6, na: 280, ka: 150, ca: 22, fe: 1.2 }, { sv: [['1 cup', 180]] }),
  dish('Ven Pongal', 'Ven pongal', 78, { k: 180, pr: 4.2, cb: 28, fb: 2, su: 0.5, ft: 6, sf: 1.6, na: 280, ka: 150, ca: 22, fe: 1.2 }, { sv: [['1 cup', 180]], w: 'Ven pongal' }),
  dish('Upma', 'Upma', 84, { k: 145, pr: 3.5, cb: 23, fb: 2.4, su: 0.8, ft: 4.5, sf: 1.2, na: 260, ka: 130, ca: 20, fe: 1.1 }, { sv: [['1 cup', 150]] }),
  dish('Chapati', 'Chapati', 95, { k: 297, pr: 9.8, cb: 46, fb: 6.5, su: 1.5, ft: 9.5, sf: 2.5, na: 300, ka: 250, ca: 30, fe: 2.8 }, { sv: [['1 chapati', 45]] }),
  dish('Parotta', 'Parotta', 82, { k: 330, pr: 6.5, cb: 45, fb: 1.8, su: 1, ft: 14, sf: 4, na: 380, ka: 140, ca: 22, fe: 1.5 }, { sv: [['1 parotta', 80]] }),
  dish('Sambar', 'Sambar (dish)', 88, { k: 75, pr: 4.2, cb: 10.5, fb: 3, su: 1.5, ft: 2, sf: 0.5, na: 240, ka: 200, ca: 45, fe: 1.8 }, { sv: [['1 katori', 150]] }),
  dish('Rasam', 'Rasam', 80, { k: 35, pr: 1.2, cb: 5, fb: 1.2, su: 1, ft: 1, sf: 0.2, na: 300, ka: 150, ca: 25, fe: 0.8 }, { sv: [['1 katori', 150]] }),
  dish('Curd Rice', 'Curd rice', 85, { k: 145, pr: 3.8, cb: 22, fb: 0.8, su: 2, ft: 4.2, sf: 2, ch: 10, na: 230, ka: 130, ca: 80, fe: 0.6 }, { sv: [['1 cup', 180]] }),
  dish('Lemon Rice', 'Lemon rice', 78, { k: 165, pr: 3.2, cb: 28, fb: 1.2, su: 0.5, ft: 5, sf: 1.2, na: 280, ka: 120, ca: 20, fe: 1 }, { sv: [['1 cup', 180]] }),
  dish('Tomato Rice', 'Tomato rice', 75, { k: 150, pr: 3.2, cb: 26, fb: 1.5, su: 2, ft: 4, sf: 1, na: 290, ka: 170, ca: 22, fe: 1.1 }, { sv: [['1 cup', 180]] }),
  dish('Vegetable Biryani', 'Biryani', 89, { k: 190, pr: 4.2, cb: 30, fb: 2.2, su: 1.5, ft: 6, sf: 1.8, na: 320, ka: 200, ca: 28, fe: 1.4 }, { sv: [['1 plate', 300]] }),
  dish('Chicken Biryani', 'Chicken biryani', 96, { k: 220, pr: 11, cb: 27, fb: 1.5, su: 1.2, ft: 8, sf: 2.2, ch: 28, na: 350, ka: 220, ca: 24, fe: 1.5 }, { sv: [['1 plate', 300]], diet: 'non_vegetarian' }),
  dish('Vegetable Kichadi', 'Khichdi', 84, { k: 120, pr: 4, cb: 20, fb: 2.5, su: 1, ft: 2.5, sf: 0.6, na: 210, ka: 160, ca: 25, fe: 1.3 }, { sv: [['1 cup', 200]] }),
  dish('Dal', 'Dal', 93, { k: 116, pr: 6.8, cb: 18, fb: 4.5, su: 1, ft: 1.5, sf: 0.3, na: 180, ka: 260, ca: 25, fe: 1.8 }, { sv: [['1 katori', 150]] }, 'Dal (food)'),
  dish('Chole', 'Chole', 88, { k: 160, pr: 8, cb: 24, fb: 7, su: 3, ft: 4, sf: 0.6, na: 300, ka: 320, ca: 45, fe: 2.5 }, { sv: [['1 katori', 150]] }, 'Chana masala'),
  dish('Sundal', 'Sundal', 76, { k: 185, pr: 8.5, cb: 27, fb: 7, su: 4, ft: 5, sf: 0.8, na: 240, ka: 310, ca: 45, fe: 2.6 }, { sv: [['1 katori', 100]] }),
  dish('Puttu', 'Puttu', 74, { k: 185, pr: 3.5, cb: 38, fb: 4, su: 0.3, ft: 1.5, sf: 0.4, na: 60, ka: 150, ca: 15, fe: 1.5 }, { sv: [['1 piece', 100]] }),
  dish('Appam', 'Appam', 78, { k: 145, pr: 2.8, cb: 29, fb: 1, su: 2, ft: 2, sf: 0.6, na: 90, ka: 110, ca: 15, fe: 0.8 }, { sv: [['1 appam', 70]] }),
  dish('Adai', 'Adai (dish)', 70, { k: 200, pr: 8.5, cb: 30, fb: 5, su: 1, ft: 5.5, sf: 1.3, na: 220, ka: 280, ca: 45, fe: 2.4 }, { sv: [['1 adai', 90]] }, 'Adai'),
  dish('Paniyaram', 'Kuzhi paniyaram', 72, { k: 185, pr: 4.8, cb: 29, fb: 2.5, su: 1.5, ft: 5.5, sf: 1.4, na: 230, ka: 160, ca: 25, fe: 1.4 }, { sv: [['2 pieces', 60]], w: 'Kuzhi paniyaram' }, 'Kuzhi paniyaram'),
]);

/* J. HEALTHY SNACKS */
add('healthy-snacks', 'vegan', [
  { n: 'Roasted Chickpeas', w: 'Chickpea', st: 'roasted', pop: 83, k: 380, pr: 20, cb: 58, fb: 12, su: 5, ft: 6.5, sf: 1, na: 300, ka: 800, ca: 50, fe: 4.5, sv: [['1 handful', 30]] },
  { n: 'Sprouts', w: 'Sprout', w2: 'Mung bean', sci: 'Vigna radiata', st: 'raw', pop: 86, k: 30, pr: 3, cb: 5.9, fb: 1.8, su: 0, ft: 0.2, sf: 0, na: 6, ka: 149, ca: 13, fe: 0.9, vc: 13.2, sv: [['1 katori', 100]] },
  { n: 'Peanut Sundal', w: 'Sundal', st: 'ready_to_eat', pop: 72, k: 240, pr: 11, cb: 18, fb: 5, su: 3, ft: 14, sf: 2, na: 220, ka: 420, ca: 55, fe: 2.2, sv: [['1 katori', 100]], v: false, src: EST, ref: EST_REF },
  { n: 'Vegetable Salad', w: 'Salad', st: 'raw', pop: 88, k: 45, pr: 1.6, cb: 7, fb: 2, su: 3, ft: 1, sf: 0.2, na: 90, ka: 250, ca: 30, fe: 0.9, va: 150, vc: 25, sv: [['1 bowl', 150]], v: false, src: EST, ref: EST_REF },
  { n: 'Fruit Salad', w: 'Fruit salad', st: 'raw', pop: 82, k: 60, pr: 0.7, cb: 14.5, fb: 1.8, su: 11.5, ft: 0.2, sf: 0, na: 5, ka: 180, ca: 14, fe: 0.3, vc: 25, sv: [['1 bowl', 150]], v: false, src: EST, ref: EST_REF },
  { n: 'Roasted Makhana', w: 'Fox nut', w2: 'Makhana', sci: 'Euryale ferox', st: 'roasted', pop: 79, k: 360, pr: 9.7, cb: 68, fb: 2, su: 0.5, ft: 7, sf: 1.5, na: 320, ka: 380, ca: 60, fe: 1.4, sv: [['1 bowl', 30]] },
  { n: 'Boiled Eggs', w: 'Boiled egg', w2: 'Egg', st: 'boiled', pop: 90, k: 155, pr: 12.6, cb: 1.1, fb: 0, su: 1.1, ft: 10.6, sf: 3.3, ch: 373, na: 124, ka: 126, ca: 50, fe: 1.2, mg: 10, va: 160, b12: 1.1, vd: 2, sv: [['1 egg', 50]] },
]);
add('healthy-snacks', 'vegetarian', [
  { n: 'Greek Yogurt Bowl', w: 'Strained yogurt', st: 'ready_to_eat', pop: 81, k: 95, pr: 7, cb: 9, fb: 0.8, su: 7, ft: 3, sf: 1.5, ch: 10, na: 45, ka: 150, ca: 90, fe: 0.2, sv: [['1 bowl', 150]], v: false, src: EST, ref: EST_REF },
  { n: 'Oats Bowl', w: 'Oatmeal', st: 'cooked', pop: 85, k: 100, pr: 4, cb: 15, fb: 1.8, su: 5, ft: 2.5, sf: 0.8, ch: 8, na: 45, ka: 150, ca: 90, fe: 0.7, sv: [['1 bowl', 200]], v: false, src: EST, ref: EST_REF },
]);

/* K. OILS & FATS */
add('oils-fats', 'vegan', [
  { n: 'Olive Oil', w: 'Olive oil', st: 'liquid', pop: 84, k: 884, pr: 0, cb: 0, fb: 0, su: 0, ft: 100, sf: 13.8, mf: 72.9, pf: 10.5, na: 2, ka: 1, ve: 14.4, vk: 60.2, sv: [['1 tsp', 4.5], ['1 tbsp', 13.5]] },
  { n: 'Coconut Oil', w: 'Coconut oil', st: 'liquid', pop: 82, k: 862, pr: 0, cb: 0, fb: 0, su: 0, ft: 100, sf: 82.5, na: 0, ve: 0.1, vk: 0.5, sv: [['1 tsp', 4.5], ['1 tbsp', 13.5]] },
  { n: 'Groundnut Oil', w: 'Peanut oil', st: 'liquid', pop: 76, k: 884, pr: 0, cb: 0, fb: 0, su: 0, ft: 100, sf: 17.7, mf: 48.3, pf: 32.7, ve: 15.7, sv: [['1 tsp', 4.5], ['1 tbsp', 13.5]] },
  { n: 'Sunflower Oil', w: 'Sunflower oil', st: 'liquid', pop: 80, k: 884, pr: 0, cb: 0, fb: 0, su: 0, ft: 100, sf: 10.1, mf: 27.6, pf: 59.9, ve: 41.1, sv: [['1 tsp', 4.5], ['1 tbsp', 13.5]] },
  { n: 'Sesame Oil', w: 'Sesame oil', st: 'liquid', pop: 73, k: 884, pr: 0, cb: 0, fb: 0, su: 0, ft: 100, sf: 14.2, mf: 39.7, pf: 41.7, ve: 1.4, vk: 13.1, sv: [['1 tsp', 4.5]] },
  { n: 'Mustard Oil', w: 'Mustard oil', st: 'liquid', pop: 78, k: 884, pr: 0, cb: 0, fb: 0, su: 0, ft: 100, sf: 11.6, mf: 57.7, pf: 26.6, ve: 3.1, vk: 0, sv: [['1 tsp', 4.5]] },
  { n: 'Rice Bran Oil', w: 'Rice bran oil', st: 'liquid', pop: 69, k: 884, pr: 0, cb: 0, fb: 0, su: 0, ft: 100, sf: 19.7, mf: 39.3, pf: 34.9, ve: 32.3, vk: 24.7, sv: [['1 tsp', 4.5]] },
]);

/* L. OTHER FOOD PRODUCTS */
add('other-products', 'vegetarian', [
  { n: 'Dark Chocolate', w: 'Dark chocolate', st: 'processed', pop: 88, k: 598, pr: 7.8, cb: 45.9, fb: 10.9, su: 24, ft: 42.6, sf: 24.5, ch: 3, na: 20, ka: 715, ca: 73, fe: 11.9, mg: 228, ve: 0.6, sv: [['1 square', 10]] },
  { n: 'Honey', w: 'Honey', st: 'processed', pop: 83, k: 304, pr: 0.3, cb: 82.4, fb: 0.2, su: 82.1, ft: 0, na: 4, ka: 52, ca: 6, fe: 0.4, vc: 0.5, sv: [['1 tbsp', 21], ['1 tsp', 7]] },
  { n: 'Jaggery', w: 'Jaggery', st: 'processed', pop: 80, k: 383, pr: 0.4, cb: 98, fb: 0, su: 96, ft: 0.1, na: 30, ka: 328, ca: 80, fe: 4.6, sv: [['1 tsp', 4.5]] },
  { n: 'Sugar', w: 'Sugar', st: 'processed', pop: 70, k: 387, pr: 0, cb: 100, fb: 0, su: 100, as: 100, ft: 0, na: 1, ka: 2, ca: 1, sv: [['1 tsp', 4]] },
  { n: 'Peanut Butter', w: 'Peanut butter', st: 'processed', pop: 90, k: 588, pr: 25.1, cb: 20, fb: 6, su: 9.2, ft: 50, sf: 10.3, mf: 24.6, pf: 15.6, na: 429, ka: 649, ca: 43, fe: 1.7, mg: 168, ve: 9.1, sv: [['1 tbsp', 16]] },
  { n: 'Jam', w: 'Fruit preserves', w2: 'Jam', st: 'processed', pop: 66, k: 278, pr: 0.4, cb: 68.9, fb: 1.1, su: 50, as: 45, ft: 0.1, na: 32, ka: 60, ca: 8, v: false, src: EST, ref: EST_REF, sv: [['1 tbsp', 20]] },
  { n: 'Tomato Sauce', w: 'Ketchup', w2: 'Tomato sauce', st: 'processed', pop: 76, k: 112, pr: 1.3, cb: 25.8, fb: 0.3, su: 21.8, as: 15, ft: 0.1, na: 907, ka: 382, ca: 15, fe: 0.4, vc: 4, v: false, src: EST, ref: EST_REF, sv: [['1 tbsp', 17]] },
  { n: 'Packaged Cereals', w: 'Corn flakes', st: 'processed', pop: 74, k: 357, pr: 7.5, cb: 84, fb: 3, su: 8, as: 6, ft: 0.4, sf: 0.1, na: 729, ka: 168, ca: 5, fe: 6.7, b1: 0.8, vc: 20, b12: 0, sv: [['1 cup', 28]], v: false, src: EST, ref: EST_REF },
  { n: 'Breakfast Products (Muesli)', w: 'Muesli', st: 'processed', pop: 71, k: 360, pr: 9, cb: 70, fb: 8, su: 18, ft: 6, sf: 1.2, na: 200, ka: 350, ca: 80, fe: 3, sv: [['1 cup', 55]], v: false, src: EST, ref: EST_REF },
  { n: 'Protein Powders', w: 'Whey protein', w2: 'Protein powder', st: 'processed', pop: 87, k: 380, pr: 75, cb: 10, fb: 2, su: 6, ft: 5, sf: 3, ch: 150, na: 300, ka: 500, ca: 400, b2: 0.5, b12: 1.5, sv: [['1 scoop', 30]], v: false, src: EST, ref: EST_REF },
]);
add('other-products', 'vegan', [
  { n: 'Soy Protein Isolate', w: 'Soy protein', st: 'processed', pop: 64, k: 335, pr: 88, cb: 0, fb: 0, su: 0, ft: 1, sf: 0.2, na: 900, ka: 50, ca: 200, fe: 10, sv: [['1 scoop', 30]], v: false, src: EST, ref: EST_REF },
]);

/* ---------- image metadata is added by fetch-images.mjs ---------- */
const missingImages = [];
function servingsFor(food) {
  const isLiquid = food.u === L;
  const cat = food.category;
  const list = [];
  if (isLiquid) list.push({ serving_name: '100 ml', quantity: 100, unit: 'ml', equivalent_grams: 100, equivalent_ml: 100, is_default: true });
  else list.push({ serving_name: '100 g', quantity: 100, unit: 'g', equivalent_grams: 100, equivalent_ml: null, is_default: true });
  const base = food.sv || [];
  for (const [name, grams] of base) {
    list.push({ serving_name: name, quantity: 1, unit: name.toLowerCase().includes('tbsp') ? 'tbsp' : name.toLowerCase().includes('tsp') ? 'tsp' : name.toLowerCase().includes('glass') ? 'glass' : name.toLowerCase().includes('cup') ? 'cup' : 'serving', equivalent_grams: grams, equivalent_ml: isLiquid ? grams : null, is_default: false });
  }
  if (cat === 'oils-fats' && !base.length) {
    list.push({ serving_name: '1 tsp', quantity: 1, unit: 'tsp', equivalent_grams: 4.5, equivalent_ml: null, is_default: false }, { serving_name: '1 tbsp', quantity: 1, unit: 'tbsp', equivalent_grams: 13.5, equivalent_ml: null, is_default: false });
  }
  if (!isLiquid && !base.length && (cat === 'nuts-seeds')) {
    list.push({ serving_name: '1 handful', quantity: 1, unit: 'handful', equivalent_grams: 28, equivalent_ml: null, is_default: false });
  }
  if (['milk-dairy'].includes(cat) && !isLiquid && !base.length) {
    list.push({ serving_name: '1 katori', quantity: 1, unit: 'katori', equivalent_grams: 100, equivalent_ml: null, is_default: false });
  }
  return list;
}

function benefitsFor(food) {
  const out = [];
  if (food.pr >= 10) out.push({ title: 'Protein source', description: `${food.n} provides about ${food.pr} g of protein per 100 g. Protein supports muscle repair and growth.`, evidence_reference: food.ref || USDA_REF });
  if (food.fb >= 5) out.push({ title: 'Dietary fibre', description: `About ${food.fb} g of fibre per 100 g. Fibre supports digestion and helps you feel full.`, evidence_reference: food.ref || USDA_REF });
  if ((food.vc || 0) >= 20) out.push({ title: 'Vitamin C', description: `Provides about ${food.vc} mg of vitamin C per 100 g. Vitamin C supports the immune system and skin.`, evidence_reference: food.ref || USDA_REF });
  if ((food.ca || 0) >= 150) out.push({ title: 'Calcium', description: `Provides about ${food.ca} mg of calcium per 100 g. Calcium supports bones and teeth.`, evidence_reference: food.ref || USDA_REF });
  if ((food.fe || 0) >= 2) out.push({ title: 'Iron', description: `Provides about ${food.fe} mg of iron per 100 g. Iron helps carry oxygen in the blood.`, evidence_reference: food.ref || USDA_REF });
  if ((food.ka || 0) >= 300) out.push({ title: 'Potassium', description: `Provides about ${food.ka} mg of potassium per 100 g. Potassium supports normal blood pressure.`, evidence_reference: food.ref || USDA_REF });
  if (!out.length) out.push({ title: 'Low energy density', description: `${food.n} gives about ${food.k} kcal per 100 g, so it can fit a balanced plate with other foods.`, evidence_reference: food.ref || USDA_REF });
  return out;
}

function slugify(s) {
  return s.toLowerCase().replace(/&/g, 'and').replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '');
}

const seen = new Set();
const foods = [];
for (const food of d) {
  const verified = food.v !== undefined ? food.v : true;
  const source = food.src || (food.category === 'indian-foods' ? IFCT : USDA);
  const ref = food.ref || (food.category === 'indian-foods' ? IFCT_REF : USDA_REF);
  const diet = food.diet || food.g;
  const slug = slugify(food.n);
  if (seen.has(slug)) { console.warn('duplicate slug skipped', food.n); continue; }
  seen.add(slug);
  foods.push({
    category_slug: food.category, name: food.n, slug, description: food.desc || describe(food),
    scientific_name: food.sci || null, food_type: ['indian-foods', 'healthy-snacks', 'smoothies-drinks', 'other-products'].includes(food.category) ? (food.category === 'other-products' ? 'processed' : 'composite') : 'generic',
    dietary_type: diet, preparation_state: food.st || 'raw', per_unit: food.u === L ? '100ml' : '100g',
    image_url: null, image_source: null, image_attribution: null, image_license: null,
    calories: food.k ?? null, protein: food.pr ?? null, carbohydrates: food.cb ?? null, dietary_fiber: food.fb ?? null,
    total_sugars: food.su ?? null, added_sugars: food.as ?? null, total_fat: food.ft ?? null, saturated_fat: food.sf ?? null,
    monounsaturated_fat: food.mf ?? null, polyunsaturated_fat: food.pf ?? null, cholesterol: food.ch ?? null, sodium: food.na ?? null,
    potassium: food.ka ?? null, calcium: food.ca ?? null, iron: food.fe ?? null, magnesium: food.mg ?? null,
    vitamin_a: food.va ?? null, vitamin_b1: food.b1 ?? null, vitamin_b2: food.b2 ?? null, vitamin_b6: food.b6 ?? null, vitamin_b12: food.b12 ?? null,
    vitamin_c: food.vc ?? null, vitamin_d: food.vd ?? null, vitamin_e: food.ve ?? null, vitamin_k: food.vk ?? null,
    data_source: source, source_reference: ref, data_updated_at: '2026-01-01', is_verified: verified, is_active: true, popularity: food.pop || 50,
    serving_sizes: servingsFor(food), benefits: benefitsFor({ ...food, ref }),
  });
}
function describe(food) {
  const unit = food.u === L ? '100 ml' : '100 g';
  const state = (food.st || 'raw').replace(/_/g, ' ');
  const dietText = (food.diet || food.g) === 'non_vegetarian' ? 'non-vegetarian' : (food.diet || food.g);
  return `${food.n} is a ${dietText} food (${state}). Nutrition values are shown per ${unit} edible portion.`;
}

foods.sort((a, b) => a.category_slug.localeCompare(b.category_slug) || a.name.localeCompare(b.name));

const out = {
  generated_at: new Date().toISOString(),
  categories: categories.map((c, i) => ({ ...c, display_order: i + 1 })),
  foods,
};
fs.mkdirSync(path.dirname(OUT), { recursive: true });
fs.writeFileSync(OUT, JSON.stringify(out, null, 2));
console.log(`wrote ${foods.length} foods in ${categories.length} categories -> ${OUT}`);
const withImg = foods.filter((f) => f.image_url).length;
const verified = foods.filter((f) => f.is_verified).length;
console.log(`images: ${withImg}/${foods.length}, verified: ${verified}, unverified: ${foods.length - verified}`);
