import { cookies } from 'next/headers'
import { apiClient } from '../api/client'

export interface User {
  id: string
  email: string
  name?: string
  created_at: string
}

export interface Session {
  user: User
  accessToken: string
}

export async function verifySession(): Promise<Session | null> {
  const cookieStore = await cookies()
  const accessToken = cookieStore.get('access_token')?.value

  if (!accessToken) {
    return null
  }

  try {
    const user = await apiClient<User>('/api/v1/users/me', {
      headers: {
        Authorization: `Bearer ${accessToken}`,
      },
    })

    return {
      user,
      accessToken,
    }
  } catch (error) {
    // トークンが無効な場合はnullを返す
    return null
  }
}

export async function getSession(): Promise<Session | null> {
  return verifySession()
}
