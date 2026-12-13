import type { ChangeEvent, ReactElement, Ref } from "react";
import { useFieldControl } from "./fieldControl.ts";
import "./Field.css";

export interface SelectOption {
  readonly value: string;
  readonly label: string;
}

export interface SelectProps {
  readonly value: string;
  readonly options: readonly SelectOption[];
  readonly onChange: (value: string) => void;
  readonly onBlur?: (() => void) | undefined;
  readonly ref?: Ref<HTMLSelectElement> | undefined;
  readonly name?: string | undefined;
  /** 必須であることを読み上げに伝える。ブラウザの検証の吹き出しは使わず、Field の error で出す。 */
  readonly required?: boolean | undefined;
  readonly disabled?: boolean | undefined;
}

export const Select = ({
  value,
  options,
  onChange,
  onBlur,
  ref,
  name,
  required = false,
  disabled = false,
}: SelectProps): ReactElement => {
  const control = useFieldControl();
  const handleChange = (event: ChangeEvent<HTMLSelectElement>): void =>
    onChange(event.target.value);
  return (
    <select
      aria-describedby={control.describedBy}
      aria-invalid={control.invalid}
      aria-required={required}
      className="ps-input"
      // biome-ignore lint/nursery/noDisabledAttribute: 無効時はブラウザ標準の操作・送信の制御を使う。
      disabled={disabled}
      id={control.id}
      name={name}
      onBlur={onBlur}
      onChange={handleChange}
      ref={ref}
      value={value}
    >
      {options.map((option) => (
        <option key={option.value} value={option.value}>
          {option.label}
        </option>
      ))}
    </select>
  );
};
