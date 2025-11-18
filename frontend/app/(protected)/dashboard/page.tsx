import { redirect } from 'next/navigation'
import { getUser } from '@/app/lib/auth/dal'
import { logout } from '@/app/actions/auth'

export default async function DashboardPage() {
  const user = await getUser()

  if (!user) {
    redirect('/login')
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <nav className="bg-white shadow">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div className="flex h-16 justify-between">
            <div className="flex items-center">
              <h1 className="text-xl font-bold">ダッシュボード</h1>
            </div>
            <div className="flex items-center">
              <form action={logout}>
                <button
                  type="submit"
                  className="rounded-md bg-red-600 px-4 py-2 text-sm text-white hover:bg-red-700"
                >
                  ログアウト
                </button>
              </form>
            </div>
          </div>
        </div>
      </nav>

      <main className="mx-auto max-w-7xl px-4 py-6 sm:px-6 lg:px-8">
        <div className="rounded-lg bg-white p-6 shadow">
          <h2 className="text-2xl font-bold text-gray-900">
            ようこそ、{user.name || user.email}さん
          </h2>
          <div className="mt-4 space-y-2 text-gray-600">
            <p>
              <span className="font-medium">メールアドレス:</span> {user.email}
            </p>
            <p>
              <span className="font-medium">ユーザーID:</span> {user.id}
            </p>
            <p>
              <span className="font-medium">登録日:</span>{' '}
              {new Date(user.created_at).toLocaleDateString('ja-JP')}
            </p>
          </div>
        </div>
      </main>
    </div>
  )
}
