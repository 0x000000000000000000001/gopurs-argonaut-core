import { spawnSync } from "node:child_process";
import { cpSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, isAbsolute, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const dev = process.argv.includes("--dev") || process.argv.includes("-d");

function resolveGopursBin() {
  const configured = process.env.GOPURS_BIN;
  if (configured) {
    if (!isAbsolute(configured) && configured.includes("/")) {
      return resolve(process.cwd(), configured);
    }
    return configured;
  }
  const sibling = resolve(root, "../gopurs/bin/gopurs");
  if (existsSync(sibling)) return sibling;
  return "gopurs";
}

function parseDependencies(pursFile) {
  const content = readFileSync(pursFile, "utf8");
  const declared = [...content.matchAll(/^-- @dependencies: (.*)$/gm)]
    .map((match) => match[1])
    .join(" ")
    .trim();
  if (!declared) {
    throw new Error(`Missing -- @dependencies header in ${pursFile}`);
  }
  return declared.split(/\s+/);
}

function collectExtraPackages(repoRoot, dependencies) {
  const packages = new Map();
  const queue = [];
  const visited = new Set();

  const addPackage = (pkgName, pkgDir) => {
    const abs = resolve(pkgDir);
    if (!existsSync(join(abs, "spago.yaml"))) return;
    if (!packages.has(pkgName)) packages.set(pkgName, abs);
    if (!visited.has(abs)) {
      visited.add(abs);
      queue.push(abs);
    }
  };

  addPackage("argonaut-core", repoRoot);
  const parent = dirname(repoRoot);
  for (const dep of dependencies) {
    addPackage(dep, join(parent, `gopurs-${dep}`));
  }

  while (queue.length > 0) {
    const cur = queue.shift();
    const text = readFileSync(join(cur, "spago.yaml"), "utf8");
    const extraMatch = text.match(/extraPackages:\s*\n([\s\S]*)/);
    if (!extraMatch) continue;
    for (const match of extraMatch[1].matchAll(/^\s{4}([a-z0-9-]+):\s*\n\s{6}path:\s*["']?([^"'\r\n]+?)["']?\s*$/gm)) {
      addPackage(match[1], resolve(cur, match[2]));
    }
  }

  return [...packages.entries()].sort(([a], [b]) => a.localeCompare(b));
}

const gopursBin = resolveGopursBin();
const sourceFile = join(root, "test/compact-dom.purs");
const dependencies = parseDependencies(sourceFile);
const extraPackages = collectExtraPackages(root, dependencies);

const workspace = mkdtempSync(join(tmpdir(), "gopurs-compact-dom-"));
const fixtureDir = join(workspace, "fixture");
const env = { ...process.env, GOWORK: "off", GOMAXPROCS: "4" };

const run = (name, command, args, cwd) => {
  const result = spawnSync(command, args, { cwd, env, encoding: "utf8", maxBuffer: 32 * 1024 * 1024 });
  const output = (result.stdout ?? "") + (result.stderr ?? "");
  const log = join(workspace, `${name}.log`);
  writeFileSync(log, output);
  if (result.error || result.status !== 0) {
    console.error(output.slice(-10000));
    throw result.error ?? new Error(`${name} failed (${result.status}); log: ${log}`);
  }
  console.log(`${name}: passed`);
};

let success = false;
try {
  mkdirSync(join(fixtureDir, "src"), { recursive: true });
  cpSync(sourceFile, join(fixtureDir, "src/Main.purs"));
  const spagoYaml =
    "package:\n  name: compact-dom-test\n  dependencies:\n" +
    dependencies.map((name) => `    - ${name}\n`).join("") +
    "workspace:\n  packageSet:\n    registry: 77.10.1\n  extraPackages:\n" +
    extraPackages.map(([name, dir]) => `    ${name}:\n      path: ${JSON.stringify(dir)}\n`).join("");
  writeFileSync(join(fixtureDir, "spago.yaml"), spagoYaml);

  run("purescript", "spago", ["build", "-q"], fixtureDir);
  run(
    "javascript",
    "node",
    ["--input-type=module", "-e", "import { main } from './output/Main/index.js'; main();"],
    fixtureDir,
  );
  run("generate-go", gopursBin, [...(dev ? ["--dev"] : []), "--main", "Main"], fixtureDir);
  const output = join(fixtureDir, "output");
  run("go-race", "go", ["run", "-race", "./main"], output);
  success = true;
} finally {
  if (success) rmSync(workspace, { recursive: true, force: true });
  else console.error(`Kept failing compact-DOM workspace: ${workspace}`);
}
