import { useEffect } from 'react'
import type { Etat, Sinistre } from '../api'

// Les états où un dossier avance sans l'assuré : la saga attend l'expert,
// Indemnisation ou la banque (chapitre V.5). Les autres attendent l'assuré
// (coordonnées à rectifier) ou sont clos.
const avanceSeul = new Set<Etat>(['en_expertise', 'reglement_demande', 'annulation_demandee'])

export const enCours = (sinistres: Sinistre[] | null | undefined) => !!sinistres?.some((s) => avanceSeul.has(s.etat))

// La signature de ce que l'écran montre : elle change quand un dossier bouge.
export const signature = (sinistres: Sinistre[] | null | undefined) =>
  (sinistres ?? []).map((s) => `${s.numero}:${s.etat}`).join(' ')

const PREMIER = 1000
const DERNIER = 30_000

// useSuivi recharge l'écran tant qu'un dossier avance seul : après 1 s, puis
// 2 s, 4 s… jusqu'à 30 s entre deux rechargements, et de nouveau 1 s dès que
// quelque chose a bougé. Rien quand tout est clos ou attend l'assuré, rien
// tant que l'onglet est caché ; un rechargement au retour sur l'onglet.
export function useSuivi(actif: boolean, version: string, reload: () => void) {
  useEffect(() => {
    if (!actif) return
    let delai = PREMIER
    let minuteur: ReturnType<typeof setTimeout> | undefined
    const planifier = () => {
      minuteur = setTimeout(() => {
        if (document.visibilityState === 'visible') reload()
        delai = Math.min(delai * 2, DERNIER)
        planifier()
      }, delai)
    }
    const auRetour = () => {
      if (document.visibilityState === 'visible') reload()
    }
    planifier()
    document.addEventListener('visibilitychange', auRetour)
    return () => {
      clearTimeout(minuteur)
      document.removeEventListener('visibilitychange', auRetour)
    }
  }, [actif, version, reload])
}
