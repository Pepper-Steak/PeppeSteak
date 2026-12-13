import type { ReactElement } from "react";
import type { InstanceConnection } from "../../../api/compute.ts";
import { Button, ButtonLink } from "../../../components/ui/Button/Button.tsx";
import { Card, CardRow, Section } from "../../../components/ui/Card/Card.tsx";
import { CodeBlock } from "../../../components/ui/CodeBlock/CodeBlock.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Row, Stack } from "../../../components/ui/Stack/Stack.tsx";
import { StatusPill } from "../../../components/ui/StatusPill/StatusPill.tsx";
import { Switch } from "../../../components/ui/Switch/Switch.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import type { PublicationEndpoint } from "../../publication/public.ts";
import { instanceDetailCopy as copy } from "./instanceDetailCopy.ts";
import type { ReadyInstanceDetailProps } from "./instanceDetailTypes.ts";

interface ConnectionProps {
  readonly connection: InstanceConnection | undefined;
  readonly connectionError: boolean;
  readonly onRetry: () => void;
}

const fingerprint = (value: string | null): string => {
  if (value === null) {
    return copy.unknown;
  }
  return value;
};

const ReadyConnection = ({
  connection,
}: {
  readonly connection: InstanceConnection;
}): ReactElement => {
  const config = [
    `Host ${connection.instanceAddress}`,
    `  HostName ${connection.instanceAddress}`,
    `  User ${connection.instanceUser}`,
    `  ProxyJump ${connection.bastionUser}@${connection.bastionHost}:${String(connection.bastionPort)}`,
    `  HostKeyAlias ${connection.instanceAddress}`,
  ].join("\n");
  return (
    <Stack>
      <Row align="between">
        <Text>{copy.connection}</Text>
        <StatusPill label={copy.connectionReady} tone="ok" />
      </Row>
      <Text>{`踏み台: ${connection.bastionHost}:${String(connection.bastionPort)}（${connection.bastionUser}）`}</Text>
      <Text>{`VM: ${connection.instanceAddress}（${connection.instanceUser}）`}</Text>
      <Text>{`踏み台の fingerprint: ${connection.bastionHostKeyFingerprint}`}</Text>
      <Text>{`VM の fingerprint: ${fingerprint(connection.instanceHostKeyFingerprint)}`}</Text>
      <Section title="SSH 設定例">
        <Card>
          <CodeBlock value={config} />
        </Card>
      </Section>
    </Stack>
  );
};

const ConnectionDetails = ({
  connection,
  connectionError,
  onRetry,
}: ConnectionProps): ReactElement => {
  if (connectionError) {
    return (
      <Notice
        actions={
          <Button onClick={onRetry} variant="on-tint">
            {copy.retry}
          </Button>
        }
        title={copy.connectionFailed}
        tone="error"
      />
    );
  }
  if (connection === undefined || connection.status === "preparing") {
    return <Notice title={copy.connectionPreparing} tone="note" />;
  }
  if (connection.status === "host_key_unknown") {
    return <Notice title={copy.hostKeyWarning} tone="warn" />;
  }
  return <ReadyConnection connection={connection} />;
};

const ConnectionSection = (props: ReadyInstanceDetailProps): ReactElement => (
  <Section title={copy.connection}>
    <Card>
      <ConnectionDetails
        connection={props.connection}
        connectionError={props.connectionError}
        onRetry={props.onRetryConnection}
      />
    </Card>
  </Section>
);

const KeyLookupSection = ({
  instance,
  keyLookupBusy,
  onToggleKeyLookup,
}: Pick<
  ReadyInstanceDetailProps,
  "instance" | "keyLookupBusy" | "onToggleKeyLookup"
>): ReactElement => (
  <Section title="接続の鍵">
    <Card>
      <Stack>
        <Text>{copy.keyLookupHelp}</Text>
        <Switch
          checked={instance.keyLookupEnabled}
          disabled={keyLookupBusy}
          label={copy.keyLookup}
          onChange={onToggleKeyLookup}
        />
      </Stack>
    </Card>
  </Section>
);

type EndpointStatus = "available" | "failed" | "pending";

const endpointStatus = (endpoint: PublicationEndpoint): EndpointStatus => {
  if (endpoint.dns === "ready" && endpoint.route === "ready" && endpoint.tls === "ready") {
    return "available";
  }
  if (endpoint.dns === "failed" || endpoint.route === "failed" || endpoint.tls === "failed") {
    return "failed";
  }
  return "pending";
};

const endpointLabel = (status: EndpointStatus): "利用可能" | "失敗" | "準備中" => {
  if (status === "available") {
    return copy.webReady;
  }
  if (status === "failed") {
    return copy.webFailed;
  }
  return copy.preparing;
};

const endpointTone = (status: EndpointStatus): "ok" | "error" | "running" => {
  if (status === "available") {
    return "ok";
  }
  if (status === "failed") {
    return "error";
  }
  return "running";
};

const EndpointRow = ({ endpoint }: { readonly endpoint: PublicationEndpoint }): ReactElement => {
  const status = endpointStatus(endpoint);
  return (
    <CardRow>
      <Row align="between">
        <Text>{`${endpoint.publicName}:${String(endpoint.port)}`}</Text>
        <StatusPill label={endpointLabel(status)} tone={endpointTone(status)} />
      </Row>
    </CardRow>
  );
};

const EndpointSection = ({
  endpoints,
}: Pick<ReadyInstanceDetailProps, "endpoints">): ReactElement => {
  let content: ReactElement;
  if (endpoints.length === 0) {
    content = (
      <Card>
        <Text>{copy.emptyEndpoints}</Text>
        <ButtonLink to="/borrower/publications">{copy.endpoint}</ButtonLink>
      </Card>
    );
  } else {
    content = (
      <Card variant="list">
        {endpoints.map((endpoint: PublicationEndpoint) => (
          <EndpointRow endpoint={endpoint} key={endpoint.id} />
        ))}
      </Card>
    );
  }
  return <Section title={copy.endpoint}>{content}</Section>;
};

export { ConnectionSection, EndpointSection, KeyLookupSection };
