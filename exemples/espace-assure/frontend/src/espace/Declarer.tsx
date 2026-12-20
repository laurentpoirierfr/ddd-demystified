import { cloneElement, useState, type FormEvent, type ReactElement } from 'react'
import { api, ApiError, nature, type Declaration, type Nature } from '../api'

const vide = (natures: Nature[]): Declaration => ({ nature: natures[0], survenu_le: '', iban: '' })

type Champ = keyof Declaration
type ErreursParChamp = Partial<Record<Champ, string>>

// parChamp range les refus du métier sous le champ qu'ils nomment
// (errors[].location, « body.iban ») : l'écran ne lit pas le texte pour
// savoir où l'afficher. Ce qui ne nomme aucun champ de la saisie reste
// général.
function parChamp(err: ApiError, form: Declaration): { champs: ErreursParChamp; general?: string } {
  const champs: ErreursParChamp = {}
  for (const e of err.problem.errors ?? []) {
    const champ = e.location?.replace(/^body\./, '')
    if (champ && champ in form) champs[champ as Champ] = e.message
  }
  return Object.keys(champs).length ? { champs } : { champs, general: err.message }
}

// Déclarer : la seule commande de l'assuré. Elle part avec une clé
// d'idempotence, tirée pour cette saisie : un double clic, ou un nouvel essai
// après une réponse perdue, renvoie la même clé, et Sinistres rend le même
// dossier. Toute modification de la saisie en fait une autre déclaration,
// donc une nouvelle clé ; une déclaration réussie aussi.
export function Declarer({ contrat, natures, onDeclare }: { contrat: string; natures: Nature[]; onDeclare: () => void }) {
  const [form, setForm] = useState(() => vide(natures))
  const [cle, setCle] = useState(() => crypto.randomUUID())
  const [envoi, setEnvoi] = useState(false)
  const [erreur, setErreur] = useState<string>()
  const [champs, setChamps] = useState<ErreursParChamp>({})
  const [declare, setDeclare] = useState<string>()
  const changer = (f: Declaration) => {
    setForm(f)
    setChamps({})
    setCle(crypto.randomUUID())
  }
  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (envoi) return
    setEnvoi(true)
    setErreur(undefined)
    setChamps({})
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
      if (err instanceof ApiError) {
        const { champs, general } = parChamp(err, form)
        setChamps(champs)
        setErreur(general)
      } else {
        setErreur(
          'La connexion a été interrompue : votre déclaration a peut-être été reçue. ' +
            'Renvoyez-la, elle ne sera pas enregistrée deux fois.',
        )
      }
    } finally {
      setEnvoi(false)
    }
  }
  return (
    <form onSubmit={submit} className="carte form">
      <h2>Déclarer un sinistre</h2>
      <Champ erreur={champs.nature} id="nature">
        <select
          aria-label="Nature"
          value={form.nature}
          onChange={(e) => changer({ ...form, nature: e.target.value as Nature })}
        >
          {natures.map((n) => (
            <option key={n} value={n}>
              {nature(n)}
            </option>
          ))}
        </select>
      </Champ>
      <Champ erreur={champs.survenu_le} id="survenu_le">
        <input
          aria-label="Survenu le"
          type="date"
          value={form.survenu_le}
          onChange={(e) => changer({ ...form, survenu_le: e.target.value })}
          required
        />
      </Champ>
      <Champ erreur={champs.iban} id="iban">
        <input aria-label="IBAN" placeholder="IBAN" value={form.iban} onChange={(e) => changer({ ...form, iban: e.target.value })} required />
      </Champ>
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

// Champ : un champ de la saisie, et le refus qui le concerne, juste dessous.
// Le refus est relié au champ (aria-describedby) : un lecteur d'écran le lit
// avec le champ, et les tests le trouvent comme lui.
function Champ({ erreur, id, children }: { erreur?: string; id: string; children: ReactElement<Record<string, unknown>> }) {
  const idErreur = `erreur-${id}`
  return (
    <div className={`champ champ-${id}${erreur ? ' invalide' : ''}`}>
      {cloneElement(children, { 'aria-invalid': erreur ? true : undefined, 'aria-describedby': erreur ? idErreur : undefined })}
      {erreur && (
        <small className="champ-erreur" role="alert" id={idErreur} data-champ={id}>
          {erreur}
        </small>
      )}
    </div>
  )
}
