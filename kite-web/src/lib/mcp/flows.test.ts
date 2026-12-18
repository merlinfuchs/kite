import { describe, expect, it } from "vitest";
import { componentFlowContext } from "./flows";

describe("componentFlowContext", () => {
  const data = {
    components: [
      {
        type: 1,
        components: [
          {
            type: 25,
            groups: [
              {
                components: [
                  { type: 26, style: 1, label: "Edit", flow_source_id: "edit" },
                  { type: 26, style: 3, label: "Docs", flow_source_id: "docs" },
                ],
              },
            ],
          },
        ],
      },
    ],
  };

  it("runs a button flow for a menu item", () => {
    expect(componentFlowContext(data, "edit")).toBe("component_button");
  });

  it("runs no flow for a link menu item", () => {
    expect(componentFlowContext(data, "docs")).toBeUndefined();
  });
});
