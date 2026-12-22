// Les routes de l'application. Elles sont dans routes.json, et non dans le
// code, pour qu'un test du service du menu les lise aussi (chapitre VII.7) :
// une entrée du menu qui ne mène à aucune page casse ce test, au lieu
// d'afficher « Page introuvable » à l'assuré.
import routes from './routes.json'

export type Page = 'accueil' | 'contrats' | 'espace' | 'urgence' | 'garanties' | 'devis'
type Route = { chemin: string; page: Page }

export const ROUTES = routes as Route[]

// trouver rend la page d'un chemin et ses paramètres (:numero), ou null.
export function trouver(path: string): { page: Page; params: Record<string, string> } | null {
  const morceaux = path.split('/')
  for (const r of ROUTES) {
    const motif = r.chemin.split('/')
    if (motif.length !== morceaux.length) continue
    const params: Record<string, string> = {}
    const ok = motif.every((m, i) => {
      if (!m.startsWith(':')) return m === morceaux[i]
      params[m.slice(1)] = decodeURIComponent(morceaux[i])
      return morceaux[i] !== ''
    })
    if (ok) return { page: r.page, params }
  }
  return null
}
