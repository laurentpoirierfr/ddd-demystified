import { useState, type FormEvent } from 'react'
import { api, euros, nature, etat, ApiError, type Franchise } from './api'
import { Link } from './router'
import { useApi } from './useApi'

function Failure({ error, retry }: { error: ApiError; retry: () => void }) {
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

const franchise = (f: Franchise) =>
  f.pourcent ? `${f.pourcent} % (de ${euros(f.min_centimes ?? 0)} à ${euros(f.max_centimes ?? 0)})` : euros(f.fixe_centimes ?? 0)

// L'espace d'un contrat : une seule requête, composée par le BFF à partir de
// Contrats et de Sinistres. Sans Sinistres, le contrat reste affiché.
export function EspacePage({ contrat }: { contrat: string }) {
  const { data, error, reload } = useApi(() => api.espace(contrat), [contrat])
  if (error) return <Failure error={error} retry={reload} />
  if (!data) return <p aria-busy="true">Chargement…</p>
  const c = data.contrat
  return (
    <section>
      <h1>Contrat <span className="m">{c.numero}</span></h1>
      <p className="muted">
        {c.titulaire}, {c.adresse} ; depuis le {c.effet}
        {c.fin && `, résilié au ${c.fin}`}
      </p>
      <div className="carte">
        <h2>Mes garanties</h2>
        <div className="garanties">
          {c.garanties.map((g) => (
            <div className="garantie" key={g.nature}>
              <strong>{nature(g.nature)}</strong>
              <span>Franchise : {franchise(g.franchise)}</span>
              <span>Plafond : {euros(g.plafond_centimes)}</span>
            </div>
          ))}
        </div>
      </div>
      <div className="carte">
      <h2>Mes sinistres</h2>
      {data.partial && (
        <div className="warning" role="status">
          Vos sinistres ne peuvent pas être affichés pour l'instant.
        </div>
      )}
      {data.sinistres?.length === 0 && <p className="vide">Aucun sinistre déclaré sur ce contrat.</p>}
      {!!data.sinistres?.length && (
        <table>
          <thead>
            <tr>
              <th>Dossier</th>
              <th>Nature</th>
              <th>Survenu le</th>
              <th>Où en est-il ?</th>
              <th>Indemnité</th>
            </tr>
          </thead>
          <tbody>
            {data.sinistres.map((s) => (
              <tr key={s.numero}>
                <td className="m">{s.numero}</td>
                <td>{nature(s.nature)}</td>
                <td className="m">{s.survenu_le}</td>
                <td>
                  <span className={`etat etat-${s.etat}`} title={s.etat}>
                    {etat(s.etat)}
                  </span>
                  {s.motif && <span className="motif">{s.motif}</span>}
                </td>
                <td className="m">{euros(s.indemnite_centimes)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      </div>
      <Declarer contrat={c.numero} natures={c.garanties.map((g) => g.nature)} onDeclare={reload} />
    </section>
  )
}

function Declarer({ contrat, natures, onDeclare }: { contrat: string; natures: string[]; onDeclare: () => void }) {
  const [form, setForm] = useState({ nature: natures[0] ?? '', survenu_le: '', iban: '' })
  const [erreur, setErreur] = useState<string>()
  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setErreur(undefined)
    try {
      await api.declarer(contrat, form)
      setForm({ ...form, survenu_le: '' })
      onDeclare()
    } catch (err) {
      setErreur((err as Error).message)
    }
  }
  return (
    <form onSubmit={submit} className="carte form">
      <h2>Déclarer un sinistre</h2>
      <select value={form.nature} onChange={(e) => setForm({ ...form, nature: e.target.value })}>
        {natures.map((n) => (
          <option key={n} value={n}>
            {nature(n)}
          </option>
        ))}
      </select>
      <input type="date" value={form.survenu_le} onChange={(e) => setForm({ ...form, survenu_le: e.target.value })} required />
      <input placeholder="IBAN" value={form.iban} onChange={(e) => setForm({ ...form, iban: e.target.value })} required />
      <button type="submit">Déclarer</button>
      {erreur && <p className="error">{erreur}</p>}
    </form>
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
