import { describe, expect, it } from "vitest";
import { testNode } from "./testUtils";
import { findNodes } from "./search";
import { getNodeValues } from "./nodes";

const node = testNode;

describe("findNodes", () => {
  const nodes = [
    node("entry", "entry_command", { name: "welcome" }, { x: 0, y: 0 }),
    node(
      "reply",
      "action_response_create",
      {
        message_data: {
          content: "Hello there",
          embeds: [{ title: "Welcome to the server" }],
        },
      },
      { x: 0, y: 200 }
    ),
    node(
      "log",
      "action_log",
      { custom_label: "Audit", log_message: "user joined" },
      { x: -300, y: 200 }
    ),
    node(
      "note",
      "note",
      { note_text: "Remember to update the welcome text" },
      {
        x: 0,
        y: 400,
      }
    ),
  ];

  it("finds blocks by their title", () => {
    expect(findNodes(nodes, "audit")).toEqual(["log"]);
    // The title of the type still finds a renamed block.
    const logTitle = getNodeValues("action_log").defaultTitle;
    expect(findNodes(nodes, logTitle)).toEqual(["log"]);
  });

  it("finds blocks by the text of their settings", () => {
    expect(findNodes(nodes, "hello")).toEqual(["reply"]);
    expect(findNodes(nodes, "user joined")).toEqual(["log"]);
  });

  it("orders matches from top to bottom, then left to right", () => {
    expect(findNodes(nodes, "welcome")).toEqual(["entry", "reply", "note"]);
    expect(findNodes(nodes, "e")).toEqual(
      expect.arrayContaining(["log", "reply"])
    );
    const both = findNodes(nodes, "e");
    expect(both.indexOf("log")).toBeLessThan(both.indexOf("reply"));
  });

  it("finds notes by their title and text", () => {
    expect(findNodes(nodes, "remember")).toEqual(["note"]);
    expect(findNodes(nodes, "note")).toEqual(["note"]);
    expect(findNodes(nodes, "unknown")).toEqual([]);
  });

  it("finds nothing for an empty query or no match", () => {
    expect(findNodes(nodes, "  ")).toEqual([]);
    expect(findNodes(nodes, "nothing like this")).toEqual([]);
  });
});
