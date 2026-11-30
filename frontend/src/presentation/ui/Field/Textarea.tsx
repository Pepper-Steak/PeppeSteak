import type { ChangeEvent, ReactElement, Ref } from "react";
import { useFieldControl } from "./fieldControl.ts";
import { monoAttributes } from "./monoAttributes.ts";
import "./Field.css";

export interface TextareaProps {
  readonly value: string;
  readonly onChange: (value: string) => void;
  readonly onBlur?: (() => void) | undefined;
  readonly ref?: Ref<HTMLTextAreaElement> | undefined;
  readonly name?: string | undefined;
  readonly placeholder?: string | undefined;
  readonly rows?: number | undefined;
  /** 鍵など、1文字ずつ見分けたい値。 */
  readonly mono?: boolean | undefined;
  readonly maxLength?: number | undefined;
  /** 必須であることを読み上げに伝える。ブラウザの検証の吹き出しは使わず、Field の error で出す。 */
  readonly required?: boolean | undefined;
  readonly disabled?: boolean | undefined;
}

export const Textarea = ({
  value,
  onChange,
  onBlur,
  ref,
  name,
  placeholder,
  rows = 4,
  mono = false,
  maxLength,
  required = false,
  disabled = false,
}: TextareaProps): ReactElement => {
  const control = useFieldControl();
  const handleChange = (event: ChangeEvent<HTMLTextAreaElement>): void =>
    onChange(event.target.value);
  return (
    <textarea
      aria-describedby={control.describedBy}
      aria-invalid={control.invalid}
      aria-required={required}
      className="ps-input"
      {...monoAttributes(mono)}
      // biome-ignore lint/nursery/noDisabledAttribute: 無効時はブラウザ標準の操作・送信の制御を使う。
      disabled={disabled}
      id={control.id}
      maxLength={maxLength}
      name={name}
      onBlur={onBlur}
      onChange={handleChange}
      placeholder={placeholder}
      ref={ref}
      rows={rows}
      value={value}
    />
  );
};
