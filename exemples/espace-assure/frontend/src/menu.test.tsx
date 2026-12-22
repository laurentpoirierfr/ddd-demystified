import { render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import App from './App'
import { Page } from './Page'
import { ContratsPage } from './contrats'
import { ROUTES } from './routes'
import { fauxBFF, fauxBFFParChemin, menu } from './test/faux-bff'

// Le menu (chapitre VII.7) : l'écran affiche ce que le service du menu
// donne, sans rien en déduire.
describe('Le menu', () => {
  it("affiche les entrées que le service donne, et marque la page affichée", async () => {
    const requetes = fauxBFFParChemin({
      '/api/moi': { status: 200, corps: { connecte: false } },
      '/api/menu/espace': { status: 200, corps: menu('/', '/urgence', '/devis', 'https://intranet.example/') },
    })
    render(<App />)
    const nav = within(await screen.findByRole('list'))
    expect((await nav.findAllByRole('link')).map((a) => a.getAttribute('href'))).toEqual([
      '/',
      '/urgence',
      '/devis',
      'https://intranet.example/',
    ])
    expect(nav.getByRole('link', { name: 'libellé /' }).getAttribute('aria-current')).toBe('page')
    expect(nav.getByRole('link', { name: /intranet/ }).textContent).toContain('↗')
    expect(requetes.map((r) => r.chemin)).toContain('/api/menu/espace')
  })

  it("garde l'accueil quand le service ne répond pas", async () => {
    fauxBFFParChemin({ '/api/moi': { status: 200, corps: { connecte: false } }, '/api/menu': 'coupure' })
    render(<App />)
    const nav = within(await screen.findByRole('list'))
    expect((await nav.findAllByRole('link')).map((a) => a.textContent)).toEqual(['Accueil'])
  })

  // Le pendant du test Go du service du menu : chaque route de routes.json
  // mène à une page. Le test Go vérifie qu'aucune entrée du menu ne mène
  // ailleurs qu'à une de ces routes.
  it.each(ROUTES.map((r) => r.chemin))('mène %s à une page', (chemin) => {
    fauxBFF('attente')
    render(<Page path={chemin.replace(':numero', 'H-1042')} />)
    expect(screen.queryByText('Page introuvable')).toBeNull()
  })

  it('ne mène pas un chemin inconnu à une page', () => {
    render(<Page path="/contrats/H-1042/autre" />)
    expect(screen.getByText('Page introuvable')).toBeTruthy()
  })
})

describe('Mes contrats', () => {
  it('liste les contrats que Contrats rend, avec un lien vers chacun', async () => {
    fauxBFF({
      status: 200,
      corps: {
        contrats: [
          {
            numero: 'H-1042',
            statut: 'en-cours',
            effet: '2026-01-01',
            souscrit_le: '2026-01-01T09:00:00Z',
            modifie_le: '2026-01-01T09:00:00Z',
            version: 1,
            assure: { nom: 'Claire Martin', courriel: 'martin@example.com' },
            bien: { adresse: '12 rue des Lilas, Lyon', valeur_centimes: 30000000 },
            garanties: [],
          },
        ],
      },
    })
    render(<ContratsPage />)
    expect((await screen.findByRole('link', { name: 'H-1042' })).getAttribute('href')).toBe('/contrats/H-1042')
  })
})
