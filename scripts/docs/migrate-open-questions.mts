#!/usr/bin/env node

import { execFile } from "node:child_process";
import { mkdir, readFile, writeFile } from "node:fs/promises";
import { dirname, resolve } from "node:path";
import process from "node:process";
import { promisify } from "node:util";

interface Question {
  readonly completion: string;
  readonly id: string;
  readonly priority: string;
  readonly question: string;
}

interface IssueReference {
  readonly number: number;
  readonly url: string;
}

interface Issue extends IssueReference {
  readonly title: string;
}

interface Mapping {
  readonly schemaVersion: number;
  readonly questions: Record<string, IssueReference>;
}

const root = resolve(import.meta.dirname, "../..");
const repository = "Pepper-Steak/PeppeSteak";
const sourceRevisionPath = resolve(root, "scripts/docs/question-source-revision.txt");
const sourcePath = "docs/decisions.md";
const mappingPath = resolve(root, "docs/open-questions.json");
const bodyTemplatePath = resolve(root, "scripts/docs/question-issue-template.md");
const minimumColumnCount = 4;
const titleLengthLimit = 250;
const mappingSchemaVersion = 1;
const questionMarker = "## 未決事項";
const newlinePattern = /\r?\n/u;
const nextHeadingPattern = /^## /mu;
const questionRowPattern = /^\|\s*(?<id>Q-\d+)\s*\|/u;
const leadingPipePattern = /^\|/u;
const trailingPipePattern = /\|$/u;
const titleSummaryPattern = /[。；;]/u;
const trailingPunctuationPattern = /[。；;]$/u;
const legacyIdInTitlePattern = /^\[(?<id>Q-\d+)\]/u;
const issueNumberPattern = /\/issues\/(?<number>\d+)$/u;

const execFileAsync = promisify(execFile);

/** 名前付きの捕獲グループの値。 */
const groupOf = (match: RegExpExecArray | null, group: string): string | undefined =>
  match?.groups?.[group];

const run = async (command: string, args: readonly string[]): Promise<string> => {
  const { stdout } = await execFileAsync(command, args, { cwd: root, encoding: "utf8" });
  return stdout.trim();
};

const readSource = async (): Promise<string> => {
  const sourceRevision = (await readFile(sourceRevisionPath, "utf8")).trim();
  return run("git", ["show", `${sourceRevision}:${sourcePath}`]);
};

const parseQuestionRow = (line: string): Question => {
  const cells = line
    .trim()
    .replace(leadingPipePattern, "")
    .replace(trailingPipePattern, "")
    .split("|")
    .map((cell): string => cell.trim());
  const [id, priority, question, ...completionParts] = cells;
  if (
    cells.length < minimumColumnCount ||
    id === undefined ||
    priority === undefined ||
    question === undefined
  ) {
    throw new Error(`Invalid question row: ${line}`);
  }
  return { completion: completionParts.join("|"), id, priority, question };
};

const findQuestionSection = (source: string): string => {
  const markerIndex = source.indexOf(questionMarker);
  if (markerIndex < 0) {
    throw new Error("The source question table was not found.");
  }
  const afterMarker = source.slice(markerIndex + questionMarker.length);
  const nextHeading = nextHeadingPattern.exec(afterMarker);
  let section = afterMarker;
  if (nextHeading !== null) {
    section = afterMarker.slice(0, nextHeading.index);
  }
  return section;
};

const parseQuestions = (source: string): Question[] => {
  const questions = findQuestionSection(source)
    .split(newlinePattern)
    .filter((line): boolean => questionRowPattern.test(line))
    .map(parseQuestionRow);
  if (questions.length === 0) {
    throw new Error("The source contains no questions.");
  }
  return questions;
};

const makeTitle = ({ id, question }: Question): string => {
  const summary = (question.split(titleSummaryPattern, 1)[0] ?? "")
    .trim()
    .replace(trailingPunctuationPattern, "");
  return `[${id}] ${summary}`.slice(0, titleLengthLimit);
};

const makeBody = async (question: Question): Promise<string> => {
  const template = await readFile(bodyTemplatePath, "utf8");
  return template
    .replaceAll("{{ID}}", question.id)
    .replace("{{PRIORITY}}", question.priority)
    .replace("{{QUESTION}}", question.question)
    .replace("{{COMPLETION}}", question.completion);
};

const listIssues = async (): Promise<Issue[]> => {
  const output = await run("gh", [
    "api",
    `repos/${repository}/issues?state=all&per_page=100`,
    "--jq",
    ".[] | [.number, .title, .html_url] | @json",
  ]);
  return output
    .split(newlinePattern)
    .filter(Boolean)
    .map((line): Issue => {
      const [number, title, url]: [number, string, string] = JSON.parse(line);
      return { number, title, url };
    });
};

const legacyIssue = (issue: Issue): { id: string; issue: Issue }[] => {
  const id = groupOf(legacyIdInTitlePattern.exec(issue.title), "id");
  if (id === undefined) {
    return [];
  }
  return [{ id, issue }];
};

const indexExistingIssues = (issues: readonly Issue[]): Map<string, Issue> => {
  const byLegacyId = new Map<string, Issue>();
  for (const { id, issue } of issues.flatMap(legacyIssue)) {
    if (byLegacyId.has(id)) {
      throw new Error(`Duplicate issue for ${id}.`);
    }
    byLegacyId.set(id, issue);
  }
  return byLegacyId;
};

const readMappingText = async (): Promise<string | undefined> => {
  try {
    return await readFile(mappingPath, "utf8");
  } catch (error: unknown) {
    if (error instanceof Error && "code" in error && error.code === "ENOENT") {
      return;
    }
    throw error;
  }
};

/** 対応表のファイルが持つ項目だけを取り出す。 */
const readMapping = async (): Promise<Mapping> => {
  const text = await readMappingText();
  if (text === undefined) {
    return { schemaVersion: mappingSchemaVersion, questions: {} };
  }
  const { schemaVersion, questions }: Mapping = JSON.parse(text);
  return { schemaVersion, questions };
};

const writeMapping = async (mapping: Mapping): Promise<void> => {
  await mkdir(dirname(mappingPath), { recursive: true });
  await writeFile(mappingPath, `${JSON.stringify(mapping, undefined, 2)}\n`);
};

const createIssue = async (question: Question): Promise<IssueReference> => {
  const body = await makeBody(question);
  const url = await run("gh", [
    "issue",
    "create",
    "--repo",
    repository,
    "--title",
    makeTitle(question),
    "--body",
    body,
    "--label",
    "question",
  ]);
  const number = Number(groupOf(issueNumberPattern.exec(url), "number"));
  if (!Number.isInteger(number)) {
    throw new Error(`Could not parse the created issue URL: ${url}`);
  }
  return { number, url };
};

const migrateQuestion = async (
  question: Question,
  mapping: Mapping,
  existingIssues: ReadonlyMap<string, Issue>,
  shouldApply: boolean,
): Promise<void> => {
  const existing = existingIssues.get(question.id);
  if (existing === undefined && !shouldApply) {
    process.stdout.write(`DRY-RUN ${makeTitle(question)}\n`);
    return;
  }
  const issue = existing ?? (await createIssue(question));
  mapping.questions[question.id] = { number: issue.number, url: issue.url };
  if (shouldApply) {
    await writeMapping(mapping);
  }
  process.stdout.write(`${question.id}: #${issue.number}\n`);
};

const migrateQuestions = async (
  questions: readonly Question[],
  mapping: Mapping,
  existingIssues: ReadonlyMap<string, Issue>,
  shouldApply: boolean,
): Promise<void> => {
  for (const question of questions) {
    if (mapping.questions[question.id] === undefined) {
      // biome-ignore lint/performance/noAwaitInLoops: Sequential creation keeps Issue IDs deterministic and saves a checkpoint after each API call.
      await migrateQuestion(question, mapping, existingIssues, shouldApply);
    }
  }
};

const main = async (): Promise<void> => {
  const shouldApply = process.argv.includes("--apply");
  const questions = parseQuestions(await readSource());
  const mapping = await readMapping();
  const issues = await listIssues();
  await migrateQuestions(questions, mapping, indexExistingIssues(issues), shouldApply);
  if (!shouldApply) {
    process.stdout.write("Dry run only. Pass --apply to create missing issues.\n");
  }
};

main().catch((error: unknown): void => {
  process.stderr.write(`${String(error)}\n`);
  process.exitCode = 1;
});
