import { euros, nature, type Franchise, type Garantie } from '../api'

const franchise = (f: Franchise) =>
  f.pourcent ? `${f.pourcent} % (de ${euros(f.min_centimes ?? 0)} à ${euros(f.max_centimes ?? 0)})` : euros(f.fixe_centimes ?? 0)

// Consulter : ce que le contrat couvre, avec quelle franchise et jusqu'où.
export function Garanties({ garanties }: { garanties: Garantie[] }) {
  return (
    <div className="carte">
      <h2>Mes garanties</h2>
      <div className="garanties">
        {garanties.map((g) => (
          <div className="garantie" key={g.nature}>
            <strong>{nature(g.nature)}</strong>
            <span>Franchise : {franchise(g.franchise)}</span>
            <span>Plafond : {euros(g.plafond_centimes)}</span>
            {g.vetuste_pourcent ? <span>Vétusté : {g.vetuste_pourcent} %</span> : null}
          </div>
        ))}
      </div>
    </div>
  )
}
