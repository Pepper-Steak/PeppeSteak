import type { ChangeEvent, ReactElement, Ref } from "react";
import { useFieldControl } from "./fieldControl.ts";
import { monoAttributes } from "./monoAttributes.ts";
import "./Field.css";

export interface TextInputProps {
  readonly value: string;
  readonly onChange: (value: string) => void;
  /** エラーは欄から離れたときに出す。その判定に使う。 */
  readonly onBlur?: (() => void) | undefined;
  /** 送信したときに、問題のある欄へフォーカスを移すために使う。 */
  readonly ref?: Ref<HTMLInputElement> | undefined;
  readonly name?: string | undefined;
  /** 「例: …」と形を書く。ラベルの代わりにしない。 */
  readonly placeholder?: string | undefined;
  readonly autoComplete?: string | undefined;
  /** 鍵・公開名・コマンドなど、1文字ずつ見分けたい値。 */
  readonly mono?: boolean | undefined;
  readonly inputMode?: "text" | "numeric" | "url" | undefined;
  readonly type?: "text" | "date" | "number" | undefined;
  readonly step?: "any" | undefined;
  readonly maxLength?: number | undefined;
  /** 必須であることを読み上げに伝える。ブラウザの検証の吹き出しは使わず、Field の error で出す。 */
  readonly required?: boolean | undefined;
  readonly disabled?: boolean | undefined;
}

export const TextInput = ({
  value,
  onChange,
  onBlur,
  ref,
  name,
  placeholder,
  autoComplete = "off",
  mono = false,
  inputMode = "text",
  maxLength,
  type = "text",
  step,
  required = false,
  disabled = false,
}: TextInputProps): ReactElement => {
  const control = useFieldControl();
  const handleChange = (event: ChangeEvent<HTMLInputElement>): void => onChange(event.target.value);
  return (
    <input
      aria-describedby={control.describedBy}
      aria-invalid={control.invalid}
      aria-required={required}
      autoComplete={autoComplete}
      className="ps-input"
      {...monoAttributes(mono)}
      disabled={disabled}
      id={control.id}
      inputMode={inputMode}
      maxLength={maxLength}
      name={name}
      onBlur={onBlur}
      onChange={handleChange}
      placeholder={placeholder}
      ref={ref}
      step={step}
      type={type}
      value={value}
    />
  );
};
