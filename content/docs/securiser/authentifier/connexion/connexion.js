// VII.2.1 : la connexion de Mme Martin, vue du navigateur. Chaque page
// chargée (navigation), avec les seuls noms des paramètres : leurs valeurs
// changent à chaque passage.
const puppeteer = require("puppeteer");
const { ESPACE } = process.env;

const montrer = (adresse) => {
  const u = new URL(adresse);
  const lieu = u.origin === ESPACE ? "BFF" : "Keycloak";
  const params = [...u.searchParams.keys()];
  const chemin = u.pathname.replace("/realms/assurance/protocol/openid-connect", "…");
  return `${lieu.padEnd(8)} ${chemin}${params.length ? " ?" + params.join("&") : ""}`;
};

(async () => {
  const navigateur = await puppeteer.launch({ executablePath: "/usr/bin/chromium-browser", args: ["--no-sandbox", "--disable-gpu"] });
  const page = await navigateur.newPage();
  await page.setViewport({ width: 1000, height: 520 });
  await page.emulateMediaFeatures([{ name: "prefers-color-scheme", value: "dark" }]);
  const vus = [];
  page.on("response", (r) => {
    if (r.request().isNavigationRequest() && r.request().frame() === page.mainFrame())
      vus.push(`  ${r.request().method().padEnd(4)} ${montrer(r.url())}  → ${r.status()}`);
  });
  await page.goto(`${ESPACE}/contrats/H-1042`, { waitUntil: "networkidle0" });
  console.log("== L'espace, sans session : " + (await page.$eval("[role=alert] strong", (e) => e.textContent)));
  await Promise.all([page.waitForNavigation(), page.click("[role=alert] a")]);
  await page.type("#username", "martin");
  await page.type("#password", "martin");
  await Promise.all([page.waitForNavigation({ waitUntil: "networkidle0" }), page.click("#kc-login")]);
  await page.waitForSelector(".compte");
  console.log("\n== Le flux, page par page");
  console.log(vus.join("\n"));
  console.log("\n== De retour dans l'espace");
  console.log("  en-tête : " + (await page.$eval(".compte", (e) => e.childNodes[0].textContent)));
  console.log("  titre   : " + (await page.$eval("main h1", (e) => e.textContent)));
  await page.screenshot({ path: "/sortie/connexion.png" });
  await navigateur.close();
})().catch((e) => { console.error(e); process.exit(1); });
