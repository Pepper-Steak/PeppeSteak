import type { ReactElement } from "react";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import { PageHeader } from "../../../components/ui/PageHeader/PageHeader.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";

interface Topic {
  readonly title: string;
  readonly paragraphs: readonly string[];
}

const undo: Topic = {
  paragraphs: [
    "元に戻せる操作では、操作のあとに表示される「元に戻す」を使います。",
    "元に戻せない操作では、確認に表示される対象と影響を読んでから実行してください。",
  ],
  title: "元に戻す操作と確認",
};

const borrowerTopics: readonly Topic[] = [
  {
    paragraphs: [
      "ホームで、選んでいる持ち主の利用量と上限、貸出の期限を確認できます。",
      "処理中の操作は操作履歴で進み具合を確認し、失敗した場合はどの段階で止まったかを確認してください。",
    ],
    title: "状態の見方",
  },
  {
    paragraphs: [
      "貸出の期限が近づくとホームに案内が出ます。延長を希望する場合は、この管理画面の外で貸し手に連絡してください。",
      "貸出が終わると VM への接続や Web 公開が利用できなくなります。",
    ],
    title: "貸出の期限",
  },
  undo,
  {
    paragraphs: [
      "外向きの接続、VM の鍵の照会、踏み台の SSH 接続などを記録する方針です。アクセスログ、アプリのログ、踏み台の SSH ログは 90 日間保存します。",
      "組織への出入りを含む監査記録と、IP や公開名の割当の履歴は 1 年間保存します。",
    ],
    title: "記録する内容と保存期間",
  },
  {
    paragraphs: [
      "セキュリティ更新に伴い、管理用 VM が夜間に再起動することがあります。",
      "借り手の Web アプリの公開名どうしは、ブラウザーから同じサイトとして扱われます。他の公開名のアプリからも Cookie を上書きされることがあるため、Cookie には __Host- 接頭辞を付け、CSRF 対策を SameSite だけに頼らないでください。",
    ],
    title: "夜間の保守と Web 公開",
  },
  {
    paragraphs: [
      "VM は貸し出された仮想マシンです。持ち主は、VM などを管理する個人または組織を指します。",
      "利用料金：メンバーに昼飯1回おごり",
      "この文言は F-14 のユーモア表示で、実際の料金を示すものではありません。",
    ],
    title: "用語と料金",
  },
];

const lenderTopics: readonly Topic[] = [
  {
    paragraphs: [
      "ホームでは全体の状態と、優先して確認する項目を見られます。手動対応が必要な項目は「要対応」で確認してください。",
      "処理履歴では処理の状態を確認し、失敗した場合はどの段階で止まったかを確認してください。",
    ],
    title: "状態の見方",
  },
  {
    paragraphs: [
      "借り手の貸出期限と上限を確認してください。貸出を終了する場合は、失われる VM 接続と Web 公開への影響を確認します。",
      "貸出を終了したあとは、処理の進み具合と残っているディスクを確認してください。",
    ],
    title: "期限と貸出の終了",
  },
  undo,
  {
    paragraphs: [
      "貸出は、個人または組織に対する資源の利用枠です。提供ホストは VM を動かす貸し手の機器です。",
    ],
    title: "用語",
  },
];

interface Props {
  readonly ownerLabel?: string | undefined;
  readonly audience: "borrower" | "lender";
}

const guideByAudience = {
  borrower: { title: "利用案内", topics: borrowerTopics },
  lender: { title: "利用案内（貸し手）", topics: lenderTopics },
} as const;

const UsageGuidePresentational = ({ audience, ownerLabel }: Props): ReactElement => {
  const { title, topics } = guideByAudience[audience];

  return (
    <Stack gap="large">
      <PageHeader owner={ownerLabel} title={title} />
      {topics.map((topic) => (
        <Section key={topic.title} title={topic.title}>
          <Card>
            <Stack>
              {topic.paragraphs.map((paragraph) => (
                <Text key={paragraph}>{paragraph}</Text>
              ))}
            </Stack>
          </Card>
        </Section>
      ))}
    </Stack>
  );
};

export { UsageGuidePresentational };
