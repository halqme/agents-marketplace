#!/usr/bin/env bun

// Each plugins/<name>/plugin.json (Agent Plugins 1.0) is the source of truth.
// This script generates both marketplaces and the README plugin list from them,
// and checks the plugins against the spec and the repository conventions.
//   scripts/sync.js          write the generated files
//   scripts/sync.js --check  exit 1 if any generated file is out of date

import { readdir } from "node:fs/promises";

const SCHEMA = "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json";
/** Reverse-domain namespace for this marketplace's data in `plugin.json` `extensions`. */
const EXTENSION = "io.github.halqme.halqme-plugins";

/** @typedef {{ name: string, url?: string, email?: string }} Person */
/** @typedef {"Coding" | "Productivity"} Category */

/**
 * plugins/<name>/plugin.json, per https://agent-plugins.org/schemas/1.0.0/plugin.schema.json
 * @typedef {object} PluginManifest
 * @property {string} $schema
 * @property {string} name
 * @property {string} [version]
 * @property {string} [description]
 * @property {Person} [author]
 * @property {string} [homepage]
 * @property {string} [repository]
 * @property {string} [license]
 * @property {string[]} [keywords]
 * @property {Record<string, Record<string, unknown>>} [extensions]
 *   `extensions[EXTENSION].category` is this plugin's {@link Category}.
 */

/** A plugin directory name under plugins/ paired with its manifest. @typedef {[dir: string, manifest: PluginManifest]} LoadedPlugin */

/**
 * .claude-plugin/marketplace.json. Claude Code documents only
 * .claude-plugin/plugin.json as a plugin manifest; without one, "the entry is
 * the manifest" (https://code.claude.com/docs/en/plugins/marketplace-reference),
 * so each entry repeats the metadata from plugin.json.
 * @typedef {object} ClaudeMarketplace
 * @property {string} name
 * @property {Person} owner
 * @property {{ description: string }} metadata
 * @property {(Omit<PluginManifest, "$schema" | "extensions"> & { source: string })[]} plugins
 */

/**
 * .agents/plugins/marketplace.json
 * @typedef {object} CodexMarketplace
 * @property {string} name
 * @property {{ displayName: string }} interface
 * @property {{
 *   name: string,
 *   source: { source: "local", path: string },
 *   policy: { installation: "AVAILABLE", authentication: "ON_USE" },
 *   category: Category,
 * }[]} plugins
 */

/** Repository-relative path → generated content. @typedef {Map<string, string>} GeneratedFiles */

const marketplace = {
  name: "halqme",
  displayName: "halqme",
  description:
    "halqme's agent plugins: Linear coordination and skills for coding and writing",
  /** @type {Person} */
  owner: { name: "halqme", url: "https://github.com/halqme" },
  repository: "https://github.com/halqme/halqme-plugins",
};

/** @type {ReadonlySet<string>} */
const MANIFEST_KEYS = new Set([
  "$schema",
  "name",
  "version",
  "description",
  "author",
  "homepage",
  "repository",
  "license",
  "keywords",
  "extensions",
]);
const NAME_PATTERN = /^(?!.*(?:--|\.\.))[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?$/;

/** @type {string} */
const root = Bun.fileURLToPath(new URL("..", import.meta.url));
/** @type {boolean} */
const check = Bun.argv.includes("--check");
const repoSlug = new URL(marketplace.repository).pathname.slice(1);

/** @param {string} path */
const fileAt = (path) => Bun.file(`${root}${path}`);
/** @param {unknown} value @returns {string} */
const json = (value) => JSON.stringify(value, null, 2) + "\n";

/**
 * Formats text as bun fmt would format the file at `path`.
 * @param {string} path
 * @param {string} text
 * @returns {Promise<string>}
 */
async function format(path, text) {
  const proc = Bun.spawn(["bun", "fmt", "--stdin-filepath", path], {
    cwd: root,
    stdin: new Blob([text]),
    stdout: "pipe",
    stderr: "inherit",
  });
  const out = await Bun.readableStreamToText(proc.stdout);
  if ((await proc.exited) !== 0) throw new Error(`bun fmt failed for ${path}`);
  return out;
}

/**
 * @param {string} cwd
 * @returns {Promise<boolean>}
 */
async function hasSkill(cwd) {
  const iter = new Bun.Glob("skills/*/SKILL.md").scan({ cwd, onlyFiles: true });
  return !(await iter.next()).done;
}

/**
 * Loads every plugin manifest, reporting what breaks the spec or this repository's conventions.
 * @returns {Promise<{ plugins: LoadedPlugin[], problems: string[] }>}
 */
async function loadPlugins() {
  const [license, entries] = await Promise.all([
    fileAt("LICENSE").text(),
    readdir(`${root}plugins`, { withFileTypes: true }),
  ]);
  const dirs = entries
    .filter((entry) => entry.isDirectory())
    .map((entry) => entry.name)
    .sort();

  const results = await Promise.all(
    dirs.map(async (dir) => {
      const at = `plugins/${dir}`;
      /** @type {string[]} */
      const problems = [];
      const file = fileAt(`${at}/plugin.json`);
      if (!(await file.exists())) {
        problems.push(`${at}/ has no plugin.json`);
        return { plugin: /** @type {LoadedPlugin | null} */ (null), problems };
      }

      const pluginLicense = fileAt(`${at}/LICENSE`);
      const [manifest, skillFound, pluginLicenseText] = await Promise.all([
        /** @type {Promise<PluginManifest>} */ (file.json()),
        hasSkill(`${root}${at}`),
        pluginLicense.exists().then((ok) => (ok ? pluginLicense.text() : null)),
      ]);

      if (manifest.$schema !== SCHEMA)
        problems.push(`${at}/plugin.json: $schema must be ${SCHEMA}`);
      if (manifest.name !== dir)
        problems.push(`${at}/plugin.json: name must be "${dir}"`);
      else if (!NAME_PATTERN.test(manifest.name))
        problems.push(
          `${at}/plugin.json: invalid plugin name "${manifest.name}"`,
        );
      for (const key of Object.keys(manifest))
        if (!MANIFEST_KEYS.has(key))
          problems.push(`${at}/plugin.json: unknown field "${key}"`);
      const category = manifest.extensions?.[EXTENSION]?.category;
      if (typeof category !== "string" || category.length === 0)
        problems.push(
          `${at}/plugin.json: set extensions["${EXTENSION}"].category`,
        );
      if (!skillFound) problems.push(`${at}/ has no skills/<name>/SKILL.md`);
      if (pluginLicenseText !== license)
        problems.push(`${at}/LICENSE must match the root LICENSE`);

      return {
        plugin: /** @type {LoadedPlugin} */ ([dir, manifest]),
        problems,
      };
    }),
  );

  /** @type {LoadedPlugin[]} */
  const plugins = [];
  /** @type {string[]} */
  const problems = [];
  for (const result of results) {
    problems.push(...result.problems);
    if (result.plugin) plugins.push(result.plugin);
  }
  return { plugins, problems };
}

/**
 * @param {LoadedPlugin[]} plugins
 * @returns {ClaudeMarketplace}
 */
function claudeMarketplace(plugins) {
  return {
    name: marketplace.name,
    owner: marketplace.owner,
    metadata: { description: marketplace.description },
    plugins: plugins.map(([dir, p]) => ({
      name: p.name,
      version: p.version,
      description: p.description,
      author: p.author,
      homepage: p.homepage,
      repository: p.repository,
      license: p.license,
      keywords: p.keywords,
      source: `./plugins/${dir}`,
    })),
  };
}

/**
 * @param {LoadedPlugin[]} plugins
 * @returns {CodexMarketplace}
 */
function codexMarketplace(plugins) {
  return {
    name: marketplace.name,
    interface: { displayName: marketplace.displayName },
    plugins: plugins.map(([dir, p]) => ({
      name: p.name,
      source: { source: "local", path: `./plugins/${dir}` },
      policy: { installation: "AVAILABLE", authentication: "ON_USE" },
      category: /** @type {Category} */ (p.extensions?.[EXTENSION]?.category),
    })),
  };
}

/**
 * Replaces each region between `<!-- sync:<name> -->` and `<!-- /sync:<name> -->`.
 * @param {string} readme
 * @param {LoadedPlugin[]} plugins
 * @returns {string}
 */
function syncReadme(readme, plugins) {
  /** @type {Record<"plugins" | "install", string>} */
  const regions = {
    plugins: [
      "| Plugin | What it adds |",
      "| -- | -- |",
      ...plugins.map(
        ([dir, p]) =>
          `| [\`${p.name}\`](plugins/${dir}/) | ${p.description ?? ""} |`,
      ),
    ].join("\n"),
    install: [
      "```sh",
      "# Claude Code",
      `/plugin marketplace add ${repoSlug}`,
      ...plugins.map(
        ([, p]) => `/plugin install ${p.name}@${marketplace.name}`,
      ),
      "",
      "# Codex",
      `codex plugin marketplace add ${repoSlug}   # then install from /plugins`,
      "```",
    ].join("\n"),
  };
  for (const [name, body] of Object.entries(regions)) {
    const start = `<!-- sync:${name} -->\n`;
    const end = `\n<!-- /sync:${name} -->`;
    const from = readme.indexOf(start);
    const to = from === -1 ? -1 : readme.indexOf(end, from + start.length);
    if (from === -1 || to === -1)
      throw new Error(`README.md has no <!-- sync:${name} --> region`);
    readme = `${readme.slice(0, from + start.length)}${body}${readme.slice(to)}`;
  }
  return readme;
}

/**
 * Writes (or, with --check, only reports) files whose content differs.
 * @param {GeneratedFiles} files
 * @returns {Promise<string[]>} the paths that were out of date
 */
async function writeStale(files) {
  const checked = await Promise.all(
    Array.from(files, async ([path, text]) => {
      const file = fileAt(path);
      const [want, have] = await Promise.all([
        format(path, text),
        file.exists().then((ok) => (ok ? file.text() : undefined)),
      ]);
      if (have === want) return null;
      if (!check) await Bun.write(file, want);
      return path;
    }),
  );
  return checked.filter((path) => path !== null);
}

const { plugins, problems } = await loadPlugins();
if (problems.length > 0) {
  for (const problem of problems) console.error(`error: ${problem}`);
  process.exit(1);
}

/** @type {GeneratedFiles} */
const files = new Map([
  [".claude-plugin/marketplace.json", json(claudeMarketplace(plugins))],
  [".agents/plugins/marketplace.json", json(codexMarketplace(plugins))],
  ["README.md", syncReadme(await fileAt("README.md").text(), plugins)],
]);
const stale = await writeStale(files);

if (check && stale.length > 0) {
  console.error(
    "Out of sync with plugins/*/plugin.json (run scripts/sync.js):",
  );
  for (const path of stale) console.error(`  ${path}`);
}
if (!check) for (const path of stale) console.log(`wrote ${path}`);
process.exit(check && stale.length > 0 ? 1 : 0);
