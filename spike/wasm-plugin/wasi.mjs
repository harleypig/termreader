// Runs a WASI program under Node: node wasi.mjs directory program.wasm args...
// The directory is the program's "/".
import { readFile } from "node:fs/promises";
import { WASI } from "node:wasi";

const [dir, file, ...args] = process.argv.slice(2);
const wasi = new WASI({
  version: "preview1",
  args: [file, ...args],
  preopens: { "/": dir },
});
const module = await WebAssembly.compile(await readFile(file));

process.exitCode = wasi.start(
  await WebAssembly.instantiate(module, wasi.getImportObject()),
);
