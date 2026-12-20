import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { etats, type Etat, type Sinistre } from '../api'
import { sinistre } from '../test/faux-bff'
import { Sinistres } from './Sinistres'

// La ligne d'un dossier, telle que l'assuré la lit.
const ligne = (numero: string) => screen.getByRole('row', { name: new RegExp(numero) }).textContent

describe('Mes sinistres', () => {
  it.each(Object.keys(etats) as Etat[])('dit l’état %s avec son mot et son explication', (e) => {
    render(<Sinistres sinistres={[sinistre({ etat: e })]} />)
    expect(ligne('S-000001')).toContain(etats[e].mot)
    expect(ligne('S-000001')).toContain(etats[e].explication)
  })

  it('donne le motif de Sinistres quand il y en a un', () => {
    render(<Sinistres sinistres={[sinistre({ etat: 'refuse', motif: 'contrat H-1042, vol : garantie non souscrite' })]} />)
    expect(ligne('S-000001')).toContain('contrat H-1042, vol : garantie non souscrite')
  })

  it('affiche tel quel un état que l’écran ne connaît pas encore', () => {
    const inconnu = { ...sinistre(), etat: 'en_contestation' } as unknown as Sinistre
    render(<Sinistres sinistres={[inconnu]} />)
    expect(ligne('S-000001')).toContain('en contestation')
  })

  it('distingue « Sinistres n’a pas répondu » de « aucun sinistre »', () => {
    const { unmount } = render(<Sinistres sinistres={null} />)
    expect(screen.getByRole('status').textContent).toContain('ne peuvent pas être affichés')
    unmount()
    render(<Sinistres sinistres={[]} />)
    expect(screen.getByText('Aucun sinistre déclaré sur ce contrat.')).toBeTruthy()
  })
})
