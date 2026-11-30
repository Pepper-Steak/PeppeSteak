import { type ReactElement, type RefObject, useEffect, useId, useRef, useState } from "react";
import { Button } from "../Button/Button.tsx";
import { Field } from "../Field/Field.tsx";
import { TextInput } from "../Field/TextInput.tsx";
import "./ConfirmPanel.css";

const cancelLabel = "やめる";
const headingTag = { 2: "h2", 3: "h3", 4: "h4" } as const;
const imeKeyCode = 229;

/** 名前の欄に入っている文字。確認する名前が変わったら、前の入力は使わない。 */
const typedFor = (typedName: TypedName, requireName: string | undefined): string => {
  if (typedName.target !== requireName) {
    return "";
  }
  return typedName.text;
};

interface TypedName {
  /** どの名前に対して入力したか。名前が変わったら入力をなかったことにする。 */
  readonly target: string | undefined;
  readonly text: string;
}

const useTypedName = (requireName: string | undefined): [string, (text: string) => void] => {
  const [typedName, setTypedName] = useState<TypedName>({ target: requireName, text: "" });
  const type = (text: string): void => setTypedName({ target: requireName, text });
  return [typedFor(typedName, requireName), type];
};

/** 開いたときにパネルへフォーカスを移す。パネルの中にフォーカスがあるときだけ、Esc でやめる。 */
const usePanelFocus = (panel: RefObject<HTMLElement | null>, cancel: () => void): void => {
  useEffect(() => {
    const previousFocus = document.activeElement;
    panel.current?.focus();
    return (): void => {
      if (previousFocus instanceof HTMLElement && previousFocus.isConnected) {
        previousFocus.focus();
      }
    };
  }, [panel]);
  useEffect(() => {
    const handleKey = (event: KeyboardEvent): void => {
      // Safari では変換を終えるキーで isComposing が先に false になることがある。
      if (event.isComposing || event.keyCode === imeKeyCode) {
        return;
      }
      if (event.key === "Escape" && panel.current?.contains(document.activeElement) === true) {
        cancel();
      }
    };
    document.addEventListener("keydown", handleKey);
    return (): void => document.removeEventListener("keydown", handleKey);
  }, [panel, cancel]);
};

export interface ConfirmFact {
  /** 同じパネルの中で重ならない言葉にする（行の key に使う）。 */
  readonly term: string;
  readonly detail: string;
  /** 失われるもの。赤で出す。 */
  readonly lost?: boolean | undefined;
}

export interface ConfirmPanelProps {
  /** 例: 「web-01」を削除しますか */
  readonly title: string;
  /** 何が消え、何が残るか。 */
  readonly facts: readonly ConfirmFact[];
  readonly confirmLabel: string;
  readonly onConfirm: () => void;
  /** 「やめる」と Esc。結果待ちのあいだは呼ばない。 */
  readonly onCancel: () => void;
  readonly busy?: boolean | undefined;
  /** 段階 3: この名前を入力するまで確定できない。段階 2 では付けない。 */
  readonly requireName?: string | undefined;
  /** 置く場所の見出しより1つ下にする。ふつうはセクションの中なので 3。 */
  readonly headingLevel?: 2 | 3 | 4 | undefined;
}

/**
 * 取り消せない操作の確認。押した場所のすぐ下に開く（ダイアログにしない）。
 * 開いたときにパネルへフォーカスを移し、題名と中身を読み上げさせる。
 */
export const ConfirmPanel = ({
  title,
  facts,
  confirmLabel,
  onConfirm,
  onCancel,
  busy = false,
  requireName,
  headingLevel = 3,
}: ConfirmPanelProps): ReactElement => {
  const titleId = useId();
  const panel = useRef<HTMLElement>(null);
  const [typed, handleType] = useTypedName(requireName);
  const isLocked = requireName !== undefined && typed.trim() !== requireName;
  const Heading = headingTag[headingLevel];
  const cancel = (): void => {
    if (!busy) {
      onCancel();
    }
  };
  usePanelFocus(panel, cancel);
  return (
    <section aria-labelledby={titleId} className="ps-confirm" ref={panel} tabIndex={-1}>
      <Heading className="ps-confirm__title" id={titleId}>
        {title}
      </Heading>
      <dl className="ps-confirm__facts">
        {facts.flatMap((fact) => [
          <dt data-lost={fact.lost ?? false} key={`${fact.term}-term`}>
            {fact.term}
          </dt>,
          <dd key={`${fact.term}-detail`}>{fact.detail}</dd>,
        ])}
      </dl>
      {requireName !== undefined && (
        <Field hint={`確定するには「${requireName}」と入力してください。`} label="名前の確認">
          <TextInput mono={true} onChange={handleType} value={typed} />
        </Field>
      )}
      <div className="ps-confirm__actions">
        <Button busy={busy} disabled={isLocked} onClick={onConfirm} variant="danger">
          {confirmLabel}
        </Button>
        <Button onClick={cancel} variant="text">
          {cancelLabel}
        </Button>
      </div>
    </section>
  );
};
