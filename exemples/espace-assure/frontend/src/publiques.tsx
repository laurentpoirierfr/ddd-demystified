// Les pages de l'anonyme (chapitre VII.7) : ce qu'une personne non connectée
// peut faire. L'anonyme est un profil à part entière, avec ses pages, et
// non une absence de droits.
import { useState, type FormEvent } from 'react'
import { connexion } from './api'

export function UrgencePage() {
  return (
    <section>
      <h1>Que faire après un sinistre</h1>
      <p className="muted">Dans l'ordre, avant même de nous appeler.</p>
      <ol className="carte etapes">
        <li>
          <strong>Mettez-vous en sécurité</strong>, et appelez les secours (18 ou 112) s'il y a un danger.
        </li>
        <li>
          <strong>Limitez les dégâts</strong> : coupez l'eau, le gaz ou l'électricité ; bâchez une toiture
          ouverte.
        </li>
        <li>
          <strong>Gardez les preuves</strong> : photos, factures, objets abîmés. Ne jetez rien avant le passage
          de l'expert.
        </li>
        <li>
          <strong>Déclarez le sinistre</strong> dans les cinq jours ouvrés, deux en cas de vol, et portez
          plainte pour un vol.
        </li>
      </ol>
      <div className="carte">
        <h2>Déclarer en ligne</h2>
        <p>La déclaration se fait depuis votre espace, sur le contrat concerné.</p>
        <a className="bouton" href={connexion('/contrats')}>
          Se connecter pour déclarer
        </a>
      </div>
    </section>
  )
}

const garanties = [
  { nom: 'Incendie', quoi: 'Le feu, la fumée, la foudre et les explosions.' },
  { nom: 'Dégât des eaux', quoi: "Les fuites, les ruptures de canalisation, les infiltrations par la toiture." },
  { nom: 'Vol', quoi: 'Le vol et le vandalisme, après effraction.' },
  { nom: 'Bris de glace', quoi: 'Les vitres, baies vitrées et vérandas.' },
  { nom: 'Catastrophe naturelle', quoi: "Inondation, sécheresse, tempête : après l'arrêté qui la reconnaît." },
  { nom: 'Dommages électriques', quoi: "Les appareils abîmés par une surtension ou la foudre, avec la garantie incendie." },
]

export function GarantiesPage() {
  return (
    <section>
      <h1>Nos garanties</h1>
      <p className="muted">Ce que l'assurance habitation peut couvrir ; votre contrat dit ce qu'il couvre.</p>
      <div className="garanties">
        {garanties.map((g) => (
          <div className="garantie" key={g.nom}>
            <strong>{g.nom}</strong>
            <span>{g.quoi}</span>
          </div>
        ))}
      </div>
    </section>
  )
}

// Le devis : un formulaire, sans tarif derrière. Le chapitre montre le menu
// de l'anonyme ; la souscription en ligne n'est pas le sujet.
export function DevisPage() {
  const [envoye, setEnvoye] = useState(false)
  const envoyer = (e: FormEvent) => {
    e.preventDefault()
    setEnvoye(true)
  }
  return (
    <section>
      <h1>Demander un devis</h1>
      <p className="muted">Trois questions, et un conseiller vous rappelle.</p>
      {envoye ? (
        <div className="carte" role="status">
          <strong>Demande notée.</strong>
          <p>Démonstration : la demande n'est envoyée nulle part.</p>
        </div>
      ) : (
        <form className="carte form" onSubmit={envoyer}>
          <select aria-label="Le bien" required defaultValue="">
            <option value="" disabled>
              Le bien
            </option>
            <option>Maison</option>
            <option>Appartement</option>
          </select>
          <input aria-label="Code postal" placeholder="Code postal" pattern="\d{5}" required />
          <input aria-label="Téléphone" placeholder="Téléphone" type="tel" required />
          <button type="submit">Être rappelé</button>
        </form>
      )}
    </section>
  )
}
