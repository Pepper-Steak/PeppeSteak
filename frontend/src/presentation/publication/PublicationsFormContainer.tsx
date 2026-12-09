import { type ReactElement, useState } from "react";
import { checkPublicName } from "../../application/publication/publications.ts";
import { PublicationsPresentational } from "./PublicationsPresentational.tsx";
import type {
  Props,
  PublicationField,
  PublicationFieldErrors,
  PublicationList,
  PublicationRow,
} from "./publicationProps.ts";
import { formErrors, publicNameError } from "./publicationViewState.ts";

interface ContainerProps extends Props {
  readonly reservedNames?: ReadonlySet<string> | undefined;
}

const domain = "iaas.tukushityann.net";

const withPublicUrl = (row: PublicationRow, copy: (url: string) => void): PublicationRow => {
  if (row.status !== "ready" || checkPublicName(row.name) !== undefined) {
    return { ...row, onCopyUrl: undefined, url: undefined };
  }
  const url = `https://${row.name}.${domain}`;
  return { ...row, onCopyUrl: (): void => copy(url), url };
};

const withPublicUrls = (list: PublicationList, copy: (url: string) => void): PublicationList => {
  if (list.status !== "ready") {
    return list;
  }
  return { ...list, rows: list.rows.map((row) => withPublicUrl(row, copy)) };
};

const visibleErrors = (
  { fields, errors, reservedNames }: ContainerProps,
  hasSubmitted: boolean,
  hasCheckedName: boolean,
): PublicationFieldErrors => {
  if (hasSubmitted) {
    return { ...errors, ...formErrors(fields, reservedNames) };
  }
  if (hasCheckedName) {
    return {
      ...errors,
      publicName: publicNameError(fields.publicName, reservedNames) ?? errors.publicName,
    };
  }
  return errors;
};

const useCopyNotice = (): {
  readonly copy: (url: string) => void;
  readonly copyNotice: Props["notice"];
  readonly resetCopy: () => void;
} => {
  const [copyNotice, setCopyNotice] = useState<Props["notice"]>();
  const resetCopy = (): void => setCopyNotice(undefined);
  const copy = (url: string): void => {
    const write = async (): Promise<void> => {
      try {
        await navigator.clipboard.writeText(url);
        setCopyNotice({ kind: "success", title: "URL をコピーしました。" });
      } catch {
        setCopyNotice({
          kind: "error",
          title: "コピーできませんでした。リンクから URL をコピーしてください。",
        });
      }
    };
    write().catch(() => undefined);
  };

  return { copy, copyNotice, resetCopy };
};

const PublicationsFormContainer = (props: ContainerProps): ReactElement => {
  const { fields, reservedNames, onChange, onRegister } = props;
  const [hasCheckedName, setNameChecked] = useState<boolean>(false);
  const [hasSubmitted, setSubmitted] = useState<boolean>(false);
  const { copy, copyNotice, resetCopy } = useCopyNotice();
  const checkName = (): void => setNameChecked(true);
  const submit = (): void => {
    setSubmitted(true);
    if (Object.keys(formErrors(fields, reservedNames)).length === 0) {
      onRegister();
    }
  };
  const change = (field: PublicationField, value: string): void => {
    resetCopy();
    onChange(field, value);
  };
  return (
    <PublicationsPresentational
      {...props}
      errors={visibleErrors(props, hasSubmitted, hasCheckedName)}
      list={withPublicUrls(props.list, copy)}
      copyNotice={copyNotice}
      onChange={change}
      onPublicNameBlur={checkName}
      onRegister={submit}
    />
  );
};

export { PublicationsFormContainer };
