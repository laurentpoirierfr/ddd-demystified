import type { ApiError } from './api'
import { Link } from './router'

export function Failure({ error, retry }: { error: ApiError; retry: () => void }) {
  return (
    <div className="error" role="alert">
      <strong>
        {error.problem.status} {error.problem.title}
      </strong>
      <p>{error.message}</p>
      <button onClick={retry}>Réessayer</button>
    </div>
  )
}

// L'accueil. L'authentification viendra en partie VII : en attendant, le
// contrat se choisit dans l'adresse.
export function AccueilPage() {
  return (
    <section className="carte accueil">
      <h1>Bienvenue dans votre espace</h1>
      <p>Vos garanties, vos sinistres et leur avancement, au même endroit.</p>
      <Link to="/contrats/H-1042">Voir mon contrat H-1042</Link>
    </section>
  )
}

export function NotFoundPage() {
  return (
    <section className="carte accueil">
      <h1>Page introuvable</h1>
      <Link to="/">Retour à l'accueil</Link>
    </section>
  )
}
