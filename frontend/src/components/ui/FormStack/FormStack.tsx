import type { ReactElement, ReactNode, SubmitEvent } from "react";
import "./FormStack.css";

interface FormStackProps {
  readonly children: ReactNode;
  readonly noValidate?: boolean;
  readonly onSubmit: (event: SubmitEvent<HTMLFormElement>) => void;
}

/** 入力欄を縦に並べ、単独の送信ボタンを行の先頭に置く。 */
export const FormStack = ({ children, noValidate, onSubmit }: FormStackProps): ReactElement => (
  <form className="ps-form-stack" noValidate={noValidate} onSubmit={onSubmit}>
    {children}
  </form>
);
