import 'server-only'
import { cache } from 'react'
import { getSession, type User } from './session'

export const getUser = cache(async (): Promise<User | null> => {
  const session = await getSession()
  return session?.user || null
})
