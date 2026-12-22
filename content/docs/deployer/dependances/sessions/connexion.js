// VIII.3.3 : Mme Martin se connecte dans le navigateur ; le script écrit le
// cookie de session du BFF, que la démonstration reprend ensuite avec curl.
const puppeteer = require("puppeteer");
const { ESPACE } = process.env;

(async () => {
  const navigateur = await puppeteer.launch({ executablePath: "/usr/bin/chromium-browser", args: ["--no-sandbox", "--disable-gpu"] });
  const page = await navigateur.newPage();
  await page.goto(`${ESPACE}/auth/connexion?retour=%2Fcontrats`, { waitUntil: "networkidle0" });
  await page.type("#username", "martin");
  await page.type("#password", "martin");
  await Promise.all([page.waitForNavigation({ waitUntil: "networkidle0" }), page.click("#kc-login")]);
  const cookie = (await page.cookies(ESPACE)).find((c) => c.name.endsWith("espace_session"));
  console.log(`${cookie.name}=${cookie.value}`);
  await navigateur.close();
})().catch((e) => { console.error(e); process.exit(1); });
