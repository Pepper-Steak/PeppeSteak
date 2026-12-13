import type { ReactElement, ReactNode } from "react";
import { Button, ButtonLink } from "../../../components/ui/Button/Button.tsx";
import { Card, CardRow, Section } from "../../../components/ui/Card/Card.tsx";
import { ConfirmPanel } from "../../../components/ui/ConfirmPanel/ConfirmPanel.tsx";
import { type ListError, ListState } from "../../../components/ui/ListState/ListState.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import { ConsolePagePresentational } from "../../../shell/ConsolePagePresentational.tsx";
import { SshKeyGenerationGuide } from "./sshKeyGenerationGuide.tsx";
import { KeyRegistrationForm } from "./sshKeyRegistrationForm.tsx";
import type {
  SshKeyDeletionState,
  SshKeyListState,
  SshKeyRowProps,
  SshKeysPresentationalProps,
} from "./sshKeysTypes.ts";
import "./SshKeys.css";

type SshKey = Extract<SshKeyDeletionState, { readonly status: "confirming" }>["key"];

const emptyList = {
  body: "公開鍵を登録すると、VM への接続に使えます。",
  title: "登録済みの鍵はありません",
};
const loadingLabel = "登録済みの鍵を読み込み中";
const emptyChildren: ReactNode = undefined;
const ignoreRetry = (): void => {
  // This callback is not used while the list is loading, empty, or ready.
};
const noError: ListError = { message: "", onRetry: ignoreRetry };
const fingerprintLabel = "fingerprint";
const registerSuccessBody = "登録した鍵は、VM への接続に使えます。";
const nextStepBody = "次は VM を作成してください。登録した鍵で、作った VM に接続できます。";
const registerErrorTitle = "鍵を登録できませんでした";
const registeredTitle = "鍵を登録しました";
const deletionErrorTitle = "鍵を削除できませんでした";
const deletionRetryLabel = "もう一度削除";
const nextStepTitle = "次にやること";
const nextStepSectionTitle = "鍵の作り方";
const nextStepDescription = "対応形式は ssh-ed25519 です。公開鍵ファイル（.pub）の中身を使います。";
const keyRemovalImpact = "この鍵を使う VM へ接続できなくなります。";
const remainingResources = "VM 本体とほかの登録済み鍵";
const deleteButtonText = "削除";
const vmScreenLinkText = "VM の画面へ";

const deleteKeyLabel = (name: string): string => `${name} を削除`;
const deleteConfirmationTitle = (name: string): string => `「${name}」を削除しますか`;

interface DeleteConfirmationProps {
  readonly deletion: SshKeyDeletionState;
  readonly keyData: SshKey;
  readonly ownerName: string;
  readonly onConfirmDelete: () => void;
  readonly onCancelDelete: () => void;
}

const DeleteConfirmation = ({
  deletion,
  keyData,
  ownerName,
  onCancelDelete,
  onConfirmDelete,
}: DeleteConfirmationProps): ReactElement | undefined => {
  if (deletion.status !== "confirming" || deletion.key.id !== keyData.id) {
    return undefined;
  }
  return (
    <ConfirmPanel
      confirmLabel="削除する"
      facts={[
        {
          detail: `SSH 公開鍵「${keyData.name}」（${keyData.fingerprint}）。${keyRemovalImpact}`,
          lost: true,
          term: "消えるもの",
        },
        { detail: remainingResources, term: "残るもの" },
        { detail: ownerName, term: "持ち主" },
      ]}
      onCancel={onCancelDelete}
      onConfirm={onConfirmDelete}
      title={deleteConfirmationTitle(keyData.name)}
    />
  );
};

const KeyRow = ({ keyData, deleting, onDelete }: SshKeyRowProps): ReactElement => {
  const handleDelete = (): void => onDelete(keyData);
  return (
    <CardRow>
      <div className="ps-ssh-keys__key-details">
        <Text>{keyData.name}</Text>
        <Text variant="muted">
          {fingerprintLabel} <code className="ps-ssh-keys__fingerprint">{keyData.fingerprint}</code>
        </Text>
      </div>
      <Button
        aria-label={deleteKeyLabel(keyData.name)}
        busy={deleting}
        onClick={handleDelete}
        variant="danger-text"
      >
        {deleteButtonText}
      </Button>
    </CardRow>
  );
};

interface KeyListProps {
  readonly state: SshKeyListState;
  readonly deletion: SshKeyDeletionState;
  readonly ownerName: string;
  readonly onDelete: (key: SshKey) => void;
  readonly onConfirmDelete: () => void;
  readonly onCancelDelete: () => void;
}

interface KeyListItemProps extends DeleteConfirmationProps {
  readonly deleting: boolean;
  readonly onDelete: (key: SshKey) => void;
}

const KeyListItem = ({
  deleting,
  onDelete,
  ...confirmationProps
}: KeyListItemProps): ReactElement => (
  <>
    <KeyRow deleting={deleting} keyData={confirmationProps.keyData} onDelete={onDelete} />
    <DeleteConfirmation {...confirmationProps} />
  </>
);

const unexpectedListState = (state: never): never => {
  throw new Error(`未対応の鍵一覧状態です: ${state}`);
};

const KeyList = ({
  deletion,
  onCancelDelete,
  onConfirmDelete,
  onDelete,
  ownerName,
  state,
}: KeyListProps): ReactElement => {
  switch (state.status) {
    case "loading":
    case "empty":
      return (
        <ListState
          empty={emptyList}
          error={noError}
          loadingLabel={loadingLabel}
          status={state.status}
        >
          {emptyChildren}
        </ListState>
      );
    case "error":
      return (
        <ListState
          empty={emptyList}
          error={{ message: state.message, onRetry: state.onRetry }}
          loadingLabel={loadingLabel}
          status="error"
        >
          {emptyChildren}
        </ListState>
      );
    case "ready":
      return (
        <ListState empty={emptyList} error={noError} loadingLabel={loadingLabel} status="ready">
          <Card variant="list">
            {state.keys.map((keyData) => (
              <KeyListItem
                deletion={deletion}
                deleting={state.deletingKeyId === keyData.id}
                key={keyData.id}
                keyData={keyData}
                onCancelDelete={onCancelDelete}
                onConfirmDelete={onConfirmDelete}
                onDelete={onDelete}
                ownerName={ownerName}
              />
            ))}
          </Card>
        </ListState>
      );
    default:
      return unexpectedListState(state);
  }
};

const deletionSuccessTitle = (
  kind: "deleted" | "undone",
): "登録を取り消しました" | "鍵を削除しました" => {
  if (kind === "undone") {
    return "登録を取り消しました";
  }
  return "鍵を削除しました";
};

const RegistrationMessages = ({
  registerError,
  registered,
  onUndoRegistration,
}: Pick<
  SshKeysPresentationalProps,
  "registerError" | "registered" | "onUndoRegistration"
>): ReactElement => (
  <>
    {registerError !== undefined && (
      <Notice title={registerErrorTitle} tone="error">
        {registerError}
      </Notice>
    )}
    {registered !== undefined && (
      <>
        <Notice
          actions={
            <ButtonLink to="/borrower/vms" variant="on-tint">
              {vmScreenLinkText}
            </ButtonLink>
          }
          title={registeredTitle}
          tone="success"
          undo={{ onUndo: onUndoRegistration }}
        >
          {registerSuccessBody}
        </Notice>
        <Section title={nextStepTitle}>
          <Card>
            <Text>{nextStepBody}</Text>
          </Card>
        </Section>
      </>
    )}
  </>
);

const DeletionMessages = ({
  deletion,
  onRetryDelete,
}: Pick<SshKeysPresentationalProps, "deletion" | "onRetryDelete">): ReactElement | undefined => {
  if (deletion.status === "error") {
    return (
      <Notice
        actions={
          <Button onClick={onRetryDelete} variant="on-tint">
            {deletionRetryLabel}
          </Button>
        }
        title={deletionErrorTitle}
        tone="error"
      >
        {deletion.message}
      </Notice>
    );
  }
  if (deletion.status === "success") {
    return <Notice title={deletionSuccessTitle(deletion.kind)} tone="success" />;
  }
  return undefined;
};

const SshKeysPresentational = (props: SshKeysPresentationalProps): ReactElement => (
  <ConsolePagePresentational
    ownerLabel={`持ち主: ${props.ownerName}`}
    techName="SSH 公開鍵"
    title="接続の鍵"
  >
    <Stack gap="large">
      <RegistrationMessages
        onUndoRegistration={props.onUndoRegistration}
        registerError={props.registerError}
        registered={props.registered}
      />
      <DeletionMessages deletion={props.deletion} onRetryDelete={props.onRetryDelete} />
      <Section title="登録済みの鍵">
        <KeyList
          deletion={props.deletion}
          onCancelDelete={props.onCancelDelete}
          onConfirmDelete={props.onConfirmDelete}
          onDelete={props.onDelete}
          ownerName={props.ownerName}
          state={props.list}
        />
      </Section>
      <Section title="鍵を追加">
        <KeyRegistrationForm {...props.form} />
      </Section>
      <SshKeyGenerationGuide description={nextStepDescription} title={nextStepSectionTitle} />
    </Stack>
  </ConsolePagePresentational>
);

export { SshKeysPresentational };
