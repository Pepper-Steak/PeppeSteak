import type { ReactElement } from "react";
import type { ComputeInstance } from "../../../api/compute.ts";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import { ConfirmPanel } from "../../../components/ui/ConfirmPanel/ConfirmPanel.tsx";
import { DateTime } from "../../../components/ui/DateTime/DateTime.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Row, Stack } from "../../../components/ui/Stack/Stack.tsx";
import { StatusPill } from "../../../components/ui/StatusPill/StatusPill.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import type { Lending } from "../../lending/public.ts";
import {
  instanceLifecycleLabel,
  instanceLifecycleTone,
  instancePowerLabel,
  instancePowerTone,
} from "../instanceLabels.ts";
import {
  ConnectionSection,
  EndpointSection,
  KeyLookupSection,
} from "./instanceDetailConnection.tsx";
import { instanceDetailCopy as copy } from "./instanceDetailCopy.ts";
import type { ReadyInstanceDetailProps } from "./instanceDetailTypes.ts";

const isLendingPaused = (lending: Lending): boolean => {
  if (lending.kind === "none") {
    return false;
  }
  return lending.status === "paused";
};

const StopImpact = ({
  endpoints,
}: {
  readonly endpoints: ReadyInstanceDetailProps["endpoints"];
}): ReactElement | undefined => {
  if (endpoints.length === 0) {
    return undefined;
  }
  const publicNames = endpoints.map((endpoint) => endpoint.publicName).join("、");
  return (
    <Notice
      title={`VM を停止すると、関連する Web 公開も利用できなくなります（${publicNames}）。`}
      tone="warn"
    />
  );
};

const InstanceState = ({
  instance,
  now,
}: {
  readonly instance: ComputeInstance;
  readonly now: Date;
}): ReactElement => {
  let observedAt: ReactElement;
  if (instance.observedAt === null) {
    observedAt = <Text>{copy.lastObservedUnknown}</Text>;
  } else {
    observedAt = (
      <Text>
        {`${copy.lastObserved} `}
        <DateTime now={now} value={new globalThis.Date(instance.observedAt)} />
      </Text>
    );
  }
  return (
    <Section title={copy.state}>
      <Card>
        <Stack>
          <Row align="between">
            <Text>{copy.lifecycle}</Text>
            <StatusPill
              label={instanceLifecycleLabel(instance.lifecycle)}
              tone={instanceLifecycleTone(instance.lifecycle)}
            />
          </Row>
          <Row align="between">
            <Text>{copy.power}</Text>
            <StatusPill
              label={instancePowerLabel(instance.observedState)}
              tone={instancePowerTone(instance.observedState)}
            />
          </Row>
          {observedAt}
          <Text>{`VM の名前: ${instance.name}`}</Text>
        </Stack>
      </Card>
    </Section>
  );
};

const PowerAction = ({
  instance,
  busy,
  isPaused,
  endpoints,
  onStart,
  onStop,
}: {
  readonly instance: ComputeInstance;
  readonly busy: boolean;
  readonly isPaused: boolean;
  readonly endpoints: ReadyInstanceDetailProps["endpoints"];
  readonly onStart: () => void;
  readonly onStop: () => void;
}): ReactElement => {
  if (instance.lifecycle !== "ready") {
    return <Text>{copy.stopHelp}</Text>;
  }
  if (instance.observedState === "running") {
    return (
      <>
        <StopImpact endpoints={endpoints} />
        <Button busy={busy} disabled={isPaused} onClick={onStop} variant="secondary">
          {copy.stop}
        </Button>
      </>
    );
  }
  if (instance.observedState === "stopped") {
    return (
      <Button busy={busy} disabled={isPaused} onClick={onStart} variant="secondary">
        {copy.start}
      </Button>
    );
  }
  return <Notice title="状態を確認できないため、起動・停止できません。" tone="warn" />;
};

const DeleteAction = (props: ReadyInstanceDetailProps): ReactElement => {
  let confirmation: ReactElement | undefined;
  if (props.confirmingDelete) {
    confirmation = (
      <ConfirmPanel
        busy={props.busy}
        confirmLabel={copy.deleteConfirm}
        facts={[
          {
            detail: `${props.instance.name}${copy.deleteData}`,
            lost: true,
            term: copy.deleteWhat,
          },
          { detail: copy.deleteKept, term: "残るもの" },
        ]}
        onCancel={props.onCancelDelete}
        onConfirm={props.onConfirmDelete}
        title={`${props.instance.name}${copy.deletePrompt}`}
      />
    );
  }
  return (
    <>
      <Button onClick={props.onDelete} variant="danger-text">
        {copy.delete}
      </Button>
      {confirmation}
    </>
  );
};

const ReadyDeleteAction = (props: ReadyInstanceDetailProps): ReactElement | undefined => {
  if (props.instance.lifecycle !== "ready") {
    return undefined;
  }
  return <DeleteAction {...props} />;
};

const ActionFeedback = (props: ReadyInstanceDetailProps): ReactElement => {
  let errorNotice: ReactElement | undefined;
  if (props.actionError !== undefined) {
    errorNotice = <Notice title={props.actionError} tone="error" />;
  }
  let pausedNotice: ReactElement | undefined;
  if (isLendingPaused(props.lending)) {
    pausedNotice = <Notice title={copy.paused} tone="warn" />;
  }
  let undoNotice: ReactElement | undefined;
  if (props.stopped) {
    undoNotice = <Notice tone="success" title={copy.stopped} undo={{ onUndo: props.onUndoStop }} />;
  }
  return (
    <>
      {errorNotice}
      {undoNotice}
      {pausedNotice}
    </>
  );
};

export const InstanceDetailActions = (props: ReadyInstanceDetailProps): ReactElement => (
  <Stack gap="large">
    <ActionFeedback {...props} />
    <InstanceState instance={props.instance} now={props.now} />
    <ConnectionSection {...props} />
    <KeyLookupSection
      instance={props.instance}
      keyLookupBusy={props.keyLookupBusy}
      onToggleKeyLookup={props.onToggleKeyLookup}
    />
    <EndpointSection endpoints={props.endpoints} />
    <Section title={copy.title}>
      <Card>
        <Stack>
          <PowerAction
            busy={props.busy}
            endpoints={props.endpoints}
            instance={props.instance}
            isPaused={isLendingPaused(props.lending)}
            onStart={props.onStart}
            onStop={props.onStop}
          />
          <ReadyDeleteAction {...props} />
        </Stack>
      </Card>
    </Section>
  </Stack>
);
