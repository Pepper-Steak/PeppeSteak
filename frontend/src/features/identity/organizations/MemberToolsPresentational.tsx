import type { ReactElement, SubmitEvent } from "react";
import { Avatar } from "../../../components/ui/Avatar/Avatar.tsx";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import { DateTime } from "../../../components/ui/DateTime/DateTime.tsx";
import { Field } from "../../../components/ui/Field/Field.tsx";
import { TextInput } from "../../../components/ui/Field/TextInput.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Row, Stack } from "../../../components/ui/Stack/Stack.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import type { GitHubTool, InviteTool, IssuedLink } from "./organizationTypes.ts";
import "./Organization.css";

const inviteHint = "招待する人が分かる名前です。リンクは 72 時間、1 回だけ使えます。";
const issueLabel = "招待リンクを発行";
const lookupLabel = "相手を確かめる";
const addLabel = "組織に加える";
const githubHint = "ユーザー名から相手を確かめてから、数値の ID で加えます。";
const linkHint = "このリンクを、自分の連絡手段で渡してください。";
const expiresLabel = "期限";
const ignoreChange = (): void => {
  // リンクは読み取り専用で、選んでコピーするために入力欄に出す。
};

const preventSubmit = (event: SubmitEvent<HTMLFormElement>, action: () => void): void => {
  event.preventDefault();
  action();
};

const ToolError = ({
  title,
  message,
}: {
  readonly title: string;
  readonly message: string | undefined;
}): ReactElement | undefined => {
  if (message === undefined) {
    return undefined;
  }
  return (
    <Notice title={title} tone="error">
      {message}
    </Notice>
  );
};

const IssuedInvitation = ({
  issued,
  now,
}: {
  readonly issued: IssuedLink | undefined;
  readonly now: Date;
}): ReactElement | undefined => {
  if (issued === undefined) {
    return undefined;
  }
  return (
    <Notice title={`${issued.displayName} さんの招待リンクを発行しました`} tone="success">
      <Stack gap="small">
        <Field hint={linkHint} label="招待リンク">
          <TextInput mono={true} onChange={ignoreChange} value={issued.url} />
        </Field>
        <Text variant="muted">
          {expiresLabel} <DateTime kind="deadline" now={now} value={issued.expiresAt} />
        </Text>
      </Stack>
    </Notice>
  );
};

const InviteForm = ({
  invite,
  now,
}: {
  readonly invite: InviteTool;
  readonly now: Date;
}): ReactElement => {
  const submit = (event: SubmitEvent<HTMLFormElement>): void =>
    preventSubmit(event, invite.onIssue);
  return (
    <Stack>
      <ToolError message={invite.error} title="招待リンクを発行できませんでした" />
      <form className="ps-organization__form" noValidate={true} onSubmit={submit}>
        <Field hint={inviteHint} label="招待する人の名前">
          <TextInput
            maxLength={64}
            onChange={invite.onDisplayNameChange}
            placeholder="例: 新入生 A さん"
            value={invite.displayName}
          />
        </Field>
        <Button busy={invite.issuing} submit={true} variant="secondary">
          {issueLabel}
        </Button>
      </form>
      <IssuedInvitation issued={invite.issued} now={now} />
    </Stack>
  );
};

const FoundAccount = ({ github }: { readonly github: GitHubTool }): ReactElement | undefined => {
  if (github.found === undefined) {
    return undefined;
  }
  const name = github.found.name ?? github.found.login;
  return (
    <Notice
      actions={
        <Button busy={github.adding} onClick={github.onAdd} variant="secondary">
          {addLabel}
        </Button>
      }
      title={`${name}（@${github.found.login}）`}
      tone="note"
    >
      <Row>
        <Avatar description={`@${github.found.login} のアバター`} src={github.found.avatarUrl} />
        <Text>{`GitHub の ID ${github.found.id} を組織に加えます。`}</Text>
      </Row>
    </Notice>
  );
};

const AddedAccount = ({
  name,
}: {
  readonly name: string | undefined;
}): ReactElement | undefined => {
  if (name === undefined) {
    return undefined;
  }
  return <Notice title={`${name} を加えました`} tone="success" />;
};

const GitHubForm = ({ github }: { readonly github: GitHubTool }): ReactElement => {
  const submit = (event: SubmitEvent<HTMLFormElement>): void =>
    preventSubmit(event, github.onLookup);
  return (
    <Stack>
      <ToolError message={github.error} title="GitHub のアカウントを加えられませんでした" />
      <form className="ps-organization__form" noValidate={true} onSubmit={submit}>
        <Field hint={githubHint} label="GitHub のユーザー名">
          <TextInput
            maxLength={39}
            mono={true}
            onChange={github.onUsernameChange}
            placeholder="例: octocat"
            value={github.username}
          />
        </Field>
        <Row>
          <Button busy={github.looking} submit={true} variant="secondary">
            {lookupLabel}
          </Button>
        </Row>
      </form>
      <FoundAccount github={github} />
      <AddedAccount name={github.added} />
    </Stack>
  );
};

const MemberToolsPresentational = ({
  invite,
  github,
  now,
}: {
  readonly invite: InviteTool;
  readonly github: GitHubTool;
  readonly now: Date;
}): ReactElement => (
  <Section title="メンバーを加える">
    <Card>
      <Stack gap="large">
        <InviteForm invite={invite} now={now} />
        <GitHubForm github={github} />
      </Stack>
    </Card>
  </Section>
);

export { MemberToolsPresentational };
