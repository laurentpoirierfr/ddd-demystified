// Mes contrats (chapitre VII.7) : l'entrée du menu de l'assuré. Contrats ne
// lui rend que les siens : la liste n'est pas filtrée ici.
import { api } from './api'
import { Failure } from './pages'
import { Link } from './router'
import { useApi } from './useApi'

export function ContratsPage() {
  const { data, error, reload } = useApi(() => api.contrats(), [])
  if (error && !data) return <Failure error={error} retry={reload} />
  if (!data) return <p aria-busy="true">Chargement…</p>
  const contrats = data.contrats ?? []
  return (
    <section>
      <h1>Mes contrats</h1>
      {contrats.length === 0 ? (
        <p className="vide">Aucun contrat à votre nom.</p>
      ) : (
        <div className="carte">
          <table>
            <thead>
              <tr>
                <th>Contrat</th>
                <th>Bien assuré</th>
                <th>Depuis</th>
              </tr>
            </thead>
            <tbody>
              {contrats.map((c) => (
                <tr key={c.numero}>
                  <td>
                    <Link to={`/contrats/${c.numero}`}>
                      <span className="m">{c.numero}</span>
                    </Link>
                  </td>
                  <td>{c.bien.adresse}</td>
                  <td>{c.effet}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
