import { useState, type FormEvent } from 'react'
import { api, ApiError, nature, type Declaration } from '../api'

const vide = (natures: string[]): Declaration => ({ nature: natures[0] ?? '', survenu_le: '', iban: '' })

// Déclarer : la seule commande de l'assuré. Elle part avec une clé
// d'idempotence, tirée pour cette saisie : un double clic, ou un nouvel essai
// après une réponse perdue, renvoie la même clé, et Sinistres rend le même
// dossier. Toute modification de la saisie en fait une autre déclaration,
// donc une nouvelle clé ; une déclaration réussie aussi.
export function Declarer({ contrat, natures, onDeclare }: { contrat: string; natures: string[]; onDeclare: () => void }) {
  const [form, setForm] = useState(() => vide(natures))
  const [cle, setCle] = useState(() => crypto.randomUUID())
  const [envoi, setEnvoi] = useState(false)
  const [erreur, setErreur] = useState<string>()
  const [declare, setDeclare] = useState<string>()
  const changer = (f: Declaration) => {
    setForm(f)
    setCle(crypto.randomUUID())
  }
  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (envoi) return
    setEnvoi(true)
    setErreur(undefined)
    setDeclare(undefined)
    try {
      const s = await api.declarer(contrat, form, cle)
      setDeclare(s.numero)
      setForm({ ...form, survenu_le: '' })
      setCle(crypto.randomUUID())
      onDeclare()
    } catch (err) {
      // La clé est gardée : renvoyer la même saisie ne crée pas de doublon.
      // Sans réponse, on ne sait pas si la déclaration est arrivée : le dire.
      setErreur(
        err instanceof ApiError
          ? err.message
          : 'La connexion a été interrompue : votre déclaration a peut-être été reçue. ' +
              'Renvoyez-la, elle ne sera pas enregistrée deux fois.',
      )
    } finally {
      setEnvoi(false)
    }
  }
  return (
    <form onSubmit={submit} className="carte form">
      <h2>Déclarer un sinistre</h2>
      <select aria-label="Nature" value={form.nature} onChange={(e) => changer({ ...form, nature: e.target.value })}>
        {natures.map((n) => (
          <option key={n} value={n}>
            {nature(n)}
          </option>
        ))}
      </select>
      <input
        aria-label="Survenu le"
        type="date"
        value={form.survenu_le}
        onChange={(e) => changer({ ...form, survenu_le: e.target.value })}
        required
      />
      <input aria-label="IBAN" placeholder="IBAN" value={form.iban} onChange={(e) => changer({ ...form, iban: e.target.value })} required />
      <button type="submit" disabled={envoi}>
        {envoi ? 'Envoi…' : 'Déclarer'}
      </button>
      {declare && (
        <p className="succes" role="status">
          Sinistre <span className="m">{declare}</span> déclaré.
        </p>
      )}
      {erreur && (
        <p className="error" role="alert">
          {erreur}
        </p>
      )}
    </form>
  )
}
