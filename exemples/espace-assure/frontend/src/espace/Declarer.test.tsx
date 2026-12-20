import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { naturesDeclarables, type Problem } from '../api'
import { fauxBFF, sinistre } from '../test/faux-bff'
import { Declarer } from './Declarer'

const IBAN = 'FR76 3000 6000 0112 3456 7890 189'

// L'assuré ouvre le formulaire et le remplit, comme il le ferait : par les
// libellés des champs, pas par des sélecteurs CSS.
async function remplir(date = '2026-04-02') {
  const u = userEvent.setup()
  render(<Declarer contrat="H-1042" natures={naturesDeclarables} onDeclare={() => {}} />)
  await u.selectOptions(screen.getByLabelText('Nature'), 'Dégât des eaux')
  await u.type(screen.getByLabelText('Survenu le'), date)
  await u.type(screen.getByLabelText('IBAN'), IBAN)
  return u
}
const declarer = (u: ReturnType<typeof userEvent.setup>) => u.click(screen.getByRole('button', { name: 'Déclarer' }))
const ibanFaux: Problem = {
  type: 'urn:sinistres:regle:iban-invalide',
  title: 'Déclaration refusée',
  status: 422,
  detail: 'IBAN invalide : clé de contrôle fausse',
  errors: [{ location: 'body.iban', message: 'IBAN invalide : clé de contrôle fausse' }],
}
// La description d'un champ, telle qu'un lecteur d'écran la lit avec lui.
const description = (champ: HTMLElement) =>
  document.getElementById(champ.getAttribute('aria-describedby') ?? '')?.textContent

describe('Déclarer un sinistre', () => {
  it('envoie la saisie au BFF, et dit le numéro du dossier', async () => {
    const requetes = fauxBFF({ status: 201, corps: sinistre({ numero: 'S-000007' }) })
    await declarer(await remplir())
    expect(await screen.findByRole('status')).toHaveProperty('textContent', 'Sinistre S-000007 déclaré.')
    expect(requetes).toMatchObject([
      {
        methode: 'POST',
        chemin: '/api/espace/H-1042/sinistres',
        corps: { nature: 'degat-des-eaux', survenu_le: '2026-04-02', iban: IBAN },
      },
    ])
  })

  it('affiche un refus du métier sous le champ qu’il nomme', async () => {
    fauxBFF({ status: 422, corps: ibanFaux })
    await declarer(await remplir())
    await screen.findByRole('alert')
    const iban = screen.getByLabelText('IBAN')
    expect(iban.getAttribute('aria-invalid')).toBe('true')
    expect(description(iban)).toBe('IBAN invalide : clé de contrôle fausse')
    expect(screen.getByLabelText('Survenu le').getAttribute('aria-invalid')).toBeNull()
  })

  it('efface le refus quand l’assuré corrige le champ', async () => {
    fauxBFF({ status: 422, corps: ibanFaux })
    const u = await remplir()
    await declarer(u)
    await screen.findByRole('alert')
    await u.type(screen.getByLabelText('IBAN'), ' ')
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('n’envoie qu’une déclaration sur un double clic', async () => {
    const requetes = fauxBFF('attente')
    const u = await remplir()
    await u.dblClick(screen.getByRole('button', { name: 'Déclarer' }))
    expect(requetes).toHaveLength(1)
    expect(screen.getByRole('button', { name: 'Envoi…' })).toHaveProperty('disabled', true)
  })

  it('renvoie la même clé après une coupure : un seul dossier', async () => {
    const requetes = fauxBFF('coupure', { status: 201, corps: sinistre() })
    const u = await remplir()
    await declarer(u)
    expect((await screen.findByRole('alert')).textContent).toContain('peut-être été reçue')
    await declarer(u)
    await screen.findByRole('status')
    expect(requetes).toHaveLength(2)
    expect(requetes[0].cle).toBeTruthy()
    expect(requetes[1].cle).toBe(requetes[0].cle)
  })

  it('tire une nouvelle clé pour une autre saisie', async () => {
    const requetes = fauxBFF('coupure')
    const u = await remplir()
    await declarer(u)
    await screen.findByRole('alert')
    await u.clear(screen.getByLabelText('Survenu le'))
    await u.type(screen.getByLabelText('Survenu le'), '2026-04-03')
    await declarer(u)
    expect(requetes[1].cle).not.toBe(requetes[0].cle)
  })
})
