import { Check, Circle, CircleDot } from "lucide-react";
import type { ReactElement } from "react";
import { Icon } from "../Icon/Icon.tsx";
import "../base/base.css";
import "./Stepper.css";

const iconByState = { done: Check, later: Circle, now: CircleDot } as const;
const stateLabel = { done: "完了", later: "これから", now: "進行中" } as const;

const currentIf = (state: StepState): "step" | undefined => {
  if (state === "now") {
    return "step";
  }
  return undefined;
};

export type StepState = "done" | "now" | "later";

export interface Step {
  readonly label: string;
  readonly state: StepState;
}

export interface StepperProps {
  /** 例: 登録の進み具合 */
  readonly label: string;
  readonly steps: readonly Step[];
}

/** 時間のかかる処理の段階。色に加えて、アイコンと読み上げで状態を伝える。 */
export const Stepper = ({ label, steps }: StepperProps): ReactElement => (
  <ol aria-label={label} className="ps-steps">
    {steps.map((step) => (
      <li
        aria-current={currentIf(step.state)}
        className="ps-steps__item"
        data-state={step.state}
        key={step.label}
      >
        <Icon icon={iconByState[step.state]} size="small" />
        {step.label}
        <span className="ps-visually-hidden">{`（${stateLabel[step.state]}）`}</span>
      </li>
    ))}
  </ol>
);
