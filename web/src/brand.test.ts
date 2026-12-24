import { expect, test } from "vitest";
import { NAME } from "./brand";

test("the product has a name", () => {
  expect(NAME).not.toBe("");
});
