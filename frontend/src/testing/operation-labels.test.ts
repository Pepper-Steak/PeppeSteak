// biome-ignore-all lint/security/noSecrets: 日本語のテスト名だけを使う。
import { describe, expect, it } from "vitest";
import {
  operationStepLabel,
  operationTargetLabel,
} from "../presentation/lending/operationLabels.ts";

describe("操作履歴の表示名", () => {
  it("段階名を日本語で表示し、未知の値は区切り文字だけ整える", () => {
    expect(operationStepLabel("clone_template")).toBe("テンプレートを複製");
    expect(operationStepLabel("future_step")).toBe("future step");
  });

  it("対象の種類を日本語にする", () => {
    expect(operationTargetLabel("instance")).toBe("VM");
    expect(operationTargetLabel("endpoint")).toBe("Web 公開");
    expect(operationTargetLabel("lending")).toBe("貸出");
  });
});
