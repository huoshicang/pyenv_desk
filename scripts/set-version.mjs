import fs from "node:fs";
import { fileURLToPath } from "node:url";

const version = process.argv[2];
if (!version) {
  console.error("usage: node scripts/set-version.mjs <version>");
  process.exit(1);
}

const path = fileURLToPath(new URL("../wails.json", import.meta.url));
const config = JSON.parse(fs.readFileSync(path, "utf8"));
config.info = config.info || {};
config.info.productName = config.info.productName || "pyenv desk";
config.info.productVersion = version;

fs.writeFileSync(path, JSON.stringify(config, null, 2) + "\n");
console.log(`wails.json productVersion = ${version}`);
