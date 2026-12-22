// Un faux BFF, à la place du réseau, pour les tests de composants. Ses
// réponses sont typées par le contrat de l'espace assuré (les types générés
// du chapitre VI.3) : une donnée de test qui ne respecte plus le contrat ne
// compile pas, comme l'écran.
import { vi } from 'vitest'
import type { ContratListe, Espace, Menu, Moi, Problem, Sinistre } from '../api'

export type Requete = { methode: string; chemin: string; corps?: unknown; cle?: string; a: number }
type Corps = Espace | Sinistre | Problem | Moi | Menu | { contrats: ContratListe[] | null }
type Reponse = { status: number; corps: Corps } | 'coupure' | 'attente'

// fauxBFF remplace fetch : chaque requête reçoit la réponse suivante de la
// liste (la dernière se répète), et s'inscrit dans requetes. « coupure » :
// la connexion tombe sans réponse ; « attente » : la réponse n'arrive pas.
export function fauxBFF(...reponses: Reponse[]) {
  return fauxBFFPar((_, n) => reponses[Math.min(n, reponses.length) - 1])
}

// fauxBFFParChemin : la réponse dépend du début du chemin (le plus long
// préfixe connu) ; 404 pour un chemin inconnu.
export function fauxBFFParChemin(table: Record<string, Reponse>) {
  const prefixes = Object.keys(table).sort((a, b) => b.length - a.length)
  return fauxBFFPar((chemin) => {
    const p = prefixes.find((p) => chemin.startsWith(p))
    return p ? table[p] : { status: 404, corps: { type: 'about:blank', title: 'Not Found', status: 404 } }
  })
}

function fauxBFFPar(repondre: (chemin: string, n: number) => Reponse) {
  const requetes: Requete[] = []
  vi.stubGlobal(
    'fetch',
    vi.fn(async (chemin: string, init?: RequestInit) => {
      const entetes = new Headers(init?.headers)
      requetes.push({
        methode: init?.method ?? 'GET',
        chemin,
        corps: init?.body ? JSON.parse(String(init.body)) : undefined,
        cle: entetes.get('Idempotency-Key') ?? undefined,
        a: Date.now(),
      })
      const r = repondre(chemin, requetes.length)
      if (r === 'coupure') throw new TypeError('Failed to fetch')
      if (r === 'attente') return new Promise<Response>(() => {})
      // Pas de vrai Response : la lecture de son corps passe par des minuteurs,
      // que l'horloge simulée des tests de suivi arrêterait.
      const { status, corps } = r
      return { ok: status < 400, status, statusText: '', json: async () => corps } as Response
    }),
  )
  return requetes
}

export const sinistre = (s: Partial<Sinistre> = {}): Sinistre => ({
  numero: 'S-000001',
  nature: 'degat-des-eaux',
  survenu_le: '2026-04-02',
  etat: 'en_expertise',
  indemnite_centimes: 0,
  depuis: '2026-04-02T09:00:00Z',
  ...s,
})

export const espace = (sinistres: Sinistre[] | null = []): Espace => ({
  contrat: {
    numero: 'H-1042',
    titulaire: 'Claire Martin',
    adresse: '12 rue des Lilas, Lyon',
    effet: '2026-01-01',
    statut: 'actif',
    garanties: [],
  },
  sinistres,
  partial: sinistres === null,
})

export const menu = (...chemins: string[]): Menu => ({
  profils: ['anonyme'],
  entrees: chemins.map((chemin) => ({ chemin, libelle: `libellé ${chemin}`, externe: chemin.startsWith('https://') })),
})
