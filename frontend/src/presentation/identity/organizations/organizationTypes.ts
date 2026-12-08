import type {
  GoogleAccountMode as AccountMode,
  ApplicationDraft,
  ApplicationField,
  MemberRemoval as Removal,
} from "../../../application/identity/organizationRules.ts";
import type {
  GitHubUser,
  OrganizationMember,
  Organization as OrganizationValue,
} from "../../../application/identity/organizations.ts";

/** プレゼンテーショナル部品が使う組織の値。application の DTO と同じ形。 */
type Organization = OrganizationValue;
type MemberRemoval = Removal;
type GoogleAccountMode = AccountMode;

type AdminAction = "appoint" | "dismiss" | "none";

interface MemberRow {
  readonly member: OrganizationMember;
  readonly self: boolean;
  readonly admin: AdminAction;
  readonly removal: MemberRemoval;
}

interface MemberActions {
  readonly busyUserId: string | undefined;
  readonly onToggleAdmin: (row: MemberRow) => void;
  readonly onRemove: (row: MemberRow) => void;
}

interface MemberTableProps {
  readonly caption: string;
  readonly rows: readonly MemberRow[];
  /** 操作の列を出さないときは undefined（組織の管理者でないメンバー）。 */
  readonly actions: MemberActions | undefined;
}

interface RemovalConfirmProps {
  readonly row: MemberRow;
  readonly organizationName: string;
  readonly busy: boolean;
  readonly onConfirm: () => void;
  readonly onCancel: () => void;
}

type MemberListState =
  | { readonly status: "loading" }
  | { readonly status: "error"; readonly message: string; readonly onRetry: () => void }
  | { readonly status: "ready"; readonly rows: readonly MemberRow[] };

/** メンバーを外す確認と、メンバーの操作の失敗。 */
interface MemberManagement {
  readonly actions: MemberActions;
  readonly confirming: MemberRow | undefined;
  readonly removing: boolean;
  readonly error: string | undefined;
  readonly onConfirmRemove: () => void;
  readonly onCancelRemove: () => void;
}

/** `draft: none / leaving / restored`（screens.md の「組織」）。 */
type DraftNotice =
  | { readonly draft: "none" }
  | {
      readonly draft: "leaving";
      readonly onStay: () => void;
      readonly onLeave: () => void;
      readonly onDiscard: () => void;
    }
  | { readonly draft: "restored"; readonly savedAt: Date; readonly onClear: () => void };

interface ApplicationFormProps {
  readonly values: ApplicationDraft;
  readonly errors: Partial<Record<ApplicationField, string>>;
  readonly submitting: boolean;
  readonly submitError: string | undefined;
  readonly draft: DraftNotice;
  readonly onChange: (values: ApplicationDraft) => void;
  readonly onSubmit: () => void;
}

interface IssuedLink {
  readonly displayName: string;
  readonly url: string;
  readonly expiresAt: Date;
}

interface InviteTool {
  readonly displayName: string;
  readonly issuing: boolean;
  readonly error: string | undefined;
  readonly issued: IssuedLink | undefined;
  readonly onDisplayNameChange: (value: string) => void;
  readonly onIssue: () => void;
}

interface GitHubTool {
  readonly username: string;
  readonly looking: boolean;
  readonly adding: boolean;
  readonly error: string | undefined;
  readonly found: GitHubUser | undefined;
  readonly added: string | undefined;
  readonly onUsernameChange: (value: string) => void;
  readonly onLookup: () => void;
  readonly onAdd: () => void;
}

interface WithdrawalState {
  readonly confirming: boolean;
  readonly busy: boolean;
  readonly error: string | undefined;
  readonly onWithdraw: () => void;
  readonly onConfirm: () => void;
  readonly onCancel: () => void;
}

/** 画面の状態。`org: active / none / pending`、`role: admin / member`（screens.md の「組織」）。 */
type OrganizationView =
  | { readonly org: "loading" }
  | { readonly org: "error"; readonly message: string; readonly onRetry: () => void }
  | {
      readonly org: "none";
      readonly canApply: boolean;
      readonly hasOrganizations: boolean;
      readonly form: ApplicationFormProps;
    }
  | {
      readonly org: "pending";
      readonly organization: Organization;
      readonly withdrawal: WithdrawalState;
    }
  | {
      readonly org: "active";
      readonly role: "admin";
      readonly organization: Organization;
      readonly members: MemberListState;
      readonly management: MemberManagement;
      readonly invite: InviteTool;
      readonly github: GitHubTool;
    }
  | {
      readonly org: "active";
      readonly role: "member";
      readonly organization: Organization;
      readonly members: MemberListState;
    };

interface OrganizationPresentationalProps {
  readonly ownerLabel: string | undefined;
  readonly now: Date;
  readonly view: OrganizationView;
}

export type {
  AdminAction,
  ApplicationFormProps,
  DraftNotice,
  GitHubTool,
  GoogleAccountMode,
  InviteTool,
  IssuedLink,
  MemberActions,
  MemberListState,
  MemberManagement,
  MemberRemoval,
  MemberRow,
  MemberTableProps,
  Organization,
  OrganizationPresentationalProps,
  OrganizationView,
  RemovalConfirmProps,
  WithdrawalState,
};
