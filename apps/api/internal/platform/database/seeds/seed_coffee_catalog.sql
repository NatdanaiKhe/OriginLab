-- Seed product categories (idempotent: skip if category name already exists)
INSERT INTO product_categories (name, description, is_active)
SELECT v.name, v.description, TRUE
FROM (VALUES
  ('Beans 250g', 'Single-origin and signature house blends roasted to order in 250g valve bags.'),
  ('Beans 1kg', 'Whole-bean 1kg roaster bags for daily brewers, studios, and espresso bars.'),
  ('Brewing Gear', 'Precision pour-over drippers, burr grinders, kettles, and scales.'),
  ('Mugs', 'Hand-thrown stoneware mugs, tasting cups, and glass servers.'),
  ('Merch', 'OriginLab roastery apparel, canvas totes, and coffee accessories.')
) AS v(name, description)
WHERE NOT EXISTS (
  SELECT 1 FROM product_categories pc WHERE pc.name = v.name
);

-- Seed 18 coffee products across all 5 categories (prices in THB satang, idempotent)
INSERT INTO products (id, name, description, price, stock_on_hand, image_url, is_active, category_id)
SELECT
  v.id::uuid,
  v.name,
  v.description,
  v.price,
  v.stock_on_hand,
  v.image_url,
  TRUE,
  (
    SELECT pc.id
    FROM product_categories pc
    WHERE pc.name = v.category_name
    ORDER BY pc.is_active DESC, pc.id ASC
    LIMIT 1
  )
FROM (VALUES
  -- Beans 250g
  (
    '10000000-0000-4000-8000-000000000001',
    'Beans 250g',
    'Doi Pangkhon Washed (250g)',
    'Origin: Chiang Rai, Thailand | Roast: Light-Medium | Tasting Notes: Red plum, wildflower honey, jasmine blossom, crisp citrus finish.',
    42000,
    34,
    'https://images.unsplash.com/photo-1616074569487-d129daddd3a4?auto=format&fit=crop&w=800&q=80'
  ),
  (
    '10000000-0000-4000-8000-000000000002',
    'Beans 250g',
    'Ethiopia Yirgacheffe Worka (250g)',
    'Origin: Gedeb, Ethiopia | Roast: Light | Tasting Notes: Bergamot, white peach, honeysuckle, silky tea-like body.',
    54000,
    4,
    'https://images.unsplash.com/photo-1761936513644-cbc5f3207139?auto=format&fit=crop&w=800&q=80'
  ),
  (
    '10000000-0000-4000-8000-000000000003',
    'Beans 250g',
    'Colombia Huila Pink Bourbon (250g)',
    'Origin: Huila, Colombia | Roast: Light-Medium | Tasting Notes: Blood orange, raspberry jam, panela sugar, bright acidity.',
    58000,
    22,
    'https://images.unsplash.com/photo-1775434779476-341b758be27a?auto=format&fit=crop&w=800&q=80'
  ),
  (
    '10000000-0000-4000-8000-000000000004',
    'Beans 250g',
    'Mae Taeng Natural Anaerobic (250g)',
    'Origin: Chiang Mai, Thailand | Roast: Light | Tasting Notes: Tropical mango, cacao nibs, ripe strawberry, winey sweetness.',
    62000,
    3,
    'https://images.unsplash.com/photo-1561766859-f29422062842?auto=format&fit=crop&w=800&q=80'
  ),
  (
    '10000000-0000-4000-8000-000000000005',
    'Beans 250g',
    'OriginLab House Espresso Blend (250g)',
    'Origin: Thailand & Brazil | Roast: Medium-Dark | Tasting Notes: Dark chocolate, toasted hazelnut, caramel, velvety crema.',
    38000,
    48,
    'https://images.unsplash.com/photo-1631644070178-4ff7c0d3ee38?auto=format&fit=crop&w=800&q=80'
  ),
  (
    '10000000-0000-4000-8000-000000000006',
    'Beans 250g',
    'Guatemala Antigua Honey (250g)',
    'Origin: Sacatepequez, Guatemala | Roast: Medium | Tasting Notes: Milk chocolate, roasted almond, baked apple, balanced sweetness.',
    49000,
    19,
    'https://images.unsplash.com/photo-1590093217544-da597729d81a?auto=format&fit=crop&w=800&q=80'
  ),

  -- Beans 1kg
  (
    '10000000-0000-4000-8000-000000000007',
    'Beans 1kg',
    'OriginLab House Espresso Blend (1kg)',
    'Origin: Thailand & Brazil | Roast: Medium-Dark | Tasting Notes: Dark chocolate, toasted hazelnut, caramel, syrupy espresso body.',
    125000,
    25,
    'https://images.unsplash.com/photo-1604931904196-8e49ab6bf656?auto=format&fit=crop&w=800&q=80'
  ),
  (
    '10000000-0000-4000-8000-000000000008',
    'Beans 1kg',
    'Doi Chang Classic Filter (1kg)',
    'Origin: Chiang Rai, Thailand | Roast: Medium | Tasting Notes: Cane sugar, roasted macadamia, sweet tangerine, clean finish.',
    139000,
    2,
    'https://images.unsplash.com/photo-1690983324988-bbceeeecbe58?auto=format&fit=crop&w=800&q=80'
  ),
  (
    '10000000-0000-4000-8000-000000000009',
    'Beans 1kg',
    'Brazil Cerrado Sweet Bourbon (1kg)',
    'Origin: Minas Gerais, Brazil | Roast: Medium-Dark | Tasting Notes: Praline, cocoa powder, dried fig, low-acidity daily drinker.',
    129000,
    16,
    'https://images.unsplash.com/photo-1693570860207-93de69ecca3f?auto=format&fit=crop&w=800&q=80'
  ),

  -- Brewing Gear
  (
    '10000000-0000-4000-8000-000000000010',
    'Brewing Gear',
    'Ceramic V60 Pour-Over Dripper (02)',
    'Ribbed spiral ceramic cone for 1-4 cups with high thermal retention and even filter extraction.',
    79000,
    28,
    'https://images.unsplash.com/photo-1750378626749-bda23e8afab4?auto=format&fit=crop&w=800&q=80'
  ),
  (
    '10000000-0000-4000-8000-000000000011',
    'Brewing Gear',
    'Precision Gooseneck Pour Kettle (800ml)',
    'Matte black stainless steel gooseneck kettle with counterbalanced handle and built-in lid thermometer.',
    189000,
    3,
    'https://images.unsplash.com/photo-1594213114663-d94db9b17125?auto=format&fit=crop&w=800&q=80'
  ),
  (
    '10000000-0000-4000-8000-000000000012',
    'Brewing Gear',
    '38mm CNC Manual Burr Grinder',
    'Aerospace-grade aluminum hand grinder with 38mm stainless steel heptagonal burrs and 36-click stepped adjustment.',
    249000,
    14,
    'https://images.unsplash.com/photo-1532443888773-3ba2e09f17c9?auto=format&fit=crop&w=800&q=80'
  ),
  (
    '10000000-0000-4000-8000-000000000013',
    'Brewing Gear',
    'Digital Brew Scale with Timer',
    '0.1g precision waterproof espresso and pour-over scale with auto-tare, flow-rate timer, and USB-C rechargeable battery.',
    145000,
    21,
    'https://images.unsplash.com/photo-1637133390319-f2f885dd5f49?auto=format&fit=crop&w=800&q=80'
  ),

  -- Mugs
  (
    '10000000-0000-4000-8000-000000000014',
    'Mugs',
    'Hand-Thrown Stoneware Pour Mug (280ml)',
    'Speckled raw-clay stoneware mug glazed in warm oat, crafted by Chiang Mai ceramicists.',
    59000,
    5,
    'https://images.unsplash.com/photo-1582529025473-d826a9c0c7f2?auto=format&fit=crop&w=800&q=80'
  ),
  (
    '10000000-0000-4000-8000-000000000015',
    'Mugs',
    'Double-Walled Borosilicate Tasting Cup (180ml)',
    'Heat-insulated clear tasting glass shaped to concentrate volatile aromatics for filter coffee.',
    42000,
    32,
    'https://images.unsplash.com/photo-1561890704-ece9173b7a24?auto=format&fit=crop&w=800&q=80'
  ),
  (
    '10000000-0000-4000-8000-000000000016',
    'Mugs',
    'Range Glass Coffee Server (600ml)',
    'Heat-resistant borosilicate glass carafe with volume markings and drip-free spout.',
    65000,
    18,
    'https://images.unsplash.com/photo-1795035431588-bb65da60fbfe?auto=format&fit=crop&w=800&q=80'
  ),

  -- Merch
  (
    '10000000-0000-4000-8000-000000000017',
    'Merch',
    'OriginLab Heavyweight Canvas Tote',
    '14oz unbleached cotton canvas tote with screen-printed roastery stamp and interior bottle pocket.',
    49000,
    40,
    'https://images.unsplash.com/photo-1572196284554-4e321b0e7e0b?auto=format&fit=crop&w=800&q=80'
  ),
  (
    '10000000-0000-4000-8000-000000000018',
    'Merch',
    'Roastery Heavyweight Washed Tee',
    '260gsm combed cotton boxy-fit t-shirt in charcoal ink with minimalist OriginLab back print.',
    89000,
    2,
    'https://images.unsplash.com/photo-1610502778270-c5c6f4c7d575?auto=format&fit=crop&w=800&q=80'
  )
) AS v(id, category_name, name, description, price, stock_on_hand, image_url)
ON CONFLICT (id) DO UPDATE SET
  image_url = EXCLUDED.image_url,
  updated_at = now();
