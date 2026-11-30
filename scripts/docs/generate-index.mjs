#!/usr/bin/env node

import { readdir, readFile, writeFile } from "node:fs/promises";
import { relative, resolve, sep } from "node:path";
import process from "node:process";

const root = resolve(import.meta.dirname, "../..");
const indexPath = resolve(root, "docs/decisions.md");
const catalogPath = resolve(root, "docs/catalog.json");
const factDirectory = resolve(root, "docs/facts");
const adrDirectory = resolve(root, "docs/adr");
const issueMapPath = resolve(root, "docs/open-questions.json");
const templatePath = resolve(root, "scripts/docs/index-template.md");
const mappingSchemaVersion = 1;
const catalogSchemaVersion = 1;
const factPattern = /^## (?<heading>[^\n]+)\n\n(?<body>[\s\S]*?)(?=\n## [^\n]+\n|$)/gmu;
const factSubjectPattern = /^# (?<subject>.+)$/mu;
const legacyFactIdPattern = /^F-\d{2}$/u;
const adrIdPattern = /^id: (?<id>D-\d{2})$/mu;
const adrFilenamePattern = /^(?<name>\d{4}-\d{2}-\d{2}-.+)\.md$/u;
const decisionPattern = /^## 決定\n\n(?<decision>[\s\S]*?)(?=\n\n## |$)/mu;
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
        return [relative(factDirectory, path).split(sep).join("/")];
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
      const subjectMatch = factSubjectPattern.exec(contents);
      const subject = subjectMatch?.groups.subject ?? file;
      return [...contents.matchAll(factPattern)].map((match) => ({
        body: match.groups.body.trim(),
        file,
        heading: match.groups.heading,
        isLegacyId: legacyFactIdPattern.test(match.groups.heading),
        subject,
      }));
    }),
  );
  return recordsByFile.flat().sort((left, right) => {
    if (left.isLegacyId !== right.isLegacyId) {
      if (left.isLegacyId) {
        return -1;
      }
      return 1;
    }
    if (left.isLegacyId) {
      return left.heading.localeCompare(right.heading, "en");
    }
    return (
      left.subject.localeCompare(right.subject, "ja") ||
      left.heading.localeCompare(right.heading, "ja")
    );
  });
};

const readDecisions = async () => {
  const entries = await readdir(adrDirectory, { withFileTypes: true });
  const files = entries.filter((entry) => entry.isFile() && entry.name.endsWith(".md"));
  const records = await Promise.all(
    files.map(async ({ name }) => {
      const contents = await readFile(resolve(adrDirectory, name), "utf8");
      const id = adrIdPattern.exec(contents)?.groups.id;
      const filename = adrFilenamePattern.exec(name)?.groups.name;
      const decision = decisionPattern.exec(contents)?.groups.decision.trim();
      const label = id ?? filename;
      if (label === undefined || decision === undefined) {
        throw new Error(`Invalid ADR metadata: ${name}`);
      }
      return { decision, file: name, isLegacyId: id !== undefined, label };
    }),
  );
  return records.sort((left, right) => {
    if (left.isLegacyId !== right.isLegacyId) {
      if (left.isLegacyId) {
        return -1;
      }
      return 1;
    }
    return left.label.localeCompare(right.label, "en");
  });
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

const buildCatalog = (facts, decisions, questions) => ({
  schemaVersion: catalogSchemaVersion,
  facts: facts.map((fact) => {
    let anchor = "";
    // biome-ignore lint/nursery/noNull: 生成するカタログでは旧 ID がない項目にも null を書く。
    let legacyId = null;
    if (fact.isLegacyId) {
      anchor = `#${fact.heading.toLowerCase()}`;
      legacyId = fact.heading;
    }
    return {
      heading: fact.heading,
      subject: fact.subject,
      path: `docs/facts/${fact.file}${anchor}`,
      legacyId,
    };
  }),
  decisions: decisions.map((decision) => {
    // biome-ignore lint/nursery/noNull: 生成するカタログでは旧 ID がない項目にも null を書く。
    let legacyId = null;
    if (decision.isLegacyId) {
      legacyId = decision.label;
    }
    return {
      reference: decision.label,
      path: `docs/adr/${decision.file}`,
      legacyId,
    };
  }),
  legacyQuestionIssues: questions.map((question) => ({
    legacyId: question.id,
    issueNumber: question.number,
    url: question.url,
  })),
});

const buildArtifacts = async () => {
  const [facts, decisions, questions, template] = await Promise.all([
    readFacts(),
    readDecisions(),
    readQuestions(),
    readFile(templatePath, "utf8"),
  ]);
  const factRows = facts
    .map((fact) => {
      let anchor = "";
      if (fact.isLegacyId) {
        anchor = `#${fact.heading.toLowerCase()}`;
      }
      return `| ${escapeTableCell(fact.heading)} | ${fact.subject} | ${escapeTableCell(shorten(fact.body))} | [開く](facts/${fact.file}${anchor}) |`;
    })
    .join("\n");
  const decisionRows = decisions
    .map(
      (decision) =>
        `| ${decision.label} | ${escapeTableCell(shorten(decision.decision))} | [ADR](adr/${decision.file}) |`,
    )
    .join("\n");
  const questionRows = questions
    .map((question) => `| ${question.id} | [#${question.number}](${question.url}) |`)
    .join("\n");
  const index = template
    .replace("<!-- facts -->", factRows)
    .replace("<!-- decisions -->", decisionRows)
    .replace("<!-- questions -->", questionRows);
  const catalog = buildCatalog(facts, decisions, questions);
  return { catalog: `${JSON.stringify(catalog, undefined, 2)}\n`, index };
};

const persistArtifacts = async ({ catalog, index }, check) => {
  if (check) {
    const current = await Promise.all(
      [indexPath, catalogPath].map((path) =>
        readFile(path, "utf8").catch((error) => {
          if (error.code === "ENOENT") {
            return;
          }
          throw error;
        }),
      ),
    );
    if (current[0] !== index || current[1] !== catalog) {
      throw new Error("Generated docs index or catalog is stale. Run pnpm run docs:index.");
    }
    process.stdout.write("Generated docs index and catalog are current.\n");
    return;
  }
  await Promise.all([writeFile(indexPath, index, "utf8"), writeFile(catalogPath, catalog, "utf8")]);
  process.stdout.write("Generated docs index and catalog.\n");
};

const main = async () => {
  const generated = await buildArtifacts();
  await persistArtifacts(generated, process.argv.includes("--check"));
};

main().catch((error) => {
  process.stderr.write(`${String(error)}\n`);
  process.exitCode = 1;
});
