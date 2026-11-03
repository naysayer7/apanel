import router from '@/router'

const API_BASE_URL = '/api'

export interface ApiErrorResponse {
  status: number
  message: string
  details?: string
}

export async function get(url: string) {
  url = API_BASE_URL + url
  const response = await fetch(url, {
    method: 'GET',
  })
  return handleResponse(response)
}

export async function post(url: string, body: unknown) {
  url = API_BASE_URL + url
  const response = await fetch(url, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(body),
  })
  return handleResponse(response)
}

async function handleResponse(response: Response) {
  let data = null
  try {
    data = await response.json()
  } catch {
    // Not every response has a JSON body (e.g. 429 from the rate limiter)
  }
  if (!response.ok) {
    if (response.status === 401) {
      router.push('/login')
      return Promise.reject({ status: 401, message: 'Unauthorized' })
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
