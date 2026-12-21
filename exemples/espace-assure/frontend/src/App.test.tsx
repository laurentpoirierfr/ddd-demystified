import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import App from './App'
import { fauxBFF } from './test/faux-bff'
import { EspacePage } from './espace/EspacePage'

// La connexion vue de l'écran (chapitre VII.2) : l'écran ne voit jamais de
// jeton, seulement s'il y a une session et le nom de la personne.
describe('La personne connectée', () => {
  it('ne propose rien quand le BFF ne demande pas de connexion', async () => {
    fauxBFF({ status: 404, corps: { type: 'about:blank', title: 'Not Found', status: 404 } })
    render(<App />)
    await screen.findByText('Bienvenue dans votre espace')
    expect(screen.queryByText('Se connecter')).toBeNull()
  })

  it('propose de se connecter, et de revenir à la page', async () => {
    fauxBFF({ status: 200, corps: { connecte: false } })
    render(<App />)
    const lien = await screen.findByRole('link', { name: 'Se connecter' })
    expect(lien.getAttribute('href')).toBe('/auth/connexion?retour=%2F')
  })

  it('affiche son nom et le geste pour sortir', async () => {
    fauxBFF({ status: 200, corps: { connecte: true, nom: 'Claire Martin' } })
    render(<App />)
    expect(await screen.findByText('Claire Martin')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Se déconnecter' })).toBeTruthy()
  })

  it('invite à se connecter quand une API répond 401', async () => {
    fauxBFF({ status: 401, corps: { type: 'about:blank', title: 'Unauthorized', status: 401, detail: 'authentication required' } })
    render(<EspacePage contrat="H-1042" />)
    expect(await screen.findByText('Connectez-vous pour voir votre espace')).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Se connecter' }).getAttribute('href')).toContain('/auth/connexion?retour=')
  })
})
