import axe from "axe-core";

/**
 * axe-core で、ARIA の役割・名前・つながりの誤りを探す（テスト専用）。
 * happy-dom は描画をしないので、コントラスト（tokens.json の生成で確かめる）と、
 * ページ全体の目印（画面のテストで確かめる）は対象から外す。
 */
export const a11yViolations = async (container: Element): Promise<readonly string[]> => {
  const results = await axe.run(container, {
    rules: { "color-contrast": { enabled: false }, region: { enabled: false } },
  });
  return results.violations.map(
    (violation) =>
      `${violation.id}: ${violation.help} (${violation.nodes.map((node) => node.html).join(", ")})`,
  );
};
