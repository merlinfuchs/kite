import { readdirSync } from "node:fs";
import { nodeVariableIds } from "./variableIds";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { messageSchema } from "../message/schema";
import { getTemplates, templateFiles } from "./templateFiles";
import { parameterKeys, referencedParameters } from "./parameters";
import {
  featuredTemplates,
  formatParameterValue,
  maxParameterOptions,
  parameterValueFits,
  Template,
  templateParameterSchema,
  templateFileSchema,
  TemplateFile,
} from "./templates";

function templateFlows(file: TemplateFile) {
  return [
    ...file.commands.map((c) => c.flow_source),
    ...file.event_listeners.map((l) => l.flow_source),
    ...(file.messages ?? []).flatMap((m) => Object.values(m.flow_sources)),
  ];
}

// The strings in the blocks and messages of a template, with the path to
// each.
function blockStrings(file: TemplateFile) {
  const flows = templateFlows(file);
  const res: { path: string; value: string }[] = [];
  const walk = (value: unknown, path: string) => {
    if (typeof value === "string") res.push({ path, value });
    else if (Array.isArray(value))
      value.forEach((v, i) => walk(v, `${path}.${i}`));
    else if (value && typeof value === "object") {
      for (const [key, v] of Object.entries(value)) walk(v, `${path}.${key}`);
    }
  };
  for (const flow of flows) {
    for (const node of flow.nodes) walk(node.data, node.id);
  }
  for (const message of file.messages ?? []) {
    walk(message.data, message.id);
    if (message.send_to) walk(message.send_to, `${message.id}.send_to`);
  }
  return res;
}

// Files that don't match the format fail their own test below.
const files = templateFiles.flatMap((file) => {
  const res = templateFileSchema.safeParse(file);
  return res.success ? [res.data] : [];
});

describe("templates", () => {
  it("match the file embedded in the service", async () => {
    // Without usage, which is only for the credit calculator of the pricing
    // page.
    const installed = (templateFiles as TemplateFile[]).map((t) => ({
      id: t.id,
      version: t.version,
      name: t.name,
      description: t.description,
      icon: t.icon,
      category: t.category,
      about: t.about,
      faq: t.faq,
      setup: t.setup ?? [],
      ...(t.shared_bot ? { shared_bot: true } : {}),
      ...(t.shared_bot_about ? { shared_bot_about: t.shared_bot_about } : {}),
      ...(t.intents ? { intents: t.intents } : {}),
      parameters: t.parameters,
      commands: t.commands,
      event_listeners: t.event_listeners,
      messages: t.messages ?? [],
      variables: t.variables ?? [],
      changelog: t.changelog ?? [],
    }));
    await expect(JSON.stringify(installed, null, 2) + "\n").toMatchFileSnapshot(
      "../../../../kite-service/internal/core/bundle/templates.json"
    );
  });

  it("match the template file format", () => {
    for (const file of templateFiles) {
      const res = templateFileSchema.safeParse(file);
      expect(res.error?.issues, (file as TemplateFile).id).toBeUndefined();
    }
  });

  it("validates dropdown parameter options and defaults", () => {
    const parameter = {
      key: "choice",
      label: "Choice",
      description: "Pick one",
      type: "dropdown",
      required: true,
      options: [
        { label: "First choice", value: "first" },
        { label: "Second choice", value: "second" },
      ],
    };

    expect(
      templateParameterSchema.safeParse({
        ...parameter,
        default: "first",
      }).success
    ).toBe(true);
    expect(
      templateParameterSchema.safeParse({
        ...parameter,
        options: [
          { label: "First choice", value: "same" },
          { label: "Second choice", value: "same" },
        ],
      }).success
    ).toBe(false);
    expect(
      templateParameterSchema.safeParse({
        ...parameter,
        options: [],
      }).success
    ).toBe(false);
    expect(
      templateParameterSchema.safeParse({
        ...parameter,
        default: "missing",
      }).success
    ).toBe(false);
    // The service compares values as they are, so they aren't trimmed.
    expect(
      templateParameterSchema.parse({
        ...parameter,
        options: [{ label: "Fast", value: "fast " }],
        default: "fast ",
      }).options
    ).toEqual([{ label: "Fast", value: "fast " }]);
    expect(
      templateParameterSchema.safeParse({
        ...parameter,
        options: [{ label: "Blank", value: "  " }],
      }).success
    ).toBe(false);
    expect(
      templateParameterSchema.safeParse({
        ...parameter,
        options: Array.from({ length: maxParameterOptions + 1 }, (_, i) => ({
          label: `Option ${i}`,
          value: `${i}`,
        })),
      }).success
    ).toBe(false);

    // Values are shown as their label, and a removed option doesn't fit.
    expect(formatParameterValue(parameter, "second")).toBe("Second choice");
    expect(parameterValueFits(parameter, "second")).toBe(true);
    expect(parameterValueFits(parameter, "removed")).toBe(false);
    expect(parameterValueFits(parameter, "")).toBe(true);
  });

  // Apps see the notes when they update, so every new version needs some.
  it("have notes for every version after the first", () => {
    for (const file of templateFiles as TemplateFile[]) {
      const versions = (file.changelog ?? []).map((c) => c.version);
      const expected = Array.from(
        { length: file.version - 1 },
        (_, i) => file.version - i
      );
      expect(versions, file.id).toEqual(expected);
    }
  });

  it("have unique ids", () => {
    const ids = getTemplates().map((t) => t.id);
    expect(new Set(ids).size).toBe(ids.length);
  });

  // The keys match what an app installed to a later version of the template.
  it("have unique item keys", () => {
    for (const template of getTemplates()) {
      const keys = [
        ...template.commands,
        ...template.eventListeners,
        ...template.messages,
        ...template.variables,
      ].map((item) => item.key);
      expect(new Set(keys).size, template.id).toBe(keys.length);
    }
  });

  it("only use their own parameters, and all of them", () => {
    for (const file of files) {
      const declared = file.parameters.map((p) => p.key);
      const used = new Set([
        ...templateFlows(file).flatMap((flow) => referencedParameters(flow)),
        ...(file.messages ?? []).flatMap((m) => (m.send_to ? [m.send_to] : [])),
      ]);
      expect(
        [...used].filter((key) => !declared.includes(key)),
        file.id
      ).toEqual([]);
      expect(
        declared.filter((key) => !used.has(key)),
        file.id
      ).toEqual([]);
    }
  });

  // An ID typed into a block only exists in the server it was copied from, it
  // has to be a parameter instead.
  it("have no Discord IDs in their blocks", () => {
    for (const file of files) {
      const ids = blockStrings(file).filter((s) =>
        /\b\d{17,20}\b/.test(s.value)
      );
      expect(ids, file.id).toEqual([]);
    }
  });

  it("have messages the message editor accepts", () => {
    for (const file of files) {
      for (const message of file.messages ?? []) {
        const res = messageSchema.safeParse(message.data);
        expect(res.error?.issues ?? [], message.id).toEqual([]);
      }
    }
  });

  // Blocks can only use the messages that are added along with them.
  it("only use their own messages", () => {
    for (const file of files) {
      const ids = (file.messages ?? []).map((m) => m.id);
      const used = templateFlows(file).flatMap((flow) =>
        flow.nodes.flatMap((n) =>
          typeof n.data.message_template_id === "string"
            ? [n.data.message_template_id]
            : []
        )
      );
      expect(
        used.filter((id) => !ids.includes(id)),
        file.id
      ).toEqual([]);
    }
  });

  // Blocks can only use the variables that are added along with them.
  it("only use their own variables, and all of them", () => {
    for (const file of files) {
      const ids = (file.variables ?? []).map((v) => v.id);
      const used = new Set(
        templateFlows(file).flatMap((flow) =>
          flow.nodes.flatMap((n) => nodeVariableIds(n.data))
        )
      );
      expect(
        [...used].filter((id) => !ids.includes(id)),
        file.id
      ).toEqual([]);
      expect(
        ids.filter((id) => !used.has(id)),
        file.id
      ).toEqual([]);
    }
  });

  it("post messages in channel parameters", () => {
    for (const file of files) {
      for (const message of file.messages ?? []) {
        if (!message.send_to) continue;
        const parameter = file.parameters.find(
          (p) => p.key === message.send_to
        );
        expect(parameter?.type, message.id).toBe("channel");
      }
    }
  });

  // Only flows have parameters, the content of a message can't use them yet.
  it("have no parameters in their messages", () => {
    for (const file of files) {
      for (const message of file.messages ?? []) {
        expect(parameterKeys(JSON.stringify(message.data)), message.id).toEqual(
          []
        );
      }
    }
  });
});

describe("marketplace", () => {
  // Templates are at /marketplace/<id>, next to pages like a future
  // /marketplace/browse, which would win. Users' bundles have random IDs of
  // 16 characters, so only official templates can clash.
  it("has no template with the name of one of its pages", () => {
    for (const dir of ["marketplace", "apps/[appId]/marketplace"]) {
      const pages = readdirSync(join(__dirname, "../../pages", dir)).map(
        (name) => name.replace(/\.tsx$/, "")
      );
      for (const template of getTemplates()) {
        expect(pages, `${dir}/${template.id}`).not.toContain(template.id);
      }
    }
  });

  it("features staff picks and featurable templates of users, one per creator", () => {
    const official = getTemplates();
    const user = (
      id: string,
      picked: Partial<Template> = { featurable: true },
      creator = id
    ): Template => ({
      ...official[0]!,
      id,
      listed: true,
      ...picked,
      author: {
        kind: "user",
        discordId: creator,
        name: creator,
        username: creator,
        avatarUrl: "",
      },
    });
    const templates = [
      ...official.map((t) => ({ ...t, featurable: true })),
      user("a"),
      user("b", { staffPick: true }),
      user("c"),
      user("c2", { featurable: true }, "c"),
      user("d"),
      user("plain", {}),
      user("unlisted", { featurable: true, listed: false }),
    ];

    const featured = featuredTemplates(templates, 20000);
    expect(featured).toHaveLength(3);
    expect(featured.every((t) => t.author.kind === "user")).toBe(true);
    expect(featured.map((t) => t.id)).not.toContain("plain");
    expect(featured.map((t) => t.id)).not.toContain("unlisted");
    const creators = featured.map((t) =>
      t.author.kind === "user" ? t.author.discordId : ""
    );
    expect(new Set(creators).size).toBe(3);
    expect(featuredTemplates(templates, 20000)).toEqual(featured);
    const days = new Set(
      [20000, 20001, 20002, 20003].map((day) =>
        featuredTemplates(templates, day)
          .map((t) => t.id)
          .join()
      )
    );
    expect(days.size).toBeGreaterThan(1);

    // Nothing is featured while no user's was picked or found good enough.
    expect(featuredTemplates([...official, user("plain", {})], 20000)).toEqual(
      []
    );
  });
});
