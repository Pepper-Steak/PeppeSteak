#!/usr/bin/env node

import { execFile } from "node:child_process";
import { mkdir, readFile, writeFile } from "node:fs/promises";
import { dirname, resolve } from "node:path";
import process from "node:process";
import { promisify } from "node:util";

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

const run = async (command, args) => {
  const { stdout } = await execFileAsync(command, args, { cwd: root, encoding: "utf8" });
  return stdout.trim();
};

const readSource = async () => {
  const sourceRevision = (await readFile(sourceRevisionPath, "utf8")).trim();
  return run("git", ["show", `${sourceRevision}:${sourcePath}`]);
};

const parseQuestionRow = (line) => {
  const cells = line
    .trim()
    .replace(leadingPipePattern, "")
    .replace(trailingPipePattern, "")
    .split("|")
    .map((cell) => cell.trim());
  if (cells.length < minimumColumnCount) {
    throw new Error(`Invalid question row: ${line}`);
  }
  const [id, priority, question, ...completionParts] = cells;
  return { completion: completionParts.join("|"), id, priority, question };
};

const findQuestionSection = (source) => {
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

const parseQuestions = (source) => {
  const questions = findQuestionSection(source)
    .split(newlinePattern)
    .filter((line) => questionRowPattern.test(line))
    .map(parseQuestionRow);
  if (questions.length === 0) {
    throw new Error("The source contains no questions.");
  }
  return questions;
};

const makeTitle = ({ id, question }) => {
  const summary = question
    .split(titleSummaryPattern, 1)[0]
    .trim()
    .replace(trailingPunctuationPattern, "");
  return `[${id}] ${summary}`.slice(0, titleLengthLimit);
};

const makeBody = async (question) => {
  const template = await readFile(bodyTemplatePath, "utf8");
  return template
    .replaceAll("{{ID}}", question.id)
    .replace("{{PRIORITY}}", question.priority)
    .replace("{{QUESTION}}", question.question)
    .replace("{{COMPLETION}}", question.completion);
};

const listIssues = async () => {
  const output = await run("gh", [
    "api",
    `repos/${repository}/issues?state=all&per_page=100`,
    "--jq",
    ".[] | [.number, .title, .html_url] | @json",
  ]);
  return output
    .split(newlinePattern)
    .filter(Boolean)
    .map((line) => {
      const [number, title, url] = JSON.parse(line);
      return { number, title, url };
    });
};

const legacyIssue = (issue) => {
  const id = legacyIdInTitlePattern.exec(issue.title)?.groups.id;
  if (id === undefined) {
    return [];
  }
  return [{ id, issue }];
};

const indexExistingIssues = (issues) => {
  const byLegacyId = new Map();
  for (const { id, issue } of issues.flatMap(legacyIssue)) {
    if (byLegacyId.has(id)) {
      throw new Error(`Duplicate issue for ${id}.`);
    }
    byLegacyId.set(id, issue);
  }
  return byLegacyId;
};

const readMappingText = async () => {
  try {
    return await readFile(mappingPath, "utf8");
  } catch (error) {
    if (error.code === "ENOENT") {
      return;
    }
    throw error;
  }
};

/** 対応表のファイルが持つ項目だけを取り出す。 */
const readMapping = async () => {
  const text = await readMappingText();
  if (text === undefined) {
    return { schemaVersion: mappingSchemaVersion, questions: {} };
  }
  const { schemaVersion, questions } = JSON.parse(text);
  return { schemaVersion, questions };
};

const writeMapping = async (mapping) => {
  await mkdir(dirname(mappingPath), { recursive: true });
  await writeFile(mappingPath, `${JSON.stringify(mapping, undefined, 2)}\n`);
};

const createIssue = async (question) => {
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
  const number = Number(issueNumberPattern.exec(url)?.groups.number);
  if (!Number.isInteger(number)) {
    throw new Error(`Could not parse the created issue URL: ${url}`);
  }
  return { number, url };
};

const migrateQuestion = async (question, mapping, existingIssues, apply) => {
  const existing = existingIssues.get(question.id);
  if (existing === undefined && !apply) {
    process.stdout.write(`DRY-RUN ${makeTitle(question)}\n`);
    return;
  }
  const issue = existing ?? (await createIssue(question));
  mapping.questions[question.id] = { number: issue.number, url: issue.url };
  if (apply) {
    await writeMapping(mapping);
  }
  process.stdout.write(`${question.id}: #${issue.number}\n`);
};

const migrateQuestions = async (questions, mapping, existingIssues, apply) => {
  for (const question of questions) {
    if (mapping.questions[question.id] === undefined) {
      // biome-ignore lint/performance/noAwaitInLoops: Sequential creation keeps Issue IDs deterministic and saves a checkpoint after each API call.
      await migrateQuestion(question, mapping, existingIssues, apply);
    }
  }
};

const main = async () => {
  const shouldApply = process.argv.includes("--apply");
  const questions = parseQuestions(await readSource());
  const mapping = await readMapping();
  const issues = await listIssues();
  await migrateQuestions(questions, mapping, indexExistingIssues(issues), shouldApply);
  if (!shouldApply) {
    process.stdout.write("Dry run only. Pass --apply to create missing issues.\n");
  }
};

main().catch((error) => {
  process.stderr.write(`${String(error)}\n`);
  process.exitCode = 1;
});
