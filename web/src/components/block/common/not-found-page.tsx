import { ArrowLeft, SearchX } from 'lucide-react'
import { Link } from '@tanstack/react-router'

import EmptyState from '@/components/block/common/empty-state'
import { Button } from '@/components/ui/button'

/** Full-page 404 for routes that do not exist. */
export default function NotFoundPage() {
  return (
    <div className="flex min-h-svh items-center justify-center p-6">
      <EmptyState
        icon={SearchX}
        title="Halaman tidak ditemukan"
        description="Alamat ini tidak ada atau sudah dipindahkan. Periksa kembali tautannya."
        action={
          <Button asChild>
            <Link to="/dashboard">
              <ArrowLeft />
              <span>Kembali ke Acara saya</span>
            </Link>
          </Button>
        }
      />
    </div>
  )
}
