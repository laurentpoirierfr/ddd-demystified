import { etat, euros, nature, type Sinistre } from '../api'

// Suivre : où en est chaque dossier. null : Sinistres n'a pas répondu, ce
// qui n'est pas la même chose qu'aucun sinistre.
export function Sinistres({ sinistres }: { sinistres: Sinistre[] | null }) {
  return (
    <div className="carte">
      <h2>Mes sinistres</h2>
      {sinistres === null && (
        <div className="warning" role="status">
          Vos sinistres ne peuvent pas être affichés pour l'instant.
        </div>
      )}
      {sinistres?.length === 0 && <p className="vide">Aucun sinistre déclaré sur ce contrat.</p>}
      {!!sinistres?.length && (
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
            {sinistres.map((s) => (
              <tr key={s.numero} data-dossier={s.numero}>
                <td className="m">{s.numero}</td>
                <td>{nature(s.nature)}</td>
                <td className="m">{s.survenu_le}</td>
                <td>
                  <span className={`etat etat-${s.etat}`} title={s.etat} data-etat={s.etat}>
                    {etat(s.etat).mot}
                  </span>
                  {/* Le motif de Sinistres, s'il y en a un ; sinon, ce que l'état veut dire. */}
                  <span className="motif">{s.motif ?? etat(s.etat).explication}</span>
                </td>
                <td className="m">{euros(s.indemnite_centimes)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  )
}
