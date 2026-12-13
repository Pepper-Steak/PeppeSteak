import type { ReactElement } from "react";
import { Navigate, useNavigate, useParams } from "react-router";
import { ApiQueryError, httpStatus } from "../../../api/apiErrors.ts";
import type { LendingEndImpact } from "../../../api/lending.ts";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { ConsolePagePresentational } from "../../../shell/ConsolePagePresentational.tsx";
import { ApiErrorRedirect } from "../../../shell/errors/ApiErrorRedirect.tsx";
import { ApiReadFeedback } from "../../../shell/errors/ApiReadFeedback.tsx";
import { type ApiErrorState, apiErrorRoute } from "../../../shell/errors/apiErrorRoute.ts";
import { LendingEndPresentational } from "./LendingEndPresentational.tsx";
import { confirmationFacts } from "./lendingEndView.ts";
import { useLendingEndOperation } from "./useLendingEndOperation.ts";
import { useLendingImpact } from "./useLendingImpact.ts";

const returnTo = "/lender/borrowers";
const title = "貸出の終了";

interface Props {
  readonly lendingId: string;
  readonly onBack: () => void;
}

const ReadyImpact = ({
  lendingId,
  onBack,
  impact,
}: Props & { readonly impact: LendingEndImpact }): ReactElement => {
  const { busy, confirm, error, failure, progress } = useLendingEndOperation(lendingId);
  if (failure !== undefined && apiErrorRoute(failure, "/") !== undefined) {
    return <ApiErrorRedirect failure={failure} />;
  }
  if (progress !== undefined) {
    return <LendingEndPresentational onBack={onBack} view={progress} />;
  }
  if (impact.status === "terminating" || impact.status === "terminated") {
    return (
      <LendingEndPresentational
        onBack={onBack}
        view={{
          kind: "unavailable",
          message:
            "この貸出は終了処理中か、すでに終了しています。処理履歴で状況を確認してください。",
        }}
      />
    );
  }
  if (error instanceof ApiQueryError && apiErrorRoute(error.failure, "/") !== undefined) {
    return <ApiErrorRedirect failure={error.failure} />;
  }
  return (
    <LendingEndPresentational
      onBack={onBack}
      view={{
        busy,
        error: error?.message,
        facts: confirmationFacts(impact),
        kind: "confirm",
        name: impact.name,
        onConfirm: confirm,
      }}
    />
  );
};

const LoadImpact = ({ lendingId, onBack }: Props): ReactElement => {
  const query = useLendingImpact(lendingId);
  if (
    query.error instanceof ApiQueryError &&
    query.error.failure.kind === "problem" &&
    query.error.failure.status === httpStatus.notFound &&
    query.error.failure.code === "lending.not_found"
  ) {
    return (
      <Navigate
        replace={true}
        state={{ back: "borrowers", kind: "notfound" } satisfies ApiErrorState}
        to="/error"
      />
    );
  }
  if (query.error !== undefined) {
    return (
      <ApiReadFeedback
        error={query.error}
        onRetry={query.refetch}
        title="終了の影響範囲を取得できませんでした。"
      />
    );
  }
  if (query.data === undefined) {
    return <Notice title="終了の影響範囲を確認中" tone="note" />;
  }
  return <ReadyImpact impact={query.data} lendingId={lendingId} onBack={onBack} />;
};

const LendingEndContainer = (): ReactElement => {
  const { lendingId } = useParams();
  const navigate = useNavigate();
  const back = (): void | Promise<void> => navigate(returnTo);
  if (lendingId === undefined) {
    return <Navigate replace={true} to={returnTo} />;
  }
  return (
    <ConsolePagePresentational title={title}>
      <LoadImpact key={lendingId} lendingId={lendingId} onBack={back} />
    </ConsolePagePresentational>
  );
};

export { LendingEndContainer };
