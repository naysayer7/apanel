const API_BASE_URL = 'http://localhost:3000/api'

export async function get(url: string) {
  url = API_BASE_URL + url
  const response = await fetch(url, {
    method: 'GET',
  })
  const data = await response.json()
  return response.ok ? data : Promise.reject(response)
}

export async function post(url: string, data: any) {
  url = API_BASE_URL + url
  await fetch(url, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(data),
  })
}
