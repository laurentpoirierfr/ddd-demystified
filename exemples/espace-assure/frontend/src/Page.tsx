import { ContratsPage } from './contrats'
import { EspacePage } from './espace/EspacePage'
import { AccueilPage, NotFoundPage } from './pages'
import { DevisPage, GarantiesPage, UrgencePage } from './publiques'
import { trouver } from './routes'

// Page : la page d'un chemin, d'après la table des routes (routes.json),
// que le test du service du menu lit aussi.
export function Page({ path }: { path: string }) {
  const r = trouver(path)
  switch (r?.page) {
    case 'accueil':
      return <AccueilPage />
    case 'contrats':
      return <ContratsPage />
    case 'espace':
      return /^[HA]-\d{4,10}$/.test(r.params.numero) ? <EspacePage contrat={r.params.numero} /> : <NotFoundPage />
    case 'urgence':
      return <UrgencePage />
    case 'garanties':
      return <GarantiesPage />
    case 'devis':
      return <DevisPage />
  }
  return <NotFoundPage />
}
