import { useEffect, useState } from 'react'
import { api, connexion, type Moi } from './api'
import { Menu } from './menu'
import { usePath } from './navigation'
import { Page } from './Page'

export default function App() {
  const path = usePath()
  return (
    <>
      <header>
        <strong>Espace assuré</strong>
        <nav>
          <Menu path={path} />
          <Compte path={path} />
        </nav>
      </header>
      <main>
        <Page path={path} />
      </main>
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
