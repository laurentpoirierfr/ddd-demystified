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
        </nav>
      </header>
      <main>{page(path)}</main>
    </>
  )
}
