import type { ReactElement } from "react";
import { ApiReadFeedback } from "../../app/ApiReadFeedback.tsx";
import { ConsolePagePresentational } from "../../app/ConsolePagePresentational.tsx";
import { ButtonLink } from "../../ui/Button/Button.tsx";
import { Card, Section } from "../../ui/Card/Card.tsx";
import { Notice } from "../../ui/Notice/Notice.tsx";
import { Stack } from "../../ui/Stack/Stack.tsx";
import { Stepper } from "../../ui/Stepper/Stepper.tsx";

const copy = {
  firstStep: "接続の鍵を登録",
  heading: "はじめに",
  inviteAccepted: "招待を受け入れました。",
  keysLink: "接続の鍵を登録",
  loading: "準備状況を確認しています。",
  noOwner: "表示できる持ち主がありません。",
  openWeb: "Web で公開",
  secondStep: "VM を作成",
  step1: "1. 接続の鍵を登録",
  step2: "2. VM を作成",
  step3: "3. Web で公開",
  stepLabel: "利用開始までの手順",
  stepTitle: "利用開始までの3ステップ",
  thirdStep: "Web で公開",
  vmLink: "VM を作成",
} as const;

type Props =
  | { readonly state: "no-owner"; readonly ownerLabel: string | undefined }
  | { readonly state: "loading"; readonly ownerLabel: string | undefined }
  | {
      readonly state: "error";
      readonly ownerLabel: string | undefined;
      readonly message: string;
      readonly errors: readonly (Error | null | undefined)[];
      readonly onRetry: () => void;
    }
  | {
      readonly state: "ready";
      readonly ownerLabel: string | undefined;
      readonly from: "invite" | "login";
      readonly hasKeys: boolean;
      readonly hasInstance: boolean;
    };

type ReadyProps = Extract<Props, { readonly state: "ready" }>;

const invitationNotice = (from: ReadyProps["from"]): ReactElement | undefined => {
  if (from !== "invite") {
    return undefined;
  }
  return <Notice title={copy.inviteAccepted} tone="success" />;
};

const secondStepState = (hasKeys: boolean, hasInstance: boolean): "done" | "now" | "later" => {
  if (hasInstance) {
    return "done";
  }
  if (hasKeys) {
    return "now";
  }
  return "later";
};

const thirdStepState = (hasInstance: boolean): "now" | "later" => {
  if (hasInstance) {
    return "now";
  }
  return "later";
};

const Steps = (props: ReadyProps): ReactElement => {
  let first: "done" | "now" = "now";
  if (props.hasKeys) {
    first = "done";
  }
  return (
    <Section title={copy.stepTitle}>
      <Card>
        <Stepper
          label={copy.stepLabel}
          steps={[
            { label: copy.firstStep, state: first },
            { label: copy.secondStep, state: secondStepState(props.hasKeys, props.hasInstance) },
            { label: copy.thirdStep, state: thirdStepState(props.hasInstance) },
          ]}
        />
      </Card>
    </Section>
  );
};

const stepLinkVariant = (isCurrent: boolean): "primary" | "secondary" => {
  if (isCurrent) {
    return "primary";
  }
  return "secondary";
};

const StepLinks = (props: ReadyProps): ReactElement => (
  <>
    <Section title={copy.step1}>
      <Card>
        <ButtonLink to="/borrower/keys" variant={stepLinkVariant(!props.hasKeys)}>
          {copy.keysLink}
        </ButtonLink>
      </Card>
    </Section>
    <Section title={copy.step2}>
      <Card>
        <ButtonLink
          to="/borrower/vms/create"
          variant={stepLinkVariant(props.hasKeys && !props.hasInstance)}
        >
          {copy.vmLink}
        </ButtonLink>
      </Card>
    </Section>
    <Section title={copy.step3}>
      <Card>
        <ButtonLink
          to="/borrower/publications"
          variant={stepLinkVariant(props.hasKeys && props.hasInstance)}
        >
          {copy.openWeb}
        </ButtonLink>
      </Card>
    </Section>
  </>
);

const ReadyBody = (props: ReadyProps): ReactElement => (
  <Stack gap="large">
    {invitationNotice(props.from)}
    <Steps {...props} />
    <StepLinks {...props} />
  </Stack>
);

const ScreenBody = (props: Props): ReactElement => {
  if (props.state === "no-owner") {
    return <Notice title={copy.noOwner} tone="note" />;
  }
  if (props.state === "loading") {
    return <Notice title={copy.loading} tone="note" />;
  }
  if (props.state === "error") {
    return <ApiReadFeedback errors={props.errors} onRetry={props.onRetry} title={props.message} />;
  }
  return <ReadyBody {...props} />;
};

export const BorrowerStartPresentational = (props: Props): ReactElement => (
  <ConsolePagePresentational ownerLabel={props.ownerLabel} title={copy.heading}>
    <ScreenBody {...props} />
  </ConsolePagePresentational>
);
