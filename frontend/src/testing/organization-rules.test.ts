// biome-ignore-all lint/security/noSecrets: 日本語のテスト名と合成の値を使う。
import { describe, expect, it } from "vitest";
import {
  hasDraftInput,
  memberRemoval,
  toGoogleAccounts,
  validateApplication,
} from "../domain/identity/organization.ts";

const nameLimit = 64;
const purposeLimit = 500;
const workspaceLabelLimit = 63;
const draft = { domain: "", googleMode: "invited_only", name: "ml-lab", purpose: "研究" } as const;

describe("組織の申請の入力", () => {
  it("名前と目的があれば問題はない", () => {
    expect(validateApplication(draft)).toStrictEqual({});
  });

  it("空・長すぎる値と、Workspace のドメインの不足を見つける", () => {
    expect(
      validateApplication({
        domain: "",
        googleMode: "workspace",
        name: " ",
        purpose: "a".repeat(purposeLimit + 1),
      }),
    ).toStrictEqual({ domain: "required", name: "required", purpose: "tooLong" });
    expect(
      validateApplication({ ...draft, domain: "localhost", googleMode: "workspace" }),
    ).toStrictEqual({
      domain: "invalidDomain",
    });
  });

  it("ワークスペースのドメインラベルの形式と長さを確かめる", () => {
    const tooLongDomain = ["a", "b", "c", "d"]
      .map((label) => label.repeat(workspaceLabelLimit))
      .join(".");
    for (const domain of [
      "-lab.example.jp",
      "lab-.example.jp",
      `${"a".repeat(workspaceLabelLimit + 1)}.jp`,
      tooLongDomain,
    ]) {
      expect(validateApplication({ ...draft, domain, googleMode: "workspace" })).toStrictEqual({
        domain: "invalidDomain",
      });
    }
  });

  it("名前の長さは文字の数で数える", () => {
    expect(validateApplication({ ...draft, name: "研".repeat(nameLimit) })).toStrictEqual({});
    expect(validateApplication({ ...draft, name: "研".repeat(nameLimit + 1) })).toStrictEqual({
      name: "tooLong",
    });
  });

  it("ドメインは Workspace 全体のときだけ送り、小文字にそろえる", () => {
    expect(toGoogleAccounts("workspace", " Lab.Example.AC.jp ")).toStrictEqual({
      domain: "lab.example.ac.jp",
      mode: "workspace",
    });
    expect(toGoogleAccounts("invited_only", "lab.example.ac.jp")).toStrictEqual({
      domain: undefined,
      mode: "invited_only",
    });
    expect(hasDraftInput({ ...draft, name: "", purpose: "" })).toBe(false);
  });
});

describe("メンバーを外す操作", () => {
  const invitation = { memberships: [{ route: "invitation" }] } as const;
  const workspace = { memberships: [{ route: "workspace_domain" }] } as const;
  const github = { memberships: [{ route: "github_org" }] } as const;

  it("除外は Workspace の経路の人、外すは招待の人で、GitHub の Org の人には出さない", () => {
    const context = { kind: "invitation", lender: false } as const;
    expect(
      [invitation, workspace, github].map((member) => memberRemoval(member, context)),
    ).toStrictEqual(["remove", "exclude", "none"]);
  });

  it("連携した GitHub の Org の組織では、貸し手だけが招待の人を外せる", () => {
    expect(memberRemoval(invitation, { kind: "github_org", lender: false })).toBe("none");
    expect(memberRemoval(invitation, { kind: "github_org", lender: true })).toBe("remove");
  });
});
