import { useEffect, useState } from "react";
import {
  type BorrowerOwner,
  ownerKey,
  selectOwner,
} from "../../application/identity/ownerSelection.ts";
import type { CurrentUser } from "../../application/identity/session.ts";
import type { NavOwnerSwitch } from "../ui/AppShell/NavRail.tsx";
import { useApiUseCases } from "./apiUseCasesContext.ts";
import type { ConsoleScope } from "./consoleScope.ts";

const ownerCaption = ({ kind, displayName }: BorrowerOwner): string => {
  if (kind === "user") {
    return `個人（${displayName}）`;
  }
  return `${displayName}（組織）`;
};

interface OwnerSelection {
  readonly scope: ConsoleScope;
  readonly switcher: NavOwnerSwitch | undefined;
}

const useStoredKey = (
  id: string,
  candidates: readonly BorrowerOwner[],
): readonly [BorrowerOwner | undefined, (key: string) => void] => {
  const { ownerPreference } = useApiUseCases();
  const [selectedKey, setSelectedKey] = useState<string | undefined>(() =>
    ownerPreference.read(id),
  );
  const owner = selectOwner(candidates, selectedKey);
  const key = owner && ownerKey(owner);
  useEffect(() => {
    if (key !== undefined) {
      ownerPreference.save(id, key);
    }
  }, [id, key, ownerPreference]);
  // 選択中の組織が候補から消えたら、再び候補に現れても勝手に戻さない。
  if (selectedKey !== key) {
    setSelectedKey(key);
  }
  return [owner, setSelectedKey];
};

const ownerCandidates = ({ role, borrowers }: CurrentUser): readonly BorrowerOwner[] => {
  if (role === "borrower") {
    return borrowers;
  }
  return [];
};

export const useOwnerSelection = (user: CurrentUser): OwnerSelection => {
  const candidates = ownerCandidates(user);
  const [owner, setSelectedKey] = useStoredKey(user.id, candidates);
  if (owner === undefined) {
    return { scope: { owner: undefined, ownerLabel: undefined }, switcher: undefined };
  }
  const changeOwner = (key: string): void => {
    if (candidates.some((candidate) => ownerKey(candidate) === key)) {
      setSelectedKey(key);
    }
  };
  return {
    scope: { owner, ownerLabel: `持ち主: ${ownerCaption(owner)}` },
    switcher: {
      label: "表示する持ち主",
      onChange: changeOwner,
      options: candidates.map((candidate) => ({
        label: ownerCaption(candidate),
        value: ownerKey(candidate),
      })),
      value: ownerKey(owner),
    },
  };
};
