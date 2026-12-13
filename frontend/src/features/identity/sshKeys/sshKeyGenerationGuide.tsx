import type { ReactElement } from "react";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import "./SshKeys.css";

const keygenCommand = "ssh-keygen -t ed25519";
const linuxPublicKeyCommand = "cat ~/.ssh/id_ed25519.pub";
const windowsPublicKeyCommand = "Get-Content $env:USERPROFILE\\.ssh\\id_ed25519.pub";
const keygenStep = "ターミナルで鍵を作ります（質問は Enter で進められます）。";
const displayKeyStep = "公開鍵を表示して、上の欄に貼り付けます。";
const macGuideTitle = "macOS・Linux";
const macTerminalLabel = "macOS・Linux のターミナル";
const windowsGuideTitle = "Windows PowerShell";
const windowsTerminalLabel = "PowerShell";

interface GenerationInstructionsProps {
  readonly heading: string;
  readonly terminal: string;
  readonly showPublicKey: string;
}

const privateKeyReminder = (terminal: string): string =>
  `${terminal} に作られる .pub ファイルの中身だけを登録してください。秘密鍵は手元に残します。`;

const GenerationInstructions = ({
  heading,
  terminal,
  showPublicKey,
}: GenerationInstructionsProps): ReactElement => (
  <details className="ps-ssh-keys__os-guide">
    <summary>{heading}</summary>
    <ol className="ps-ssh-keys__steps">
      <li>
        {keygenStep}
        <pre className="ps-ssh-keys__command">
          <code>{keygenCommand}</code>
        </pre>
      </li>
      <li>
        {displayKeyStep}
        <pre className="ps-ssh-keys__command">
          <code>{showPublicKey}</code>
        </pre>
      </li>
      <li>{privateKeyReminder(terminal)}</li>
    </ol>
  </details>
);

interface Props {
  readonly title: string;
  readonly description: string;
}

const SshKeyGenerationGuide = ({ title, description }: Props): ReactElement => (
  <Section description={description} title={title}>
    <Card>
      <div className="ps-ssh-keys__guide">
        <GenerationInstructions
          heading={macGuideTitle}
          showPublicKey={linuxPublicKeyCommand}
          terminal={macTerminalLabel}
        />
        <GenerationInstructions
          heading={windowsGuideTitle}
          showPublicKey={windowsPublicKeyCommand}
          terminal={windowsTerminalLabel}
        />
      </div>
    </Card>
  </Section>
);

export { SshKeyGenerationGuide };
