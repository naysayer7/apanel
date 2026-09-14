const API_BASE_URL = window.apiBaseUrl as string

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
  const data = await response.json()
  if (!response.ok) {
    const error: ApiErrorResponse = {
      status: response.status,
      message: data.message || 'An error occurred',
      details: data.details,
    }
    return Promise.reject(error)
  }
  return data
}
