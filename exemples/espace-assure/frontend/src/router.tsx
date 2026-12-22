// Link navigue sans recharger la page (voir navigation.ts).
import type { MouseEvent, ReactNode } from 'react'
import { navigate } from './navigation'

export function Link({ to, courant, children }: { to: string; courant?: boolean; children: ReactNode }) {
  const onClick = (e: MouseEvent) => {
    if (e.metaKey || e.ctrlKey || e.shiftKey || e.button !== 0) return // nouvel onglet : laisser faire
    e.preventDefault()
    navigate(to)
  }
  return (
    <a href={to} onClick={onClick} aria-current={courant ? 'page' : undefined}>
      {children}
    </a>
  )
}
