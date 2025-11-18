import Link from 'next/link'
import { SignupForm } from '@/app/components/forms/SignupForm'

export default function SignupPage() {
  return (
    <div className="flex min-h-screen items-center justify-center bg-gray-50 px-4 py-12 sm:px-6 lg:px-8">
      <div className="w-full max-w-md space-y-8">
        <div>
          <h2 className="mt-6 text-center text-3xl font-bold tracking-tight text-gray-900">
            新規アカウント作成
          </h2>
        </div>
        <div className="mt-8 rounded-lg bg-white px-8 py-10 shadow">
          <SignupForm />
          <div className="mt-6 text-center text-sm">
            <span className="text-gray-600">既にアカウントをお持ちですか？ </span>
            <Link
              href="/login"
              className="font-medium text-blue-600 hover:text-blue-500"
            >
              ログイン
            </Link>
          </div>
        </div>
      </div>
    </div>
  )
}
