// VI.3.3 : les refus du métier dans le formulaire de déclaration. Pour
// chaque saisie, ce que l'écran affiche, et sous quel champ.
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
  await page.setViewport({ width: 1000, height: 560 });
  await page.emulateMediaFeatures([{ name: "prefers-color-scheme", value: "dark" }]);
  await page.goto(`${ESPACE}/contrats/H-1042`, { waitUntil: "networkidle0" });
  const IBAN = "FR76 3000 6000 0112 3456 7890 189";
  const cas = [
    ["un IBAN dont la clé est fausse", "degat-des-eaux", "2026-04-02", "FR76 3000 6000 0112 3456 7890 198"],
    ["un sinistre survenu dans le futur", "degat-des-eaux", "2099-01-01", IBAN],
    ["un vol, que le contrat ne couvre pas", "vol", "2026-04-02", IBAN],
  ];
  console.log("== Dans le formulaire : ce que l'écran affiche, et où");
  for (const [titre, nature, jour, iban] of cas) {
    await remplir(page, "select[aria-label=Nature]", nature);
    await remplir(page, "input[aria-label='Survenu le']", jour);
    await remplir(page, "input[aria-label=IBAN]", iban);
    await page.click("button[type=submit]");
    await page.waitForSelector("form [role=alert], form [role=status]");
    const vu = await page.evaluate(() => {
      const champ = document.querySelector("form [data-champ]");
      if (champ) return `sous le champ ${champ.dataset.champ} : « ${champ.textContent} »`;
      const autre = document.querySelector("form [role=alert], form [role=status]");
      return `en bas du formulaire : « ${autre.textContent} »`;
    });
    console.log(`  ${titre}\n      ${vu}`);
    if (titre.startsWith("un IBAN")) await (await page.$("form")).screenshot({ path: "/sortie/refus.png" });
  }
  const numero = (await page.$eval("form [role=status]", (el) => el.textContent)).match(/S-\d+/)[0];
  await page.waitForSelector(`[data-dossier=${numero}]`);
  const ligne = await page.$eval(`[data-dossier=${numero}]`, (tr) => [...tr.cells].map((c) => c.innerText.replace(/\n/g, " — ")).join(" | "));
  console.log(`  et dans la liste des sinistres : ${ligne}`);
  await navigateur.close();
})().catch((e) => { console.error(e); process.exit(1); });
