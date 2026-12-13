import { configure } from "@testing-library/react";

// テストを並列に実行すると、画面の描画と MSW の応答が既定の 1 秒を超えることがある。
// 負荷による偶発的な失敗を避けるため、findBy* と waitFor の待ち時間を延ばす。
const asyncUtilTimeoutMs = 5000;

configure({ asyncUtilTimeout: asyncUtilTimeoutMs });
