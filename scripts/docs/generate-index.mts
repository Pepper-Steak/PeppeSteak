#!/usr/bin/env node

import { readdir, readFile, writeFile } from "node:fs/promises";
import { relative, resolve, sep } from "node:path";
import process from "node:process";

interface Fact {
  readonly body: string;
  readonly file: string;
  readonly heading: string;
  readonly isLegacyId: boolean;
  readonly subject: string;
}

interface Decision {
  readonly decision: string;
  readonly file: string;
  readonly isLegacyId: boolean;
  readonly label: string;
}

interface Question {
  readonly id: string;
  readonly number: number;
  readonly url: string;
}

interface IssueMapping {
  readonly schemaVersion: number;
  readonly questions: Readonly<Record<string, { readonly number: number; readonly url: string }>>;
}

interface Catalog {
  readonly schemaVersion: number;
  readonly facts: readonly {
    readonly heading: string;
    readonly subject: string;
    readonly path: string;
    readonly legacyId: string | null;
  }[];
  readonly decisions: readonly {
    readonly reference: string;
    readonly path: string;
    readonly legacyId: string | null;
  }[];
  readonly legacyQuestionIssues: readonly {
    readonly legacyId: string;
    readonly issueNumber: number;
    readonly url: string;
  }[];
}

interface Artifacts {
  readonly catalog: string;
  readonly index: string;
}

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
const escapeTableCell = (value: string): string =>
  value.replaceAll("|", "\\|").replaceAll("\n", " ");

/** 名前付きの捕獲グループの値。 */
const groupOf = (match: RegExpExecArray | null, group: string): string | undefined =>
  match?.groups?.[group];

const shorten = (value: string, maxLength = 110): string => {
  const trimmed = value.trim();
  const characters = Array.from(trimmed);
  if (characters.length <= maxLength) {
    return trimmed;
  }
  return `${characters.slice(0, maxLength - 1).join("")}…`;
};

const listMarkdownFiles = async (directory: string): Promise<string[]> => {
  const entries = await readdir(directory, { withFileTypes: true });
  const filesByEntry = await Promise.all(
    entries.map((entry): Promise<string[]> | string[] => {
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

const toFact = (file: string, subject: string, match: RegExpExecArray): Fact => {
  const heading = groupOf(match, "heading");
  const body = groupOf(match, "body");
  if (heading === undefined || body === undefined) {
    throw new Error(`Invalid fact: ${file}`);
  }
  return {
    body: body.trim(),
    file,
    heading,
    isLegacyId: legacyFactIdPattern.test(heading),
    subject,
  };
};

const readFacts = async (): Promise<Fact[]> => {
  const files = await listMarkdownFiles(factDirectory);
  const recordsByFile = await Promise.all(
    files.map(async (file): Promise<Fact[]> => {
      const contents = await readFile(resolve(factDirectory, file), "utf8");
      const subject = groupOf(factSubjectPattern.exec(contents), "subject") ?? file;
      return [...contents.matchAll(factPattern)].map((match): Fact => toFact(file, subject, match));
    }),
  );
  return recordsByFile.flat().sort((left, right): number => {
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

const readDecisions = async (): Promise<Decision[]> => {
  const entries = await readdir(adrDirectory, { withFileTypes: true });
  const files = entries.filter((entry): boolean => entry.isFile() && entry.name.endsWith(".md"));
  const records = await Promise.all(
    files.map(async ({ name }): Promise<Decision> => {
      const contents = await readFile(resolve(adrDirectory, name), "utf8");
      const id = groupOf(adrIdPattern.exec(contents), "id");
      const filename = groupOf(adrFilenamePattern.exec(name), "name");
      const decision = groupOf(decisionPattern.exec(contents), "decision")?.trim();
      const label = id ?? filename;
      if (label === undefined || decision === undefined) {
        throw new Error(`Invalid ADR metadata: ${name}`);
      }
      return { decision, file: name, isLegacyId: id !== undefined, label };
    }),
  );
  return records.sort((left, right): number => {
    if (left.isLegacyId !== right.isLegacyId) {
      if (left.isLegacyId) {
        return -1;
      }
      return 1;
    }
    return left.label.localeCompare(right.label, "en");
  });
};

const readIfExists = async (path: string): Promise<string | undefined> => {
  try {
    return await readFile(path, "utf8");
  } catch (error: unknown) {
    if (error instanceof Error && "code" in error && error.code === "ENOENT") {
      return;
    }
    throw error;
  }
};

const readQuestions = async (): Promise<Question[]> => {
  const text = await readIfExists(issueMapPath);
  if (text === undefined) {
    return [];
  }
  const mapping: IssueMapping = JSON.parse(text);
  if (mapping.schemaVersion !== mappingSchemaVersion || typeof mapping.questions !== "object") {
    throw new Error("Invalid issue mapping.");
  }
  return Object.entries(mapping.questions)
    .map(([id, issue]): Question => ({ id, number: issue.number, url: issue.url }))
    .sort((left, right): number => left.id.localeCompare(right.id, "en"));
};

const buildCatalog = (
  facts: readonly Fact[],
  decisions: readonly Decision[],
  questions: readonly Question[],
): Catalog => ({
  schemaVersion: catalogSchemaVersion,
  facts: facts.map((fact): Catalog["facts"][number] => {
    let anchor = "";
    // biome-ignore lint/nursery/noNull: 生成するカタログでは旧 ID がない項目にも null を書く。
    let legacyId: string | null = null;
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
  decisions: decisions.map((decision): Catalog["decisions"][number] => {
    // biome-ignore lint/nursery/noNull: 生成するカタログでは旧 ID がない項目にも null を書く。
    let legacyId: string | null = null;
    if (decision.isLegacyId) {
      legacyId = decision.label;
    }
    return {
      reference: decision.label,
      path: `docs/adr/${decision.file}`,
      legacyId,
    };
  }),
  legacyQuestionIssues: questions.map((question): Catalog["legacyQuestionIssues"][number] => ({
    legacyId: question.id,
    issueNumber: question.number,
    url: question.url,
  })),
});

const buildArtifacts = async (): Promise<Artifacts> => {
  const [facts, decisions, questions, template] = await Promise.all([
    readFacts(),
    readDecisions(),
    readQuestions(),
    readFile(templatePath, "utf8"),
  ]);
  const factRows = facts
    .map((fact): string => {
      let anchor = "";
      if (fact.isLegacyId) {
        anchor = `#${fact.heading.toLowerCase()}`;
      }
      return `| ${escapeTableCell(fact.heading)} | ${fact.subject} | ${escapeTableCell(shorten(fact.body))} | [開く](facts/${fact.file}${anchor}) |`;
    })
    .join("\n");
  const decisionRows = decisions
    .map(
      (decision): string =>
        `| ${decision.label} | ${escapeTableCell(shorten(decision.decision))} | [ADR](adr/${decision.file}) |`,
    )
    .join("\n");
  const questionRows = questions
    .map((question): string => `| ${question.id} | [#${question.number}](${question.url}) |`)
    .join("\n");
  const index = template
    .replace("<!-- facts -->", factRows)
    .replace("<!-- decisions -->", decisionRows)
    .replace("<!-- questions -->", questionRows);
  const catalog = buildCatalog(facts, decisions, questions);
  return { catalog: `${JSON.stringify(catalog, undefined, 2)}\n`, index };
};

const persistArtifacts = async (
  { catalog, index }: Artifacts,
  isCheckOnly: boolean,
): Promise<void> => {
  if (isCheckOnly) {
    const [currentIndex, currentCatalog] = await Promise.all([
      readIfExists(indexPath),
      readIfExists(catalogPath),
    ]);
    if (currentIndex !== index || currentCatalog !== catalog) {
      throw new Error("Generated docs index or catalog is stale. Run pnpm run docs:index.");
    }
    process.stdout.write("Generated docs index and catalog are current.\n");
    return;
  }
  await Promise.all([writeFile(indexPath, index, "utf8"), writeFile(catalogPath, catalog, "utf8")]);
  process.stdout.write("Generated docs index and catalog.\n");
};

const main = async (): Promise<void> => {
  const generated = await buildArtifacts();
  await persistArtifacts(generated, process.argv.includes("--check"));
};

main().catch((error: unknown): void => {
  process.stderr.write(`${String(error)}\n`);
  process.exitCode = 1;
});
