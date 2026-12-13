import { type ReactElement, useId } from "react";
import "./ChoiceGroup.css";

const ChoiceCard = ({
  choice,
  name,
  selected,
  onChange,
}: {
  readonly choice: Choice;
  readonly name: string;
  readonly selected: boolean;
  readonly onChange: (value: string) => void;
}): ReactElement => {
  const id = useId();
  const titleId = `${id}-title`;
  const bodyId = `${id}-body`;
  const handleChange = (): void => onChange(choice.value);
  return (
    <label className="ps-choice">
      <input
        aria-describedby={bodyId}
        aria-labelledby={titleId}
        checked={selected}
        className="ps-choice__input"
        name={name}
        onChange={handleChange}
        type="radio"
        value={choice.value}
      />
      <span className="ps-choice__title" id={titleId}>
        {choice.title}
        {choice.badge !== undefined && <span className="ps-badge">{choice.badge}</span>}
      </span>
      <span className="ps-choice__body" id={bodyId}>
        {choice.body}
      </span>
    </label>
  );
};

export interface Choice {
  readonly value: string;
  readonly title: string;
  /** 何に向いているかを1文で。CPU やメモリの数字ではなく用途で書く。 */
  readonly body: string;
  /** 「おすすめ」など、ひとこと。 */
  readonly badge?: string | undefined;
}

export interface ChoiceGroupProps {
  readonly legend: string;
  readonly disabled?: boolean | undefined;
  readonly choices: readonly Choice[];
  readonly value: string;
  readonly onChange: (value: string) => void;
}

/** 用途から選ぶ、カードの選択肢。中身はラジオボタンで、1つだけ選べ、矢印キーで移れる。 */
export const ChoiceGroup = ({
  legend,
  disabled = false,
  choices,
  value,
  onChange,
}: ChoiceGroupProps): ReactElement => {
  const nameId = useId();
  return (
    <fieldset
      className="ps-choices"
      // biome-ignore lint/nursery/noDisabledAttribute: 処理中は選択肢の変更をまとめて止める。
      disabled={disabled}
    >
      <legend className="ps-choices__legend">{legend}</legend>
      {choices.map((choice) => (
        <ChoiceCard
          choice={choice}
          key={choice.value}
          name={nameId}
          onChange={onChange}
          selected={choice.value === value}
        />
      ))}
    </fieldset>
  );
};
