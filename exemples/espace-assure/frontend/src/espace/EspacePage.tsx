import { api, naturesDeclarables } from '../api'
import { Failure } from '../pages'
import { useApi } from '../useApi'
import { Declarer } from './Declarer'
import { Garanties } from './Garanties'
import { Sinistres } from './Sinistres'
import { enCours, signature, useSuivi } from './suivi'

// L'espace d'un contrat : trois tâches de l'assuré sur un écran, consulter
// ses garanties, suivre ses sinistres, en déclarer un. Une seule requête,
// composée par le BFF à partir de Contrats et de Sinistres.
export function EspacePage({ contrat }: { contrat: string }) {
  const { data, error, reload } = useApi(() => api.espace(contrat), [contrat])
  useSuivi(enCours(data?.sinistres), signature(data?.sinistres), reload)
  if (error && !data) return <Failure error={error} retry={reload} />
  if (!data) return <p aria-busy="true">Chargement…</p>
  const c = data.contrat
  return (
    <section>
      <h1>
        Contrat <span className="m">{c.numero}</span>
      </h1>
      <p className="muted">
        {c.titulaire}, {c.adresse} ; depuis le {c.effet}
        {c.fin && `, résilié au ${c.fin}`}
      </p>
      {error && (
        <div className="warning" role="status">
          L'écran n'a pas pu être mis à jour ; il le sera au prochain essai.
        </div>
      )}
      <Garanties garanties={c.garanties} />
      <Sinistres sinistres={data.sinistres} />
      <Declarer contrat={c.numero} natures={naturesDeclarables} onDeclare={reload} />
    </section>
  )
}
