import { describe, expect, test } from "vitest";
import {
  isMissingOrToday,
  parseDateOnlyString,
  serializeDateOnlyFields,
  toDateOnlyString,
  todayDateOnly,
  utc8DateString,
} from "./dates";

describe("utc8DateString", () => {
  test("uses the UTC+8 calendar day around the UTC boundary", () => {
    expect(utc8DateString(new Date("2026-12-16T15:59:59.000Z"))).toBe("2026-12-16");
    expect(utc8DateString(new Date("2026-12-16T16:00:00.000Z"))).toBe("2026-12-17");
    expect(utc8DateString(new Date("2026-12-17T15:59:59.999Z"))).toBe("2026-12-17");
  });
});

describe("parseDateOnlyString", () => {
  test("parses valid dates as UTC midnight", () => {
    expect(parseDateOnlyString("2025-05-01")?.toISOString()).toBe("2025-05-01T00:00:00.000Z");
  });

  test("rejects invalid and rolled-over dates", () => {
    expect(parseDateOnlyString("2026-02-31")).toBeNull();
    expect(parseDateOnlyString("2026-13-01")).toBeNull();
    expect(parseDateOnlyString("2026-2-3")).toBeNull();
    expect(parseDateOnlyString("not-a-date")).toBeNull();
  });
});

describe("todayDateOnly", () => {
  test("returns today's UTC+8 date at UTC midnight", () => {
    expect(todayDateOnly(new Date("2026-12-16T16:00:00.000Z")).toISOString()).toBe("2026-12-17T00:00:00.000Z");
    expect(todayDateOnly(new Date("2026-12-17T15:59:59.999Z")).toISOString()).toBe("2026-12-17T00:00:00.000Z");
  });
});

describe("toDateOnlyString", () => {
  test("serializes Date objects using the UTC+8 calendar day", () => {
    expect(toDateOnlyString(new Date("2025-04-30T16:00:00.000Z"))).toBe("2025-05-01");
    expect(toDateOnlyString(new Date("2025-05-01T00:00:00.000Z"))).toBe("2025-05-01");
  });

  test("keeps date-only strings and treats empty values as empty", () => {
    expect(toDateOnlyString("2025-05-01")).toBe("2025-05-01");
    expect(toDateOnlyString("")).toBe("");
    expect(toDateOnlyString(null)).toBe("");
    expect(toDateOnlyString(undefined)).toBe("");
  });

  test("returns empty for invalid values", () => {
    expect(toDateOnlyString("not-a-date")).toBe("");
    expect(toDateOnlyString(new Date("invalid"))).toBe("");
  });
});

describe("isMissingOrToday", () => {
  const now = new Date("2026-12-17T04:00:00.000Z"); // 2026-12-17 12:00 UTC+8

  test("treats empty and today as unfilled", () => {
    expect(isMissingOrToday(null, now)).toBe(true);
    expect(isMissingOrToday("", now)).toBe(true);
    expect(isMissingOrToday("2026-12-17", now)).toBe(true);
    expect(isMissingOrToday(new Date("2026-12-17T00:00:00.000Z"), now)).toBe(true);
  });

  test("treats any other date as filled", () => {
    expect(isMissingOrToday("2026-12-16", now)).toBe(false);
    expect(isMissingOrToday(new Date("2026-12-16T00:00:00.000Z"), now)).toBe(false);
  });
});

describe("serializeDateOnlyFields", () => {
  test("replaces date fields with date-only strings and leaves other fields alone", () => {
    const payload = {
      name: "item",
      purchaseTime: new Date("2025-05-01T00:00:00.000Z"),
      soldTime: "",
      warrantyExpires: "2025-05-02",
      quantity: 3,
    };

    expect(serializeDateOnlyFields(payload, ["purchaseTime", "soldTime", "warrantyExpires"])).toEqual({
      name: "item",
      purchaseTime: "2025-05-01",
      soldTime: "",
      warrantyExpires: "2025-05-02",
      quantity: 3,
    });
  });

  test("converts a UTC+8 local midnight Date back to its local calendar date", () => {
    // 2025-05-01 00:00 at UTC+8 is 2025-04-30T16:00:00Z.
    const localMidnight = new Date("2025-04-30T16:00:00.000Z");
    expect(serializeDateOnlyFields({ purchaseTime: localMidnight }, ["purchaseTime"])).toEqual({
      purchaseTime: "2025-05-01",
    });
  });
});
