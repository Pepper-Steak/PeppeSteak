import { createContext, use } from "react";

/** 入力欄に渡す、ラベルと説明のつながり。 */
export interface FieldControl {
  readonly id: string;
  readonly describedBy: string | undefined;
  readonly invalid: boolean;
}

/** Field が中の入力欄へ渡す。入力欄の部品の外からは useFieldControl で読む。 */
export const FieldControlContext = createContext<FieldControl | undefined>(undefined);

/** 入力欄の部品が、囲んでいる Field のラベルと説明を受け取る。Field の外では使えない。 */
export const useFieldControl = (): FieldControl => {
  const control = use(FieldControlContext);
  if (control === undefined) {
    throw new Error("入力欄は Field の中に置いてください。ラベルと説明をつなぐためです。");
  }
  return control;
};
