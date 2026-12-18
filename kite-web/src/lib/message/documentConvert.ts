import type { z } from "zod";
import type {
  EmbedField,
  Message,
  MessageComponent,
  MessageComponentAccessory,
  MessageComponentActionRow,
  MessageComponentButton,
  MessageComponentCollapsible,
  MessageComponentCollapsibleChild,
  MessageComponentCollapsibleItem,
  MessageComponentContainer,
  MessageComponentContainerChild,
  MessageComponentFile,
  MessageComponentMediaGallery,
  MessageComponentMediaGalleryItem,
  MessageComponentMenuGroup,
  MessageComponentMenuItem,
  MessageComponentOverflowMenu,
  MessageComponentSection,
  MessageComponentSelectMenu,
  MessageComponentSelectMenuOption,
  MessageComponentSeparator,
  MessageComponentTextDisplay,
  MessageComponentThumbnail,
  MessageEmbed,
} from "./schema";
import {
  parseMessageData,
  type messageSchema as restoreMessageSchema,
} from "./schemaRestore";
import { getUniqueId } from "@/lib/utils";
import type { DocumentData, Node, NodeId } from "./document";

/** A message as the lenient restore schema parses it, which is what the editor loads. */
export type RestoredMessage = z.infer<typeof restoreMessageSchema>;

type RestoredComponent = RestoredMessage["components"][number];
type RestoredEmbed = RestoredMessage["embeds"][number];
type RestoredSection = Extract<RestoredComponent, { type: 9 }>;
type RestoredGalleryItem = Extract<
  RestoredComponent,
  { type: 12 }
>["items"][number];
type RestoredCollapsibleItem = Extract<
  RestoredComponent,
  { type: 24 }
>["items"][number];
type RestoredOverflowMenu = Extract<
  Extract<RestoredComponent, { type: 1 }>["components"][number],
  { type: 25 }
>;
type RestoredMenuGroup = RestoredOverflowMenu["groups"][number];
type RestoredMenuItem = RestoredMenuGroup["components"][number];
type RestoredSelectMenuOption = Extract<
  Extract<RestoredComponent, { type: 1 }>["components"][number],
  { options: unknown }
>["options"][number];

/** Names the array on the parent that a child sits in. */
export type ChildSlot =
  | "embeds"
  | "components"
  | "fields"
  | "options"
  | "items"
  | "groups"
  | "accessory";

export function childSlots(node: Node): ChildSlot[] {
  switch (node.type) {
    case "message":
      return ["embeds", "components"];
    case "embed":
      return ["fields"];
    case "actionRow":
    case "container":
    case "collapsibleItem":
    case "menuGroup":
      return ["components"];
    case "overflowMenu":
      return ["groups"];
    case "section":
      return ["components", "accessory"];
    case "selectMenu":
      return ["options"];
    case "mediaGallery":
    case "collapsible":
      return ["items"];
    default:
      return [];
  }
}

export function childIds(node: Node | undefined, slot: ChildSlot): NodeId[] {
  if (!node) return [];

  switch (node.type) {
    case "message":
      if (slot === "embeds") return node.embedIds;
      if (slot === "components") return node.componentIds;
      return [];
    case "embed":
      return slot === "fields" ? node.fieldIds : [];
    case "actionRow":
    case "container":
    case "collapsibleItem":
    case "menuGroup":
      return slot === "components" ? node.childIds : [];
    case "overflowMenu":
      return slot === "groups" ? node.groupIds : [];
    case "section":
      if (slot === "components") return node.childIds;
      if (slot === "accessory")
        return node.accessoryId ? [node.accessoryId] : [];
      return [];
    case "selectMenu":
      return slot === "options" ? node.optionIds : [];
    case "mediaGallery":
    case "collapsible":
      return slot === "items" ? node.itemIds : [];
    default:
      return [];
  }
}

export function setChildIds(node: Node, slot: ChildSlot, ids: NodeId[]) {
  switch (node.type) {
    case "message":
      if (slot === "embeds") node.embedIds = ids;
      if (slot === "components") node.componentIds = ids;
      return;
    case "embed":
      if (slot === "fields") node.fieldIds = ids;
      return;
    case "actionRow":
    case "container":
    case "collapsibleItem":
    case "menuGroup":
      if (slot === "components") node.childIds = ids;
      return;
    case "overflowMenu":
      if (slot === "groups") node.groupIds = ids;
      return;
    case "section":
      if (slot === "components") node.childIds = ids;
      if (slot === "accessory") node.accessoryId = ids[0] ?? null;
      return;
    case "selectMenu":
      if (slot === "options") node.optionIds = ids;
      return;
    case "mediaGallery":
    case "collapsible":
      if (slot === "items") node.itemIds = ids;
      return;
    default:
  }
}

export function fromMessage(message: RestoredMessage): DocumentData {
  const nodes: Record<NodeId, Node> = {};

  function nodeId(): NodeId {
    let id = getUniqueId().toString();
    while (id in nodes) {
      id = getUniqueId().toString();
    }
    // Reserve the id, the caller fills the node in once its children are built.
    nodes[id] = undefined as unknown as Node;
    return id;
  }

  function addField(field: EmbedField, parentId: NodeId): NodeId {
    const id = nodeId();
    nodes[id] = {
      type: "embedField",
      id,
      parentId,
      discordId: field.id,
      name: field.name,
      value: field.value,
      inline: field.inline,
    };
    return id;
  }

  function addEmbed(embed: RestoredEmbed, parentId: NodeId): NodeId {
    const id = nodeId();
    const fieldIds = embed.fields.map((field) => addField(field, id));
    nodes[id] = {
      type: "embed",
      id,
      parentId,
      discordId: embed.id,
      title: embed.title,
      description: embed.description,
      url: embed.url,
      timestamp: embed.timestamp,
      timestamp_now: embed.timestamp_now || undefined,
      color: embed.color,
      footer: embed.footer,
      author: embed.author,
      provider: embed.provider,
      image: embed.image,
      thumbnail: embed.thumbnail,
      fieldIds,
    };
    return id;
  }

  function addOption(
    option: RestoredSelectMenuOption,
    parentId: NodeId
  ): NodeId {
    const id = nodeId();
    nodes[id] = {
      type: "selectOption",
      id,
      parentId,
      discordId: option.id,
      label: option.label,
      value: option.value,
      description: option.description,
      emoji: option.emoji,
      default: option.default,
    };
    return id;
  }

  function addGalleryItem(item: RestoredGalleryItem, parentId: NodeId): NodeId {
    const id = nodeId();
    nodes[id] = {
      type: "mediaGalleryItem",
      id,
      parentId,
      discordId: item.id,
      media: item.media,
      description: item.description,
      spoiler: item.spoiler,
    };
    return id;
  }

  function addCollapsibleItem(
    item: RestoredCollapsibleItem,
    parentId: NodeId
  ): NodeId {
    const id = nodeId();
    const childIds = item.components.map((child) => addComponent(child, id));
    nodes[id] = {
      type: "collapsibleItem",
      id,
      parentId,
      discordId: item.id,
      label: item.label,
      description: item.description,
      expanded: item.expanded,
      childIds,
    };
    return id;
  }

  function addMenuItem(item: RestoredMenuItem, parentId: NodeId): NodeId {
    const id = nodeId();
    nodes[id] = {
      type: "menuItem",
      id,
      parentId,
      discordId: item.id,
      style: item.style,
      label: item.label,
      description: item.description,
      emoji: item.emoji,
      url: item.url,
      disabled: item.disabled,
      flow_source_id: item.flow_source_id,
    };
    return id;
  }

  function addMenuGroup(group: RestoredMenuGroup, parentId: NodeId): NodeId {
    const id = nodeId();
    const childIds = group.components.map((item) => addMenuItem(item, id));
    nodes[id] = {
      type: "menuGroup",
      id,
      parentId,
      discordId: group.id,
      label: group.label,
      childIds,
    };
    return id;
  }

  function addComponent(
    component:
      | RestoredComponent
      | NonNullable<RestoredSection["accessory"]>
      | Extract<RestoredComponent, { type: 1 }>["components"][number],
    parentId: NodeId
  ): NodeId {
    const id = nodeId();

    switch (component.type) {
      case 1: {
        const childIds = component.components.map((child) =>
          addComponent(child, id)
        );
        nodes[id] = {
          type: "actionRow",
          id,
          parentId,
          discordId: component.id,
          childIds,
        };
        break;
      }
      case 2:
        nodes[id] = {
          type: "button",
          id,
          parentId,
          discordId: component.id,
          style: component.style,
          label: component.label,
          emoji: component.emoji,
          url: component.style === 5 ? component.url : undefined,
          disabled: component.disabled,
          flow_source_id: component.flow_source_id,
        };
        break;
      case 3:
      case 5:
      case 6:
      case 7:
      case 8: {
        // Only string selects have options, Discord fills in the others.
        const optionIds =
          component.type === 3
            ? component.options.map((option) => addOption(option, id))
            : [];
        nodes[id] = {
          type: "selectMenu",
          id,
          parentId,
          discordId: component.id,
          select_type: component.type === 3 ? undefined : component.type,
          channel_types:
            component.type === 8 ? component.channel_types : undefined,
          placeholder: component.placeholder,
          min_values: component.min_values,
          max_values: component.max_values,
          disabled: component.disabled,
          optionIds,
          flow_source_id: component.flow_source_id,
        };
        break;
      }
      case 9: {
        const childIds = component.components.map((child) =>
          addComponent(child, id)
        );
        const accessoryId = component.accessory
          ? addComponent(component.accessory, id)
          : null;
        nodes[id] = {
          type: "section",
          id,
          parentId,
          discordId: component.id,
          childIds,
          accessoryId,
        };
        break;
      }
      case 10:
        nodes[id] = {
          type: "textDisplay",
          id,
          parentId,
          discordId: component.id,
          content: component.content,
        };
        break;
      case 11:
        nodes[id] = {
          type: "thumbnail",
          id,
          parentId,
          discordId: component.id,
          media: component.media,
          description: component.description,
          spoiler: component.spoiler,
          size: component.size,
        };
        break;
      case 12: {
        const itemIds = component.items.map((item) => addGalleryItem(item, id));
        nodes[id] = {
          type: "mediaGallery",
          id,
          parentId,
          discordId: component.id,
          itemIds,
        };
        break;
      }
      case 13:
        nodes[id] = {
          type: "file",
          id,
          parentId,
          discordId: component.id,
          file: component.file,
          spoiler: component.spoiler,
        };
        break;
      case 14:
        nodes[id] = {
          type: "separator",
          id,
          parentId,
          discordId: component.id,
          divider: component.divider,
          spacing: component.spacing,
        };
        break;
      case 17: {
        const childIds = component.components.map((child) =>
          addComponent(child, id)
        );
        nodes[id] = {
          type: "container",
          id,
          parentId,
          discordId: component.id,
          accent_color: component.accent_color,
          spoiler: component.spoiler,
          childIds,
        };
        break;
      }
      case 25: {
        const groupIds = component.groups.map((group) =>
          addMenuGroup(group, id)
        );
        nodes[id] = {
          type: "overflowMenu",
          id,
          parentId,
          discordId: component.id,
          groupIds,
        };
        break;
      }
      case 24: {
        const itemIds = component.items.map((item) =>
          addCollapsibleItem(item, id)
        );
        nodes[id] = {
          type: "collapsible",
          id,
          parentId,
          discordId: component.id,
          itemIds,
        };
        break;
      }
    }

    return id;
  }

  const rootId = nodeId();
  const embedIds = message.embeds.map((embed) => addEmbed(embed, rootId));
  const componentIds = message.components.map((component) =>
    addComponent(component, rootId)
  );

  nodes[rootId] = {
    type: "message",
    id: rootId,
    parentId: null,
    discordId: getUniqueId(),
    content: message.content,
    username: message.username,
    avatar_url: message.avatar_url,
    tts: message.tts,
    thread_name: message.thread_name,
    flags: message.flags,
    allowed_mentions: message.allowed_mentions,
    attachments: message.attachments,
    embedIds,
    componentIds,
  };

  return { nodes, rootId };
}

export interface ConvertedMessage {
  message: Message;
  /** `"embeds.0.fields.2"` and the like, as used by the validation store. */
  pathToId: Map<string, NodeId>;
  idToPath: Map<NodeId, string>;
}

const cache = new WeakMap<
  Record<NodeId, Node>,
  { rootId: NodeId; converted: ConvertedMessage }
>();

/**
 * Builds the message payload from the document, along with the mapping between
 * node ids and the zod issue paths for that payload. Memoized on the `nodes`
 * object, which immer replaces on every change.
 */
export function toMessage(state: DocumentData): ConvertedMessage {
  const cached = cache.get(state.nodes);
  if (cached && cached.rootId === state.rootId) {
    return cached.converted;
  }

  const pathToId = new Map<string, NodeId>();
  const idToPath = new Map<NodeId, string>();

  function record(id: NodeId, path: string) {
    pathToId.set(path, id);
    idToPath.set(id, path);
  }

  function node(id: NodeId): Node | undefined {
    return state.nodes[id];
  }

  function embedField(id: NodeId, path: string): EmbedField {
    const field = node(id);
    if (field?.type !== "embedField") throw new Error(`not a field: ${id}`);

    record(id, path);
    return {
      id: field.discordId,
      name: field.name,
      value: field.value,
      inline: field.inline,
    };
  }

  function embed(id: NodeId, path: string): MessageEmbed {
    const embedNode = node(id);
    if (embedNode?.type !== "embed") throw new Error(`not an embed: ${id}`);

    record(id, path);
    return {
      id: embedNode.discordId,
      title: embedNode.title,
      description: embedNode.description,
      url: embedNode.url,
      timestamp: embedNode.timestamp,
      timestamp_now: embedNode.timestamp_now || undefined,
      color: embedNode.color,
      footer: embedNode.footer,
      author: embedNode.author,
      provider: embedNode.provider,
      image: embedNode.image,
      thumbnail: embedNode.thumbnail,
      fields: embedNode.fieldIds.map((fieldId, i) =>
        embedField(fieldId, `${path}.fields.${i}`)
      ),
    };
  }

  function selectOption(
    id: NodeId,
    path: string
  ): MessageComponentSelectMenuOption {
    const option = node(id);
    if (option?.type !== "selectOption")
      throw new Error(`not an option: ${id}`);

    record(id, path);
    return {
      id: option.discordId,
      label: option.label,
      // Left empty rather than undefined so validation points at the input.
      value: option.value ?? "",
      description: option.description,
      emoji: option.emoji,
      default: option.default,
    };
  }

  function galleryItem(
    id: NodeId,
    path: string
  ): MessageComponentMediaGalleryItem {
    const item = node(id);
    if (item?.type !== "mediaGalleryItem")
      throw new Error(`not a gallery item: ${id}`);

    record(id, path);
    return {
      id: item.discordId,
      media: item.media,
      description: item.description,
      spoiler: item.spoiler,
    };
  }

  function collapsibleItem(
    id: NodeId,
    path: string
  ): MessageComponentCollapsibleItem {
    const item = node(id);
    if (item?.type !== "collapsibleItem")
      throw new Error(`not a collapsible item: ${id}`);

    record(id, path);
    return {
      id: item.discordId,
      label: item.label,
      description: item.description,
      expanded: item.expanded,
      components: item.childIds.map(
        (childId, i) =>
          component(
            childId,
            `${path}.components.${i}`
          ) as MessageComponentCollapsibleChild
      ),
    };
  }

  function menuItem(id: NodeId, path: string): MessageComponentMenuItem {
    const item = node(id);
    if (item?.type !== "menuItem") throw new Error(`not a menu item: ${id}`);

    record(id, path);
    return {
      id: item.discordId,
      type: 26,
      style: item.style,
      label: item.label,
      description: item.description,
      emoji: item.emoji,
      // Kept while the style is switched, but only a link item sends it.
      url: item.style === 3 ? item.url : undefined,
      disabled: item.disabled,
      flow_source_id: item.flow_source_id,
    };
  }

  function menuGroup(id: NodeId, path: string): MessageComponentMenuGroup {
    const group = node(id);
    if (group?.type !== "menuGroup") throw new Error(`not a menu group: ${id}`);

    record(id, path);
    return {
      id: group.discordId,
      label: group.label,
      components: group.childIds.map((childId, i) =>
        menuItem(childId, `${path}.components.${i}`)
      ),
    };
  }

  function component(
    id: NodeId,
    path: string
  ):
    | MessageComponent
    | MessageComponentButton
    | MessageComponentSelectMenu
    | MessageComponentThumbnail
    | MessageComponentOverflowMenu {
    const componentNode = node(id);
    if (!componentNode) throw new Error(`unknown node: ${id}`);

    record(id, path);

    switch (componentNode.type) {
      case "actionRow":
        return {
          id: componentNode.discordId,
          type: 1,
          components: componentNode.childIds.map(
            (childId, i) =>
              component(childId, `${path}.components.${i}`) as
                | MessageComponentButton
                | MessageComponentSelectMenu
                | MessageComponentOverflowMenu
          ),
        } satisfies MessageComponentActionRow;
      case "button":
        return componentNode.style === 5
          ? ({
              id: componentNode.discordId,
              type: 2,
              style: 5,
              label: componentNode.label,
              emoji: componentNode.emoji,
              url: componentNode.url ?? "",
              disabled: componentNode.disabled,
              flow_source_id: componentNode.flow_source_id,
            } satisfies MessageComponentButton)
          : ({
              id: componentNode.discordId,
              type: 2,
              style: componentNode.style,
              label: componentNode.label,
              emoji: componentNode.emoji,
              disabled: componentNode.disabled,
              flow_source_id: componentNode.flow_source_id,
            } satisfies MessageComponentButton);
      case "selectMenu": {
        const selectType = componentNode.select_type ?? 3;
        return {
          id: componentNode.discordId,
          type: selectType,
          placeholder: componentNode.placeholder,
          // Discord treats a missing limit as 1, but the backend can only
          // leave both out, so a lone limit would otherwise be sent as 0.
          min_values: componentNode.min_values ?? 1,
          max_values: componentNode.max_values ?? 1,
          disabled: componentNode.disabled,
          // Options of a string select are kept while the type is switched,
          // but only a string select sends them.
          options:
            selectType === 3
              ? componentNode.optionIds.map((optionId, i) =>
                  selectOption(optionId, `${path}.options.${i}`)
                )
              : [],
          channel_types:
            selectType === 8 && componentNode.channel_types?.length
              ? componentNode.channel_types
              : undefined,
          flow_source_id: componentNode.flow_source_id,
        } satisfies MessageComponentSelectMenu;
      }
      case "section": {
        const accessory =
          componentNode.accessoryId &&
          (component(
            componentNode.accessoryId,
            `${path}.accessory`
          ) as MessageComponentAccessory);

        // A section always carries an accessory in the schema. A missing one is
        // left out so validation reports it instead of the payload faking one.
        return {
          id: componentNode.discordId,
          type: 9,
          components: componentNode.childIds.map(
            (childId, i) =>
              component(
                childId,
                `${path}.components.${i}`
              ) as MessageComponentTextDisplay
          ),
          ...(accessory ? { accessory } : {}),
        } as MessageComponentSection;
      }
      case "textDisplay":
        return {
          id: componentNode.discordId,
          type: 10,
          content: componentNode.content,
        } satisfies MessageComponentTextDisplay;
      case "thumbnail":
        return {
          id: componentNode.discordId,
          type: 11,
          media: componentNode.media,
          description: componentNode.description,
          spoiler: componentNode.spoiler,
          size: componentNode.size,
        } satisfies MessageComponentThumbnail;
      case "mediaGallery":
        return {
          id: componentNode.discordId,
          type: 12,
          items: componentNode.itemIds.map((itemId, i) =>
            galleryItem(itemId, `${path}.items.${i}`)
          ),
        } satisfies MessageComponentMediaGallery;
      case "file":
        return {
          id: componentNode.discordId,
          type: 13,
          file: componentNode.file,
          spoiler: componentNode.spoiler,
        } satisfies MessageComponentFile;
      case "separator":
        return {
          id: componentNode.discordId,
          type: 14,
          divider: componentNode.divider,
          spacing: componentNode.spacing,
        } satisfies MessageComponentSeparator;
      case "container":
        return {
          id: componentNode.discordId,
          type: 17,
          accent_color: componentNode.accent_color,
          spoiler: componentNode.spoiler,
          components: componentNode.childIds.map(
            (childId, i) =>
              component(
                childId,
                `${path}.components.${i}`
              ) as MessageComponentContainerChild
          ),
        } satisfies MessageComponentContainer;
      case "overflowMenu":
        return {
          id: componentNode.discordId,
          type: 25,
          groups: componentNode.groupIds.map((groupId, i) =>
            menuGroup(groupId, `${path}.groups.${i}`)
          ),
        } satisfies MessageComponentOverflowMenu;
      case "collapsible":
        return {
          id: componentNode.discordId,
          type: 24,
          items: componentNode.itemIds.map((itemId, i) =>
            collapsibleItem(itemId, `${path}.items.${i}`)
          ),
        } satisfies MessageComponentCollapsible;
      default:
        throw new Error(`not a component: ${id}`);
    }
  }

  const root = state.nodes[state.rootId];
  if (root?.type !== "message") {
    throw new Error(`document root is not a message: ${state.rootId}`);
  }

  record(root.id, "");

  const message: Message = {
    content: root.content,
    username: root.username,
    avatar_url: root.avatar_url,
    tts: root.tts,
    thread_name: root.thread_name,
    flags: root.flags,
    allowed_mentions: root.allowed_mentions,
    attachments: root.attachments,
    embeds: root.embedIds.map((id, i) => embed(id, `embeds.${i}`)),
    components: root.componentIds.map(
      (id, i) => component(id, `components.${i}`) as MessageComponent
    ),
  };

  const converted = { message, pathToId, idToPath };
  cache.set(state.nodes, { rootId: state.rootId, converted });
  return converted;
}

// parsePreviewMessage is the message of stored data to show in a preview, or
// null if it isn't one. It's read like the editor reads it, so messages that
// don't pass validation, like ones saved before a rule was added, still show.
export function parsePreviewMessage(data: unknown): Message | null {
  try {
    return toMessage(fromMessage(parseMessageData(data))).message;
  } catch {
    return null;
  }
}
