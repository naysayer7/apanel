import { post } from './client'

export async function auth(password: string): Promise<{ message: string; sessionId: string }> {
  return await post(`/auth`, { password })
}

export async function setPassword(password: string): Promise<void> {
  await post('/auth/password', { password })
}
