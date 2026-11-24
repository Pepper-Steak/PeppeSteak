import { type ReactElement, type ReactNode, useId } from "react";
import { type FieldControl, FieldControlContext } from "./fieldControl.ts";
import "./Field.css";

const describedBy = (ids: readonly (string | undefined)[]): string | undefined => {
  const present = ids.filter((id) => id !== undefined);
  if (present.length === 0) {
    return undefined;
  }
  return present.join(" ");
};

const idIf = (id: string, value: string | undefined): string | undefined => {
  if (value === undefined) {
    return undefined;
  }
  return id;
};

interface FieldBaseProps {
  readonly label: string;
  /** 何を入れるか、どこで手に入るかを1文で。 */
  readonly hint?: string | undefined;
  /** TextInput・Textarea・Select のどれか1つ。 */
  readonly children: ReactNode;
}

/** エラーと良い知らせは同時に出さない。 */
type FieldResult =
  | {
      /** 何が違うかと、どう直すかを1文で。欄から離れたときか送信したときに出す。 */
      readonly error?: string | undefined;
      readonly ok?: undefined;
    }
  | {
      readonly error?: undefined;
      /** 入力を確かめられたとき（例: 鍵の形式を確認しました）。入力中に出してよい。 */
      readonly ok?: string | undefined;
    };

export type FieldProps = FieldBaseProps & FieldResult;

/** ラベル・説明・エラーを、中の入力欄につなぐ。エラーは出たときに読み上げる。 */
export const Field = ({ label, hint, error, ok, children }: FieldProps): ReactElement => {
  const id = useId();
  const hintId = idIf(`${id}-hint`, hint);
  const errorId = idIf(`${id}-error`, error);
  const okId = idIf(`${id}-ok`, ok);
  const control: FieldControl = {
    describedBy: describedBy([hintId, errorId, okId]),
    id,
    invalid: error !== undefined,
  };
  return (
    <div className="ps-field">
      <label className="ps-field__label" htmlFor={id}>
        {label}
      </label>
      {hint !== undefined && (
        <p className="ps-field__message" data-tone="hint" id={hintId}>
          {hint}
        </p>
      )}
      <FieldControlContext value={control}>{children}</FieldControlContext>
      {error !== undefined && (
        <p className="ps-field__message" data-tone="error" id={errorId} role="alert">
          {error}
        </p>
      )}
      {ok !== undefined && (
        <p className="ps-field__message" data-tone="ok" id={okId} role="status">
          {ok}
        </p>
      )}
    </div>
  );
};
