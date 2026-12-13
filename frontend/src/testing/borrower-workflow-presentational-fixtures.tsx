// biome-ignore-all lint/security/noSecrets: 合成の画面データと日本語のテスト名を使う。
import { render } from "@testing-library/react";
import type { ComponentProps, ReactElement } from "react";
import { MemoryRouter } from "react-router";
import type { InstanceCreatePresentational } from "../features/compute/create/InstanceCreatePresentational.tsx";
import type { ReadyInstanceDetailProps } from "../features/compute/detail/instanceDetailTypes.ts";
import type { ComputeInstance } from "../features/compute/instance.ts";
import type { InstanceConnection } from "../features/compute/instances.ts";
import type { ConsoleLending } from "../features/lending/consoleReads.ts";
import { instanceCreationAvailability } from "../features/lending/instanceCreationAvailability.ts";
import type { Operation } from "../features/operation/operation.ts";

export const noAction = (): void => undefined;
export const noActionAsync = (): Promise<void> => Promise.resolve();
export const now = new Date("2026-12-07T00:00:00.000Z");
export const limits = {
  cpuCores: 4,
  instanceCount: 2,
  memoryMiB: 4096,
  publicNameCount: 2,
  storageGiB: 40,
};
export const activeLending: ConsoleLending = {
  expiresAt: "2026-12-20T00:00:00.000Z",
  kind: "present",
  limits,
  status: "active",
  usage: {
    cpuCores: 1,
    instanceCount: 1,
    memoryMiB: 1024,
    publicNameCount: 0,
    storageGiB: 10,
  },
};
export const sampleInstance: ComputeInstance = {
  activeOperationId: undefined,
  borrowerId: "alice",
  createdAt: "2026-12-01T00:00:00.000Z",
  desiredState: "running",
  id: "vm-1",
  ipAddress: "192.0.2.10",
  keyLookupEnabled: true,
  lendingId: "lending-1",
  lifecycle: "ready",
  name: "web-server",
  observedAt: "2026-12-07T00:00:00.000Z",
  observedState: "running",
  sizeId: "small",
  templateId: "linux",
};
export const sampleOperation: Operation = {
  borrower: { id: "alice", kind: "user" },
  createdAt: "2026-12-07T00:00:00.000Z",
  failure: undefined,
  id: "operation-1",
  kind: "start_instance",
  lendingId: "lending-1",
  requestedBy: "alice",
  status: "pending",
  steps: [{ name: "power_on", status: "running" }],
  target: { id: "vm-1", type: "instance" },
  updatedAt: "2026-12-07T00:00:00.000Z",
};
export const template = { id: "linux", name: "Linux" };
export const size = {
  cpuCores: 2,
  id: "small",
  memoryMiB: 2048,
  name: "Small",
  storageGiB: 20,
};

export const renderScreen = (element: ReactElement): void => {
  render(<MemoryRouter>{element}</MemoryRouter>);
};

export const detailConnection = (status: InstanceConnection["status"]): InstanceConnection => ({
  bastionHost: "bastion.example.test",
  bastionHostKeyFingerprint: "SHA256:bastion",
  bastionPort: 2222,
  bastionUser: "alice",
  instanceAddress: "192.0.2.10",
  instanceHostKeyFingerprint: "SHA256:vm",
  instanceUser: "ubuntu",
  status,
});

export const detailProps = (
  overrides: Partial<ReadyInstanceDetailProps> = {},
): ReadyInstanceDetailProps => ({
  actionError: undefined,
  busy: false,
  keyLookupBusy: false,
  confirmingDelete: false,
  connection: detailConnection("ready"),
  connectionError: false,
  endpoints: [],
  instance: sampleInstance,
  lending: activeLending,
  now,
  onCancelDelete: noAction,
  onConfirmDelete: noActionAsync,
  onDelete: noAction,
  onRetryConnection: noAction,
  onStart: noActionAsync,
  onStop: noActionAsync,
  onToggleKeyLookup: noActionAsync,
  onUndoStop: noActionAsync,
  ownerLabel: "個人（Alice）",
  state: "ready",
  stopped: false,
  ...overrides,
});

export const createProps = (
  lending: ConsoleLending = activeLending,
): Extract<ComponentProps<typeof InstanceCreatePresentational>, { readonly state: "ready" }> => ({
  availability: instanceCreationAvailability(lending, size),
  busy: false,
  copyFeedback: undefined,
  error: undefined,
  lending,
  name: "web-server",
  onCopyError: noActionAsync,
  onCreate: noAction,
  onNameChange: noAction,
  onRetry: noAction,
  onSizeChange: noAction,
  onTemplateChange: noAction,
  ownerLabel: "個人（Alice）",
  sizeId: size.id,
  sizes: [size],
  state: "ready",
  templateId: template.id,
  templates: [template],
});
