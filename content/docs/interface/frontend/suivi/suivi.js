// VI.2.2 : l'écran « mon contrat » dans un vrai navigateur, pendant que la
// saga fait avancer le dossier sans l'assuré. On note ce que l'écran montre,
// quand, et chaque requête qu'il envoie au BFF.
const puppeteer = require("puppeteer");
const { ESPACE, SINISTRES } = process.env;

const t0 = Date.now();
const t = () => ((Date.now() - t0) / 1000).toFixed(1).padStart(5) + " s";
const pause = (ms) => new Promise((r) => setTimeout(r, ms));

// remplir : donne une valeur à un champ comme le ferait l'utilisateur, pour
// que React la voie.
async function remplir(page, selecteur, valeur) {
  await page.evaluate((sel, v) => {
    const el = document.querySelector(sel);
    const proto = el.tagName === "SELECT" ? HTMLSelectElement.prototype : HTMLInputElement.prototype;
    Object.getOwnPropertyDescriptor(proto, "value").set.call(el, v);
    el.dispatchEvent(new Event(el.tagName === "SELECT" ? "change" : "input", { bubbles: true }));
  }, selecteur, valeur);
}

(async () => {
  const navigateur = await puppeteer.launch({ executablePath: "/usr/bin/chromium-browser", args: ["--no-sandbox", "--disable-gpu"] });
  const page = await navigateur.newPage();
  const requetes = [];
  page.on("request", (r) => {
    const u = new URL(r.url());
    if (u.pathname.startsWith("/api/")) requetes.push({ at: Date.now(), quoi: `${r.method()} ${u.pathname}` });
  });
  await page.goto(`${ESPACE}/contrats/H-1042`, { waitUntil: "networkidle0" });

  await remplir(page, "select[aria-label=Nature]", "degat-des-eaux");
  await remplir(page, "input[aria-label='Survenu le']", "2026-03-14");
  await remplir(page, "input[aria-label=IBAN]", "FR76 3000 6000 0112 3456 7890 189");
  const declareLe = Date.now();
  await page.click("button[type=submit]");
  await page.waitForSelector("[data-dossier=S-000001] [data-etat]");

  // Ce que l'écran montre du dossier, relevé toutes les 50 ms.
  const vus = [];
  let dernier = "";
  let expertise = 0, regleVu = 0;
  const releve = setInterval(async () => {
    const e = await page.$eval("[data-dossier=S-000001] [data-etat]", (el) => el.textContent).catch(() => "");
    if (e && e !== dernier) {
      dernier = e;
      vus.push({ at: Date.now(), e });
      if (e === "réglé") regleVu = Date.now();
    }
  }, 50);

  // L'expert passe 5 s après la déclaration : son geste ne passe pas par
  // l'espace assuré, mais par l'API de Sinistres.
  await pause(5000 - (Date.now() - declareLe));
  expertise = Date.now();
  await fetch(`${SINISTRES}/v1/sinistres/S-000001/expertise`, {
    method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ dommages_centimes: 200000 }),
  });
  while (!regleVu) await pause(100);
  await pause(60_000); // le dossier est clos : l'écran ne devrait plus rien demander
  clearInterval(releve);
  const fin = Date.now();

  const rel = (at) => ((at - declareLe) / 1000).toFixed(1).padStart(5) + " s";
  console.log("== Ce que l'écran montre du dossier S-000001 (temps depuis le clic sur « Déclarer »)");
  for (const v of vus) console.log(`  ${rel(v.at)}  ${v.e}`);
  console.log(`  (l'expert envoie son rapport à ${rel(expertise)})`);

  // Les étapes, selon Sinistres : la date de chaque ligne de l'historique.
  const s = await (await fetch(`${SINISTRES}/v1/sinistres/S-000001`)).json();
  console.log("\n== Les mêmes étapes, selon l'historique de Sinistres");
  for (const h of s.historique) console.log(`  ${rel(Date.parse(h.le))}  ${h.quoi.replace(/FR76 \*\*\*\* \*\*\*\* \d+/, "FR76 …")}`);

  console.log("\n== Les requêtes de l'écran au BFF après la déclaration");
  const apres = requetes.filter((r) => r.at >= declareLe);
  for (const r of apres) console.log(`  ${rel(r.at)}  ${r.quoi}`);
  const pendant = apres.filter((r) => r.at <= regleVu).length;
  const ensuite = apres.filter((r) => r.at > regleVu).length;
  console.log(`  dossier en cours (${((regleVu - declareLe) / 1000).toFixed(0)} s) : ${pendant} requête(s) ; dossier clos, pendant les ${((fin - regleVu) / 1000).toFixed(0)} s suivantes : ${ensuite}`);

  await page.screenshot({ path: "/sortie/suivi.png" });
  await navigateur.close();
})().catch((e) => { console.error(e); process.exit(1); });
