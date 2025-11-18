import Link from 'next/link'
import { LoginForm } from '@/app/components/forms/LoginForm'

export default function LoginPage() {
  return (
    <div className="flex min-h-screen items-center justify-center bg-gray-50 px-4 py-12 sm:px-6 lg:px-8">
      <div className="w-full max-w-md space-y-8">
        <div>
          <h2 className="mt-6 text-center text-3xl font-bold tracking-tight text-gray-900">
            アカウントにログイン
          </h2>
        </div>
        <div className="mt-8 rounded-lg bg-white px-8 py-10 shadow">
          <LoginForm />
          <div className="mt-6 text-center text-sm">
            <span className="text-gray-600">アカウントをお持ちでないですか？ </span>
            <Link
              href="/signup"
              className="font-medium text-blue-600 hover:text-blue-500"
            >
              サインアップ
            </Link>
          </div>
        </div>
      </div>
    </div>
  )
}
