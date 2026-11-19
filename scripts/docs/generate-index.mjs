#!/usr/bin/env node

import { readdir, readFile, writeFile } from "node:fs/promises";
import { relative, resolve } from "node:path";
import process from "node:process";

const root = resolve(import.meta.dirname, "../..");
const indexPath = resolve(root, "docs/decisions.md");
const factDirectory = resolve(root, "docs/facts");
const adrDirectory = resolve(root, "docs/adr");
const issueMapPath = resolve(root, "docs/open-questions.json");
const templatePath = resolve(root, "scripts/docs/index-template.md");
const mappingSchemaVersion = 1;
const factPattern = /^## (?<id>F-\d{2})\n\n(?<body>[\s\S]*?)(?=\n## F-\d{2}\n|$)/gmu;
const adrIdPattern = /^id: (?<id>D-\d{2})$/mu;
const decisionPattern = /^## 決定\n\n(?<decision>[\s\S]*?)(?=\n\n## |$)/mu;
const factSubjects = new Map([
  ["dns/route53.md", "Route 53"],
  ["hosts/hyperv-pc.md", "Hyper-V 用 PC"],
  ["hosts/optiplex-8100.md", "OptiPlex 8100"],
  ["hosts/poweredge-t110-ii.md", "PowerEdge T110 II"],
  ["hosts/provided-hosts.md", "提供ホスト"],
  ["hosts/storage.md", "ストレージ"],
  ["network/inventory.md", "ネットワーク機器"],
  ["network/ipv6.md", "IPv6"],
  ["network/ix3315.md", "IX3315"],
  ["network/wan.md", "WAN 回線"],
  ["project.md", "プロジェクト"],
]);

const escapeTableCell = (value) => value.replaceAll("|", "\\|").replaceAll("\n", " ");

const shorten = (value, maxLength = 110) => {
  const trimmed = value.trim();
  const characters = Array.from(trimmed);
  if (characters.length <= maxLength) {
    return trimmed;
  }
  return `${characters.slice(0, maxLength - 1).join("")}…`;
};

const listMarkdownFiles = async (directory) => {
  const entries = await readdir(directory, { withFileTypes: true });
  const filesByEntry = await Promise.all(
    entries.map((entry) => {
      const path = resolve(directory, entry.name);
      if (entry.isDirectory()) {
        return listMarkdownFiles(path);
      }
      if (entry.isFile() && entry.name.endsWith(".md")) {
        return [relative(factDirectory, path)];
      }
      return [];
    }),
  );
  return filesByEntry.flat().sort();
};

const readFacts = async () => {
  const files = await listMarkdownFiles(factDirectory);
  const recordsByFile = await Promise.all(
    files.map(async (file) => {
      const contents = await readFile(resolve(factDirectory, file), "utf8");
      return [...contents.matchAll(factPattern)].map((match) => ({
        body: match.groups.body.trim(),
        file,
        id: match.groups.id,
        subject: factSubjects.get(file) ?? file,
      }));
    }),
  );
  return recordsByFile.flat().sort((left, right) => left.id.localeCompare(right.id, "en"));
};

const readDecisions = async () => {
  const entries = await readdir(adrDirectory, { withFileTypes: true });
  const files = entries.filter((entry) => entry.isFile() && entry.name.endsWith(".md"));
  const records = await Promise.all(
    files.map(async ({ name }) => {
      const contents = await readFile(resolve(adrDirectory, name), "utf8");
      const id = adrIdPattern.exec(contents)?.groups.id;
      const decision = decisionPattern.exec(contents)?.groups.decision.trim();
      if (id === undefined || decision === undefined) {
        throw new Error(`Invalid ADR metadata: ${name}`);
      }
      return { decision, file: name, id };
    }),
  );
  return records.sort((left, right) => left.id.localeCompare(right.id, "en"));
};

const readQuestions = async () => {
  let mapping;
  try {
    mapping = JSON.parse(await readFile(issueMapPath, "utf8"));
  } catch (error) {
    if (error.code === "ENOENT") {
      return [];
    }
    throw error;
  }
  if (mapping.schemaVersion !== mappingSchemaVersion || typeof mapping.questions !== "object") {
    throw new Error("Invalid issue mapping.");
  }
  return Object.entries(mapping.questions)
    .map(([id, issue]) => ({ id, number: issue.number, url: issue.url }))
    .sort((left, right) => left.id.localeCompare(right.id, "en"));
};

const buildIndex = async () => {
  const [facts, decisions, questions, template] = await Promise.all([
    readFacts(),
    readDecisions(),
    readQuestions(),
    readFile(templatePath, "utf8"),
  ]);
  const factRows = facts
    .map(
      (fact) =>
        `| ${fact.id} | ${fact.subject} | ${escapeTableCell(shorten(fact.body))} | [開く](facts/${fact.file}#${fact.id.toLowerCase()}) |`,
    )
    .join("\n");
  const decisionRows = decisions
    .map(
      (decision) =>
        `| ${decision.id} | ${escapeTableCell(shorten(decision.decision))} | [ADR](adr/${decision.file}) |`,
    )
    .join("\n");
  const questionRows = questions
    .map((question) => `| ${question.id} | [#${question.number}](${question.url}) |`)
    .join("\n");
  return template
    .replace("<!-- facts -->", factRows)
    .replace("<!-- decisions -->", decisionRows)
    .replace("<!-- questions -->", questionRows);
};

const persistIndex = async (generated, check) => {
  if (check) {
    const current = await readFile(indexPath, "utf8");
    if (current !== generated) {
      throw new Error("Generated index is stale. Run pnpm run docs:index.");
    }
    process.stdout.write("Generated index is current.\n");
    return;
  }
  await writeFile(indexPath, generated, "utf8");
  process.stdout.write("Generated index.\n");
};

const main = async () => {
  const generated = await buildIndex();
  await persistIndex(generated, process.argv.includes("--check"));
};

main().catch((error) => {
  process.stderr.write(`${String(error)}\n`);
  process.exitCode = 1;
});
