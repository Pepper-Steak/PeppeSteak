import type { ReactElement } from "react";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import { type ListError, ListState } from "../../../components/ui/ListState/ListState.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { ConsolePagePresentational } from "../../../shell/ConsolePagePresentational.tsx";
import { ApplicationFormPresentational } from "./ApplicationFormPresentational.tsx";
import { MemberRemovalConfirm, MemberTablePresentational } from "./MemberTablePresentational.tsx";
import { MemberToolsPresentational } from "./MemberToolsPresentational.tsx";
import { googleText, kindText, memberCountText } from "./organizationLabels.ts";
import type {
  MemberListState,
  MemberManagement,
  Organization,
  OrganizationPresentationalProps,
  OrganizationView,
} from "./organizationTypes.ts";
import { PendingApplicationPresentational } from "./PendingApplicationPresentational.tsx";
import "./Organization.css";
import { assertNever } from "../../../lib/assertNever.ts";

type ActiveView = Extract<OrganizationView, { readonly org: "active" }>;
type NoneView = Extract<OrganizationView, { readonly org: "none" }>;

const pageTitle = "組織";
const kindTerm = "種類";
const googleTerm = "Google の扱い";
const membersTerm = "メンバー";
const applyDescription =
  "研究室やサークルの仲間と、同じ VM を使えます。貸し手が承認すると作られます。";
const memberAskBody = "招待やメンバーの変更は、組織の管理者に頼んでください。";
const notEligibleBody =
  // biome-ignore lint/security/noSecrets: 画面に出す文言で、秘密情報ではない。
  "組織を申請できるのは、招待で登録した人です。GitHub の Org から入った人は申請できず、「Workspace 全体」から入った人は組織の設定によります。";
const switchOwnerBody = "所属している組織は、メニューの「持ち主」で組織を選ぶと見られます。";
const membersEmpty = { body: "メンバーを加えると、ここに出ます。", title: "メンバーはいません" };
const ignoreRetry = (): void => {
  // 読み込み中と表示中は再試行を使わない。
};

const listError = (state: MemberListState): ListError => {
  if (state.status === "error") {
    return { message: state.message, onRetry: state.onRetry };
  }
  return { message: "", onRetry: ignoreRetry };
};

const listStatus = (state: MemberListState): "loading" | "error" | "empty" | "ready" => {
  if (state.status === "ready" && state.rows.length === 0) {
    return "empty";
  }
  return state.status;
};

const Summary = ({ organization }: { readonly organization: Organization }): ReactElement => (
  <Section title={organization.name}>
    <Card>
      <dl className="ps-organization__facts">
        <dt>{kindTerm}</dt>
        <dd>{kindText(organization.kind)}</dd>
        <dt>{googleTerm}</dt>
        <dd>{googleText(organization.googleAccounts)}</dd>
        <dt>{membersTerm}</dt>
        <dd>{memberCountText(organization.memberCount)}</dd>
      </dl>
    </Card>
  </Section>
);

const MemberError = ({
  management,
}: {
  readonly management: MemberManagement;
}): ReactElement | undefined => {
  if (management.error === undefined) {
    return undefined;
  }
  return (
    <Notice title="メンバーを変更できませんでした" tone="error">
      {management.error}
    </Notice>
  );
};

const RemovalConfirm = ({
  management,
  organizationName,
}: {
  readonly management: MemberManagement;
  readonly organizationName: string;
}): ReactElement | undefined => {
  if (management.confirming === undefined) {
    return undefined;
  }
  return (
    <MemberRemovalConfirm
      busy={management.removing}
      onCancel={management.onCancelRemove}
      onConfirm={management.onConfirmRemove}
      organizationName={organizationName}
      row={management.confirming}
    />
  );
};

type MemberListStateRows = Extract<MemberListState, { readonly status: "ready" }>["rows"];

const memberActions = (view: ActiveView): MemberManagement["actions"] | undefined => {
  if (view.role === "admin") {
    return view.management.actions;
  }
  return undefined;
};

const memberRows = ({ members }: ActiveView): MemberListStateRows => {
  if (members.status === "ready") {
    return members.rows;
  }
  return [];
};

const Members = ({ view }: { readonly view: ActiveView }): ReactElement => (
  <ListState
    empty={membersEmpty}
    error={listError(view.members)}
    loadingLabel="メンバーを読み込み中"
    status={listStatus(view.members)}
  >
    <MemberTablePresentational
      actions={memberActions(view)}
      caption="メンバー"
      rows={memberRows(view)}
    />
  </ListState>
);

const AdminSections = ({
  view,
  now,
}: {
  readonly view: ActiveView;
  readonly now: Date;
}): ReactElement | undefined => {
  if (view.role !== "admin") {
    return undefined;
  }
  return (
    <>
      <MemberToolsPresentational github={view.github} invite={view.invite} now={now} />
      <MemberError management={view.management} />
      <RemovalConfirm management={view.management} organizationName={view.organization.name} />
    </>
  );
};

const MemberNotice = ({ view }: { readonly view: ActiveView }): ReactElement | undefined => {
  if (view.role !== "member") {
    return undefined;
  }
  return (
    <Notice title="あなたはこの組織のメンバーです" tone="note">
      {memberAskBody}
    </Notice>
  );
};

const ActiveOrganization = ({
  view,
  now,
}: {
  readonly view: ActiveView;
  readonly now: Date;
}): ReactElement => (
  <>
    <Summary organization={view.organization} />
    <MemberNotice view={view} />
    <AdminSections now={now} view={view} />
    <Section title="メンバー">
      <Members view={view} />
    </Section>
  </>
);

const SwitchOwnerNotice = ({ view }: { readonly view: NoneView }): ReactElement | undefined => {
  if (!view.hasOrganizations) {
    return undefined;
  }
  return (
    <Notice title="組織に所属しています" tone="note">
      {switchOwnerBody}
    </Notice>
  );
};

const Apply = ({ view, now }: { readonly view: NoneView; readonly now: Date }): ReactElement => {
  if (!view.canApply) {
    return (
      <>
        <SwitchOwnerNotice view={view} />
        <Notice title="組織を申請できません" tone="note">
          {notEligibleBody}
        </Notice>
      </>
    );
  }
  return (
    <>
      <SwitchOwnerNotice view={view} />
      <Section description={applyDescription} title="組織を申請">
        <ApplicationFormPresentational form={view.form} now={now} />
      </Section>
    </>
  );
};

const Body = ({
  view,
  now,
}: {
  readonly view: OrganizationView;
  readonly now: Date;
}): ReactElement => {
  switch (view.org) {
    case "loading":
      return <Notice title="組織を読み込み中" tone="note" />;
    case "error":
      return (
        <ListState empty={membersEmpty} error={view} loadingLabel="" status="error">
          {undefined}
        </ListState>
      );
    case "none":
      return <Apply now={now} view={view} />;
    case "pending":
      return (
        <PendingApplicationPresentational
          now={now}
          organization={view.organization}
          withdrawal={view.withdrawal}
        />
      );
    case "active":
      return <ActiveOrganization now={now} view={view} />;
    default:
      return assertNever(view, "組織の画面の状態");
  }
};

const OrganizationPresentational = ({
  ownerLabel,
  now,
  view,
}: OrganizationPresentationalProps): ReactElement => (
  <ConsolePagePresentational ownerLabel={ownerLabel} title={pageTitle}>
    <Stack gap="large">
      <Body now={now} view={view} />
    </Stack>
  </ConsolePagePresentational>
);

export { OrganizationPresentational };
