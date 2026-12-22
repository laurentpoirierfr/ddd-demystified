// Le menu de l'espace (chapitre VII.7). L'écran ne le déduit pas : il le
// demande au service du menu, le seul à lire le jeton. Un menu ne protège
// rien : une entrée cachée reste une adresse que l'on peut taper, et
// chaque service revérifie (chapitre VII.3).
import { useEffect, useState } from 'react'
import { api, type EntreeMenu } from './api'
import { Link } from './router'

// Sans réponse du service, l'accueil seulement : le menu manque, l'espace
// reste utilisable.
const repli: EntreeMenu[] = [{ chemin: '/', libelle: 'Accueil', externe: false }]

export function Menu({ path }: { path: string }) {
  const [entrees, setEntrees] = useState<EntreeMenu[] | null>(null)
  useEffect(() => {
    api.menu().then(
      (m) => setEntrees(m.entrees ?? repli),
      () => setEntrees(repli),
    )
  }, [])
  if (!entrees) return <ul className="menu" aria-busy="true" />
  return (
    <ul className="menu">
      {entrees.map((e) => (
        <li key={e.chemin}>
          {e.externe ? (
            <a href={e.chemin} rel="noopener">
              {e.libelle} ↗
            </a>
          ) : (
            <Link to={e.chemin} courant={courant(e.chemin, path)}>
              {e.libelle}
            </Link>
          )}
        </li>
      ))}
    </ul>
  )
}

// courant : l'entrée de la page affichée ; /contrats l'est aussi pour
// /contrats/H-1042.
const courant = (chemin: string, path: string) =>
  chemin === '/' ? path === '/' : path === chemin || path.startsWith(chemin + '/')
