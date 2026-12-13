import { useState } from "react";
import { vi } from "vitest";
import { PublicationsFormContainer } from "./PublicationsFormContainer.tsx";
import type { Props, PublicationField, PublicationFields } from "./publicationProps.ts";

const Fixture = ({
  onRegister,
  host = "stg.example.test:8443",
}: {
  readonly onRegister: () => void;
  readonly host?: string;
}): React.JSX.Element => {
  const [fields, setFields] = useState({ instanceId: "vm-test", port: "8080", publicName: "" });
  const onChange: Props["onChange"] = (field: PublicationField, value: string): void => {
    setFields((current: PublicationFields) => ({ ...current, [field]: value }));
  };
  return (
    <PublicationsFormContainer
      publicationHost={host || undefined}
      busy={false}
      errors={{}}
      fields={fields}
      heldNames={[{ name: "held-test" }]}
      lending="active"
      list={{
        rows: [
          {
            id: "one",
            name: "test-publication",
            onRemove: vi.fn(),
            status: "ready",
            target: "VM",
          },
          {
            id: "two",
            name: "pending-publication",
            onRemove: vi.fn(),
            status: "pending",
            target: "VM",
          },
          { id: "three", name: "invalid name", onRemove: vi.fn(), status: "ready", target: "VM" },
        ],
        status: "ready",
      }}
      notice={undefined}
      onChange={onChange}
      onRegister={onRegister}
      onRetry={vi.fn()}
      ownerLabel={undefined}
      progress={undefined}
      reservedNames={new Set(["reserved-name"])}
      vmOptions={[{ label: "VM テスト", value: "vm-test" }]}
    />
  );
};

export { Fixture };
