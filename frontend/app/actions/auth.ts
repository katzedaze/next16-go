'use server'

import { cookies } from 'next/headers'
import { redirect } from 'next/navigation'
import { apiClient, ApiError } from '../lib/api/client'
import {
  loginSchema,
  signupSchema,
  type LoginFormData,
  type SignupFormData,
} from '../lib/schemas/auth'

interface AuthResponse {
  access_token: string
  refresh_token: string
  user: {
    id: string
    email: string
    name?: string
    created_at: string
  }
}

interface ActionResult {
  success: boolean
  error?: string
  errors?: Record<string, string[]>
}

export async function signup(formData: SignupFormData): Promise<ActionResult> {
  // バリデーション
  const validatedFields = signupSchema.safeParse(formData)

  if (!validatedFields.success) {
    return {
      success: false,
      errors: validatedFields.error.flatten().fieldErrors,
    }
  }

  try {
    const response = await apiClient<AuthResponse>('/api/v1/auth/signup', {
      method: 'POST',
      body: JSON.stringify(validatedFields.data),
    })

    // トークンをCookieに保存
    const cookieStore = await cookies()
    cookieStore.set('access_token', response.access_token, {
      httpOnly: true,
      secure: process.env.NODE_ENV === 'production',
      sameSite: 'lax',
      maxAge: 60 * 15, // 15分
    })

    cookieStore.set('refresh_token', response.refresh_token, {
      httpOnly: true,
      secure: process.env.NODE_ENV === 'production',
      sameSite: 'lax',
      maxAge: 60 * 60 * 24 * 7, // 7日
    })
  } catch (error) {
    if (error instanceof ApiError) {
      return {
        success: false,
        error: error.message || 'サインアップに失敗しました',
      }
    }
    return {
      success: false,
      error: 'サーバーエラーが発生しました',
    }
  }

  redirect('/dashboard')
}

export async function login(formData: LoginFormData): Promise<ActionResult> {
  // バリデーション
  const validatedFields = loginSchema.safeParse(formData)

  if (!validatedFields.success) {
    return {
      success: false,
      errors: validatedFields.error.flatten().fieldErrors,
    }
  }

  try {
    const response = await apiClient<AuthResponse>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify(validatedFields.data),
    })

    // トークンをCookieに保存
    const cookieStore = await cookies()
    cookieStore.set('access_token', response.access_token, {
      httpOnly: true,
      secure: process.env.NODE_ENV === 'production',
      sameSite: 'lax',
      maxAge: 60 * 15, // 15分
    })

    cookieStore.set('refresh_token', response.refresh_token, {
      httpOnly: true,
      secure: process.env.NODE_ENV === 'production',
      sameSite: 'lax',
      maxAge: 60 * 60 * 24 * 7, // 7日
    })
  } catch (error) {
    if (error instanceof ApiError) {
      return {
        success: false,
        error: error.message || 'ログインに失敗しました',
      }
    }
    return {
      success: false,
      error: 'サーバーエラーが発生しました',
    }
  }

  redirect('/dashboard')
}

export async function logout(): Promise<void> {
  const cookieStore = await cookies()
  const refreshToken = cookieStore.get('refresh_token')?.value

  if (refreshToken) {
    try {
      await apiClient('/api/v1/auth/logout', {
        method: 'POST',
      })
    } catch (error) {
      // ログアウトエラーは無視
      console.error('Logout error:', error)
    }
  }

  // Cookieを削除
  cookieStore.delete('access_token')
  cookieStore.delete('refresh_token')

  redirect('/login')
}
