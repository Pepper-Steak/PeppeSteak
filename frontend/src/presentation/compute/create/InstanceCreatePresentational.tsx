import type { ReactElement } from "react";
import { ApiReadFeedback } from "../../app/ApiReadFeedback.tsx";
import { ConsolePagePresentational } from "../../app/ConsolePagePresentational.tsx";
import { Button } from "../../ui/Button/Button.tsx";
import { Card, Section } from "../../ui/Card/Card.tsx";
import { Field } from "../../ui/Field/Field.tsx";
import { Select } from "../../ui/Field/Select.tsx";
import { TextInput } from "../../ui/Field/TextInput.tsx";
import { Notice } from "../../ui/Notice/Notice.tsx";
import { Row, Stack } from "../../ui/Stack/Stack.tsx";
import { Text } from "../../ui/Text/Text.tsx";
import { UsageBar } from "../../ui/UsageBar/UsageBar.tsx";
import type {
  InstanceCreateLending,
  InstanceCreateProps,
  InstanceCreateReadyProps,
  InstanceSizeOption,
  InstanceTemplateOption,
} from "./instanceCreateTypes.ts";

const copy = {
  create: "VM を作成",
  copyError: "相談用にコピー",
  noCatalog: "現在、選べるテンプレートまたはサイズがありません。貸し手に相談してください。",
  emptyOwner: "表示できる持ち主がありません。",
  formInstructions:
    "用途に合う Linux とサイズを選んでください。用途別の組み合わせは現在決まっていないため、テンプレートとサイズを選択します。",
  loading: "作成できる VM を確認しています。",
  maxReached: "VM の台数上限に達しています。貸し手に相談してください。",
  noCapacity: "選択したサイズは貸出の残り上限を超えています。",
  nameHint: "VM の一覧に表示する名前です。",
  noLending: "貸出がありません。貸し手に相談してください。",
  paused: "貸出は一時停止中のため、VM を作成できません。",
  ended: "貸出が終了中または終了済みのため、VM を作成できません。",
  retry: "再試行",
  title: "VM の作成",
} as const;

type Props = InstanceCreateProps;
type ReadyProps = InstanceCreateReadyProps;

const hasResourcesRemaining = (
  lending: InstanceCreateLending,
  size: InstanceSizeOption,
): boolean => {
  if (lending.kind === "none") {
    return false;
  }
  return (
    size.cpuCores <= lending.limits.cpuCores - lending.usage.cpuCores &&
    size.memoryMiB <= lending.limits.memoryMiB - lending.usage.memoryMiB &&
    size.storageGiB <= lending.limits.storageGiB - lending.usage.storageGiB
  );
};

const canCreate = (lending: InstanceCreateLending, size: InstanceSizeOption): boolean =>
  lending.kind === "present" &&
  lending.status === "active" &&
  lending.usage.instanceCount < lending.limits.instanceCount &&
  hasResourcesRemaining(lending, size);

const LendingRestriction = ({
  lending,
}: {
  readonly lending: InstanceCreateLending;
}): ReactElement | undefined => {
  if (lending.kind === "none") {
    return <Notice title={copy.noLending} tone="warn" />;
  }
  if (lending.status === "paused") {
    return <Notice title={copy.paused} tone="warn" />;
  }
  if (lending.status === "terminating" || lending.status === "terminated") {
    return <Notice title={copy.ended} tone="warn" />;
  }
  if (lending.usage.instanceCount >= lending.limits.instanceCount) {
    return <Notice title={copy.maxReached} tone="warn" />;
  }
  return undefined;
};

const LendingUsage = ({
  lending,
}: {
  readonly lending: InstanceCreateLending;
}): ReactElement | undefined => {
  if (lending.kind === "none") {
    return undefined;
  }
  return (
    <Section title="VM の台数">
      <Card>
        <UsageBar
          label="VM"
          limit={lending.limits.instanceCount}
          unit="台"
          used={lending.usage.instanceCount}
        />
      </Card>
    </Section>
  );
};

const CatalogUnavailable = ({
  templates,
  sizes,
}: {
  readonly templates: readonly InstanceTemplateOption[];
  readonly sizes: readonly InstanceSizeOption[];
}): ReactElement | undefined => {
  if (templates.length > 0 && sizes.length > 0) {
    return undefined;
  }
  return <Notice title={copy.noCatalog} tone="warn" />;
};

const CreateError = ({
  message,
  onRetry,
  onCopy,
  copyFeedback,
}: {
  readonly message: string | undefined;
  readonly onRetry: () => void;
  readonly onCopy: () => Promise<void>;
  readonly copyFeedback: string | undefined;
}): ReactElement | undefined => {
  if (message === undefined) {
    return undefined;
  }
  let feedback: ReactElement | undefined;
  if (copyFeedback !== undefined) {
    feedback = <Text>{copyFeedback}</Text>;
  }
  return (
    <Notice
      actions={
        <Row>
          <Button onClick={onRetry} variant="on-tint">
            {copy.retry}
          </Button>
          <Button onClick={onCopy} variant="on-tint">
            {copy.copyError}
          </Button>
        </Row>
      }
      title={message}
      tone="error"
    >
      {feedback}
    </Notice>
  );
};

const ReadError = ({
  errors,
  message,
  onRetry,
}: {
  readonly errors: readonly (Error | null | undefined)[];
  readonly message: string;
  readonly onRetry: () => void;
}): ReactElement => <ApiReadFeedback errors={errors} onRetry={onRetry} title={message} />;

const CreateForm = (props: ReadyProps): ReactElement => {
  const selectedSize = props.sizes.find((item) => item.id === props.sizeId);
  const sizeFits = selectedSize !== undefined && hasResourcesRemaining(props.lending, selectedSize);
  const canCreateWithSize = selectedSize !== undefined && canCreate(props.lending, selectedSize);
  const isCreateDisabled =
    !canCreateWithSize ||
    props.name.trim().length === 0 ||
    props.templates.length === 0 ||
    props.sizes.length === 0;
  const templateOptions = props.templates.map(
    (template): { readonly label: string; readonly value: string } => ({
      label: template.name,
      value: template.id,
    }),
  );
  const sizeOptions = props.sizes.map(
    (size): { readonly label: string; readonly value: string } => ({
      label: size.name,
      value: size.id,
    }),
  );
  return (
    <Stack gap="large">
      <LendingRestriction lending={props.lending} />
      <CreateError
        copyFeedback={props.copyFeedback}
        message={props.error}
        onCopy={props.onCopyError}
        onRetry={props.onRetry}
      />
      <CatalogUnavailable sizes={props.sizes} templates={props.templates} />
      <LendingUsage lending={props.lending} />
      <Section title="VM の設定">
        <Card>
          <Stack>
            <Text>{copy.formInstructions}</Text>
            <Field hint={copy.nameHint} label="VM の名前">
              <TextInput
                maxLength={63}
                onChange={props.onNameChange}
                placeholder="例: web-server"
                required={true}
                value={props.name}
              />
            </Field>
            <Field label="Linux テンプレート">
              <Select
                onChange={props.onTemplateChange}
                options={templateOptions}
                required={true}
                value={props.templateId}
              />
            </Field>
            <Field label="VM のサイズ">
              <Select
                onChange={props.onSizeChange}
                options={sizeOptions}
                required={true}
                value={props.sizeId}
              />
            </Field>
            {!sizeFits && selectedSize !== undefined && props.lending.kind === "present" && (
              <Notice title={copy.noCapacity} tone="warn" />
            )}
            <Button
              busy={props.busy}
              disabled={isCreateDisabled}
              onClick={props.onCreate}
              variant="primary"
            >
              {copy.create}
            </Button>
          </Stack>
        </Card>
      </Section>
    </Stack>
  );
};

const ReadyBody = (props: ReadyProps): ReactElement => <CreateForm {...props} />;

export const InstanceCreatePresentational = (props: Props): ReactElement => {
  let body: ReactElement;
  if (props.state === "no-owner") {
    body = <Notice title={copy.emptyOwner} tone="note" />;
  } else if (props.state === "loading") {
    body = <Notice title={copy.loading} tone="note" />;
  } else if (props.state === "error") {
    body = <ReadError errors={props.errors} message={props.message} onRetry={props.onRetry} />;
  } else {
    body = <ReadyBody {...props} />;
  }
  return (
    <ConsolePagePresentational ownerLabel={props.ownerLabel} title={copy.title}>
      {body}
    </ConsolePagePresentational>
  );
};
