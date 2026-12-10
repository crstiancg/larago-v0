import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

export default function AppLayout({ children }: { children: ReactNode }) {
    const { toast } = usePage().flash;

    return (
        <div className="min-h-screen bg-gray-50 text-gray-900">
            <header className="border-b border-gray-200 bg-white">
                <nav className="mx-auto flex max-w-5xl items-center gap-6 px-4 py-3 text-sm">
                    <Link href="/" className="font-semibold">
                        Home
                    </Link>
                    <Link href="/products" className="text-gray-700 hover:text-gray-900">
                        Products
                    </Link>
                    <Link href="/posts" className="text-gray-700 hover:text-gray-900">
                        Posts
                    </Link>
                    <Link href="/tasks" className="text-gray-700 hover:text-gray-900">
                        Tasks
                    </Link>
                </nav>
            </header>

            <main className="mx-auto max-w-5xl px-4 py-8">
                {typeof toast === 'string' && (
                    <div
                        role="status"
                        className="mb-6 rounded-md border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800"
                    >
                        {toast}
                    </div>
                )}
                {children}
            </main>
        </div>
    );
}
