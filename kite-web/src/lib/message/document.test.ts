import { beforeEach, expect, test } from "vitest";
import {
  COMPONENTS_V2_FLAG,
  type MessageComponentContainer,
  type MessageComponentSection,
} from "./schema";
import { parseMessageData } from "./schemaRestore";
import {
  type ActionRowNode,
  type ButtonNode,
  type ContainerNode,
  createDocumentStore,
  type DocumentStore,
  type MessageNode,
  type NodeId,
  type SectionNode,
  type SelectMenuNode,
  type TextDisplayNode,
} from "./document";
import { toMessage } from "./documentConvert";

const containerMessage = parseMessageData({
  content: "",
  flags: COMPONENTS_V2_FLAG,
  components: [
    {
      type: 17,
      components: [
        {
          type: 9,
          components: [{ type: 10, content: "Section text" }],
          accessory: {
            type: 2,
            style: 1,
            label: "Accessory",
            flow_source_id: "accessory-flow",
          },
        },
        {
          type: 1,
          components: [
            {
              type: 2,
              style: 1,
              label: "Click",
              flow_source_id: "button-flow",
            },
          ],
        },
      ],
    },
  ],
});

let store: ReturnType<typeof createDocumentStore>;

function state(): DocumentStore {
  return store.getState();
}

function root(): MessageNode {
  return state().nodes[state().rootId] as MessageNode;
}

function nodeIdsOfType(type: string): NodeId[] {
  return Object.values(state().nodes)
    .filter((node) => node.type === type)
    .map((node) => node.id);
}

beforeEach(() => {
  store = createDocumentStore();
  state().replaceAll(containerMessage);
});

test("insert links the node to its parent", () => {
  const embedId = state().insert(state().rootId, "embeds", "end", {
    type: "embed",
    description: "Added",
  });

  expect(root().embedIds).toEqual([embedId]);
  expect(state().nodes[embedId].parentId).toBe(state().rootId);
  expect(toMessage(state()).message.embeds[0].description).toBe("Added");
});

test("insert at an index puts the node there", () => {
  const first = state().insert(state().rootId, "embeds", "end", {
    type: "embed",
    description: "First",
  });
  const second = state().insert(state().rootId, "embeds", 0, {
    type: "embed",
    description: "Second",
  });

  expect(root().embedIds).toEqual([second, first]);
});

test("inserting a button gives it its own flow source", () => {
  const [rowId] = nodeIdsOfType("actionRow");
  const buttonId = state().insert(rowId, "components", "end", {
    type: "button",
    style: 1,
    label: "New",
  });

  const button = state().nodes[buttonId] as ButtonNode;
  expect(button.flow_source_id).toBeTruthy();
  expect(button.flow_source_id).not.toBe("button-flow");
});

test("only string selects get a first option", () => {
  const rowId = state().insert(state().rootId, "components", "end", {
    type: "actionRow",
  });
  const stringSelectId = state().insert(rowId, "components", "end", {
    type: "selectMenu",
  });
  const channelSelectId = state().insert(rowId, "components", "end", {
    type: "selectMenu",
    select_type: 8,
  });

  expect(state().nodes[stringSelectId]).toMatchObject({
    optionIds: [expect.any(String)],
  });
  expect(state().nodes[channelSelectId]).toMatchObject({ optionIds: [] });
});

test("inserting into the accessory slot replaces the old accessory", () => {
  const [sectionId] = nodeIdsOfType("section");
  const oldAccessoryId = (state().nodes[sectionId] as SectionNode).accessoryId;

  const thumbnailId = state().insert(sectionId, "accessory", "end", {
    type: "thumbnail",
    media: { url: "https://kite.onl/thumb.png" },
  });

  expect((state().nodes[sectionId] as SectionNode).accessoryId).toBe(
    thumbnailId
  );
  expect(state().nodes[oldAccessoryId as NodeId]).toBeUndefined();
});

test("remove drops every descendant", () => {
  const [containerId] = nodeIdsOfType("container");

  state().remove(containerId);

  expect(Object.keys(state().nodes)).toEqual([state().rootId]);
  expect(root().componentIds).toEqual([]);
});

test("remove ignores the root", () => {
  const before = Object.keys(state().nodes).length;
  state().remove(state().rootId);
  expect(Object.keys(state().nodes)).toHaveLength(before);
});

test("move reorders within the parent and stops at the edges", () => {
  const [containerId] = nodeIdsOfType("container");
  const [sectionId, rowId] = (state().nodes[containerId] as ContainerNode)
    .childIds;

  state().move(rowId, -1);
  expect((state().nodes[containerId] as ContainerNode).childIds).toEqual([
    rowId,
    sectionId,
  ]);

  state().move(rowId, -1);
  expect((state().nodes[containerId] as ContainerNode).childIds).toEqual([
    rowId,
    sectionId,
  ]);
});

test("duplicate deep copies with fresh ids", () => {
  const [containerId] = nodeIdsOfType("container");
  const before = new Set(Object.keys(state().nodes));

  const copyId = state().duplicate(containerId);

  expect(before.has(copyId)).toBe(false);
  expect(root().componentIds).toEqual([containerId, copyId]);

  const copies = Object.keys(state().nodes).filter((id) => !before.has(id));
  expect(copies).toHaveLength(before.size - 1); // everything but the root
});

test("duplicate gives copied buttons new flow sources and discord ids", () => {
  const [rowId] = nodeIdsOfType("actionRow");
  const [buttonId] = (state().nodes[rowId] as ActionRowNode).childIds;
  const original = state().nodes[buttonId] as ButtonNode;

  const copyId = state().duplicate(buttonId);
  const copy = state().nodes[copyId] as ButtonNode;

  expect(copy.flow_source_id).not.toBe(original.flow_source_id);
  expect(copy.discordId).not.toBe(original.discordId);
});

test("duplicate leaves accessories alone", () => {
  const [sectionId] = nodeIdsOfType("section");
  const accessoryId = (state().nodes[sectionId] as SectionNode)
    .accessoryId as NodeId;
  const before = Object.keys(state().nodes).length;

  expect(state().duplicate(accessoryId)).toBe(accessoryId);
  expect(Object.keys(state().nodes)).toHaveLength(before);
});

test("moving a button keeps the discord id that flows address it by", () => {
  const [rowId] = nodeIdsOfType("actionRow");
  const [buttonId] = (state().nodes[rowId] as ActionRowNode).childIds;
  const before = (state().nodes[buttonId] as ButtonNode).discordId;

  state().insert(rowId, "components", 0, {
    type: "button",
    style: 2,
    label: "Before",
  });

  expect((state().nodes[buttonId] as ButtonNode).discordId).toBe(before);
});

test("update patches a single node", () => {
  const [textId] = nodeIdsOfType("textDisplay");
  state().update<TextDisplayNode>(textId, { content: "Changed" });

  const container = toMessage(state()).message
    .components[0] as MessageComponentContainer;
  const section = container.components[0] as MessageComponentSection;
  expect(section.components[0].content).toBe("Changed");
});

test("setComponentsV2 toggles the flag", () => {
  state().setComponentsV2(false);
  expect(root().flags ?? 0).toBe(0);

  state().setComponentsV2(true);
  expect((root().flags ?? 0) & COMPONENTS_V2_FLAG).toBe(COMPONENTS_V2_FLAG);
});

test("setComponentsV2 keeps buttons and their flows", () => {
  const buttons = () =>
    nodeIdsOfType("button")
      .map((id) => {
        const button = state().nodes[id] as ButtonNode;
        return `${button.discordId}:${button.flow_source_id}`;
      })
      .sort();
  const before = buttons();

  state().setComponentsV2(false);

  const { message } = toMessage(state());
  expect(message.components.map((c) => c.type)).toEqual([1, 1]);
  expect(nodeIdsOfType("textDisplay")).toEqual([]);
  expect(buttons()).toEqual(before);

  state().setComponentsV2(true);

  expect(root().flags).toBe(COMPONENTS_V2_FLAG);
  expect(buttons()).toEqual(before);
});

test("setComponentsV2 keeps select menus with their options", () => {
  state().replaceAll(
    parseMessageData({
      content: "Pick",
      embeds: [{ description: "Embed" }],
      components: [
        {
          type: 1,
          components: [
            {
              type: 3,
              flow_source_id: "menu-flow",
              options: [{ label: "A" }, { label: "B" }],
            },
          ],
        },
      ],
    })
  );

  state().setComponentsV2(true);

  const menu = state().nodes[nodeIdsOfType("selectMenu")[0]] as SelectMenuNode;
  expect(menu.flow_source_id).toBe("menu-flow");
  expect(menu.optionIds).toHaveLength(2);
  expect(root().content).toBe("");
  expect(root().embedIds).toEqual([]);
});

test("replaceAll swaps the whole document", () => {
  state().replaceAll(parseMessageData({ content: "Replaced" }));

  expect(Object.keys(state().nodes)).toEqual([state().rootId]);
  expect(toMessage(state()).message.content).toBe("Replaced");
});

test("inserting a node creates the children it can't be valid without", () => {
  const rowId = state().insert(state().rootId, "components", "end", {
    type: "actionRow",
  });
  const menuId = state().insert(rowId, "components", "end", {
    type: "selectMenu",
  });
  const sectionId = state().insert(state().rootId, "components", "end", {
    type: "section",
  });

  const menu = state().nodes[menuId] as SelectMenuNode;
  const section = state().nodes[sectionId] as SectionNode;
  expect(menu.optionIds).toHaveLength(1);
  expect(section.childIds).toHaveLength(1);
  expect(state().nodes[section.accessoryId as NodeId].type).toBe("thumbnail");
});

test("a new collapsible starts with an item holding a text display", () => {
  const collapsibleId = state().insert(state().rootId, "components", "end", {
    type: "collapsible",
  });

  const { message } = toMessage(state());
  const collapsible = message.components.find(
    (c) => c.id === state().nodes[collapsibleId].discordId
  );
  expect(collapsible?.type).toBe(24);
  if (collapsible?.type !== 24) return;
  expect(collapsible.items).toHaveLength(1);
  expect(collapsible.items[0].components.map((c) => c.type)).toEqual([10]);
});

test("setComponentsV2 keeps the buttons of collapsibles", () => {
  state().replaceAll(
    parseMessageData({
      flags: COMPONENTS_V2_FLAG,
      components: [
        {
          type: 24,
          items: [
            {
              label: "A",
              components: [
                {
                  type: 1,
                  components: [
                    { type: 2, style: 1, label: "OK", flow_source_id: "ok" },
                  ],
                },
              ],
            },
          ],
        },
      ],
    })
  );

  state().setComponentsV2(false);

  const [button] = nodeIdsOfType("button");
  expect((state().nodes[button] as ButtonNode).flow_source_id).toBe("ok");
});

test("a new overflow menu starts with a group holding an item", () => {
  state().replaceAll(parseMessageData({ flags: COMPONENTS_V2_FLAG }));
  const rowId = state().insert(state().rootId, "components", "end", {
    type: "actionRow",
  });
  const menuId = state().insert(rowId, "components", "end", {
    type: "overflowMenu",
  });

  const { message } = toMessage(state());
  const row = message.components[0];
  expect(row.type).toBe(1);
  if (row.type !== 1) return;
  const menu = row.components[0];
  expect(menu.type).toBe(25);
  if (menu.type !== 25) return;
  expect(menu.groups).toHaveLength(1);
  expect(menu.groups[0].components.map((c) => c.type)).toEqual([26]);
  expect(menu.groups[0].components[0].flow_source_id).toBeTruthy();
  expect(state().nodes[menuId].type).toBe("overflowMenu");
});

test("setComponentsV2 drops overflow menus and keeps the buttons next to them", () => {
  state().replaceAll(
    parseMessageData({
      flags: COMPONENTS_V2_FLAG,
      components: [
        {
          type: 1,
          components: [
            { type: 2, style: 1, label: "OK", flow_source_id: "ok" },
            {
              type: 25,
              groups: [{ components: [{ type: 26, style: 1, label: "Edit" }] }],
            },
          ],
        },
        {
          type: 1,
          components: [
            {
              type: 25,
              groups: [{ components: [{ type: 26, style: 1, label: "Hide" }] }],
            },
          ],
        },
      ],
    })
  );

  state().setComponentsV2(false);

  const { message } = toMessage(state());
  expect(message.components).toHaveLength(1);
  expect(nodeIdsOfType("overflowMenu")).toHaveLength(0);
  const [button] = nodeIdsOfType("button");
  expect((state().nodes[button] as ButtonNode).flow_source_id).toBe("ok");
});
