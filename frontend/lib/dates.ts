// HomeBox stores date-only fields on UTC+8 calendar dates. These helpers keep
// "today" and date-only serialization independent of the browser's timezone.
export const UTC8_OFFSET_MS = 8 * 60 * 60 * 1000;

function pad2(value: number): string {
  return value.toString().padStart(2, "0");
}

/**
 * Returns the UTC+8 calendar date (YYYY-MM-DD) for an instant.
 */
export function utc8DateString(date: Date = new Date()): string {
  const shifted = new Date(date.getTime() + UTC8_OFFSET_MS);
  return `${shifted.getUTCFullYear()}-${pad2(shifted.getUTCMonth() + 1)}-${pad2(shifted.getUTCDate())}`;
}

/**
 * Builds a Date at UTC midnight for a valid YYYY-MM-DD string. This matches how
 * date-only API values are represented in the frontend, so Date#toISOString()
 * (used by the date picker) and the formatter both see the same calendar date.
 */
export function parseDateOnlyString(value: string): Date | null {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value.trim());
  if (!match) {
    return null;
  }

  const year = Number(match[1]);
  const month = Number(match[2]);
  const day = Number(match[3]);
  const date = new Date(Date.UTC(year, month - 1, day));

  // Reject dates that JS would silently roll over (e.g. 2026-02-31).
  if (date.getUTCFullYear() !== year || date.getUTCMonth() !== month - 1 || date.getUTCDate() !== day) {
    return null;
  }

  return date;
}

/**
 * Returns today's UTC+8 calendar date as a Date at UTC midnight. This is the
 * default value shown for an unset date-only field (e.g. purchaseTime).
 */
export function todayDateOnly(now: Date = new Date()): Date {
  const today = parseDateOnlyString(utc8DateString(now));
  if (!today) {
    throw new Error("Unable to determine today's UTC+8 date");
  }
  return today;
}

/**
 * Converts a date-only value to its UTC+8 calendar date (YYYY-MM-DD).
 * Empty, null, undefined or invalid values become "".
 */
export function toDateOnlyString(value: Date | string | null | undefined): string {
  if (value === null || value === undefined) {
    return "";
  }

  if (typeof value === "string") {
    const trimmed = value.trim();
    if (trimmed === "") {
      return "";
    }
    if (/^\d{4}-\d{2}-\d{2}$/.test(trimmed)) {
      return trimmed;
    }
  }

  const date = value instanceof Date ? value : new Date(value);
  if (isNaN(date.getTime())) {
    return "";
  }
  return utc8DateString(date);
}

/**
 * Whether a date-only form value is still "unfilled": empty or today (UTC+8).
 * This is the condition under which an inserted photo may replace purchaseTime.
 */
export function isMissingOrToday(value: Date | string | null | undefined, now: Date = new Date()): boolean {
  const date = toDateOnlyString(value);
  return date === "" || date === utc8DateString(now);
}

/**
 * Replaces the given date fields on a payload with YYYY-MM-DD strings so the
 * backend receives a calendar date instead of a UTC-converted timestamp.
 */
export function serializeDateOnlyFields<T extends object>(obj: T, keys: readonly string[]): T {
  const result = { ...obj } as Record<string, unknown>;
  for (const key of keys) {
    if (key in result) {
      result[key] = toDateOnlyString(result[key] as Date | string | null | undefined);
    }
  }
  return result as T;
}
