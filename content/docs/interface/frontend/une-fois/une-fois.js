// VI.2.3 : déclarer une fois, dans un vrai navigateur. Un double clic, puis
// une réponse perdue (le serveur a traité la déclaration, le navigateur ne
// le sait pas) et un nouvel essai ; avec la clé d'idempotence de
// l'application, puis sans elle.
const puppeteer = require("puppeteer");
const { ESPACE, SINISTRES } = process.env;
const pause = (ms) => new Promise((r) => setTimeout(r, ms));

async function remplir(page, selecteur, valeur) {
  await page.evaluate((sel, v) => {
    const el = document.querySelector(sel);
    const proto = el.tagName === "SELECT" ? HTMLSelectElement.prototype : HTMLInputElement.prototype;
    Object.getOwnPropertyDescriptor(proto, "value").set.call(el, v);
    el.dispatchEvent(new Event(el.tagName === "SELECT" ? "change" : "input", { bubbles: true }));
  }, selecteur, valeur);
}

const dossiers = async () => (await (await fetch(`${SINISTRES}/v1/sinistres?contrat=H-1042`)).json()).items.map((s) => s.numero);

// scenario : ouvre l'écran, saisit une déclaration, puis joue « gestes ».
// perdre : la première réponse est perdue ; sansCle : l'en-tête
// Idempotency-Key est retiré, comme si l'application ne l'envoyait pas.
async function scenario(navigateur, titre, jour, { perdre = false, sansCle = false, gestes }) {
  const page = await navigateur.newPage();
  await page.setRequestInterception(true);
  const posts = [];
  page.on("request", async (r) => {
    if (r.method() !== "POST") return r.continue();
    const headers = { ...r.headers() };
    if (sansCle) delete headers["idempotency-key"];
    posts.push(headers["idempotency-key"] ? "avec clé" : "sans clé");
    if (perdre && posts.length === 1) {
      // Le serveur reçoit la déclaration et la traite ; sa réponse se perd.
      await fetch(r.url(), { method: "POST", headers, body: r.postData() });
      return r.abort("timedout");
    }
    r.continue({ headers });
  });
  await page.goto(`${ESPACE}/contrats/H-1042`, { waitUntil: "networkidle0" });
  const avant = await dossiers();
  await remplir(page, "select[aria-label=Nature]", "degat-des-eaux");
  await remplir(page, "input[aria-label='Survenu le']", jour);
  await remplir(page, "input[aria-label=IBAN]", "FR76 3000 6000 0112 3456 7890 189");
  const vus = await gestes(page);
  await pause(500);
  const nouveaux = (await dossiers()).filter((n) => !avant.includes(n));
  console.log(`  ${titre}`);
  for (const v of vus) console.log(`      ${v}`);
  console.log(`      requêtes POST envoyées : ${posts.length} (${posts.join(", ")}) ; dossiers ouverts : ${nouveaux.length} ${nouveaux.join(" ")}`);
  await page.close();
}

const message = (page) =>
  page.$eval("form [role=status], form [role=alert]", (el) => `l'écran affiche : « ${el.textContent.trim()} »`).catch(() => "l'écran n'affiche rien");

(async () => {
  const navigateur = await puppeteer.launch({ executablePath: "/usr/bin/chromium-browser", args: ["--no-sandbox", "--disable-gpu"] });
  console.log("== Dans le navigateur");
  await scenario(navigateur, "un double clic sur « Déclarer »", "2026-05-02", {
    gestes: async (page) => {
      await Promise.all([page.click("button[type=submit]"), page.click("button[type=submit]")]);
      await page.waitForSelector("form [role=status]");
      return [await message(page)];
    },
  });
  for (const sansCle of [false, true]) {
    await scenario(navigateur, `la réponse perdue, puis « Déclarer » de nouveau (${sansCle ? "sans" : "avec"} la clé)`, sansCle ? "2026-05-04" : "2026-05-03", {
      perdre: true,
      sansCle,
      gestes: async (page) => {
        await page.click("button[type=submit]");
        await page.waitForSelector("form [role=alert]");
        const vus = [await message(page)];
        await page.click("button[type=submit]");
        await page.waitForSelector("form [role=status]");
        vus.push(await message(page));
        return vus;
      },
    });
  }
  await navigateur.close();
})().catch((e) => { console.error(e); process.exit(1); });
