// VI.2.1 : un parcours de l'assuré dans un vrai navigateur (ouvrir son
// espace, déclarer un sinistre), et toutes les requêtes que l'application
// envoie pour cela.
const puppeteer = require("puppeteer");
const { ESPACE } = process.env;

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
  await page.setViewport({ width: 1000, height: 820 });
  // Les captures du livre montrent l'application dans son thème sombre, gris.
  await page.emulateMediaFeatures([{ name: "prefers-color-scheme", value: "dark" }]);
  const vues = [];
  page.on("response", (r) => {
    const u = new URL(r.url());
    if (!u.protocol.startsWith("http")) return;
    const chemin = u.pathname.replace(/-[A-Za-z0-9_]{8}\.(js|css)$/, "-….$1");
    vues.push(`${r.request().method().padEnd(5)}${chemin.padEnd(34)}${r.status()}`);
  });
  await page.goto(`${ESPACE}/contrats/H-1042`, { waitUntil: "networkidle0" });
  await remplir(page, "select[aria-label=Nature]", "vol");
  await remplir(page, "input[aria-label='Survenu le']", "2026-04-02");
  await remplir(page, "input[aria-label=IBAN]", "FR76 3000 6000 0112 3456 7890 189");
  await page.click("button[type=submit]");
  await page.waitForSelector("form [role=status]");
  await page.waitForNetworkIdle();
  console.log("== Les requêtes du navigateur : ouvrir son espace, déclarer un vol");
  for (const v of vues) console.log(`  ${v}`);
  console.log("\n== Ce que l'écran affiche ensuite : le message, puis la liste des sinistres");
  console.log(`  ${await page.$eval("form [role=status]", (el) => el.textContent)}`);
  const lignes = await page.$$eval("table tr", (trs) => trs.map((tr) => [...tr.cells].map((c) => c.innerText.replace(/\n/g, " — ")).join(" | ")));
  for (const l of lignes) console.log(`  ${l}`);
  await page.screenshot({ path: "/sortie/ecran.png" });
  await navigateur.close();
})().catch((e) => { console.error(e); process.exit(1); });
