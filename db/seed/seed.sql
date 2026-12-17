-- seed.sql : ข้อมูลตัวอย่างของร้าน (รันซ้ำกี่ครั้งก็ได้ เพราะใช้ ON CONFLICT DO NOTHING)

INSERT INTO categories (slug, name) VALUES
    ('coffee',      'กาแฟ'),
    ('tea',         'ชา'),
    ('snacks',      'ขนม'),
    ('accessories', 'อุปกรณ์')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO products (category_id, slug, name, description, price_satang, stock, image_url, is_featured)
SELECT c.id, p.slug, p.name, p.description, p.price_satang, p.stock, p.image_url, p.is_featured
FROM (VALUES
    ('coffee',      'doi-chang-arabica',  'กาแฟอาราบิก้าดอยช้าง 250 กรัม', 'คั่วกลาง หอมถั่วและช็อกโกแลต',           32000, 40, '/images/products/doi-chang-arabica.jpg', true),
    ('coffee',      'chiang-rai-espresso','เอสเพรสโซ่เบลนด์เชียงราย 500 กรัม', 'คั่วเข้ม เหมาะกับนมสด',                 45000, 25, '/images/products/chiang-rai-espresso.jpg', false),
    ('coffee',      'cold-brew-bottle',   'โคลด์บรูว์ขวด 350 มล.',          'สกัดเย็น 18 ชั่วโมง',                     8900, 60, '/images/products/cold-brew-bottle.jpg', true),
    ('tea',         'thai-milk-tea-mix',  'ชาไทยปรุงสำเร็จ 400 กรัม',       'สูตรเข้มข้นแบบร้านดัง',                  15900, 80, '/images/products/thai-milk-tea-mix.jpg', true),
    ('tea',         'jasmine-green-tea',  'ชาเขียวมะลิ 50 ซอง',             'ชาเขียวกลิ่นมะลิอ่อน ๆ',                 12900, 35, '/images/products/jasmine-green-tea.jpg', false),
    ('tea',         'butterfly-pea-tea',  'ชาดอกอัญชัน 30 กรัม',            'ดอกอัญชันอบแห้ง ใส่มะนาวเปลี่ยนสี',       9900,  50, '/images/products/butterfly-pea-tea.jpg', false),
    ('snacks',      'durian-chips',       'ทุเรียนทอดกรอบ 100 กรัม',        'หมอนทองจันทบุรี ทอดกรอบ',                19900, 20, '/images/products/durian-chips.jpg', true),
    ('snacks',      'mango-sticky-bar',   'ข้าวเหนียวมะม่วงอบแห้ง',          'ขนมทานเล่นรสมะม่วงน้ำดอกไม้',             5900,  100,'/images/products/mango-sticky-bar.jpg', false),
    ('snacks',      'cashew-honey',       'เม็ดมะม่วงหิมพานต์อบน้ำผึ้ง 200 กรัม', 'เม็ดใหญ่ จากระนอง',                   22900, 30, '/images/products/cashew-honey.jpg', false),
    ('accessories', 'drip-kettle',        'กาดริปคอห่าน 600 มล.',           'สแตนเลส คุมสายน้ำได้แม่น',               69000, 10, '/images/products/drip-kettle.jpg', true),
    ('accessories', 'ceramic-mug',        'แก้วเซรามิกลายช้าง',             'ทำมือจากลำปาง ความจุ 300 มล.',           25000, 0,  '/images/products/ceramic-mug.jpg', false),
    ('accessories', 'paper-filter',       'กระดาษกรองกาแฟ 100 แผ่น',        'ขนาด 02 ใช้กับดริปเปอร์ทรงกรวย',          7900,  120,'/images/products/paper-filter.jpg', false)
) AS p(category_slug, slug, name, description, price_satang, stock, image_url, is_featured)
JOIN categories c ON c.slug = p.category_slug
ON CONFLICT (slug) DO NOTHING;

-- ใครเคยใส่ข้อมูลตัวอย่างชุดเก่าที่รูปเป็นไอคอนหมวด ให้เปลี่ยนเป็นรูปสินค้าจริง
-- แก้เฉพาะสินค้าตัวอย่างที่ยังใช้รูปเดิม รูปที่ admin เปลี่ยนเองแล้วไม่ถูกทับ
UPDATE products SET image_url = '/images/products/' || slug || '.jpg'
WHERE image_url IN ('/images/coffee.svg', '/images/tea.svg', '/images/snack.svg', '/images/accessory.svg')
  AND slug IN ('doi-chang-arabica', 'chiang-rai-espresso', 'cold-brew-bottle',
               'thai-milk-tea-mix', 'jasmine-green-tea', 'butterfly-pea-tea',
               'durian-chips', 'mango-sticky-bar', 'cashew-honey',
               'drip-kettle', 'ceramic-mug', 'paper-filter');

-- admin สำหรับทดสอบตอนพัฒนาเท่านั้น (รหัสผ่านจะบอกในคอร์สตอนทำส่วนหลังร้าน)
INSERT INTO users (email, password_hash, name, role) VALUES
    ('admin@sda-shop.dev', '$2a$10$5taLnOO98veWS5Ek.N/aQ.cLdv2PFlBU77AGxN2xXA5Ox63XRoPYy', 'แอดมินร้าน', 'admin')
ON CONFLICT (email) DO NOTHING;

-- ---------------------------------------------------------------------------
-- ข้อมูลตัวอย่างสำหรับโมดูล 5 (คำสั่งซื้อและหลังร้าน)
-- ทำให้เส้นหลังร้านมีของให้เห็นตั้งแต่รันครั้งแรก และมีครบทุกกรณีที่ใช้สอน
--
--   ลูกค้าตัวอย่าง 2 คน รหัสผ่าน password1234 ทั้งคู่
--     malee@example.com  คำสั่งซื้อ 3 ใบ (completed, shipped, cancelled)
--     napa@example.com   คำสั่งซื้อ 2 ใบ (paid, pending)
--   ไม่ใส่ somchai@example.com เพราะ Bruno เส้น 05 สมัครด้วยอีเมลนี้และต้องได้ 201
--   ตะกร้าและคำสั่งซื้อของ somchai จึงเริ่มว่าง แล้วค่อยเกิดจาก Bruno เส้น 09 และ 12
--   คำสั่งซื้อรวม 5 ใบ ครบทั้ง 5 สถานะ ให้หน้าหลังร้านเห็นทุกป้าย
--   ใบที่ completed ของ malee ซื้อกาแฟดอยช้างตอน 290 บาท (ตอนนี้ 320 บาท)
--     ไว้ชี้ว่าคำสั่งซื้อเก็บราคา ณ วันที่สั่ง ไม่เปลี่ยนตามราคาใหม่
--   คำสั่งซื้อของคนอื่นไว้ลองเปิดด้วย token ของ somchai (ต้องได้ 404)
--   สินค้าที่ใช้ทดสอบสต็อก: แก้วเซรามิกลายช้าง (stock 0)
--
-- รันซ้ำได้: ผู้ใช้ใช้ ON CONFLICT DO NOTHING
-- คำสั่งซื้อจะใส่ให้เฉพาะลูกค้าที่ยังไม่มีคำสั่งซื้อเลย จึงไม่เพิ่มซ้ำทุกครั้งที่รัน
-- ---------------------------------------------------------------------------

INSERT INTO users (email, password_hash, name, role) VALUES
    ('malee@example.com', '$2a$10$IL1of9qI40LremJCzlALo.kxK8aGoBychGK6jM9zIK6DJsIPY7/62', 'มาลี ศรีสุข', 'customer'),
    ('napa@example.com',  '$2a$10$IL1of9qI40LremJCzlALo.kxK8aGoBychGK6jM9zIK6DJsIPY7/62', 'นภา ใจงาม',  'customer')
ON CONFLICT (email) DO NOTHING;

-- คำสั่งซื้อตัวอย่าง: หนึ่งแถวใน items = สินค้าหนึ่งบรรทัด (ref บอกว่าอยู่ใบไหน)
-- ยอดรวมของแต่ละใบคำนวณจาก items เอง จึงตรงกันเสมอ
WITH sample_orders (ref, email, status, days_ago) AS (
    VALUES
        (1, 'malee@example.com', 'completed', 14),
        (2, 'malee@example.com', 'cancelled',  7),
        (3, 'malee@example.com', 'shipped',    3),
        (4, 'napa@example.com',  'paid',       2),
        (5, 'napa@example.com',  'pending',    1)
),
sample_items (ref, slug, price_satang, quantity) AS (
    VALUES
        (1, 'doi-chang-arabica',   29000, 1),  -- ราคาตอนสั่ง 290 บาท (ปัจจุบัน 320 บาท)
        (1, 'paper-filter',         7900, 2),
        (2, 'chiang-rai-espresso', 45000, 1),
        (3, 'durian-chips',        19900, 1),
        (4, 'jasmine-green-tea',   12900, 2),
        (5, 'drip-kettle',         69000, 1),
        (5, 'ceramic-mug',         25000, 2)
),
-- ใส่ให้เฉพาะลูกค้าที่ยังไม่มีคำสั่งซื้อ
todo AS (
    SELECT so.ref, u.id AS user_id, so.status, so.days_ago
    FROM sample_orders so
    JOIN users u ON u.email = so.email
    WHERE NOT EXISTS (SELECT 1 FROM orders o WHERE o.user_id = u.id)
),
new_orders AS (
    INSERT INTO orders (user_id, status, total_satang, created_at, updated_at)
    SELECT t.user_id, t.status,
           (SELECT sum(si.price_satang * si.quantity) FROM sample_items si WHERE si.ref = t.ref),
           now() - make_interval(days => t.days_ago),
           now() - make_interval(days => t.days_ago)
    FROM todo t
    ORDER BY t.days_ago DESC
    RETURNING id, user_id, created_at
)
INSERT INTO order_items (order_id, product_id, product_name, price_satang, quantity)
SELECT n.id, p.id, p.name, si.price_satang, si.quantity
FROM new_orders n
JOIN todo t ON t.user_id = n.user_id
           AND n.created_at = now() - make_interval(days => t.days_ago)
JOIN sample_items si ON si.ref = t.ref
JOIN products p ON p.slug = si.slug;
