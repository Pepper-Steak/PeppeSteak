/** 開発サーバーの手動確認用モックだけで使う。 */
export const setMockRole = async (role: "borrower" | "owner"): Promise<void> => {
  await globalThis.fetch(`/__mock/role?role=${role}`, { method: "POST" });
};
