import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { toLocalInput } from "./time";

// The latest moment a JavaScript Date can hold, in seconds.
const maxUnix = 8.64e12;

describe("toLocalInput", () => {
  const tz = process.env.TZ;

  afterEach(() => {
    process.env.TZ = tz;
  });

  describe("east of UTC", () => {
    beforeEach(() => {
      process.env.TZ = "Europe/Berlin";
    });

    it("gives the local time", () => {
      expect(toLocalInput(1700000000)).toBe("2023-11-14T23:13:20");
    });

    it("is empty for the latest date instead of throwing", () => {
      expect(toLocalInput(maxUnix)).toBe("");
    });
  });

  describe("west of UTC", () => {
    beforeEach(() => {
      process.env.TZ = "America/Chicago";
    });

    it("gives the local time", () => {
      expect(toLocalInput(1700000000)).toBe("2023-11-14T16:13:20");
    });

    it("doesn't throw for the latest date", () => {
      expect(() => toLocalInput(maxUnix)).not.toThrow();
    });
  });
});
