import { describe, expect, test } from "vitest";
import { messageSchema } from "./schema";
import { parseMessageData } from "./schemaRestore";
import type { DocumentData, Node, NodeId } from "./document";
import {
  RestoredMessage,
  childIds,
  childSlots,
  fromMessage,
  toMessage,
} from "./documentConvert";

const parse = (raw: unknown): RestoredMessage => parseMessageData(raw);

const emptyMessage = parse({ content: "Hello" });

const embedMessage = parse({
  content: "",
  attachments: [{ asset_id: "asset-1" }],
  embeds: [
    {
      title: "First",
      description: "Description",
      url: "https://kite.onl",
      timestamp: "2026-01-01T00:00:00.000Z",
      color: 2326507,
      author: { name: "Author", url: "https://kite.onl" },
      footer: { text: "Footer" },
      image: { url: "https://kite.onl/image.png" },
      thumbnail: { url: "https://kite.onl/thumb.png" },
      fields: [
        { name: "A", value: "1", inline: true },
        { name: "B", value: "2" },
      ],
    },
    {
      description: "Second",
      timestamp_now: true,
      fields: [{ name: "C", value: "3" }],
    },
  ],
});

const actionRowMessage = parse({
  content: "Components",
  components: [
    {
      type: 1,
      components: [
        { type: 2, style: 1, label: "Click", flow_source_id: "flow-1" },
        { type: 2, style: 5, label: "Link", url: "https://kite.onl" },
      ],
    },
    {
      type: 1,
      components: [
        {
          type: 3,
          placeholder: "Pick a color",
          min_values: 1,
          max_values: 2,
          flow_source_id: "flow-select",
          options: [
            { label: "Red", value: "red", description: "warm" },
            { label: "Blue", value: "blue", default: true },
          ],
        },
      ],
    },
  ],
});

const componentsV2Message = parse({
  content: "",
  flags: 1 << 15,
  components: [
    {
      type: 17,
      accent_color: 2326507,
      components: [
        {
          type: 9,
          components: [{ type: 10, content: "Section text" }],
          accessory: {
            type: 11,
            media: { url: "https://kite.onl/thumb.png" },
            description: "thumb",
            size: 3,
          },
        },
        { type: 10, content: "Standalone text" },
        {
          type: 12,
          items: [
            { media: { url: "https://kite.onl/one.png" } },
            { media: { url: "https://kite.onl/two.png" }, spoiler: true },
          ],
        },
        { type: 13, file: { url: "https://kite.onl/file.txt" } },
        { type: 14, divider: false, spacing: 2 },
        {
          type: 1,
          components: [{ type: 2, style: 2, label: "In container" }],
        },
        {
          type: 9,
          components: [{ type: 10, content: "With a button accessory" }],
          accessory: {
            type: 2,
            style: 1,
            label: "Accessory",
            flow_source_id: "flow-2",
          },
        },
      ],
    },
  ],
});

const collapsibleMessage = parse({
  content: "",
  flags: 1 << 15,
  components: [
    {
      type: 24,
      items: [
        {
          label: "Rules",
          description: "Read these first",
          expanded: true,
          components: [
            { type: 10, content: "Be nice" },
            {
              type: 1,
              components: [
                { type: 2, style: 1, label: "OK", flow_source_id: "flow-3" },
              ],
            },
          ],
        },
      ],
    },
    {
      type: 17,
      components: [
        {
          type: 24,
          items: [{ label: "FAQ", components: [{ type: 10, content: "Hi" }] }],
        },
      ],
    },
  ],
});

const overflowMenuMessage = parse({
  content: "",
  flags: 1 << 15,
  components: [
    {
      type: 1,
      components: [
        { type: 2, style: 1, label: "OK", flow_source_id: "flow-4" },
        {
          type: 25,
          groups: [
            {
              label: "Manage",
              components: [
                {
                  type: 26,
                  style: 1,
                  label: "Edit",
                  description: "Change the text",
                  flow_source_id: "flow-5",
                },
                {
                  type: 26,
                  style: 2,
                  label: "Delete",
                  disabled: true,
                  flow_source_id: "flow-6",
                },
              ],
            },
            {
              components: [
                {
                  type: 26,
                  style: 3,
                  label: "Docs",
                  url: "https://kite.onl/docs",
                  flow_source_id: "flow-7",
                },
              ],
            },
          ],
        },
      ],
    },
    {
      type: 9,
      components: [{ type: 10, content: "Hi" }],
      accessory: {
        type: 25,
        groups: [
          {
            components: [
              { type: 26, style: 1, label: "Hide", flow_source_id: "flow-8" },
            ],
          },
        ],
      },
    },
  ],
});

const fixtures: [string, RestoredMessage][] = [
  ["empty message", emptyMessage],
  ["embeds with fields", embedMessage],
  ["v1 action rows", actionRowMessage],
  ["v2 container", componentsV2Message],
  ["v2 collapsibles", collapsibleMessage],
  ["v2 overflow menus", overflowMenuMessage],
];

/** Path of every array element in the payload, as a zod-style path. */
function elementPaths(value: unknown, path = "", inArray = false): string[] {
  if (Array.isArray(value)) {
    return value.flatMap((entry, i) =>
      elementPaths(entry, `${path}.${i}`, true)
    );
  }
  if (value && typeof value === "object") {
    const paths = inArray ? [path] : [];
    for (const [key, entry] of Object.entries(value)) {
      // attachments are plain values on the message node, not nodes
      if (key === "attachments") continue;
      paths.push(...elementPaths(entry, path ? `${path}.${key}` : key));
    }
    return paths;
  }
  return [];
}

function allNodeIds(state: DocumentData): NodeId[] {
  return Object.keys(state.nodes);
}

function subtree(state: DocumentData, id: NodeId): NodeId[] {
  const node = state.nodes[id] as Node;
  return [
    id,
    ...childSlots(node).flatMap((slot) =>
      childIds(node, slot).flatMap((childId) => subtree(state, childId))
    ),
  ];
}

describe("round trip", () => {
  for (const [name, message] of fixtures) {
    test(name, () => {
      expect(toMessage(fromMessage(message)).message).toEqual(message);
    });
  }
});

describe("round-tripped messages pass validation", () => {
  for (const [name, message] of fixtures) {
    test(name, () => {
      const res = messageSchema.safeParse(
        toMessage(fromMessage(message)).message
      );
      expect(res.error?.issues).toBeUndefined();
    });
  }
});

describe("pathToId", () => {
  for (const [name, message] of fixtures) {
    test(name, () => {
      const {
        message: payload,
        pathToId,
        idToPath,
      } = toMessage(fromMessage(message));

      for (const path of elementPaths(payload)) {
        expect(pathToId.has(path), `missing path ${path}`).toBe(true);
      }
      for (const [path, id] of pathToId) {
        expect(idToPath.get(id)).toBe(path);
      }
    });
  }
});

test("toMessage is memoized on the nodes object", () => {
  const state = fromMessage(embedMessage);
  expect(toMessage(state)).toBe(toMessage(state));
});

test("parents point at their children", () => {
  const state = fromMessage(componentsV2Message);

  for (const id of allNodeIds(state)) {
    const node = state.nodes[id];
    for (const slot of childSlots(node)) {
      for (const childId of childIds(node, slot)) {
        expect(state.nodes[childId].parentId).toBe(id);
      }
    }
  }
});

test("a message with no embeds or components has only the root", () => {
  const state = fromMessage(emptyMessage);
  expect(allNodeIds(state)).toEqual([state.rootId]);
});

test("subtree ids are unique", () => {
  const state = fromMessage(componentsV2Message);
  const ids = subtree(state, state.rootId);
  expect(new Set(ids).size).toBe(ids.length);
  expect(ids.length).toBe(allNodeIds(state).length);
});

test("rows saved without a type load as action rows", () => {
  const legacy = parse({
    content: "",
    components: [
      { id: 1, components: [{ id: 2, type: 2, style: 1, label: "Old" }] },
    ],
  });

  const { message } = toMessage(fromMessage(legacy));
  expect(message.components[0].type).toBe(1);
});

test("a section without an accessory is reported instead of faked", () => {
  const broken = parse({
    flags: 1 << 15,
    components: [{ type: 9, components: [{ type: 10, content: "text" }] }],
  });

  const { message } = toMessage(fromMessage(broken));
  const res = messageSchema.safeParse(message);

  expect(res.success).toBe(false);
  expect(res.error?.issues.map((i) => i.path.join("."))).toContain(
    "components.0.accessory"
  );
});

test("select menu limits default to 1 when left unset", () => {
  const { message } = toMessage(
    fromMessage(
      parse({
        content: "",
        components: [
          {
            type: 1,
            components: [
              { type: 3, max_values: 2, options: [{ label: "A", value: "a" }] },
            ],
          },
        ],
      })
    )
  );

  expect(message.components?.[0]).toMatchObject({
    components: [{ min_values: 1, max_values: 2 }],
  });
});

describe("select menu validation", () => {
  const withMenu = (menu: Record<string, unknown>, extra: unknown[] = []) =>
    messageSchema.safeParse(
      toMessage(
        fromMessage(
          parse({
            content: "",
            components: [
              {
                type: 1,
                components: [
                  {
                    type: 3,
                    options: [
                      { label: "A", value: "a" },
                      { label: "B", value: "b" },
                    ],
                    ...menu,
                  },
                  ...extra,
                ],
              },
            ],
          })
        )
      ).message
    );

  const paths = (res: ReturnType<typeof withMenu>) =>
    res.error?.issues.map((i) => i.path.join(".")) ?? [];

  test("a valid menu passes", () => {
    expect(paths(withMenu({ min_values: 1, max_values: 2 }))).toEqual([]);
  });

  test("max can't be below min or above the option count", () => {
    expect(paths(withMenu({ min_values: 2, max_values: 1 }))).toContain(
      "components.0.components.0.max_values"
    );
    expect(paths(withMenu({ max_values: 3 }))).toContain(
      "components.0.components.0.max_values"
    );
  });

  test("option values are required and unique", () => {
    expect(
      paths(
        withMenu({
          options: [
            { label: "A", value: "a" },
            { label: "B", value: "a" },
          ],
        })
      )
    ).toContain("components.0.components.0.options.1.value");

    expect(
      paths(withMenu({ options: [{ label: "A" }, { label: "B", value: "b" }] }))
    ).toContain("components.0.components.0.options.0.value");
  });

  test("a select menu has to be alone in its row", () => {
    expect(
      paths(withMenu({}, [{ type: 2, style: 1, label: "Click" }]))
    ).toContain("components.0.components");
  });
});

describe("user, role, mentionable and channel selects", () => {
  const roundTrip = (menu: Record<string, unknown>) =>
    toMessage(
      fromMessage(
        parse({
          content: "",
          components: [{ type: 1, components: [menu] }],
        })
      )
    ).message;

  test.each([5, 6, 7, 8])(
    "type %i keeps its type and has no options",
    (type) => {
      const message = roundTrip({ type, placeholder: "Pick", max_values: 3 });

      expect(message.components?.[0]).toMatchObject({
        components: [
          {
            type,
            placeholder: "Pick",
            min_values: 1,
            max_values: 3,
            options: [],
          },
        ],
      });
      expect(messageSchema.safeParse(message).success).toBe(true);
    }
  );

  test("a channel select keeps its channel types", () => {
    const message = roundTrip({ type: 8, channel_types: [0, 5] });

    expect(message.components?.[0]).toMatchObject({
      components: [{ type: 8, channel_types: [0, 5] }],
    });
  });

  test("options and channel types are dropped where they don't apply", () => {
    const message = roundTrip({
      type: 5,
      channel_types: [0],
      options: [{ label: "A", value: "a" }],
    });
    const menu = (message.components?.[0] as { components: unknown[] })
      .components[0];

    expect(menu).toMatchObject({ type: 5, options: [] });
    expect(menu).not.toHaveProperty("channel_types", [0]);
  });

  test("a string select still needs an option", () => {
    const res = messageSchema.safeParse(roundTrip({ type: 3, options: [] }));

    expect(res.error?.issues.map((i) => i.path.join("."))).toContain(
      "components.0.components.0.options"
    );
  });
});

describe("media validation", () => {
  const withFile = (url: string) =>
    messageSchema.safeParse(
      toMessage(
        fromMessage(
          parse({
            flags: 1 << 15,
            components: [{ type: 13, file: { url } }],
          })
        )
      ).message
    );

  test("attachment names can contain spaces", () => {
    expect(withFile("attachment://Screenshot 2026 at 10.00.png").success).toBe(
      true
    );
  });

  test("an attachment needs a name", () => {
    expect(withFile("attachment://").success).toBe(false);
  });
});

describe("parseMessageData", () => {
  test("sets the components v2 flag when v2 components are present", () => {
    const message = parse({
      components: [{ type: 17, components: [{ type: 10, content: "Hi" }] }],
    });
    expect(message.flags).toBe(1 << 15);
  });

  test("leaves classic messages without the flag", () => {
    expect(actionRowMessage.flags).toBeUndefined();
  });
});

describe("embed text limit", () => {
  const withEmbeds = (embeds: unknown[]) =>
    messageSchema.safeParse({ content: "", embeds });

  test("counts the text of all embeds together", () => {
    const res = withEmbeds([
      { description: "a".repeat(3500) },
      { description: "b".repeat(2000), fields: [{ name: "n", value: "v" }] },
      { title: "t".repeat(500) },
    ]);
    expect(res.success).toBe(false);
    expect(res.error?.issues.some((i) => i.path.join(".") === "embeds")).toBe(
      true
    );
  });

  test("allows exactly the limit", () => {
    expect(
      withEmbeds([
        { description: "a".repeat(4000) },
        { description: "b".repeat(2000) },
      ]).success
    ).toBe(true);
  });

  test("doesn't count placeholders", () => {
    expect(
      withEmbeds([
        { description: "a".repeat(4000) },
        { description: `${"b".repeat(2000)}{{user.name}}` },
      ]).success
    ).toBe(true);
  });
});

test("hex colors load as numbers and placeholders as text", () => {
  const restored = parse({
    embeds: [
      { description: "a", color: "#ff0000" },
      { description: "b", color: "{{arg('color')}}" },
    ],
  });
  expect(restored.embeds[0].color).toBe(0xff0000);
  expect(restored.embeds[1].color).toBe("{{arg('color')}}");
  expect(messageSchema.safeParse(restored).success).toBe(true);
});

describe("collapsible validation", () => {
  const collapsible = (item: object) =>
    messageSchema.safeParse(
      parse({ flags: 1 << 15, components: [{ type: 24, items: [item] }] })
    ).success;

  test("an item needs a label and a component", () => {
    expect(
      collapsible({ label: "A", components: [{ type: 10, content: "Hi" }] })
    ).toBe(true);
    expect(
      collapsible({ label: "", components: [{ type: 10, content: "Hi" }] })
    ).toBe(false);
    expect(collapsible({ label: "A", components: [] })).toBe(false);
  });

  test("what's in a collapsible counts towards the component limit", () => {
    const texts = Array.from({ length: 10 }, () => ({
      type: 10,
      content: "Hi",
    }));
    const items = Array.from({ length: 4 }, (_, i) => ({
      label: `Item ${i}`,
      components: texts,
    }));
    expect(
      messageSchema.safeParse(
        parse({ flags: 1 << 15, components: [{ type: 24, items }] })
      ).success
    ).toBe(false);
  });
});

describe("overflow menu validation", () => {
  const item = (i: number) => ({ type: 26, style: 1, label: `Item ${i}` });
  const valid = (components: object[], flags = 1 << 15) =>
    messageSchema.safeParse(parse({ flags, components })).success;
  const row = (menu: object) => [{ type: 1, components: [menu] }];

  test("a menu has at most 8 items across its groups", () => {
    const groups = (sizes: number[]) => ({
      type: 25,
      groups: sizes.map((n) => ({
        components: Array.from({ length: n }, (_, i) => item(i)),
      })),
    });
    expect(valid(row(groups([4, 4])))).toBe(true);
    expect(valid(row(groups([4, 5])))).toBe(false);
    expect(valid(row(groups([])))).toBe(false);
    expect(valid(row(groups([0])))).toBe(false);
  });

  test("a link item needs a URL", () => {
    const menu = (extra: object) => ({
      type: 25,
      groups: [{ components: [{ ...item(1), style: 3, ...extra }] }],
    });
    expect(valid(row(menu({ url: "https://kite.onl" })))).toBe(true);
    expect(valid(row(menu({})))).toBe(false);
  });

  test("a menu can't share a row with a select menu", () => {
    const menu = { type: 25, groups: [{ components: [item(1)] }] };
    const select = {
      type: 3,
      options: [{ label: "A", value: "a" }],
    };
    expect(valid([{ type: 1, components: [menu, select] }])).toBe(false);
  });

  test("menus need components v2", () => {
    const menu = { type: 25, groups: [{ components: [item(1)] }] };
    expect(valid(row(menu), 0)).toBe(false);
  });
});
