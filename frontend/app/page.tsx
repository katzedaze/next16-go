import Link from 'next/link'
import { redirect } from 'next/navigation'
import { getUser } from './lib/auth/dal'

export default async function Home() {
  const user = await getUser()

  if (user) {
    redirect('/dashboard')
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-gray-50">
      <div className="w-full max-w-md space-y-8 text-center">
        <div>
          <h1 className="text-4xl font-bold text-gray-900">
            認証システムデモ
          </h1>
          <p className="mt-2 text-gray-600">
            Next.js 16 + Go によるJWT認証
          </p>
        </div>
        <div className="mt-8 space-y-4">
          <Link
            href="/login"
            className="block w-full rounded-md bg-blue-600 px-4 py-3 text-white hover:bg-blue-700"
          >
            ログイン
          </Link>
          <Link
            href="/signup"
            className="block w-full rounded-md border border-blue-600 px-4 py-3 text-blue-600 hover:bg-blue-50"
          >
            サインアップ
          </Link>
        </div>
      </div>
    </div>
  )
}
