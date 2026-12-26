// A very small registry, the shop where npm gets its packages. It offers the
// .tgz files of this folder, only on this computer.
//
//   node registry/server.js
//
// A port in the first argument is used in place of 4879.
const crypto = require("node:crypto");
const fs = require("node:fs");
const http = require("node:http");
const path = require("node:path");
const zlib = require("node:zlib");

// description reads package.json out of a package, which is a packed tar file.
function description(data) {
  const tar = zlib.gunzipSync(data);
  for (let at = 0; tar[at]; ) {
    const name = tar.toString("utf8", at, at + 100).replace(/\0.*$/s, "");
    const size = parseInt(tar.toString("utf8", at + 124, at + 136), 8);
    if (name === "package/package.json") return JSON.parse(tar.toString("utf8", at + 512, at + 512 + size));
    at += 512 + Math.ceil(size / 512) * 512;
  }
  throw new Error("no package.json");
}

const newer = (a, b) => a.localeCompare(b, "en", { numeric: true });

function answer(address, name) {
  const versions = {};
  for (const file of fs.readdirSync(__dirname).filter((file) => file.endsWith(".tgz"))) {
    const data = fs.readFileSync(path.join(__dirname, file));
    const about = description(data);
    if (about.name !== name) continue;
    const integrity = `sha512-${crypto.createHash("sha512").update(data).digest("base64")}`;
    versions[about.version] = { ...about, dist: { tarball: `${address}/${file}`, integrity } };
  }
  const latest = Object.keys(versions).sort(newer).at(-1);
  return latest && { name, versions, "dist-tags": { latest } };
}

const server = http.createServer((request, response) => {
  const address = `http://127.0.0.1:${server.address().port}`;
  const name = path.basename(decodeURIComponent(request.url));
  const file = path.join(__dirname, name);
  if (name.endsWith(".tgz") && fs.existsSync(file)) return response.end(fs.readFileSync(file));
  const found = answer(address, name);
  response.writeHead(found ? 200 : 404, { "Content-Type": "application/json" });
  response.end(JSON.stringify(found || { error: `no package ${name} here` }));
});

server.on("error", (error) => {
  console.error(`The registry cannot start: ${error.message}`);
  process.exit(1);
});
server.listen(Number(process.argv[2] ?? 4879), "127.0.0.1", () => {
  console.log(`The registry is at http://127.0.0.1:${server.address().port}. Ctrl+C stops it.`);
});
