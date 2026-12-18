import { describe, expect, it } from "vitest";
import { getComponentHandleIds } from "./resume";

describe("getComponentHandleIds", () => {
  it("finds the buttons inside collapsibles", () => {
    expect(
      getComponentHandleIds([
        {
          id: 1,
          type: 24,
          items: [
            {
              label: "Rules",
              components: [
                {
                  id: 2,
                  type: 1,
                  components: [
                    { id: 3, type: 2, style: 1, label: "OK" },
                    { id: 4, type: 2, style: 5, url: "https://kite.onl" },
                  ],
                },
              ],
            },
          ],
        },
      ])
    ).toEqual(["component_3"]);
  });
});
