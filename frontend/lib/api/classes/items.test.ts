import { describe, expect, test } from "vitest";
import { ItemsApi } from "./items";

type HttpCall = {
  method: "get" | "post" | "put" | "delete";
  args: Record<string, any>;
};

function makeApi(responseData: any = undefined) {
  const calls: HttpCall[] = [];
  const respond = (method: HttpCall["method"], args: Record<string, any>) => {
    calls.push({ method, args });
    return { status: 200, error: false, data: responseData, response: new Response() };
  };
  const http = {
    get: (args: Record<string, any>) => respond("get", args),
    post: (args: Record<string, any>) => respond("post", args),
    put: (args: Record<string, any>) => respond("put", args),
    delete: (args: Record<string, any>) => respond("delete", args),
  };

  const api = new ItemsApi(http as any, "");
  return { api, calls };
}

describe("ItemsApi.update", () => {
  test("sends date-only fields as YYYY-MM-DD calendar dates", async () => {
    const { api, calls } = makeApi();
    const purchaseTime = new Date("2025-05-01T00:00:00.000Z");
    const soldTime = new Date("2025-05-02T00:00:00.000Z");

    await api.update("item-1", { purchaseTime, soldTime, warrantyExpires: "" } as any);

    expect(calls).toHaveLength(1);
    expect(calls[0].method).toBe("put");
    expect(calls[0].args.body.purchaseTime).toBe("2025-05-01");
    expect(calls[0].args.body.soldTime).toBe("2025-05-02");
    expect(calls[0].args.body.warrantyExpires).toBe("");
  });
});

describe("ItemsApi.duplicate", () => {
  test("posts to the source item's duplicate endpoint and returns the new item", async () => {
    const duplicate = { id: "new-item-id", name: "same name" };
    const { api, calls } = makeApi(duplicate);

    const { data, error } = await api.duplicate("source-item-id");

    expect(error).toBe(false);
    expect(data).toEqual(duplicate);
    expect(calls).toHaveLength(1);
    expect(calls[0].method).toBe("post");
    expect(calls[0].args.url).toBe("/api/v1/items/source-item-id/duplicate");
  });
});
