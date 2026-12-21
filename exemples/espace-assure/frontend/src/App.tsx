import { useEffect, useState } from 'react'
import { api, connexion, type Moi } from './api'
import { EspacePage } from './espace/EspacePage'
import { AccueilPage, NotFoundPage } from './pages'
import { usePath } from './navigation'
import { Link } from './router'

function page(path: string) {
  if (path === '/') return <AccueilPage />
  const m = path.match(/^\/contrats\/([HA]-\d{4,10})$/)
  if (m) return <EspacePage contrat={m[1]} />
  return <NotFoundPage />
}

export default function App() {
  const path = usePath()
  return (
    <>
      <header>
        <strong>Espace assuré</strong>
        <nav>
          <Link to="/">Accueil</Link>
          <Compte path={path} />
        </nav>
      </header>
      <main>{page(path)}</main>
    </>
  )
}

// Compte : qui est connecté, et le geste pour entrer ou sortir. Rien quand le
// BFF ne demande pas de connexion.
function Compte({ path }: { path: string }) {
  const [moi, setMoi] = useState<Moi | null>(null)
  useEffect(() => {
    api.moi().then(setMoi, () => setMoi(null))
  }, [path])
  if (!moi) return null
  if (!moi.connecte) return <a href={connexion(path)}>Se connecter</a>
  const sortir = () => api.deconnecter().then((r) => window.location.assign(r.redirection))
  return (
    <span className="compte">
      {moi.nom}
      <button type="button" onClick={sortir}>
        Se déconnecter
      </button>
    </span>
  )
}
