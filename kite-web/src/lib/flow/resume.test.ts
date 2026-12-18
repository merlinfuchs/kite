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

  it("finds the items of overflow menus", () => {
    expect(
      getComponentHandleIds([
        {
          id: 1,
          type: 1,
          components: [
            { id: 2, type: 2, style: 1, label: "OK" },
            {
              id: 3,
              type: 25,
              groups: [
                {
                  components: [
                    { id: 4, type: 26, style: 1, label: "Edit" },
                    { id: 5, type: 26, style: 3, label: "Docs" },
                  ],
                },
                {
                  components: [{ id: 6, type: 26, style: 2, label: "Delete" }],
                },
              ],
            },
          ],
        },
        {
          id: 7,
          type: 9,
          components: [{ id: 8, type: 10, content: "Hi" }],
          accessory: {
            id: 9,
            type: 25,
            groups: [
              { components: [{ id: 10, type: 26, style: 1, label: "Hide" }] },
            ],
          },
        },
      ])
    ).toEqual(["component_2", "component_4", "component_6", "component_10"]);
  });
});
