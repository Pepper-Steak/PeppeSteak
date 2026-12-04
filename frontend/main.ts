/**
 * ブラウザ側の composition root。
 * src/application のユースケースに src/infrastructure の adapter を注入し、
 * src/presentation の UI を起動する入口。業務ルールはここに置かない。
 * UI フレームワークと API 契約が決まった段階で起動処理を実装する。
 */
export const bootstrap = (): never => {
  throw new Error("Frontend bootstrap is not implemented.");
};
