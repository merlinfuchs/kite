import { z } from "zod";
import "../zodConfig";
import { getUniqueId } from "@/lib/utils";
import { FlagIsComponentsV2 } from "@/lib/types/message.gen";

const VARIABLE_RE = new RegExp("\\{\\{[^}]+\\}\\}");

const HOSTNAME_RE = new RegExp("localhost|\\.[a-zA-Z]{2,}$");
const URL_PROTOCOLS = ["http:", "https:", "discord:", "attachment:"];
const urlRefinement: [(v: string) => boolean, string] = [
  (v) => {
    if (v.match(VARIABLE_RE)) return true;

    try {
      const url = new URL(v);
      return (
        URL_PROTOCOLS.includes(url.protocol) &&
        !!url.hostname.match(HOSTNAME_RE)
      );
    } catch {
      return false;
    }
  },
  "Invalid URL",
];

const IMAGE_PATH_RE = new RegExp("\\.(png|jpg|jpeg|webp|gif)$");
const imageUrlRefinement: [(v: string) => boolean, string] = [
  (v) => {
    if (v.match(VARIABLE_RE)) return true;

    try {
      const url = new URL(v);
      return !!url.hostname.match(HOSTNAME_RE); // && !!url.pathname.match(IMAGE_PATH_RE) TODO: make better image url regex
    } catch {
      return false;
    }
  },
  "Invalid image URL",
];

export const uniqueIdSchema = z.number();

export type UniqueId = z.infer<typeof uniqueIdSchema>;

export const embedFooterTextSchema = z.optional(z.string().max(2048));

export type EmbedFooterText = z.infer<typeof embedFooterTextSchema>;

export const embedFooterIconUrlSchema = z.optional(
  z.string().refine(...imageUrlRefinement)
);

export type EmbedFooterIconUrl = z.infer<typeof embedFooterIconUrlSchema>;

export const embedFooterSchema = z.optional(
  z.object({
    text: embedFooterTextSchema,
    icon_url: embedFooterIconUrlSchema,
  })
);

export type EmbedFooter = z.infer<typeof embedFooterSchema>;

export const embedImageUrlSchema = z.optional(
  z.string().refine(...urlRefinement)
);

export type EmbedImageUrl = z.infer<typeof embedImageUrlSchema>;

export const embedImageSchema = z.optional(
  z.object({
    url: embedImageUrlSchema,
  })
);

export type EmbedImage = z.infer<typeof embedImageSchema>;

export const embedThumbnailUrlSchema = z.optional(
  z.string().refine(...urlRefinement)
);

export type EmbedThumbnailUrl = z.infer<typeof embedThumbnailUrlSchema>;

export const embedThumbnailSchema = z.optional(
  z.object({
    url: embedThumbnailUrlSchema,
  })
);

export type EmbedThumbnail = z.infer<typeof embedThumbnailSchema>;

export const embedAuthorNameSchema = z.string().min(1).max(256);

export type EmbedAuthorName = z.infer<typeof embedAuthorNameSchema>;

export const embedAuthorUrlSchema = z.optional(
  z.string().refine(...urlRefinement)
);

export type EmbedAuthorUrl = z.infer<typeof embedAuthorUrlSchema>;

export const embedAuthorIconUrlSchema = z.optional(
  z.string().refine(...imageUrlRefinement)
);

export type EmbedAuthorIconUrl = z.infer<typeof embedAuthorIconUrlSchema>;

export const embedAuthorSchema = z.optional(
  z.object({
    name: embedAuthorNameSchema,
    url: embedAuthorUrlSchema,
    icon_url: embedAuthorIconUrlSchema,
  })
);

export type EmbedAuthor = z.infer<typeof embedAuthorSchema>;

export const embedProviderNameSchema = z.string().min(1).max(256);

export type EmbedProviderName = z.infer<typeof embedProviderNameSchema>;

export const embedProviderUrlSchema = z.optional(
  z.string().refine(...urlRefinement)
);

export type EmbedProviderUrl = z.infer<typeof embedProviderUrlSchema>;

export const embedProviderSchema = z.optional(
  z.object({
    name: embedProviderNameSchema,
    url: embedProviderUrlSchema,
  })
);

export type EmbedProvider = z.infer<typeof embedProviderSchema>;

export const embedFieldNameSchema = z.string().min(1).max(256);

export type EmbedFieldName = z.infer<typeof embedFieldNameSchema>;

export const embedFieldValueSchema = z.string().min(1).max(1024);

export type EmbedFieldValue = z.infer<typeof embedFieldValueSchema>;

export const embedFieldInlineSchma = z.optional(z.boolean());

export type EmbedFieldInline = z.infer<typeof embedFieldInlineSchma>;

export const embedFieldSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  name: embedFieldNameSchema,
  value: embedFieldValueSchema,
  inline: embedFieldInlineSchma,
});

export type EmbedField = z.infer<typeof embedFieldSchema>;

export const embedTitleSchema = z.optional(z.string().max(256));

export type EmbedTitle = z.infer<typeof embedTitleSchema>;

export const embedDescriptionSchema = z.optional(z.string().max(4096));

export type EmbedDescription = z.infer<typeof embedDescriptionSchema>;

export const embedUrlSchema = z.optional(z.string().refine(...urlRefinement));

export type EmbedUrl = z.infer<typeof embedUrlSchema>;

export const embedTimestampSchema = z.optional(z.string());

export type EmbedTimestamp = z.infer<typeof embedTimestampSchema>;

// A color with placeholders, like {{arg('color')}}, that flows fill in.
// Messages sent without a flow leave it out.
const colorTemplateSchema = z
  .string()
  .regex(VARIABLE_RE, "Must be a placeholder like {{arg('color')}}");

export const embedColor = z.optional(
  z.union([z.number().max(16777215), colorTemplateSchema])
);

export type EmbedColor = z.infer<typeof embedColor>;

export const embedSchema = z
  .object({
    id: uniqueIdSchema.default(() => getUniqueId()),
    title: embedTitleSchema,
    description: embedDescriptionSchema,
    url: embedUrlSchema,
    timestamp: embedTimestampSchema,
    timestamp_now: z.optional(z.boolean()),
    color: embedColor,
    footer: embedFooterSchema,
    author: embedAuthorSchema,
    provider: embedProviderSchema,
    image: embedImageSchema,
    thumbnail: embedThumbnailSchema,
    fields: z.array(embedFieldSchema).max(25).default([]),
  })
  .superRefine((data, ctx) => {
    if (
      !data.description &&
      !data.title &&
      !data.author &&
      !data.provider &&
      !data.footer &&
      !data.fields.length &&
      !data.image &&
      !data.thumbnail
    ) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["description"],
        message: "Description is required when no other fields are set",
      });
    }
  });

export type MessageEmbed = z.infer<typeof embedSchema>;

export const emojiSchema = z
  .object({
    id: z.optional(z.string()),
    name: z.string(),
    animated: z.boolean(),
  })
  .refine(
    (val) => val.id || val.name,
    "Emoji must have either an id or a name"
  );

export type Emoji = z.infer<typeof emojiSchema>;

export const buttonStyleSchema = z
  .literal(1)
  .or(z.literal(2))
  .or(z.literal(3))
  .or(z.literal(4))
  .or(z.literal(5));

export type MessageComponentButtonStyle = z.infer<typeof buttonStyleSchema>;

export const buttonSchema = z
  .object({
    id: uniqueIdSchema.default(() => getUniqueId()),
    type: z.literal(2),
    style: z.literal(1).or(z.literal(2)).or(z.literal(3)).or(z.literal(4)),
    label: z.string().max(80),
    emoji: z.optional(emojiSchema),
    disabled: z.optional(z.boolean()),
    flow_source_id: z.string().default(() => getUniqueId().toString()),
  })
  .or(
    z.object({
      id: uniqueIdSchema.default(() => getUniqueId()),
      type: z.literal(2),
      style: z.literal(5),
      label: z.string().max(80),
      emoji: z.optional(emojiSchema),
      url: z
        .string()
        .max(512)
        .refine(...urlRefinement),
      disabled: z.optional(z.boolean()),
      flow_source_id: z.string().default(() => getUniqueId().toString()),
    })
  )
  .superRefine((data, ctx) => {
    if (!data.emoji && !data.label) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["label"],
        message: "Label is required when no emoji is set",
      });
    }
  });

export type MessageComponentButton = z.infer<typeof buttonSchema>;

export const selectMenuOptionSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  label: z.string().min(1).max(100),
  value: z.string().min(1).max(100),
  description: z.optional(z.string().min(1).max(100)),
  emoji: z.optional(emojiSchema),
  default: z.optional(z.boolean()),
});

export type MessageComponentSelectMenuOption = z.infer<
  typeof selectMenuOptionSchema
>;

// String selects list their own options, Discord fills in the others with
// users, roles, users and roles (mentionable) or channels.
export const selectMenuTypeSchema = z
  .literal(3)
  .or(z.literal(5))
  .or(z.literal(6))
  .or(z.literal(7))
  .or(z.literal(8));

export type MessageComponentSelectMenuType = z.infer<
  typeof selectMenuTypeSchema
>;

export const selectMenuSchema = z
  .object({
    id: uniqueIdSchema.default(() => getUniqueId()),
    type: selectMenuTypeSchema,
    placeholder: z.optional(z.string().max(150)),
    min_values: z.optional(z.number().int().min(0).max(25)),
    max_values: z.optional(z.number().int().min(1).max(25)),
    disabled: z.optional(z.boolean()),
    options: z.array(selectMenuOptionSchema).max(25).default([]),
    channel_types: z.optional(z.array(z.number().int())),
    flow_source_id: z.string().default(() => getUniqueId().toString()),
  })
  .superRefine((data, ctx) => {
    const min = data.min_values ?? 1;
    const max = data.max_values ?? 1;
    if (max < min) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["max_values"],
        message: "Maximum can't be lower than the minimum",
      });
    }

    if (data.type !== 3) return;

    if (data.options.length === 0) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["options"],
        message: "A select menu needs at least one option",
      });
    }
    if (max > data.options.length) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["max_values"],
        message: "Maximum can't be higher than the number of options",
      });
    }

    const seen = new Set<string>();
    data.options.forEach((option, i) => {
      if (seen.has(option.value)) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ["options", i, "value"],
          message: "Every option needs a unique value",
        });
      }
      seen.add(option.value);
    });
  });

export type MessageComponentSelectMenu = z.infer<typeof selectMenuSchema>;

/** Default (1), danger (2) or link (3). */
export const menuItemStyleSchema = z.union([
  z.literal(1),
  z.literal(2),
  z.literal(3),
]);

export type MenuItemStyle = z.infer<typeof menuItemStyleSchema>;

export const menuItemSchema = z
  .object({
    id: uniqueIdSchema.default(() => getUniqueId()),
    type: z.literal(26),
    style: menuItemStyleSchema,
    label: z.string().min(1).max(80),
    description: z.optional(z.string().max(100)),
    emoji: z.optional(emojiSchema),
    url: z.optional(
      z
        .string()
        .max(512)
        .refine(...urlRefinement)
    ),
    disabled: z.optional(z.boolean()),
    flow_source_id: z.string().default(() => getUniqueId().toString()),
  })
  .superRefine((data, ctx) => {
    if (data.style === 3 && !data.url) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["url"],
        message: "A link item needs a URL",
      });
    }
  });

export type MessageComponentMenuItem = z.infer<typeof menuItemSchema>;

/** How many items Discord allows in an overflow menu, across all its groups. */
export const MAX_OVERFLOW_MENU_ITEMS = 8;

export const menuGroupSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  label: z.optional(z.string().max(80)),
  // Limited by the items of the whole menu.
  components: z.array(menuItemSchema).min(1),
});

export type MessageComponentMenuGroup = z.infer<typeof menuGroupSchema>;

export const overflowMenuSchema = z
  .object({
    id: uniqueIdSchema.default(() => getUniqueId()),
    type: z.literal(25),
    // Each group has an item, so the limit on items limits the groups too.
    groups: z.array(menuGroupSchema).min(1),
  })
  .superRefine((data, ctx) => {
    const items = data.groups.reduce((n, g) => n + g.components.length, 0);
    if (items > MAX_OVERFLOW_MENU_ITEMS) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["groups"],
        message: `An overflow menu can have at most ${MAX_OVERFLOW_MENU_ITEMS} items`,
      });
    }
  });

export type MessageComponentOverflowMenu = z.infer<typeof overflowMenuSchema>;

export const actionRowSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(1),
  components: z
    .array(z.union([buttonSchema, selectMenuSchema, overflowMenuSchema]))
    .min(1)
    .max(5)
    .refine(
      (components) =>
        components.length === 1 ||
        components.every((c) => c.type === 2 || c.type === 25),
      "A select menu has to be alone in its row"
    ),
});

export type MessageComponentActionRow = z.infer<typeof actionRowSchema>;

export const COMPONENTS_V2_FLAG = FlagIsComponentsV2;

export function hasComponentsV2Flag(flags: number | undefined): boolean {
  return ((flags ?? 0) & COMPONENTS_V2_FLAG) !== 0;
}

// Files sent with the message are referenced by name, which can contain
// anything, spaces included, so only other URLs need to be real URLs.
export const ATTACHMENT_PREFIX = "attachment://";
const mediaUrlRefinement: [(v: string) => boolean, string] = [
  (v) =>
    v.startsWith(ATTACHMENT_PREFIX)
      ? v.length > ATTACHMENT_PREFIX.length
      : urlRefinement[0](v),
  "Invalid URL",
];

export const unfurledMediaItemSchema = z.object({
  url: z.string().refine(...mediaUrlRefinement),
});

export type UnfurledMediaItem = z.infer<typeof unfurledMediaItemSchema>;

export const textDisplaySchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(10),
  content: z.string().min(1),
});

export type MessageComponentTextDisplay = z.infer<typeof textDisplaySchema>;

/** Large (0) and medium (2) shrink a size when the message has less room. */
export const thumbnailSizeSchema = z.union([
  z.literal(0),
  z.literal(1),
  z.literal(2),
  z.literal(3),
  z.literal(4),
]);

export type ThumbnailSize = z.infer<typeof thumbnailSizeSchema>;

export const thumbnailSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(11),
  media: unfurledMediaItemSchema,
  description: z.optional(z.string().max(1024)),
  spoiler: z.optional(z.boolean()),
  size: z.optional(thumbnailSizeSchema),
});

export type MessageComponentThumbnail = z.infer<typeof thumbnailSchema>;

export const accessorySchema = z.union([
  thumbnailSchema,
  buttonSchema,
  overflowMenuSchema,
]);

export type MessageComponentAccessory = z.infer<typeof accessorySchema>;

export const sectionSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(9),
  components: z.array(textDisplaySchema).min(1).max(3),
  accessory: accessorySchema,
});

export type MessageComponentSection = z.infer<typeof sectionSchema>;

export const mediaGalleryItemSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  media: unfurledMediaItemSchema,
  description: z.optional(z.string().max(1024)),
  spoiler: z.optional(z.boolean()),
});

export type MessageComponentMediaGalleryItem = z.infer<
  typeof mediaGalleryItemSchema
>;

export const mediaGallerySchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(12),
  items: z.array(mediaGalleryItemSchema).min(1).max(10),
});

export type MessageComponentMediaGallery = z.infer<typeof mediaGallerySchema>;

export const fileSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(13),
  file: unfurledMediaItemSchema,
  spoiler: z.optional(z.boolean()),
});

export type MessageComponentFile = z.infer<typeof fileSchema>;

export const separatorSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(14),
  divider: z.boolean().default(true),
  spacing: z.union([z.literal(1), z.literal(2)]).default(1),
});

export type MessageComponentSeparator = z.infer<typeof separatorSchema>;

/** What a collapsible item holds: what a container holds, except another collapsible. */
export const collapsibleChildSchema = z.discriminatedUnion("type", [
  actionRowSchema,
  textDisplaySchema,
  sectionSchema,
  mediaGallerySchema,
  separatorSchema,
  fileSchema,
]);

export type MessageComponentCollapsibleChild = z.infer<
  typeof collapsibleChildSchema
>;

export const collapsibleItemSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  label: z.string().min(1).max(100),
  description: z.optional(z.string().max(100)),
  expanded: z.optional(z.boolean()),
  components: z.array(collapsibleChildSchema).min(1).max(10),
});

export type MessageComponentCollapsibleItem = z.infer<
  typeof collapsibleItemSchema
>;

export const collapsibleSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(24),
  items: z.array(collapsibleItemSchema).min(1).max(10),
});

export type MessageComponentCollapsible = z.infer<typeof collapsibleSchema>;

// Discriminated so that issues point into the component instead of at the union.
export const containerChildSchema = z.discriminatedUnion("type", [
  ...collapsibleChildSchema.options,
  collapsibleSchema,
]);

export type MessageComponentContainerChild = z.infer<
  typeof containerChildSchema
>;

export const containerSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(17),
  components: z.array(containerChildSchema).min(1),
  accent_color: z.optional(
    z.union([z.number().int().min(0).max(0xffffff), colorTemplateSchema])
  ),
  spoiler: z.optional(z.boolean()),
});

export type MessageComponentContainer = z.infer<typeof containerSchema>;

export const componentSchema = z.discriminatedUnion("type", [
  actionRowSchema,
  sectionSchema,
  textDisplaySchema,
  mediaGallerySchema,
  fileSchema,
  separatorSchema,
  containerSchema,
  collapsibleSchema,
]);

export type MessageComponent = z.infer<typeof componentSchema>;

export const messageContentSchema = z.string().max(2000);

export type MessageContent = z.infer<typeof messageContentSchema>;

export const webhookUsernameSchema = z.optional(
  z
    .string()
    .max(80)
    .refine(
      (val) =>
        !val.toLowerCase().includes("clyde") &&
        !val.toLowerCase().includes("discord"),
      "Username can't contain 'clyde' or 'discord'"
    )
    .refine(
      (val) => val.toLowerCase() !== "everyone" && val.toLowerCase() !== "here",
      "Username can't be 'everyone'  or 'here'"
    )
);

export type WebhookUsername = z.infer<typeof webhookUsernameSchema>;

export const webhookAvatarUrlSchema = z.optional(
  z.string().refine(...imageUrlRefinement)
);

export type WebhookAvatarUrl = z.infer<typeof webhookAvatarUrlSchema>;

export const messageTtsSchema = z.boolean();

export type MessageTts = z.infer<typeof messageTtsSchema>;

export const messageAllowedMentionsSchema = z.optional(
  z.object({
    parse: z
      .array(
        z.literal("users").or(z.literal("roles")).or(z.literal("everyone"))
      )
      .optional(),
    roles: z.array(z.string()).optional(),
    users: z.array(z.string()).optional(),
    replied_user: z.boolean().optional(),
  })
);

export const messageThreadNameSchema = z.optional(z.string().max(100));

export const attachmentSchema = z.object({
  asset_id: z.string(),
});

export type MessageAttachment = z.infer<typeof attachmentSchema>;

// Discord's limits for components v2 messages.
export const MAX_COMPONENTS_V2 = 40;
const MAX_COMPONENTS_V2_TEXT = 4000;

function countComponents(components: unknown[]): {
  count: number;
  text: number;
} {
  let count = 0;
  let text = 0;

  const walk = (c: any) => {
    if (!c) return;
    count++;
    if (c.type === 10 && typeof c.content === "string") {
      text += c.content.length;
    }
    c.components?.forEach(walk);
    walk(c.accessory);
    // The items of a collapsible don't count, only what's in them. The items
    // of an overflow menu do, its groups don't.
    if (c.type === 24) {
      c.items?.forEach((item: any) => item?.components?.forEach(walk));
    }
    if (c.type === 25) {
      c.groups?.forEach((group: any) => group?.components?.forEach(walk));
    }
  };

  components.forEach(walk);
  return { count, text };
}

// Discord's limit for the text of all embeds of a message together.
export const MAX_EMBEDS_TEXT = 6000;

const VARIABLE_RE_GLOBAL = new RegExp(VARIABLE_RE.source, "g");

/**
 * The length of the text Discord counts towards MAX_EMBEDS_TEXT, without
 * placeholders. They're only filled in when the message is sent, so this is
 * the least the message can come to.
 */
export function embedsTextLength(
  embeds: {
    title?: string;
    description?: string;
    footer?: { text?: string };
    author?: { name?: string };
    fields?: { name?: string; value?: string }[];
  }[]
): number {
  const len = (s: string | undefined) =>
    s ? s.replace(VARIABLE_RE_GLOBAL, "").length : 0;

  let total = 0;
  for (const embed of embeds) {
    total += len(embed.title) + len(embed.description);
    total += len(embed.footer?.text) + len(embed.author?.name);
    for (const field of embed.fields ?? []) {
      total += len(field.name) + len(field.value);
    }
  }
  return total;
}

export const messageSchema = z
  .object({
    content: messageContentSchema.default(""),
    username: webhookUsernameSchema,
    avatar_url: webhookAvatarUrlSchema,
    tts: messageTtsSchema.default(false),
    flags: z.optional(z.number()),
    attachments: z.array(attachmentSchema).max(10).default([]),
    embeds: z.array(embedSchema).max(10).default([]),
    allowed_mentions: messageAllowedMentionsSchema,
    components: z.array(componentSchema).default([]),
    thread_name: messageThreadNameSchema,
  })
  .superRefine((data, ctx) => {
    if (hasComponentsV2Flag(data.flags)) {
      if (!data.components.length) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ["components"],
          message: "At least one component is required",
        });
      }

      const { count, text } = countComponents(data.components);
      if (count > MAX_COMPONENTS_V2) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ["components"],
          message: `A message can have at most ${MAX_COMPONENTS_V2} components`,
        });
      }
      if (text > MAX_COMPONENTS_V2_TEXT) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ["components"],
          message: `Text across all text displays can be at most ${MAX_COMPONENTS_V2_TEXT} characters`,
        });
      }
      return;
    }

    if (data.components.length > 5) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["components"],
        message: "A message can have at most 5 rows",
      });
    }

    data.components.forEach((component, i) => {
      if (component.type !== 1) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ["components", i],
          message: "Only rows are allowed without components v2",
        });
        return;
      }
      // Discord only documents overflow menus for components v2.
      component.components.forEach((child, j) => {
        if (child.type !== 25) return;
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ["components", i, "components", j],
          message:
            "Overflow menus only work with Components V2. Turn it on or remove the menu.",
        });
      });
    });

    if (embedsTextLength(data.embeds) > MAX_EMBEDS_TEXT) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["embeds"],
        message: `Text across all embeds can be at most ${MAX_EMBEDS_TEXT} characters`,
      });
    }

    // this currently doesn't take attachments into account
    if (!data.content && !data.embeds.length && !data.components.length) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["content"],
        message: "Content is required when no other fields are set",
      });
    }
  });

export type Message = z.infer<typeof messageSchema>;
