import { useState } from "react";
import type { MemberManagement, MemberRow } from "./organizationTypes.ts";
import { useRemoveMember, useSetAdmin } from "./useOrganizationQueries.ts";

const firstError = (...errors: readonly (Error | null)[]): string | undefined =>
  errors.find((error) => error !== null)?.message;

const pendingUserId = (isPending: boolean, userId: string | undefined): string | undefined => {
  if (isPending) {
    return userId;
  }
  return undefined;
};

/** 組織の管理者の指名・解除と、メンバーを外す確認。組織の管理者と貸し手が使う。 */
const useMemberManagement = (organizationId: string): MemberManagement => {
  const setAdmin = useSetAdmin(organizationId);
  const remove = useRemoveMember(organizationId);
  const [confirming, setConfirming] = useState<MemberRow | undefined>(undefined);
  const onToggleAdmin = (row: MemberRow): void => {
    remove.reset();
    setAdmin.mutate({ isAdmin: row.admin === "appoint", userId: row.member.userId });
  };
  const onRemove = (row: MemberRow): void => {
    setAdmin.reset();
    remove.reset();
    setConfirming(row);
  };
  const onConfirmRemove = (): void => {
    if (confirming !== undefined) {
      remove.mutate(confirming.member.userId, { onSuccess: () => setConfirming(undefined) });
    }
  };
  const onCancelRemove = (): void => setConfirming(undefined);
  return {
    actions: {
      busyUserId: pendingUserId(setAdmin.isPending, setAdmin.variables?.userId),
      onRemove,
      onToggleAdmin,
    },
    confirming,
    error: firstError(setAdmin.error, remove.error),
    onCancelRemove,
    onConfirmRemove,
    removing: remove.isPending,
  };
};

export { useMemberManagement };
