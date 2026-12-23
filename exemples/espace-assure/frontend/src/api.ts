// Appels au BFF. Les chemins sont relatifs : en production, l'application est
// servie par le BFF lui-même ; en développement, Vite relaie /api vers lui
// (vite.config.ts).
//
// Les types ne sont pas écrits ici : ils sont générés à partir du contrat de
// l'espace assuré (api/openapi.yaml, make web-types), lui-même généré à
// partir du code du BFF (make openapi). Un champ renommé dans le BFF casse la
// compilation de l'application, au lieu d'afficher « NaN € ».
import type { components } from './generated/espace'
import type { components as menuComponents } from './generated/menu'
import type { components as contratsComponents } from './generated/contrats'

type Schemas = components['schemas']
export type Espace = Schemas['Espace']
export type Contrat = Schemas['Contrat']
export type Garantie = Schemas['Garantie']
export type Franchise = Schemas['Franchise']
export type Sinistre = Schemas['Sinistre']
export type Declaration = Schemas['Declaration']
// Le langage publié par Sinistres, repris par le contrat de l'espace assuré.
export type Nature = Declaration['nature']
export type Etat = Sinistre['etat']

// Le menu (chapitre VII.7), du service du menu ; la liste des contrats, de
// Contrats, relayée telle quelle par le BFF.
export type Menu = menuComponents['schemas']['MenuOutputBody']
export type EntreeMenu = menuComponents['schemas']['EntreeDTO']
export type ContratListe = contratsComponents['schemas']['ContratCorps']

// Les erreurs du BFF suivent la RFC 9457 (application/problem+json) ; les
// refus du métier sont ceux de Sinistres, avec leur type et leurs champs.
export type Problem = Schemas['ErrorModel']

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
    throw new ApiError({ title: res.statusText, status: res.status, ...body })
  }
  return body as T
}

// La session (chapitre VII.2) : le BFF garde les jetons, l'écran ne sait
// que le nom de la personne connectée. /api/moi n'est pas une API composée :
// il vient de la connexion du BFF, et n'existe pas quand elle est désactivée.
export type Moi = { connecte: boolean; nom?: string }

// L'adresse qui lance la connexion, et ramène ensuite à la page retour.
export const connexion = (retour: string) => `/auth/connexion?retour=${encodeURIComponent(retour)}`

export const api = {
  // null : le BFF ne demande pas de connexion (parties V et VI).
  moi: () =>
    request<Moi>('/api/moi').catch((e: ApiError) => {
      if (e.problem.status === 404) return null
      throw e
    }),
  // Le BFF ferme sa session et rend l'adresse où fermer celle du
  // fournisseur d'identité.
  deconnecter: () => request<{ redirection: string }>('/auth/deconnexion', { method: 'POST' }),
  // Le menu de l'espace : celui de l'anonyme sans session ; avec une
  // session, le BFF joint le jeton, et le service du menu le lit.
  menu: () => request<Menu>('/api/menu/espace'),
  // Les contrats de la personne connectée : Contrats ne rend à un assuré que
  // les siens, quel que soit le filtre demandé.
  contrats: () => request<{ contrats: ContratListe[] | null }>('/api/contrats?limite=20'),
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

// Les natures, dites comme l'assuré les lit. Record<Nature, …> : une nature
// que Sinistres ajoute à son langage, et que l'écran ne sait pas dire, est
// une erreur de compilation.
const natures: Record<Nature, string> = {
  incendie: 'Incendie',
  'degat-des-eaux': 'Dégât des eaux',
  vol: 'Vol',
  'bris-de-glace': 'Bris de glace',
  'catastrophe-naturelle': 'Catastrophe naturelle',
  'dommages-electriques': 'Dommages électriques',
}
// Une garantie vient de Contrats, dont la nature n'est pas typée : un code
// inconnu s'affiche tel quel.
export const nature = (code: string) => natures[code as Nature] ?? code

// Ce que Sinistres accepte de déclarer : les natures de son langage, pas
// celles que le contrat couvre (décider de la couverture est son travail).
export const naturesDeclarables = Object.keys(natures) as Nature[]

// Les états d'un dossier : le mot, et ce qu'il veut dire pour l'assuré. Ici
// aussi, un état sans explication ne compile pas.
export const etats: Record<Etat, { mot: string; explication: string }> = {
  en_expertise: { mot: 'en expertise', explication: 'Un expert va chiffrer les dommages.' },
  reglement_demande: { mot: 'règlement demandé', explication: "L'indemnité est chiffrée ; le virement est en cours." },
  coordonnees_a_rectifier: {
    mot: 'coordonnées à rectifier',
    explication: 'Votre banque a refusé le virement : il nous faut un autre IBAN.',
  },
  regle: { mot: 'réglé', explication: "L'indemnité vous a été versée." },
  sans_indemnite: { mot: 'sans indemnité', explication: 'Les dommages ne dépassent pas la franchise.' },
  refuse: { mot: 'refusé', explication: 'Le contrat ne couvre pas ce sinistre.' },
  annulation_demandee: {
    mot: 'annulation demandée',
    explication: "Le contrat a été résilié avant le sinistre : le règlement est en cours d'annulation.",
  },
  a_recouvrer: { mot: 'à recouvrer', explication: 'Une indemnité a été versée à tort ; elle doit être remboursée.' },
}

// etat : le mot d'un état, et son explication. Le compilateur garantit qu'un
// état du contrat a les siens ; il ne garantit pas l'ordre des déploiements.
// Un état que Sinistres envoie avant que l'écran ne le connaisse s'affiche
// tel quel, au lieu de casser la page.
export const etat = (code: string) => etats[code as Etat] ?? { mot: code.replaceAll('_', ' '), explication: '' }
