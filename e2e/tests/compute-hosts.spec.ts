import { expect, test as it } from "@playwright/test";
import { login, originOf, sameOriginHeaders } from "../fixtures/session.ts";

const status = { unauthorized: 401, notImplemented: 501 } as const;
const hostsPath = "/api/v1/admin/compute-hosts";
const updatePath = `${hostsPath}/host-1`;
const capacity = { capacity: { cpuCores: 4, memoryMiB: 8192, storageGiB: 100 } } as const;

// 提供ホストの保存先と Worker の観測は #10 で接続する。それまでは認証だけを確かめ、
// 接続前の API は 501 を返す。接続後は、この仕様を容量の変更と保守中の流れに書き換える。
it.describe("提供ホストの容量・保守中", () => {
  it("requires a session for listing and updating", async ({ request }) => {
    const list = await request.get(hostsPath);
    expect(list.status()).toBe(status.unauthorized);
    expect(await list.json()).toMatchObject({ code: "auth.unauthenticated" });

    const update = await request.patch(updatePath, { data: capacity });
    expect(update.status()).toBe(status.unauthorized);
    expect(await update.json()).toMatchObject({ code: "auth.unauthenticated" });
  });

  it("answers 501 until the host store is connected", async ({ request, baseURL }) => {
    const origin = originOf(baseURL);
    const headers = sameOriginHeaders(await login(request, "dev-owner", origin), origin);

    const list = await request.get(hostsPath, { headers });
    expect(list.status()).toBe(status.notImplemented);
    expect(await list.json()).toMatchObject({ code: "api.not_implemented" });

    const update = await request.patch(updatePath, { headers, data: { maintenance: true } });
    expect(update.status()).toBe(status.notImplemented);
    expect(await update.json()).toMatchObject({ code: "api.not_implemented" });
  });
});
