import type { ReactElement } from "react";
import "./Switch.css";

const stateText = (isChecked: boolean, onText: string, offText: string): string => {
  if (isChecked) {
    return onText;
  }
  return offText;
};

export interface SwitchProps {
  readonly label: string;
  readonly checked: boolean;
  readonly onChange: (isChecked: boolean) => void;
  readonly disabled?: boolean | undefined;
  /** 色だけに頼らないよう、今の状態を言葉でも出す。 */
  readonly onText?: string | undefined;
  readonly offText?: string | undefined;
}

/** すぐに反映されるオン・オフ。保存ボタンを押してから反映するものには使わない。 */
export const Switch = ({
  label,
  checked,
  onChange,
  disabled = false,
  onText = "オン",
  offText = "オフ",
}: SwitchProps): ReactElement => {
  const handleClick = (): void => {
    if (!disabled) {
      onChange(!checked);
    }
  };
  return (
    <button
      aria-checked={checked}
      aria-disabled={disabled}
      className="ps-switch"
      onClick={handleClick}
      role="switch"
      type="button"
    >
      <span aria-hidden="true" className="ps-switch__track" />
      {label}
      <span aria-hidden="true" className="ps-switch__state">
        {stateText(checked, onText, offText)}
      </span>
    </button>
  );
};
