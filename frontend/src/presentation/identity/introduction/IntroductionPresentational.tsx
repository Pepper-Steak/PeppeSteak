import type { ReactElement } from "react";
import { ButtonLink } from "../../ui/Button/Button.tsx";
import { Card, Section } from "../../ui/Card/Card.tsx";
import { PageHeader } from "../../ui/PageHeader/PageHeader.tsx";
import { Stack } from "../../ui/Stack/Stack.tsx";
import { Text } from "../../ui/Text/Text.tsx";
import "../../app/app.css";

const logIn = "ログイン";
const lead = "自宅の計算資源を、借り手が使える形で貸し出すための管理画面です。";
const eligibility = "貸し手が登録したアカウントで利用できます。";
const borrower = "借り手は VM を作り、SSH で接続したり、Web サービスを公開したりできます。";
const lender = "貸し手は借り手ごとの資源の上限と貸出期限を管理できます。";

const IntroductionPresentational = ({ loginTo }: { readonly loginTo: string }): ReactElement => (
  <main className="ps-standalone">
    <PageHeader title="PeppeSteak の紹介" />
    <Stack>
      <Text>{lead}</Text>
      <div>
        <ButtonLink to={loginTo} variant="primary">
          {logIn}
        </ButtonLink>
      </div>
      <Text variant="muted">{eligibility}</Text>
    </Stack>
    <Section title="できること">
      <Stack>
        <Card>
          <Text>{borrower}</Text>
        </Card>
        <Card>
          <Text>{lender}</Text>
        </Card>
      </Stack>
    </Section>
  </main>
);

export { IntroductionPresentational };
