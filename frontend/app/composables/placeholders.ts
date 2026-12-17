// ข้อมูลตัวอย่าง (placeholder) ไว้แสดงแทนตอนที่ backend ยังไม่มีเส้นนั้น (404) หรือยังไม่ได้รัน
// รูปแบบตรงกับ types.ts และแท็บ Docs ใน Bruno แต่ค่าตั้งใจให้ต่างจากของจริงใน db/seed/seed.sql
// ชื่อขึ้นว่า "ตัวอย่าง" รูปเป็นสีเทา และราคาเป็นเลขกลม พอ API ใช้ได้จะเห็นทันทีว่าหน้าเปลี่ยนเป็นข้อมูลจริง
import type { Cart, Category, Order, Paged, Product } from './types'
import type { AuthUser } from './useAuth'

export const PH_CATEGORIES: Category[] = [1, 2, 3, 4].map((n) => ({
  id: 900 + n,
  slug: `sample-category-${n}`,
  name: `หมวดตัวอย่าง ${n}`,
}))

// สินค้าตัวอย่าง 12 ชิ้น หมวดละ 3 ชิ้น ชิ้นแรกของหมวดเป็นสินค้าแนะนำ และชิ้นที่ 11 สินค้าหมด
// id เริ่มที่ 901 จะได้ไม่ชนกับ id ของสินค้าจริงในฐานข้อมูล
export const PH_PRODUCTS: Product[] = Array.from({ length: 12 }, (_, i) => ({
  id: 901 + i,
  slug: `sample-product-${i + 1}`,
  name: `สินค้าตัวอย่าง ${i + 1}`,
  description: 'คำอธิบายสินค้าตัวอย่าง ข้อมูลจริงจะมาจาก API',
  price_satang: (i + 1) * 10000,
  stock: i === 10 ? 0 : 10,
  image_url: '/images/placeholder.svg',
  is_featured: i % 3 === 0,
  category: PH_CATEGORIES[Math.floor(i / 3)]!,
}))

// เส้น 3: กรองและแบ่งหน้าแบบเดียวกับที่ backend จะทำ
export function phProductPage(page: number, limit: number, category?: string, q?: string): Paged<Product> {
  // เลือกหมวดจริงมา (เส้น 2 ใช้ได้แล้ว แต่เส้น 3 ยัง) ให้แสดงสินค้าตัวอย่างทั้งหมด
  const known = PH_CATEGORIES.some((c) => c.slug === category)
  const all = PH_PRODUCTS.filter(
    (p) => (!known || p.category.slug === category) && (!q || p.name.includes(q) || p.description.includes(q)),
  )
  return { data: all.slice((page - 1) * limit, page * limit), meta: { page, limit, total: all.length } }
}

export const PH_ME: AuthUser = { id: 901, email: 'customer@sample.test', name: 'ลูกค้าตัวอย่าง', role: 'customer' }

const p = (slug: string) => PH_PRODUCTS.find((x) => x.slug === slug)!
const line = (slug: string, quantity: number) => {
  const x = p(slug)
  return { product_id: x.id, slug: x.slug, name: x.name, image_url: x.image_url, price_satang: x.price_satang, quantity, stock: x.stock }
}
const cartItems = [line('sample-product-1', 2), line('sample-product-4', 1)]
export const PH_CART: Cart = {
  items: cartItems,
  total_satang: cartItems.reduce((s, i) => s + i.price_satang * i.quantity, 0),
}

function order(id: number, status: Order['status'], created_at: string, lines: [string, number][], customer?: Order['customer']): Order {
  const items = lines.map(([slug, quantity]) => ({ product_id: p(slug).id, product_name: p(slug).name, price_satang: p(slug).price_satang, quantity }))
  return { id, status, created_at, items, total_satang: items.reduce((s, i) => s + i.price_satang * i.quantity, 0), ...(customer ? { customer } : {}) }
}

// คำสั่งซื้อของฉัน (ใหม่สุดอยู่บน)
export const PH_ORDERS: Order[] = [
  order(902, 'pending', '2026-01-02T09:00:00+07:00', [['sample-product-1', 2], ['sample-product-2', 1]]),
  order(901, 'completed', '2026-01-01T09:00:00+07:00', [['sample-product-3', 1]]),
]

// หลังร้าน: เห็นของทุกคน พร้อมบอกว่าใครสั่ง
const customer1 = { id: 901, name: 'ลูกค้าตัวอย่าง 1', email: 'customer1@sample.test' }
const customer2 = { id: 902, name: 'ลูกค้าตัวอย่าง 2', email: 'customer2@sample.test' }
export const PH_ADMIN_ORDERS: Order[] = [
  order(903, 'paid', '2026-01-03T09:00:00+07:00', [['sample-product-4', 3]], customer2),
  { ...PH_ORDERS[0]!, customer: customer1 },
  { ...PH_ORDERS[1]!, customer: customer1 },
]
