// Opens a page that runs the host in a browser and prints what the page
// showed: node browser.mjs chrome wasm_exec.js output-directory
import { spawn } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync } from "node:fs";
import { createServer } from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";

const [chrome, exec, out] = process.argv.slice(2);

const page = `<!doctype html><meta charset="utf-8"><body><script src="/exec.js"></script><script>
const get = async (f) => new Uint8Array(await (await fetch(f)).arrayBuffer());
(async () => {
  globalThis.module = await get("/fb2.wasm");
  globalThis.book = await get("/book.fb2");
  const go = new Go();
  const r = await WebAssembly.instantiate(await get("/browser.wasm"), go.importObject);
  await go.run(r.instance);
})().catch((e) => { document.body.textContent = "error: " + e; })
  .finally(() => fetch("/shown", { method: "POST",
    body: navigator.userAgent + "\\n" + document.body.textContent }));
</script>`;

const files = {
  "/exec.js": ["text/javascript", exec],
  "/fb2.wasm": ["application/wasm", join(out, "fb2.wasm")],
  "/book.fb2": ["application/xml", join(out, "book.fb2")],
  "/browser.wasm": ["application/wasm", join(out, "browser.wasm")],
};

const profile = mkdtempSync(join(tmpdir(), "browser-"));
let browser;

const done = (code) => {
  browser.once("exit", () => {
    rmSync(profile, { recursive: true, force: true });
    process.exit(code);
  });
  browser.kill();
};

const server = createServer((request, response) => {
  if (request.method === "POST") {
    let body = "";
    request.on("data", (part) => (body += part));
    request.on("end", () => {
      response.end();
      console.log(body.trimEnd());
      done(0);
    });
  } else if (files[request.url]) {
    const [type, file] = files[request.url];
    response.setHeader("content-type", type);
    response.end(readFileSync(file));
  } else if (request.url === "/") {
    response.setHeader("content-type", "text/html");
    response.end(page);
  } else {
    response.statusCode = 404;
    response.end();
  }
});

server.listen(0, "127.0.0.1", () => {
  browser = spawn(
    chrome,
    ["--headless", "--no-sandbox", "--disable-gpu", `--user-data-dir=${profile}`,
      `http://127.0.0.1:${server.address().port}/`],
    { stdio: "ignore" },
  );
  setTimeout(() => {
    console.log("no answer in 60 s");
    done(1);
  }, 60_000);
});
