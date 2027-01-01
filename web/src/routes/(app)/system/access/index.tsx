import { createFileRoute } from '@tanstack/react-router'
import { useState } from 'react'

import { AuditTab } from '@/components/access/audit-tab'
import { RolesTab } from '@/components/access/roles-tab'
import { useAccessActor } from '@/components/access/use-access-actor'
import { UsersTab } from '@/components/access/users-tab'
import { LoadingState } from '@/components/block/common/loading-state'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'

export const Route = createFileRoute('/(app)/system/access/')({ component: AccessPage })

function AccessPage() {
  const { actor, isPending } = useAccessActor()
  const [tab, setTab] = useState('users')
  const [auditTarget, setAuditTarget] = useState<string>()

  if (isPending) {
    return <LoadingState label="Memuat hak akses…" className="p-5" />
  }
  if (!actor.can('users.view')) {
    return (
      <p role="alert" className="p-5 text-sm text-destructive">
        Anda tidak memiliki izin untuk melihat pengguna dan hak akses.
      </p>
    )
  }

  const canAudit = actor.can('audit.view')
  return (
    <div className="mx-auto grid w-full max-w-6xl min-w-0 gap-6 py-3 md:px-5 md:py-6">
      <header>
        <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">Pengguna & Hak Akses</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Atur peran pengguna dan izin setiap peran. Perubahan berlaku paling lambat 30 detik.
        </p>
      </header>
      <Tabs value={tab} onValueChange={setTab}>
        <TabsList>
          <TabsTrigger value="users">Pengguna</TabsTrigger>
          <TabsTrigger value="roles">Peran</TabsTrigger>
          {canAudit && <TabsTrigger value="audit">Log Audit</TabsTrigger>}
        </TabsList>
        <TabsContent value="users">
          <UsersTab
            actor={actor}
            canViewLog={canAudit}
            onViewLog={(userId) => {
              setAuditTarget(userId)
              setTab('audit')
            }}
          />
        </TabsContent>
        <TabsContent value="roles">
          <RolesTab actor={actor} />
        </TabsContent>
        {canAudit && (
          <TabsContent value="audit">
            <AuditTab target={auditTarget} onClearTarget={() => setAuditTarget(undefined)} />
          </TabsContent>
        )}
      </Tabs>
    </div>
  )
}
