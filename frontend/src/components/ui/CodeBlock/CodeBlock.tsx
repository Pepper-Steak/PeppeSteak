import type { ReactElement } from "react";
import "./CodeBlock.css";

export interface CodeBlockProps {
  readonly value: string;
}

export const CodeBlock = ({ value }: CodeBlockProps): ReactElement => (
  <pre className="ps-code-block">
    <code>{value}</code>
  </pre>
);
