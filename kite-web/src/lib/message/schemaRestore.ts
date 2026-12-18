import { z } from "zod";
import { getUniqueId } from "@/lib/utils";
import { parseColorValue } from "@/tools/common/utils/color";
import { FlagIsComponentsV2 } from "@/lib/types/message.gen";
import { thumbnailSizeSchema } from "./schema";

export const uniqueIdSchema = z.preprocess(
  (d) => {
    if (d === null || typeof d !== "number") {
      return undefined;
    }
    return d;
  },
  z.number().default(() => getUniqueId())
);

export type UniqueId = z.infer<typeof uniqueIdSchema>;

export const embedFooterTextSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(z.string())
);

export type EmbedFooterText = z.infer<typeof embedFooterTextSchema>;

export const embedFooterIconUrlSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(z.string())
);

export type EmbedFooterIconUrl = z.infer<typeof embedFooterIconUrlSchema>;

export const embedFooterSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(
    z.object({
      text: embedFooterTextSchema,
      icon_url: embedFooterIconUrlSchema,
    })
  )
);

export type EmbedFooter = z.infer<typeof embedFooterSchema>;

export const embedImageUrlSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(z.string())
);

export type EmbedImageUrl = z.infer<typeof embedImageUrlSchema>;

export const embedImageSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(
    z.object({
      url: embedImageUrlSchema,
    })
  )
);

export type EmbedImage = z.infer<typeof embedImageSchema>;

export const embedThumbnailUrlSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(z.string())
);

export type EmbedThumbnailUrl = z.infer<typeof embedThumbnailUrlSchema>;

export const embedThumbnailSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(
    z.object({
      url: embedThumbnailUrlSchema,
    })
  )
);

export type EmbedThumbnail = z.infer<typeof embedThumbnailSchema>;

export const embedAuthorNameSchema = z.preprocess(
  (d) => d ?? undefined,
  z.string().default("")
);

export type EmbedAuthorName = z.infer<typeof embedAuthorNameSchema>;

export const embedAuthorUrlSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(z.string())
);

export type EmbedAuthorUrl = z.infer<typeof embedAuthorUrlSchema>;

export const embedAuthorIconUrlSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(z.string())
);

export type EmbedAuthorIconUrl = z.infer<typeof embedAuthorIconUrlSchema>;

export const embedAuthorSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(
    z.object({
      name: embedAuthorNameSchema,
      url: embedAuthorUrlSchema,
      icon_url: embedAuthorIconUrlSchema,
    })
  )
);

export type EmbedAuthor = z.infer<typeof embedAuthorSchema>;

export const embedProviderNameSchema = z.preprocess(
  (d) => d ?? undefined,
  z.string().default("")
);

export type EmbedProviderName = z.infer<typeof embedProviderNameSchema>;

export const embedProviderUrlSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(z.string())
);

export type EmbedProviderUrl = z.infer<typeof embedProviderUrlSchema>;

export const embedProviderSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(
    z.object({
      name: embedProviderNameSchema,
      url: embedProviderUrlSchema,
    })
  )
);

export type EmbedProvider = z.infer<typeof embedProviderSchema>;

export const embedFieldNameSchema = z.preprocess(
  (d) => d ?? undefined,
  z.string().default("")
);

export type EmbedFieldName = z.infer<typeof embedFieldNameSchema>;

export const embedFieldValueSchema = z.preprocess(
  (d) => d ?? undefined,
  z.string().default("")
);

export type EmbedFieldValue = z.infer<typeof embedFieldValueSchema>;

export const embedFieldInlineSchma = z.preprocess(
  (d) => d ?? undefined,
  z.optional(z.boolean())
);

export type EmbedFieldInline = z.infer<typeof embedFieldInlineSchma>;

export const embedFieldSchema = z.object({
  id: uniqueIdSchema,
  name: embedFieldNameSchema,
  value: embedFieldValueSchema,
  inline: embedFieldInlineSchma,
});

export type EmbedField = z.infer<typeof embedFieldSchema>;

export const embedtitleSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(z.string())
);

export type EmbedTitle = z.infer<typeof embedtitleSchema>;

export const embedDescriptionSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(z.string())
);

export type EmbedDescription = z.infer<typeof embedDescriptionSchema>;

export const embedUrlSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(z.string())
);

export type EmbedUrl = z.infer<typeof embedUrlSchema>;

export const embedTimestampSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(z.string())
);

export type EmbedTimestamp = z.infer<typeof embedTimestampSchema>;

// Text without placeholders is a hex color, which the service reads as a
// number too.
export const embedColor = z.preprocess(
  (d) =>
    typeof d === "string" && !d.includes("{{")
      ? parseColorValue(d) ?? d
      : d ?? undefined,
  z.optional(z.union([z.number(), z.string()]))
);

export type EmbedColor = z.infer<typeof embedColor>;

export const embedSchema = z.object({
  id: uniqueIdSchema,
  title: embedtitleSchema,
  description: embedDescriptionSchema,
  url: embedUrlSchema,
  timestamp: embedTimestampSchema,
  timestamp_now: z.preprocess((d) => d ?? undefined, z.optional(z.boolean())),
  color: embedColor,
  footer: embedFooterSchema,
  author: embedAuthorSchema,
  provider: embedProviderSchema,
  image: embedImageSchema,
  thumbnail: embedThumbnailSchema,
  fields: z.preprocess(
    (d) => d ?? undefined,
    z.array(embedFieldSchema).default([])
  ),
});

export type MessageEmbed = z.infer<typeof embedSchema>;

export const emojiSchema = z.object({
  id: z.optional(z.string()),
  name: z.preprocess((d) => d ?? undefined, z.string().default("")),
  animated: z.preprocess((d) => d ?? undefined, z.boolean().default(false)),
});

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
    id: uniqueIdSchema,
    type: z.literal(2),
    style: z.literal(1).or(z.literal(2)).or(z.literal(3)).or(z.literal(4)),
    label: z.preprocess((d) => d ?? undefined, z.string().default("")),
    emoji: z.preprocess((d) => d ?? undefined, z.optional(emojiSchema)),
    disabled: z.preprocess((d) => d ?? undefined, z.optional(z.boolean())),
    flow_source_id: z.preprocess(
      (d) => d ?? undefined,
      z.string().default(() => getUniqueId().toString())
    ),
  })
  .or(
    z.object({
      id: uniqueIdSchema,
      type: z.literal(2),
      style: z.literal(5),
      label: z.preprocess((d) => d ?? undefined, z.string().default("")),
      emoji: z.preprocess((d) => d ?? undefined, z.optional(emojiSchema)),
      url: z.preprocess((d) => d ?? undefined, z.string().default("")),
      disabled: z.preprocess((d) => d ?? undefined, z.optional(z.boolean())),
      flow_source_id: z.string().default(() => getUniqueId().toString()),
    })
  );

export type MessageComponentButton = z.infer<typeof buttonSchema>;

export const selectMenuOptionSchema = z.object({
  id: uniqueIdSchema,
  label: z.preprocess((d) => d ?? undefined, z.string().default("")),
  value: z.preprocess((d) => d || undefined, z.optional(z.string())),
  description: z.preprocess((d) => d || undefined, z.optional(z.string())),
  emoji: z.preprocess((d) => d ?? undefined, z.optional(emojiSchema)),
  default: z.preprocess((d) => d || undefined, z.optional(z.boolean())),
});

export type MessageComponentSelectMenuOption = z.infer<
  typeof selectMenuOptionSchema
>;

export const selectMenuSchema = z.object({
  id: uniqueIdSchema,
  type: z
    .literal(3)
    .or(z.literal(5))
    .or(z.literal(6))
    .or(z.literal(7))
    .or(z.literal(8)),
  placeholder: z.preprocess((d) => d ?? undefined, z.optional(z.string())),
  min_values: z.preprocess((d) => d ?? undefined, z.optional(z.number())),
  max_values: z.preprocess((d) => d ?? undefined, z.optional(z.number())),
  disabled: z.preprocess((d) => d ?? undefined, z.optional(z.boolean())),
  options: z.preprocess(
    (d) => d ?? undefined,
    z.array(selectMenuOptionSchema).default([])
  ),
  channel_types: z.preprocess(
    (d) => d ?? undefined,
    z.optional(z.array(z.number()))
  ),
  flow_source_id: z.string().default(() => getUniqueId().toString()),
});

export type MessageComponentSelectMenu = z.infer<typeof selectMenuSchema>;

export const menuItemSchema = z.object({
  id: uniqueIdSchema,
  type: z.literal(26),
  style: z.preprocess(
    (d) => d ?? undefined,
    z.union([z.literal(1), z.literal(2), z.literal(3)]).default(1)
  ),
  label: z.preprocess((d) => d ?? undefined, z.string().default("")),
  description: z.preprocess((d) => d || undefined, z.optional(z.string())),
  emoji: z.preprocess((d) => d ?? undefined, z.optional(emojiSchema)),
  url: z.preprocess((d) => d || undefined, z.optional(z.string())),
  disabled: z.preprocess((d) => d ?? undefined, z.optional(z.boolean())),
  flow_source_id: z.preprocess(
    (d) => d ?? undefined,
    z.string().default(() => getUniqueId().toString())
  ),
});

export const menuGroupSchema = z.object({
  id: uniqueIdSchema,
  label: z.preprocess((d) => d || undefined, z.optional(z.string())),
  components: z.preprocess(
    (d) => d ?? undefined,
    z.array(menuItemSchema).default([])
  ),
});

export const overflowMenuSchema = z.object({
  id: uniqueIdSchema,
  type: z.literal(25),
  groups: z.preprocess(
    (d) => d ?? undefined,
    z.array(menuGroupSchema).default([])
  ),
});

export const actionRowSchema = z.object({
  id: uniqueIdSchema,
  type: z.preprocess((d) => d ?? undefined, z.literal(1).default(1)),
  components: z.preprocess(
    (d) => d ?? undefined,
    z
      .array(z.union([buttonSchema, selectMenuSchema, overflowMenuSchema]))
      .default([])
  ),
});

export type MessageComponentActionRow = z.infer<typeof actionRowSchema>;

const optionalString = z.preprocess(
  (d) => d || undefined,
  z.optional(z.string())
);
const optionalBoolean = z.preprocess(
  (d) => d ?? undefined,
  z.optional(z.boolean())
);

export const unfurledMediaItemSchema = z.preprocess(
  (d) => d ?? undefined,
  z
    .object({
      url: z.preprocess((d) => d ?? undefined, z.string().default("")),
    })
    .prefault({ url: "" })
);

export const textDisplaySchema = z.object({
  id: uniqueIdSchema,
  type: z.literal(10),
  content: z.preprocess((d) => d ?? undefined, z.string().default("")),
});

export const thumbnailSchema = z.object({
  id: uniqueIdSchema,
  type: z.literal(11),
  media: unfurledMediaItemSchema,
  description: optionalString,
  spoiler: optionalBoolean,
  size: z.preprocess((d) => d ?? undefined, z.optional(thumbnailSizeSchema)),
});

export const sectionSchema = z.object({
  id: uniqueIdSchema,
  type: z.literal(9),
  components: z.preprocess(
    (d) => d ?? undefined,
    z.array(textDisplaySchema).default([])
  ),
  // Left undefined when missing, so validation reports it instead of the editor faking one.
  accessory: z.preprocess(
    (d) => d ?? undefined,
    z.optional(z.union([thumbnailSchema, buttonSchema, overflowMenuSchema]))
  ),
});

export const mediaGalleryItemSchema = z.object({
  id: uniqueIdSchema,
  media: unfurledMediaItemSchema,
  description: optionalString,
  spoiler: optionalBoolean,
});

export const mediaGallerySchema = z.object({
  id: uniqueIdSchema,
  type: z.literal(12),
  items: z.preprocess(
    (d) => d ?? undefined,
    z.array(mediaGalleryItemSchema).default([])
  ),
});

export const fileSchema = z.object({
  id: uniqueIdSchema,
  type: z.literal(13),
  file: unfurledMediaItemSchema,
  spoiler: optionalBoolean,
});

export const separatorSchema = z.object({
  id: uniqueIdSchema,
  type: z.literal(14),
  divider: z.preprocess((d) => d ?? undefined, z.boolean().default(true)),
  spacing: z.preprocess(
    (d) => d ?? undefined,
    z.union([z.literal(1), z.literal(2)]).default(1)
  ),
});

// What a collapsible item holds: what a container holds, except another collapsible.
const collapsibleChildSchema = z.union([
  actionRowSchema,
  textDisplaySchema,
  sectionSchema,
  mediaGallerySchema,
  separatorSchema,
  fileSchema,
]);

export const collapsibleItemSchema = z.object({
  id: uniqueIdSchema,
  label: z.preprocess((d) => d ?? undefined, z.string().default("")),
  description: optionalString,
  expanded: optionalBoolean,
  components: z.preprocess(
    (d) => d ?? undefined,
    z.array(collapsibleChildSchema).default([])
  ),
});

export const collapsibleSchema = z.object({
  id: uniqueIdSchema,
  type: z.literal(24),
  items: z.preprocess(
    (d) => d ?? undefined,
    z.array(collapsibleItemSchema).default([])
  ),
});

export const containerSchema = z.object({
  id: uniqueIdSchema,
  type: z.literal(17),
  components: z.preprocess(
    (d) => d ?? undefined,
    z
      .array(z.union([...collapsibleChildSchema.options, collapsibleSchema]))
      .default([])
  ),
  accent_color: embedColor,
  spoiler: optionalBoolean,
});

export const componentSchema = z.union([
  actionRowSchema,
  sectionSchema,
  textDisplaySchema,
  mediaGallerySchema,
  fileSchema,
  separatorSchema,
  containerSchema,
  collapsibleSchema,
]);

export const messageActionSchema = z
  .object({
    type: z.literal(1).or(z.literal(6)).or(z.literal(8)), // text response
    id: uniqueIdSchema,
    text: z.preprocess((d) => d ?? undefined, z.string().default("")),
    public: z.preprocess((d) => d ?? undefined, z.boolean().default(false)),
  })
  .or(
    z.object({
      type: z.literal(5).or(z.literal(7)).or(z.literal(9)), // saved messages responses, // toggle, add, remove role
      id: uniqueIdSchema,
      target_id: z.string(),
      public: z.preprocess((d) => d ?? undefined, z.boolean().default(false)),
    })
  )
  .or(
    z.object({
      type: z.literal(2).or(z.literal(3)).or(z.literal(4)), // toggle, add, remove role
      id: uniqueIdSchema.default(() => getUniqueId()),
      target_id: z.string(),
      public: z.preprocess((d) => d ?? undefined, z.boolean().default(false)),
      disable_default_response: z.preprocess(
        (d) => d ?? undefined,
        z.boolean().default(false)
      ),
    })
  )
  .or(
    z.object({
      type: z.literal(10), // permission check
      id: uniqueIdSchema.default(() => getUniqueId()),
      permissions: z.preprocess((d) => d ?? undefined, z.string().default("0")),
      role_ids: z.preprocess(
        (d) => d ?? undefined,
        z.array(z.string()).default([])
      ),
      disable_default_response: z.preprocess(
        (d) => d ?? undefined,
        z.boolean().default(false)
      ),
      text: z.preprocess((d) => d ?? undefined, z.string().default("")),
    })
  );

export type MessageAction = z.infer<typeof messageActionSchema>;

export const messageActionSetSchema = z.object({
  actions: z.array(messageActionSchema),
});

export type MessageActionSet = z.infer<typeof messageActionSetSchema>;

export const messageContentSchema = z.preprocess(
  (d) => d ?? undefined,
  z.string().default("")
);

export type MessageContent = z.infer<typeof messageContentSchema>;

export const webhookUsernameSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(z.string())
);

export type WebhookUsername = z.infer<typeof webhookUsernameSchema>;

export const webhookAvatarUrlSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(z.string())
);

export type WebhookAvatarUrl = z.infer<typeof webhookAvatarUrlSchema>;

export const messageTtsSchema = z.preprocess(
  (d) => d ?? undefined,
  z.boolean().default(false)
);

export type MessageTts = z.infer<typeof messageTtsSchema>;

export const messageAllowedMentionsSchema = z.preprocess(
  (d) => d ?? undefined,
  z.optional(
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
  )
);

export const messageThreadNameSchema = z.optional(z.string());

export const attachmentSchema = z.object({
  asset_id: z.preprocess((d) => d ?? undefined, z.string().default("")),
});

export type MessageAttachment = z.infer<typeof attachmentSchema>;

export const messageSchema = z.object({
  content: z.preprocess(
    (d) => d ?? undefined,
    messageContentSchema.default("")
  ),
  username: webhookUsernameSchema,
  avatar_url: webhookAvatarUrlSchema,
  tts: messageTtsSchema,
  attachments: z.preprocess(
    (d) => d ?? undefined,
    z.array(attachmentSchema).default([])
  ),
  embeds: z.preprocess((d) => d ?? undefined, z.array(embedSchema).default([])),
  allowed_mentions: messageAllowedMentionsSchema,
  components: z.preprocess(
    (d) => d ?? undefined,
    z.array(componentSchema).default([])
  ),
  thread_name: messageThreadNameSchema,
  flags: z.preprocess((d) => d || undefined, z.optional(z.number())),
});

export type Message = z.infer<typeof messageSchema>;

export function parseMessageData(raw: any) {
  const parsedData = messageSchema.parse(raw);

  // Pasted v2 payloads often leave out the flag, which would leave the editor
  // in classic mode with components it can't hold.
  if (parsedData.components.some((c) => c.type !== 1)) {
    parsedData.flags = (parsedData.flags ?? 0) | FlagIsComponentsV2;
  }

  return parsedData;
}
