import { describe, expect, it } from "vitest";
import getHealth from "~~/server/api/health.get";

describe("GET /api/health", () => {
  it("answers ok without a session", () => {
    expect(getHealth({} as never)).toEqual({ ok: true });
  });
});
