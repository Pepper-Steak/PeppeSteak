import type {
  GitHubConversionPreview as ConversionPreview,
  GitHubInstallation as Installation,
} from "../../../application/identity/lenderOrganizations.ts";
import type { GoogleAccountMode as AccountMode } from "../../../application/identity/organizationRules.ts";
import type { Organization as OrganizationValue } from "../../../application/identity/organizations.ts";
import type { OngoingLendingStatus } from "../../../application/lending/lendingAdmin.ts";
import type {
  LendingTermsInput,
  LendingTermsField as TermsField,
} from "../../../application/lending/lendingTermsRules.ts";

/** プレゼンテーショナル部品が使う値。application の DTO と同じ形。 */
type Organization = OrganizationValue;
type GitHubConversionPreview = ConversionPreview;
type GitHubInstallation = Installation;
type GoogleAccountMode = AccountMode;
type LendingTermsField = TermsField;

type ListState<T> =
  | { readonly status: "loading" }
  | { readonly status: "error"; readonly message: string; readonly onRetry: () => void }
  | { readonly status: "ready"; readonly items: readonly T[] };

interface OrganizationRow {
  readonly organization: Organization;
  /** 終了していない貸出があるか。承認済みで貸出のない組織に「貸出を付ける」を出す。 */
  readonly lendingStatus: OngoingLendingStatus | undefined;
}

interface LendingTermsFormProps {
  readonly terms: LendingTermsInput;
  readonly errors: Partial<Record<LendingTermsField, string>>;
  readonly onChange: (terms: LendingTermsInput) => void;
}

interface GoogleSettings {
  readonly mode: GoogleAccountMode;
  readonly domain: string;
  readonly domainError: string | undefined;
  readonly canCreate: boolean;
  readonly onModeChange: (mode: GoogleAccountMode) => void;
  readonly onDomainChange: (domain: string) => void;
  readonly onCanCreateChange: (canCreate: boolean) => void;
}

interface RejectionState {
  readonly confirming: boolean;
  readonly busy: boolean;
  readonly onReject: () => void;
  readonly onConfirm: () => void;
  readonly onCancel: () => void;
}

/** 承認と貸出の作成（approve）、または承認済みの組織への貸出の付け直し（lend）。 */
type TermsPanel =
  | {
      readonly kind: "approve";
      readonly organization: Organization;
      readonly terms: LendingTermsFormProps;
      readonly google: GoogleSettings;
      readonly rejection: RejectionState;
      readonly submitting: boolean;
      readonly error: string | undefined;
      readonly onSubmit: () => void;
      readonly onClose: () => void;
    }
  | {
      readonly kind: "lend";
      readonly organization: Organization;
      readonly terms: LendingTermsFormProps;
      readonly submitting: boolean;
      readonly error: string | undefined;
      readonly onSubmit: () => void;
      readonly onClose: () => void;
    };

interface ConversionPanel {
  readonly kind: "convert";
  readonly organization: Organization;
  readonly preview: ListState<GitHubConversionPreview>;
  readonly choices: readonly GitHubInstallation[];
  readonly selectedOrgId: string;
  readonly converting: boolean;
  readonly error: string | undefined;
  readonly onSelect: (githubOrgId: string) => void;
  readonly onConfirm: () => void;
  readonly onClose: () => void;
}

interface SettingsPanel {
  readonly kind: "settings";
  readonly organization: Organization;
  readonly google: GoogleSettings;
  readonly submitting: boolean;
  readonly error: string | undefined;
  readonly onSubmit: () => void;
  readonly onClose: () => void;
}

type LenderPanel = TermsPanel | SettingsPanel | ConversionPanel | { readonly kind: "none" };

/** 結果の知らせ。貸出だけ失敗したら、承認済みで貸出のない組織として残ったことを伝える。 */
type OutcomeNotice =
  | { readonly kind: "none" }
  | { readonly kind: "lent"; readonly name: string }
  | { readonly kind: "lendingAttached"; readonly name: string }
  | { readonly kind: "rejected"; readonly name: string }
  | { readonly kind: "lendingFailed"; readonly name: string; readonly message: string }
  | { readonly kind: "created"; readonly name: string }
  | { readonly kind: "converted"; readonly name: string }
  | { readonly kind: "settingsSaved"; readonly name: string };

interface InstallationsState {
  readonly list: ListState<GitHubInstallation>;
  readonly creatingOrgId: string | undefined;
  readonly error: string | undefined;
  readonly onCreate: (githubOrgId: string) => void;
}

interface LenderOrganizationsProps {
  readonly now: Date;
  readonly applications: ListState<Organization>;
  readonly organizations: ListState<OrganizationRow>;
  readonly installations: InstallationsState;
  readonly panel: LenderPanel;
  readonly outcome: OutcomeNotice;
  readonly onReview: (organization: Organization) => void;
  readonly onLend: (organization: Organization) => void;
  readonly onConvert: (organization: Organization) => void;
  readonly onSettings: (organization: Organization) => void;
}

export type {
  ConversionPanel,
  GitHubConversionPreview,
  GitHubInstallation,
  GoogleAccountMode,
  GoogleSettings,
  InstallationsState,
  LenderOrganizationsProps,
  LenderPanel,
  LendingTermsField,
  LendingTermsFormProps,
  ListState,
  Organization,
  OrganizationRow,
  OutcomeNotice,
  RejectionState,
  SettingsPanel,
  TermsPanel,
};
