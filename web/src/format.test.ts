import { describe, expect, it } from "vitest";
import { ago, count, daysBetween, device, instant, moment, planLabel, planSentence, proposedPlan, size } from "./format";

const at = (text: string) => new Date(text).getTime();
const now = at("2026-12-24T14:32:00");

describe("dates", () => {
  it("speaks of the past", () => {
    expect(ago(now - 20_000, now)).toBe("À l’instant");
    expect(ago(now - 5 * 60_000, now)).toBe("Il y a 5 min");
    expect(ago(at("2026-12-24T09:00:00"), now)).toBe("Il y a 5 h");
    expect(ago(at("2026-12-23T18:25:00"), now)).toBe("Hier à 18:25");
    expect(ago(at("2026-12-20T18:25:00"), now)).toBe("Il y a 4 j");
    expect(ago(at("2026-06-01T10:00:00"), now)).toBe("1 juin 2026");
    // Just after midnight, two hours ago is still two hours ago.
    expect(ago(at("2026-12-23T23:00:00"), at("2026-12-24T01:10:00"))).toBe("Il y a 2 h");
    expect(moment(at("2026-12-23T18:25:00"), now)).toBe("23/12 18:25");
  });
  it("speaks of the restart", () => {
    expect(planLabel(at("2026-12-24T22:00:00"), now)).toBe("22:00");
    expect(planLabel(at("2026-12-25T06:30:00"), now)).toBe("25/12 · 06:30");
    expect(planSentence(at("2026-12-25T06:30:00"), now)).toBe("Demain à 06:30");
    expect(planSentence(at("2027-01-02T06:30:00"), now)).toBe("2 janvier à 06:30");
  });
  it("offers the planned restart, or the next 22:00", () => {
    expect(proposedPlan(undefined, now)).toBe(at("2026-12-24T22:00:00"));
    expect(proposedPlan(undefined, at("2026-12-24T22:00:00"))).toBe(at("2026-12-25T22:00:00"));
    expect(proposedPlan(now + 1000, now)).toBe(now + 1000);
    expect(proposedPlan(now - 1000, now)).toBe(at("2026-12-24T22:00:00"));
  });
  it("counts calendar days", () => {
    expect(daysBetween(at("2026-12-24T23:59:00"), at("2026-12-25T00:01:00"))).toBe(1);
    expect(daysBetween(at("2026-03-28T12:00:00"), at("2026-03-30T00:00:00"))).toBe(2);
  });
  it("reads what is typed", () => {
    expect(instant("2026-12-24", "22:00")).toBe(at("2026-12-24T22:00:00"));
    expect(instant("", "22:00")).toBeNull();
    expect(instant("2026-13-40", "22:00")).toBeNull();
  });
});

it("writes numbers and names", () => {
  expect(count(0, "variable")).toBe("0 variable");
  expect(count(2, "variable")).toBe("2 variables");
  expect(size(230_000)).toBe("230 ko");
  expect(size(1_450_000)).toBe("1,4 Mo".replace("1,4", (1.45).toFixed(1).replace(".", ",")));
  expect(device("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605 (KHTML, like Gecko) Version/18 Safari/605")).toBe("Safari · macOS");
  expect(device("curl/8")).toBe("Navigateur");
});
