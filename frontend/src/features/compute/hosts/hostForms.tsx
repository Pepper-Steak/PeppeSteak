import { type ReactElement, type SubmitEvent, useState } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Field } from "../../../components/ui/Field/Field.tsx";
import { TextInput } from "../../../components/ui/Field/TextInput.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { hostMemoryGiB, hostMemoryMiB } from "./hostMemory.ts";
import type { HostRow, Source, Update } from "./hostTypes.ts";

const save = "貸出容量を保存";
const register = "テンプレートを追加";
const invalidCapacity =
  "CPU とストレージには 0 以上の整数を、メモリには MiB に換算できる GiB の値を入力してください。";
const invalidSource = "テンプレート名を入力し、VMID（100 以上の整数）を1つ以上入力してください。";
const minVmid = 100;
const digits = /^\d+$/u;

const numberFrom = (value: string): number => {
  if (!digits.test(value.trim())) {
    return Number.NaN;
  }
  return Number(value);
};

interface FormProps {
  readonly busy: boolean;
  readonly onUpdate: (update: Update) => void;
}

const CapacityForm = ({
  host,
  onUpdate,
  busy,
}: FormProps & { readonly host: HostRow }): ReactElement => {
  const [cpu, setCpu] = useState(String(host.capacity.cpuCores));
  const [memory, setMemory] = useState(String(hostMemoryGiB(host.capacity.memoryMiB)));
  const [storage, setStorage] = useState(String(host.capacity.storageGiB));
  const [invalid, setInvalid] = useState<boolean>(false);
  const submit = (event: SubmitEvent<HTMLFormElement>): void => {
    event.preventDefault();
    const value = {
      cpuCores: numberFrom(cpu),
      memoryMiB: hostMemoryMiB(memory),
      storageGiB: numberFrom(storage),
    };
    if (!Object.values(value).every(Number.isSafeInteger)) {
      setInvalid(true);
      return;
    }
    setInvalid(false);
    onUpdate({ id: host.id, kind: "capacity", value });
  };
  return (
    <form aria-label={`${host.name}の貸出容量`} onSubmit={submit}>
      <Stack>
        {invalid === true && <Notice title={invalidCapacity} tone="error" />}
        <Field label="CPU（コア）">
          <TextInput
            disabled={busy}
            inputMode="numeric"
            onChange={setCpu}
            required={true}
            value={cpu}
          />
        </Field>
        <Field label="メモリ（GiB）">
          <TextInput disabled={busy} onChange={setMemory} required={true} value={memory} />
        </Field>
        <Field label="ストレージ（GiB）">
          <TextInput
            disabled={busy}
            inputMode="numeric"
            onChange={setStorage}
            required={true}
            value={storage}
          />
        </Field>
        <Button busy={busy} submit={true} variant="secondary">
          {save}
        </Button>
      </Stack>
    </form>
  );
};

interface SourceInputProps {
  readonly host: HostRow;
  readonly value: string;
  readonly busy: boolean;
  readonly onChange: (hostId: string, value: string) => void;
}

const SourceInput = ({ host, value, busy, onChange }: SourceInputProps): ReactElement => {
  const change = (next: string): void => onChange(host.id, next);
  return (
    <Field label={`${host.name}の VMID`} hint="この提供ホストに登録しない場合は空欄にします。">
      <TextInput disabled={busy} inputMode="numeric" onChange={change} value={value} />
    </Field>
  );
};

const collectSources = (
  hosts: readonly HostRow[],
  vmids: ReadonlyMap<string, string>,
): Source[] => {
  const sources: Source[] = [];
  for (const host of hosts) {
    const raw = (vmids.get(host.id) ?? "").trim();
    if (raw !== "") {
      sources.push({ computeHostId: host.id, vmid: numberFrom(raw) });
    }
  }
  return sources;
};

const TemplateForm = ({
  hosts,
  onUpdate,
  busy,
}: FormProps & { readonly hosts: readonly HostRow[] }): ReactElement => {
  const [name, setName] = useState("");
  const [vmids, setVmids] = useState<ReadonlyMap<string, string>>(() => new Map());
  const [invalid, setInvalid] = useState<boolean>(false);
  const change = (hostId: string, value: string): void => {
    setVmids((existing) => new Map(existing).set(hostId, value));
  };
  const submit = (event: SubmitEvent<HTMLFormElement>): void => {
    event.preventDefault();
    const sources = collectSources(hosts, vmids);
    if (
      name.trim() === "" ||
      sources.length === 0 ||
      sources.some(({ vmid }) => !Number.isSafeInteger(vmid) || vmid < minVmid)
    ) {
      setInvalid(true);
      return;
    }
    setInvalid(false);
    onUpdate({ kind: "registration", name: name.trim(), sources });
  };
  return (
    <form aria-label={register} onSubmit={submit}>
      <Stack>
        {invalid === true && <Notice title={invalidSource} tone="error" />}
        <Field label="テンプレート名">
          <TextInput disabled={busy} onChange={setName} required={true} value={name} />
        </Field>
        {hosts.map((host) => (
          <SourceInput
            busy={busy}
            host={host}
            key={host.id}
            onChange={change}
            value={vmids.get(host.id) ?? ""}
          />
        ))}
        <Button busy={busy} submit={true}>
          {register}
        </Button>
      </Stack>
    </form>
  );
};

export { CapacityForm, TemplateForm };
