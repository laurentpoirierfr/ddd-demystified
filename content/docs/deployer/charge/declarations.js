// La tempête (chapitre VIII.9) : des assurés déclarent un sinistre par
// l'espace assuré, à un débit fixé. Le modèle est ouvert : les déclarations
// arrivent au débit demandé, que le système suive ou non, comme des clients
// qui ne savent pas que les autres déclarent en même temps. Un modèle fermé
// (N utilisateurs qui attendent chaque réponse) ralentirait avec le système,
// et cacherait la saturation.
//
// Variables : DEBIT (déclarations par seconde), DUREE, SESSIONS (des
// cookies de session de l'espace assuré, séparés par des virgules : chaque
// utilisateur virtuel garde la sienne, comme autant d'assurés), CONTRATS (numéros séparés par des
// virgules), ORIGINE (l'adresse publique de l'espace assuré), CIBLE (où
// joindre Traefik).
import http from 'k6/http'
import { Counter } from 'k6/metrics'

// Un compteur par code attendu : un compteur étiqueté n'apparaît pas, code
// par code, dans le résumé. 0 : pas de réponse dans le délai.
const attendus = ['0', '201', '400', '401', '429', '500', '502', '503', '504']
const codes = Object.fromEntries(attendus.map((c) => [c, new Counter(`code_${c}`)]))
const autres = new Counter('code_autre')
const contrats = __ENV.CONTRATS.split(',')
const sessions = __ENV.SESSIONS.split(',')

export const options = {
  discardResponseBodies: true,
  scenarios: {
    tempete: {
      executor: 'constant-arrival-rate',
      rate: Number(__ENV.DEBIT),
      timeUnit: '1s',
      duration: __ENV.DUREE || '30s',
      preAllocatedVUs: 50,
      maxVUs: 1000,
    },
  },
  summaryTrendStats: ['p(50)', 'p(95)', 'p(99)'],
}

export default function () {
  const contrat = contrats[Math.floor(Math.random() * contrats.length)]
  const r = http.post(
    `${__ENV.CIBLE}/api/espace/${contrat}/sinistres`,
    JSON.stringify({ nature: 'catastrophe-naturelle', survenu_le: '2026-12-22', iban: 'FR76 3000 6000 0112 3456 7890 189' }),
    {
      headers: {
        Host: 'espace.localhost',
        Origin: __ENV.ORIGINE,
        Cookie: `espace_session=${sessions[__VU % sessions.length]}`,
        'Content-Type': 'application/json',
        'Idempotency-Key': `tempete-${__VU}-${__ITER}-${Date.now()}`,
      },
      timeout: '10s',
      tags: { name: 'declarer' },
    },
  )
  ;(codes[String(r.status)] || autres).add(1)
}

// Le résumé, en quelques lignes : le débit obtenu, les durées, les codes.
export function handleSummary(d) {
  const m = d.metrics
  const ms = (v) => `${Math.round(v)} ms`
  const parCode = [...attendus, 'autre']
    .filter((c) => m[`code_${c}`])
    .map((c) => `${c} × ${m[`code_${c}`].values.count}`)
    .join(', ')
  const lignes = [
    `demandé ${__ENV.DEBIT}/s, obtenu ${(m.iterations.values.rate || 0).toFixed(0)}/s, abandonnées ${m.dropped_iterations ? m.dropped_iterations.values.count : 0}`,
    `durée p50 ${ms(m.http_req_duration.values['p(50)'])}, p95 ${ms(m.http_req_duration.values['p(95)'])}, p99 ${ms(m.http_req_duration.values['p(99)'])}`,
    `codes : ${parCode}`,
  ]
  return { stdout: lignes.join('\n') + '\n' }
}
