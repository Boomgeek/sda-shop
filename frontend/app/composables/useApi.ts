// ตัวช่วยเรียก API ของ backend
// - ใส่ baseURL จาก runtimeConfig.public.apiBase
// - แนบ Authorization: Bearer <token> ถ้า login แล้ว
// - แปลง error ทุกแบบให้เป็น ApiError ที่หน้าเว็บแสดงผลได้

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message)
  }
}

type Method = 'GET' | 'POST' | 'PATCH' | 'DELETE'

interface RequestOptions {
  method?: Method
  // FormData ใช้ตอนส่งไฟล์ นอกนั้นส่งเป็น object แล้วกลายเป็น JSON
  body?: Record<string, unknown> | FormData
  query?: Record<string, string | number | undefined>
}

function toApiError(e: unknown): ApiError {
  const err = e as {
    response?: { status?: number }
    statusCode?: number
    data?: { error?: { code?: string; message?: string } }
  }
  const status = err?.response?.status ?? err?.statusCode ?? 0
  if (!status) {
    return new ApiError(
      0,
      'network_error',
      'ต่อ backend ไม่ได้ (backend ยังไม่รัน หรือติด CORS) ลองเปิด Network tab ดู',
    )
  }
  const code = err.data?.error?.code ?? 'http_' + status
  const message =
    err.data?.error?.message ??
    (status === 404 ? 'ยังไม่มีเส้น API นี้ใน backend' : 'API ตอบกลับด้วย error')
  return new ApiError(status, code, message)
}

export function useApi() {
  const config = useRuntimeConfig()
  const { token } = useAuth()

  async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
    try {
      return await $fetch<T>(path, {
        baseURL: config.public.apiBase as string,
        method: options.method ?? 'GET',
        body: options.body,
        query: options.query,
        headers: token.value ? { Authorization: `Bearer ${token.value}` } : {},
      })
    } catch (e) {
      throw toApiError(e)
    }
  }

  return { request }
}

// โหลดข้อมูลตอนเปิดหน้า และโหลดใหม่เมื่อค่าใน watch เปลี่ยน
// fallback (ไม่บังคับ): ข้อมูลตัวอย่างที่ใช้แทน เมื่อ backend ยังไม่มีเส้นนี้ (404) หรือต่อไม่ได้
//   ตอนนั้น placeholder = true และ error ยังเก็บไว้ ให้ ApiState แปะป้าย "ข้อมูลตัวอย่าง"
export function useApiData<T>(
  loader: () => Promise<T>,
  watchSources: unknown[] = [],
  fallback?: () => T | null,
) {
  const data = ref<T | null>(null) as Ref<T | null>
  const error = ref<ApiError | null>(null)
  const pending = ref(true)
  const placeholder = ref(false)

  async function refresh() {
    pending.value = true
    error.value = null
    placeholder.value = false
    try {
      data.value = await loader()
    } catch (e) {
      error.value = e instanceof ApiError ? e : new ApiError(0, 'unknown', String(e))
      const sample = fallback && (error.value.status === 404 || error.value.status === 0) ? fallback() : null
      data.value = sample
      placeholder.value = sample !== null
    } finally {
      pending.value = false
    }
  }

  onMounted(refresh)
  if (watchSources.length) watch(watchSources as never, refresh)

  return { data, error, pending, placeholder, refresh }
}
