#!/usr/bin/env node
// Writes internal/spec/zz_generated.go, the table of every operation of the
// Hoxly API and its flags, from the API's OpenAPI contract (JSON). The CLI
// builds one command per entry at run time.
//
//   node gen/generate.mjs [path or https URL of openapi.json]
//
// The default input is the live contract, https://api.hoxly.app/v1/openapi.json.
// Pass a local file to build from a contract that is not deployed yet.
// Needs Node 22 or later and nothing else. Runs gofmt on the result when Go
// is installed.
import { spawnSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";
import { dirname, isAbsolute, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const DEFAULT_INPUT = "https://api.hoxly.app/v1/openapi.json";
const OUTPUT = "internal/spec/zz_generated.go";
const METHODS = ["get", "post", "put", "patch", "delete"];

// Flags every command, or every command of some kind, already has. A field
// whose flag would be one of these is an error: rename it in the API.
const RESERVED = new Set(["help", "all", "data", "idempotency-key", "api-key", "profile", "base-url", "max-retries", "timeout", "compact", "dry-run"]);
// Commands at the root that are not resources.
const TOOLS = new Set(["login", "logout", "whoami", "api", "version", "help", "completion", "gen-docs"]);

async function readSpec(input) {
  if (/^https:\/\//.test(input)) {
    const res = await fetch(input, { headers: { Accept: "application/json" } });
    if (!res.ok) throw new Error(`GET ${input} answered ${res.status}`);
    return { spec: await res.json(), source: input };
  }
  if (/^http:\/\//.test(input)) throw new Error("only https:// URLs are read");
  const path = isAbsolute(input) ? input : resolve(input === DEFAULT_INPUT ? root : process.cwd(), input);
  return { spec: JSON.parse(readFileSync(path, "utf8")), source: input === DEFAULT_INPUT ? DEFAULT_INPUT : path };
}

// --- names -----------------------------------------------------------------

/** ubicacionId -> ubicacion-id, time_off -> time-off, a.bC -> a.b-c */
const kebab = (s) => s.replace(/([a-z0-9])([A-Z])/g, "$1-$2").replace(/_/g, "-").toLowerCase();

/** The flag a field gets; must match flagName in internal/cli/resources.go. */
const flagName = (field) => (field === "data" ? "file-data" : kebab(field));

// --- schemas ---------------------------------------------------------------

function makeDeref(spec) {
  const deref = (s) => {
    let out = s ?? {};
    for (let i = 0; out.$ref && i < 20; i++) {
      const parts = out.$ref.replace(/^#\//, "").split("/");
      let target = spec;
      for (const p of parts) target = target?.[p];
      if (!target) throw new Error(`unresolved $ref ${out.$ref}`);
      const keep = out.description ? { description: out.description } : {};
      out = { ...target, ...keep };
    }
    return out;
  };
  return deref;
}

/** Flattens allOf into one object schema. */
function merge(deref, schema) {
  const s = deref(schema);
  if (!s.allOf) return s;
  const { allOf, ...rest } = s;
  const out = { type: "object", properties: {}, required: [] };
  for (const raw of [...allOf, rest]) {
    const part = merge(deref, raw);
    Object.assign(out.properties, part.properties ?? {});
    for (const r of part.required ?? []) if (!out.required.includes(r)) out.required.push(r);
    if (part.description && !out.description) out.description = part.description;
  }
  return out;
}

const typesOf = (s) => (Array.isArray(s.type) ? s.type : s.type ? [s.type] : []);

/** The schema without its null branch, and whether null is allowed. */
function nonNull(deref, schema) {
  const s = merge(deref, schema);
  const branches = s.anyOf ?? s.oneOf;
  if (branches) {
    const rest = branches.map((b) => merge(deref, b)).filter((b) => !(typesOf(b).length === 1 && typesOf(b)[0] === "null"));
    const nullable = rest.length < branches.length;
    if (rest.length === 1) {
      const { anyOf, oneOf, ...outer } = s;
      return { schema: { ...rest[0], ...(outer.description ? { description: outer.description } : {}), ...("default" in outer ? { default: outer.default } : {}) }, nullable };
    }
    return { schema: { ...s, anyOf: rest, oneOf: undefined }, nullable };
  }
  const t = typesOf(s);
  if (t.includes("null")) return { schema: { ...s, type: t.filter((x) => x !== "null") }, nullable: true };
  if (s.enum?.includes(null)) return { schema: { ...s, enum: s.enum.filter((v) => v !== null) }, nullable: true };
  return { schema: s, nullable: false };
}

const SCALARS = { string: "String", integer: "Integer", number: "Number", boolean: "Bool" };

function enumOf(deref, schema) {
  const { schema: s } = nonNull(deref, schema);
  if (s.enum) return s.enum.map(String);
  if (s.const !== undefined) return [String(s.const)];
  const branches = s.anyOf ?? s.oneOf;
  if (branches) {
    const parts = branches.map((b) => enumOf(deref, b));
    return parts.every(Boolean) ? parts.flat() : null;
  }
  return null;
}

/** String, Integer, Number or Bool for a scalar schema, otherwise null. */
function scalarKind(deref, schema) {
  const { schema: s } = nonNull(deref, schema);
  const branches = s.anyOf ?? s.oneOf;
  if (branches) return branches.every((b) => scalarKind(deref, b)) ? "String" : null;
  if (s.enum || s.const !== undefined) return "String";
  const t = typesOf(s);
  return t.length === 1 ? SCALARS[t[0]] ?? null : null;
}

/** Help text from the schema when the contract has no description, or after it. */
function hints(s) {
  const out = [];
  if (s.pattern === "^\\d{4}-\\d{2}-\\d{2}$") out.push("Date, YYYY-MM-DD.");
  else if (/^\^\(\[01\]\\d\|2\[0-3\]\):\[0-5\]\\d\$$/.test(s.pattern ?? "")) out.push("Time, HH:MM.");
  if (s.format === "uuid") out.push("UUID.");
  if (s.format === "date-time") out.push("Date and time, ISO 8601.");
  if ((s.type === "integer" || s.type === "number") && s.minimum !== undefined && s.maximum !== undefined) out.push(`${s.minimum} to ${s.maximum}.`);
  return out;
}

const plain = (s) => (s ?? "").trim().split(/\n\s*\n/)[0].replace(/\s*\n\s*/g, " ").replace(/`/g, "");

function describe(description, s) {
  return [plain(description), ...hints(s)].filter(Boolean).join(" ");
}

/**
 * One flag per scalar leaf. Objects with named properties become dotted flags
 * (`customer.name`); arrays of scalars and string maps are list and map flags;
 * anything else, such as a list of objects, takes JSON.
 */
function fields(deref, schema, prefix = "", parentRequired = true, depth = 0) {
  const s = merge(deref, schema);
  const req = new Set(s.required ?? []);
  const out = [];
  for (const [name, raw] of Object.entries(s.properties ?? {})) {
    const { schema: p, nullable } = nonNull(deref, raw);
    if (p.readOnly) continue;
    const field = {
      name: prefix + name,
      required: parentRequired && req.has(name),
      nullable,
      description: describe(p.description ?? merge(deref, raw).description, p),
      def: p.default !== undefined && typeof p.default !== "object" ? String(p.default) : "",
    };
    const kind = scalarKind(deref, p);
    if (kind) {
      out.push({ ...field, kind, enum: enumOf(deref, p) });
    } else if (typesOf(p).includes("array") && scalarKind(deref, p.items ?? {})) {
      out.push({ ...field, kind: "StringList", enum: enumOf(deref, p.items) });
    } else if (p.properties && depth < 2) {
      out.push(...fields(deref, p, `${field.name}.`, field.required, depth + 1));
    } else if (!p.properties && p.additionalProperties && typeof p.additionalProperties === "object" && scalarKind(deref, p.additionalProperties)) {
      out.push({ ...field, kind: "Map" });
    } else {
      out.push({ ...field, kind: "JSON" });
    }
  }
  return out;
}

// --- model -----------------------------------------------------------------

function model(spec) {
  const deref = makeDeref(spec);
  const ops = [];
  const problems = [];
  const seen = new Set();
  for (const [path, item] of Object.entries(spec.paths ?? {})) {
    for (const http of METHODS) {
      const op = item[http];
      if (!op) continue;
      const where = `${http.toUpperCase()} ${path}`;
      const id = op.operationId;
      if (!/^[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*$/.test(id ?? "")) {
        problems.push(`${where}: operationId ${JSON.stringify(id)} is not resource.method`);
        continue;
      }
      if (seen.has(id)) problems.push(`${where}: operationId ${id} is used twice`);
      seen.add(id);
      const [resource, method] = id.split(".");
      if (TOOLS.has(kebab(resource))) problems.push(`${id}: resource ${resource} is also a command of the CLI`);
      const params = [...(item.parameters ?? []), ...(op.parameters ?? [])].map(deref);
      const idem = params.find((p) => p.in === "header" && p.name.toLowerCase() === "idempotency-key");
      const query = params.filter((p) => p.in === "query");
      const querySchema = { type: "object", properties: {}, required: [] };
      for (const p of query) {
        querySchema.properties[p.name] = { ...(p.schema ?? { type: "string" }), ...(p.description ? { description: p.description } : {}) };
        if (p.required) querySchema.required.push(p.name);
      }
      // Query objects are maps (key[x]=v), never dotted flags.
      const queryFields = fields(deref, querySchema, "", true, 2);
      const body = op.requestBody?.content?.["application/json"];
      const bodyFields = body ? fields(deref, body.schema ?? {}) : [];
      const pathParams = params.filter((p) => p.in === "path").map((p) => ({ name: p.name, description: describe(p.description, deref(p.schema ?? {})) }));
      for (const p of pathParams) if (!path.includes(`{${p.name}}`)) problems.push(`${id}: path parameter ${p.name} is not in ${path}`);

      const flags = new Map();
      for (const f of [...queryFields, ...bodyFields]) {
        const flag = flagName(f.name);
        if (RESERVED.has(flag)) problems.push(`${id}: field ${f.name} would be --${flag}, which the CLI already uses`);
        if (flags.has(flag)) problems.push(`${id}: fields ${flags.get(flag)} and ${f.name} would both be --${flag}`);
        flags.set(flag, f.name);
      }
      const names = new Set(query.map((p) => p.name));
      ops.push({
        resource,
        method,
        http: http.toUpperCase(),
        path,
        summary: (op.summary ?? "").trim().replace(/\.$/, ""),
        description: (op.description ?? "").trim(),
        deprecated: !!op.deprecated,
        pathParams,
        query: queryFields,
        body: body ? bodyFields : null,
        idempotency: idem ? (idem.required ? "required" : "optional") : null,
        paged: names.has("page") && names.has("pageSize"),
        scopes: op["x-hoxly-scopes"] ?? [],
        feature: op["x-hoxly-plan-feature"] ?? "",
        tag: op.tags?.[0] ?? resource,
      });
    }
  }
  if (problems.length) throw new Error(`the contract does not fit the CLI:\n  ${problems.join("\n  ")}`);
  const tags = Object.fromEntries((spec.tags ?? []).map((t) => [t.name, plain(t.description)]));
  const servers = spec.servers ?? [];
  const test = servers.find((s) => /test|pre|staging/i.test(`${s.description ?? ""} ${s.url}`) && s !== servers[0]);
  return { version: String(spec.info?.version ?? ""), title: spec.info?.title ?? "", server: servers[0]?.url ?? "", testServer: test?.url ?? "", tags, ops };
}

// --- Go --------------------------------------------------------------------

const q = (s) => JSON.stringify(s ?? "");
const strings = (xs) => `[]string{${xs.map(q).join(", ")}}`;

function fieldLit(f) {
  const parts = [`Name: ${q(f.name)}`, `Kind: ${f.kind}`];
  if (f.required) parts.push("Required: true");
  if (f.nullable) parts.push("Nullable: true");
  if (f.enum?.length) parts.push(`Enum: ${strings(f.enum)}`);
  if (f.def) parts.push(`Default: ${q(f.def)}`);
  if (f.description) parts.push(`Description: ${q(f.description)}`);
  return `{${parts.join(", ")}}`;
}

function golang(m, source) {
  let out = `// Code generated by gen/generate.mjs from ${source} (${m.title} ${m.version}). DO NOT EDIT.\n\npackage spec\n\n`;
  out += `// SpecVersion is the contract's info.version.\nconst SpecVersion = ${q(m.version)}\n\n`;
  out += `// BaseURL is the default API base URL.\nconst BaseURL = ${q(m.server)}\n\n`;
  out += `// TestBaseURL is the test environment's base URL.\nconst TestBaseURL = ${q(m.testServer)}\n\n`;
  out += `// Resources describes each resource, from the contract's tags; empty when it has none.\nvar Resources = map[string]string{\n`;
  const resources = [...new Set(m.ops.map((o) => o.resource))];
  for (const r of resources) out += `\t${q(r)}: ${q(m.tags[m.ops.find((o) => o.resource === r).tag] ?? "")},\n`;
  out += "}\n\n";
  out += `// Operations lists every API operation, in the order of the contract.\nvar Operations = []Operation{\n`;
  for (const op of m.ops) {
    out += "\t{\n";
    out += `\t\tResource: ${q(op.resource)},\n\t\tMethod: ${q(op.method)},\n\t\tHTTP: ${q(op.http)},\n\t\tPath: ${q(op.path)},\n`;
    if (op.summary) out += `\t\tSummary: ${q(op.summary)},\n`;
    if (op.description) out += `\t\tDescription: ${q(op.description)},\n`;
    if (op.pathParams.length) out += `\t\tPathParams: []Param{${op.pathParams.map((p) => `{Name: ${q(p.name)}, Description: ${q(p.description)}}`).join(", ")}},\n`;
    if (op.query.length) out += `\t\tQuery: []Field{\n${op.query.map((f) => `\t\t\t${fieldLit(f)},\n`).join("")}\t\t},\n`;
    if (op.body) {
      if (op.body.length) out += `\t\tBody: []Field{\n${op.body.map((f) => `\t\t\t${fieldLit(f)},\n`).join("")}\t\t},\n`;
      out += `\t\tHasBody: true,\n`;
    }
    if (op.idempotency === "required") out += `\t\tIdempotency: IdempotencyRequired,\n`;
    if (op.idempotency === "optional") out += `\t\tIdempotency: IdempotencyOptional,\n`;
    if (op.paged) out += `\t\tPaged: true,\n`;
    if (op.scopes.length) out += `\t\tScopes: ${strings(op.scopes)},\n`;
    if (op.feature) out += `\t\tPlanFeature: ${q(op.feature)},\n`;
    if (op.deprecated) out += `\t\tDeprecated: true,\n`;
    out += "\t},\n";
  }
  out += "}\n";
  return out;
}

async function main() {
  const input = process.argv[2] ?? DEFAULT_INPUT;
  if (process.argv.length > 3 || input === "-h" || input === "--help") {
    console.error("Usage: node gen/generate.mjs [path or https URL of openapi.json]");
    process.exit(2);
  }
  const { spec, source } = await readSpec(input);
  const m = model(spec);
  const target = join(root, OUTPUT);
  writeFileSync(target, golang(m, /^https:/.test(source) ? source : "openapi.json"));
  console.log(`wrote ${OUTPUT}: ${m.ops.length} operations`);
  const r = spawnSync("gofmt", ["-w", OUTPUT], { cwd: root, stdio: "inherit" });
  if (r.error) console.warn(`gofmt not found; run it yourself: gofmt -w ${OUTPUT}`);
  else if (r.status !== 0) process.exit(r.status ?? 1);
}

main().catch((e) => {
  console.error(`generate: ${e.message}`);
  process.exit(1);
});
