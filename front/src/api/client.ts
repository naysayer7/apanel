import router from '@/router'

const API_BASE_URL = '/api'
const AUTH_URL = '/auth'
const LOGIN_PATH = '/login'

/** Statuses meaning that the session is missing or no longer valid, e.g. after the server restarted */
const AUTH_ERROR_STATUSES = [401, 403]

export interface ApiErrorResponse {
  status: number
  message: string
  details?: string
}

/** A cancelled `signal` rejects with the browser's AbortError, not an ApiErrorResponse */
export async function get(url: string, signal?: AbortSignal) {
  return request(url, { method: 'GET', signal })
}

export async function post(url: string, body: unknown) {
  return request(url, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(body),
  })
}

/**
 * Posts a form with upload progress, which fetch can't report. Errors and expired sessions
 * are handled like the other requests. `onProgress` gets the sent fraction, 0 to 1.
 */
export function postWithProgress(
  url: string,
  body: FormData,
  onProgress: (fraction: number) => void,
  signal?: AbortSignal,
) {
  return new Promise<Response>((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open('POST', API_BASE_URL + url)
    xhr.upload.addEventListener('progress', (e) => {
      if (e.lengthComputable) onProgress(e.loaded / e.total)
    })
    xhr.addEventListener('load', () =>
      resolve(new Response(xhr.responseText, { status: xhr.status, statusText: xhr.statusText })),
    )
    xhr.addEventListener('error', () => {
      const error: ApiErrorResponse = { status: 0, message: 'Server is unreachable' }
      reject(error)
    })
    xhr.addEventListener('abort', () => {
      const error: ApiErrorResponse = { status: 0, message: 'Upload cancelled' }
      reject(error)
    })
    signal?.addEventListener('abort', () => xhr.abort())
    xhr.send(body)
  }).then((response) => handleResponse(url, response))
}

export async function getStream(url: string, signal: AbortSignal) {
  const response = await fetchResponse(url, { signal })
  if (!response.ok) await handleResponse(url, response)
  if (!response.body) throw new Error('Empty stream response')
  return { stream: response.body, headers: response.headers }
}

async function request(url: string, init: RequestInit) {
  return handleResponse(url, await fetchResponse(url, init))
}

async function fetchResponse(url: string, init: RequestInit) {
  try {
    return await fetch(API_BASE_URL + url, init)
  } catch (e) {
    // Cancelled by the caller, who knows it isn't a server problem
    if (init.signal?.aborted) return Promise.reject(e)
    const error: ApiErrorResponse = {
      status: 0,
      message: 'Server is unreachable',
      details: (e as Error).message,
    }
    return Promise.reject(error)
  }
}

async function handleResponse(url: string, response: Response) {
  let data = null
  try {
    data = await response.json()
  } catch {
    // Not every response has a JSON body (e.g. 429 from the rate limiter)
  }
  if (!response.ok) {
    // A failed login is reported to the login form instead
    if (AUTH_ERROR_STATUSES.includes(response.status) && url !== AUTH_URL) {
      redirectToLogin()
      // The page is replaced by the login form, so callers are left waiting
      // instead of showing an error for a moment
      return new Promise<never>(() => {})
    }

    const error: ApiErrorResponse = {
      status: response.status,
      message: data?.message || response.statusText || 'An error occurred',
      details: data?.details || undefined,
    }
    return Promise.reject(error)
  }
  return data
}

function redirectToLogin() {
  const current = router.currentRoute.value
  if (current.path === LOGIN_PATH) return
  router.replace({ path: LOGIN_PATH, query: { redirect: current.fullPath } })
}
