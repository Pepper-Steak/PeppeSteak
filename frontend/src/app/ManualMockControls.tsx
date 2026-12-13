import type { ReactElement } from "react";
import { useState } from "react";
import { setMockRole } from "../api/mock.ts";
import { Button } from "../components/ui/Button/Button.tsx";
import "./ManualMockControls.css";

type Role = "borrower" | "owner";

const selectedRole = (): Role => {
  if (document.cookie.split(";").some((item) => item.trim() === "peppesteak_mock_role=owner")) {
    return "owner";
  }
  return "borrower";
};

const labels = {
  mockApi: "API モック",
  borrower: "借り手",
  lender: "貸し手",
} as const;

export const ManualMockControls = (): ReactElement => {
  const [role] = useState(selectedRole);
  const switchRole = async (nextRole: Role): Promise<void> => {
    await setMockRole(nextRole);
    if (nextRole === "owner") {
      globalThis.location.assign("/console/lender");
      return;
    }
    globalThis.location.assign("/console/borrower");
  };
  const switchBorrower = (): Promise<void> => switchRole("borrower");
  const switchLender = (): Promise<void> => switchRole("owner");

  return (
    <aside aria-label="手動確認用モック" className="manual-mock-controls">
      <span className="manual-mock-controls__label">{labels.mockApi}</span>
      <Button
        aria-label="借り手画面に切り替え"
        pressed={role === "borrower"}
        size="compact"
        variant="secondary"
        onClick={switchBorrower}
      >
        {labels.borrower}
      </Button>
      <Button
        aria-label="貸し手画面に切り替え"
        pressed={role === "owner"}
        size="compact"
        variant="secondary"
        onClick={switchLender}
      >
        {labels.lender}
      </Button>
    </aside>
  );
};
