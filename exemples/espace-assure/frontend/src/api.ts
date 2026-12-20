// Appels au BFF. Les chemins sont relatifs : en production, l'application est
// servie par le BFF lui-même ; en développement, Vite relaie /api vers lui
// (vite.config.ts).

export type Problem = { title: string; status: number; detail?: string }

export class ApiError extends Error {
  problem: Problem
  constructor(problem: Problem) {
    super(problem.detail ?? problem.title)
    this.problem = problem
  }
}

async function request<T>(path: string, init?: RequestInit, headers: Record<string, string> = {}): Promise<T> {
  const res = await fetch(path, {
    ...init,
    headers: { Accept: 'application/json', ...(init?.body ? { 'Content-Type': 'application/json' } : {}), ...headers },
  })
  const body = await res.json().catch(() => ({}))
  if (!res.ok) {
    // Les erreurs du BFF suivent la RFC 9457 (application/problem+json).
    throw new ApiError({ title: res.statusText, status: res.status, ...body })
  }
  return body as T
}

// Les vues de l'espace assuré, telles que le BFF les compose
// (internal/compose).
export type Franchise = { fixe_centimes?: number; pourcent?: number; min_centimes?: number; max_centimes?: number }
export type Garantie = { nature: string; franchise: Franchise; plafond_centimes: number }
export type Contrat = {
  numero: string
  titulaire: string
  adresse: string
  effet: string
  fin?: string
  statut: string
  garanties: Garantie[]
}
export type Sinistre = {
  numero: string
  nature: string
  survenu_le: string
  etat: string
  motif?: string
  indemnite_centimes: number
  depuis: string
}
export type Espace = { contrat: Contrat; sinistres: Sinistre[] | null; partial: boolean; warnings?: string[] }
export type Declaration = { nature: string; survenu_le: string; description?: string; iban: string }

export const api = {
  // Composition : le BFF appelle Contrats et Sinistres en parallèle.
  espace: (contrat: string) => request<Espace>(`/api/espace/${encodeURIComponent(contrat)}`),
  // La déclaration passe par le BFF, qui la relaie à Sinistres avec sa clé
  // d'idempotence : la même clé rend le même dossier, même envoyée deux fois.
  declarer: (contrat: string, d: Declaration, cle: string) =>
    request<Sinistre>(
      `/api/espace/${encodeURIComponent(contrat)}/sinistres`,
      { method: 'POST', body: JSON.stringify(d) },
      { 'Idempotency-Key': cle },
    ),
}

export const euros = (cents: number) =>
  (cents / 100).toLocaleString('fr-FR', { style: 'currency', currency: 'EUR' })

// Les codes des contextes, dits comme l'assuré les lit. Un code inconnu
// s'affiche tel quel : le BFF ne filtre pas les états que Sinistres ajoute.
const natures: Record<string, string> = {
  incendie: 'Incendie',
  'degat-des-eaux': 'Dégât des eaux',
  'catastrophe-naturelle': 'Catastrophe naturelle',
  vol: 'Vol',
  'bris-de-glace': 'Bris de glace',
}
export const nature = (code: string) => natures[code] ?? code

// Ce que Sinistres accepte de déclarer (l'énumération de son API), et non
// ce que le contrat couvre : décider de la couverture est le travail de
// Sinistres, qui refuse avec son motif. Le chapitre VI.3 tire cette liste
// de l'OpenAPI au lieu de la recopier.
export const naturesDeclarables = ['incendie', 'degat-des-eaux', 'vol', 'bris-de-glace', 'catastrophe-naturelle']

const etats: Record<string, string> = {
  annulation_demandee: 'annulation demandée',
  en_expertise: 'en expertise',
  reglement_demande: 'règlement demandé',
  regle: 'réglé',
  refuse: 'refusé',
  sans_indemnite: 'sans indemnité',
  coordonnees_a_rectifier: 'coordonnées à rectifier',
  a_recouvrer: 'à recouvrer',
}
export const etat = (code: string) => etats[code] ?? code
