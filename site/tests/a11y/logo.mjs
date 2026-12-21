// Writes the files made from the logo, site/static/images/logo.svg, the
// original drawing: the favicons, the PNG for places that cannot show SVG,
// and the social card. Run it after a change to the logo or to
// site/assets/images/social-card.svg (site/README.md, Social cards).
//
//   node logo.mjs
//
// It uses the accessibility check's Playwright, and CHROMIUM_PATH as
// check.mjs does.
import { copyFile, readFile, writeFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright";

const site = new URL("../../", import.meta.url);
const file = (name) => fileURLToPath(new URL(name, site));
const svg = await readFile(file("static/images/logo.svg"));

// ico wraps one PNG in an ICO of one image: a 6 byte header, then a 16 byte
// directory entry, then the PNG as it is.
function ico(png, size) {
  const head = Buffer.alloc(22);
  head.writeUInt16LE(1, 2); // type: icon
  head.writeUInt16LE(1, 4); // one image
  head.writeUInt8(size, 6);
  head.writeUInt8(size, 7);
  head.writeUInt16LE(1, 10); // color planes
  head.writeUInt16LE(32, 12); // bits a pixel
  head.writeUInt32LE(png.length, 14);
  head.writeUInt32LE(head.length, 18);
  return Buffer.concat([head, png]);
}

const browser = await chromium.launch({
  executablePath: process.env.CHROMIUM_PATH || undefined,
});
try {
  const render = async (size) => {
    const page = await browser.newPage({ viewport: { width: size, height: size } });
    await page.setContent(
      `<body style="margin:0"><img style="display:block" width="${size}" height="${size}" ` +
        `src="data:image/svg+xml;base64,${svg.toString("base64")}">`,
    );
    await page.locator("img").evaluate((img) => img.decode());
    const png = await page.screenshot({ omitBackground: true });
    await page.close();
    return png;
  };
  const icon = await render(32);
  await copyFile(file("static/images/logo.svg"), file("static/favicons/favicon.svg"));
  await writeFile(file("static/favicons/favicon-32x32.png"), icon);
  await writeFile(file("static/favicon.ico"), ico(icon, 32));
  await writeFile(file("static/favicons/apple-touch-icon-180x180.png"), await render(180));
  await writeFile(file("static/images/logo-512.png"), await render(512));

  const card = await browser.newPage({ viewport: { width: 1200, height: 630 } });
  await card.goto(new URL("assets/images/social-card.svg", site).href, { waitUntil: "load" });
  await card.evaluate(() => document.fonts.ready);
  await card.screenshot({ path: file("static/images/social-card.png") });
} finally {
  await browser.close();
}
