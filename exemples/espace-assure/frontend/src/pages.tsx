import { connexion, type ApiError } from './api'
import { Link } from './router'

export function Failure({ error, retry }: { error: ApiError; retry: () => void }) {
  if (error.problem.status === 401) {
    return (
      <div className="error" role="alert">
        <strong>Connectez-vous pour voir votre espace</strong>
        <p>Votre session est fermée, ou n'a jamais été ouverte.</p>
        <a className="bouton" href={connexion(window.location.pathname)}>
          Se connecter
        </a>
      </div>
    )
  }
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

// L'accueil. Le menu dit où aller : ses contrats pour l'assuré, les pages
// publiques pour l'anonyme (chapitre VII.7).
export function AccueilPage() {
  return (
    <section className="carte accueil">
      <h1>Bienvenue dans votre espace</h1>
      <p>Vos garanties, vos sinistres et leur avancement, au même endroit.</p>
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
