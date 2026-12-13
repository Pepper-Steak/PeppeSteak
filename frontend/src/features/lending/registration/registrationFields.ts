// biome-ignore-all lint/security/noSecrets: 画面の項目名と案内の文で、秘密情報ではない。
/** 借り手の登録の各欄と、画面に出す案内の文。 */

export type FieldName =
  | "displayName"
  | "expiresAt"
  | "cpuCores"
  | "memoryMiB"
  | "storageGiB"
  | "instanceCount"
  | "publicNameCount";

export const labels: Readonly<Record<FieldName, string>> = {
  displayName: "誰に渡すかのメモ",
  expiresAt: "貸出の期限",
  cpuCores: "CPU コア数",
  memoryMiB: "メモリ（GiB）",
  storageGiB: "ディスク（GiB）",
  instanceCount: "VM 台数",
  publicNameCount: "公開名の数",
};

export const resourceFields: readonly FieldName[] = [
  "cpuCores",
  "memoryMiB",
  "storageGiB",
  "instanceCount",
  "publicNameCount",
];

/** 欄の下に添える補足。 */
export const hints: Partial<Record<FieldName, string>> = {
  displayName: "メールアドレスは保存しません。リンクを受け入れた人のアカウントが紐付きます。",
};

export const placeholders: Partial<Record<FieldName, string>> = {
  displayName: "例: 研究室の kobayashi さん",
};

export const oneTime = "招待リンクは一度だけ使えます。発行から 72 時間で失効します。";
export const handOver =
  "PeppeSteak からはメールを送りません。このリンクを借り手に渡してください。受け入れると借り手の一覧に「有効」で出ます。";
