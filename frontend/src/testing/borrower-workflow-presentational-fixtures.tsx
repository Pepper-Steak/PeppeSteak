// biome-ignore-all lint/security/noSecrets: 合成の画面データと日本語のテスト名を使う。
import { render } from "@testing-library/react";
import type { ComponentProps, ReactElement } from "react";
import { MemoryRouter, Route, Routes } from "react-router";
import type { InstanceConnection } from "../application/compute/instances.ts";
import type { ConsoleLending } from "../application/lending/consoleReads.ts";
import { instanceCreationAvailability } from "../application/lending/instanceCreation.ts";
import type { Operation } from "../application/operation/operation.ts";
import type { ComputeInstance } from "../domain/compute/instance.ts";
import { ApiQueryError } from "../presentation/api/apiErrors.ts";
import { InstanceCreatePresentational } from "../presentation/compute/create/InstanceCreatePresentational.tsx";
import { InstanceDetailPresentational } from "../presentation/compute/detail/InstanceDetailPresentational.tsx";
import type { ReadyInstanceDetailProps } from "../presentation/compute/detail/instanceDetailTypes.ts";
import { InstanceListPresentational } from "../presentation/compute/instances/InstanceListPresentational.tsx";
import { BorrowerHomePresentational } from "../presentation/lending/home/BorrowerHomePresentational.tsx";
import { OperationListPresentational } from "../presentation/lending/operations/OperationListPresentational.tsx";
import { BorrowerStartPresentational } from "../presentation/lending/start/BorrowerStartPresentational.tsx";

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

export const renderRedirectScreen = (element: ReactElement): void => {
  render(
    <MemoryRouter initialEntries={["/source"]}>
      <Routes>
        <Route element={element} path="/source" />
        <Route element={<p>{errorPageLabel}</p>} path="/error" />
      </Routes>
    </MemoryRouter>,
  );
};

export const notFound = new ApiQueryError({
  code: "request.failed",
  errors: [],
  kind: "problem",
  status: 404,
});
export const errorPageLabel = "エラー画面";
export const lendingExpiryLabelPattern = /貸出の期限が/u;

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

export const apiErrorScreens: readonly { readonly name: string; readonly element: ReactElement }[] =
  [
    {
      element: (
        <BorrowerHomePresentational
          errors={[notFound]}
          message="ホームの情報を取得できませんでした。"
          onRetry={noAction}
          ownerLabel="個人（Alice）"
          state="failed"
        />
      ),
      name: "ホーム",
    },
    {
      element: (
        <BorrowerStartPresentational
          errors={[notFound]}
          message="利用開始の準備状況を取得できませんでした。"
          onRetry={noAction}
          ownerLabel="個人（Alice）"
          state="error"
        />
      ),
      name: "はじめに",
    },
    {
      element: (
        <InstanceListPresentational
          errors={[notFound]}
          message="VM の一覧を取得できませんでした。"
          onRetry={noAction}
          ownerLabel="個人（Alice）"
          state="error"
        />
      ),
      name: "VM 一覧",
    },
    {
      element: (
        <InstanceCreatePresentational
          errors={[notFound]}
          message="VM の作成情報を取得できませんでした。"
          onRetry={noAction}
          ownerLabel="個人（Alice）"
          state="error"
        />
      ),
      name: "VM 作成",
    },
    {
      element: (
        <InstanceDetailPresentational
          errors={[notFound]}
          onRetry={noAction}
          ownerLabel="個人（Alice）"
          state="error"
        />
      ),
      name: "VM 詳細",
    },
    {
      element: (
        <OperationListPresentational
          errors={[notFound]}
          message="操作履歴を取得できませんでした。"
          onRetry={noAction}
          ownerLabel="個人（Alice）"
          state="error"
        />
      ),
      name: "操作履歴",
    },
  ];

