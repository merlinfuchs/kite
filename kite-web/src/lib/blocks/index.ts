import { z } from "zod";
import { colorRegex, parseColorValue } from "@/tools/common/utils/color";
import {
  auditLogReasonSchema,
  decimalRegex,
  nodeBaseDataSchema,
  discordApiParamFormats,
  placeholderRegex,
  templated,
  temporaryNameSchema,
} from "../flow/dataSchema";
import {
  BlockDefinition,
  BlockField,
  BlockFieldType,
  RequestBlockDefinition,
} from "./types";
import { aiChatCompletion } from "./aiChatCompletion";
import { aiWebSearch } from "./aiWebSearch";
import { aiScore } from "./aiScore";
import { aiTranslate } from "./aiTranslate";
import { controlAiCheck } from "./controlAiCheck";
import { controlConditionAiChoice } from "./controlConditionAiChoice";
import { controlConditionItemAiChoice } from "./controlConditionItemAiChoice";
import { cookieApiCaptchaCreate } from "./cookieApiCaptchaCreate";
import { cookieApiCaptchaGet } from "./cookieApiCaptchaGet";
import { cookieApiCardCreate } from "./cookieApiCardCreate";
import { cookieApiMinecraftUserGet } from "./cookieApiMinecraftUserGet";
import { cookieApiQrCodeCreate } from "./cookieApiQrCodeCreate";
import { cookieApiTranscriptCreate } from "./cookieApiTranscriptCreate";
import { controlConditionChannel } from "./controlConditionChannel";
import { controlConditionCompare } from "./controlConditionCompare";
import { controlConditionItemChannel } from "./controlConditionItemChannel";
import { controlConditionItemCompare } from "./controlConditionItemCompare";
import { controlConditionItemElse } from "./controlConditionItemElse";
import { controlConditionItemRole } from "./controlConditionItemRole";
import { controlConditionItemUser } from "./controlConditionItemUser";
import { controlConditionRole } from "./controlConditionRole";
import { controlConditionUser } from "./controlConditionUser";
import { controlIf } from "./controlIf";
import { controlErrorHandler } from "./controlErrorHandler";
import { controlLoop } from "./controlLoop";
import { controlLoopEach } from "./controlLoopEach";
import { controlLoopEnd } from "./controlLoopEnd";
import { controlLoopExit } from "./controlLoopExit";
import { controlFlowEnd } from "./controlFlowEnd";
import { controlSleep } from "./controlSleep";
import { controlWebhookVerify } from "./controlWebhookVerify";
import { discordApiRequest } from "./discordApiRequest";
import { discordChannelCreate } from "./discordChannelCreate";
import { discordChannelDelete } from "./discordChannelDelete";
import { discordChannelEdit } from "./discordChannelEdit";
import { discordChannelGet } from "./discordChannelGet";
import { discordEntryCommand } from "./discordEntryCommand";
import { discordEntryComponentButton } from "./discordEntryComponentButton";
import { discordEntryEvent } from "./discordEntryEvent";
import { discordForumPostCreate } from "./discordForumPostCreate";
import { discordGuildEdit } from "./discordGuildEdit";
import { discordGuildGet } from "./discordGuildGet";
import { discordInviteCreate } from "./discordInviteCreate";
import { discordInviteDelete } from "./discordInviteDelete";
import { discordMemberBan } from "./discordMemberBan";
import { discordMemberEdit } from "./discordMemberEdit";
import { discordMemberGet } from "./discordMemberGet";
import { discordMemberKick } from "./discordMemberKick";
import { discordMemberRoleAdd } from "./discordMemberRoleAdd";
import { discordMemberRoleRemove } from "./discordMemberRoleRemove";
import { discordMemberTimeout } from "./discordMemberTimeout";
import { discordMemberUnban } from "./discordMemberUnban";
import { discordMemberVoiceEdit } from "./discordMemberVoiceEdit";
import { discordMessageBulkDelete } from "./discordMessageBulkDelete";
import { discordMessageCreate } from "./discordMessageCreate";
import { discordPersonaMessageCreate } from "./discordPersonaMessageCreate";
import { discordMessageDelete } from "./discordMessageDelete";
import { discordMessageEdit } from "./discordMessageEdit";
import { discordMessageForward } from "./discordMessageForward";
import { discordMessageGet } from "./discordMessageGet";
import { discordMessageList } from "./discordMessageList";
import { discordMessagePin } from "./discordMessagePin";
import { discordMessagePublish } from "./discordMessagePublish";
import { discordMessageReactionCreate } from "./discordMessageReactionCreate";
import { discordMessageReactionDelete } from "./discordMessageReactionDelete";
import { discordMessageUnpin } from "./discordMessageUnpin";
import { discordOptionCommandArgument } from "./discordOptionCommandArgument";
import { discordOptionCommandContexts } from "./discordOptionCommandContexts";
import { discordOptionCommandCooldown } from "./discordOptionCommandCooldown";
import { discordOptionCommandPermissions } from "./discordOptionCommandPermissions";
import { discordOptionEventFilter } from "./discordOptionEventFilter";
import { discordPollCreate } from "./discordPollCreate";
import { discordPollEnd } from "./discordPollEnd";
import { discordPrivateMessageCreate } from "./discordPrivateMessageCreate";
import { discordResponseCreate } from "./discordResponseCreate";
import { discordResponseDefer } from "./discordResponseDefer";
import { discordResponseDelete } from "./discordResponseDelete";
import { discordResponseEdit } from "./discordResponseEdit";
import { discordRoleCreate } from "./discordRoleCreate";
import { discordRoleDelete } from "./discordRoleDelete";
import { discordRoleEdit } from "./discordRoleEdit";
import { discordRoleGet } from "./discordRoleGet";
import { discordServerLeave } from "./discordServerLeave";
import { discordServerProfileEdit } from "./discordServerProfileEdit";
import { discordStatusSet } from "./discordStatusSet";
import { discordSuspendResponseModal } from "./discordSuspendResponseModal";
import { discordSuspendWaitMessage } from "./discordSuspendWaitMessage";
import { discordSuspendWaitReaction } from "./discordSuspendWaitReaction";
import { discordThreadCreate } from "./discordThreadCreate";
import { discordThreadMemberAdd } from "./discordThreadMemberAdd";
import { discordThreadMemberRemove } from "./discordThreadMemberRemove";
import { discordTypingTrigger } from "./discordTypingTrigger";
import { discordUserGet } from "./discordUserGet";
import { discordVoiceChannelJoin } from "./discordVoiceChannelJoin";
import { discordVoiceChannelLeave } from "./discordVoiceChannelLeave";
import { discordVoiceAudioPlay } from "./discordVoiceAudioPlay";
import { discordVoiceAudioStop } from "./discordVoiceAudioStop";
import { discordSoundboardSoundPlay } from "./discordSoundboardSoundPlay";
import { erlcCommandRun } from "./erlcCommandRun";
import { erlcServerGet } from "./erlcServerGet";
import { expressionEvaluate } from "./expressionEvaluate";
import { httpRequest } from "./httpRequest";
import { javascriptRun } from "./javascriptRun";
import { log } from "./log";
import { randomGenerate } from "./randomGenerate";
import { robloxUserGet } from "./robloxUserGet";
import { bloxlinkUserGet } from "./bloxlinkUserGet";
import { bloxlinkMemberList } from "./bloxlinkMemberList";
import { bloxlinkUserUpdate } from "./bloxlinkUserUpdate";
import { robloxGroupMemberGet } from "./robloxGroupMemberGet";
import { robloxGroupMemberRoleEdit } from "./robloxGroupMemberRoleEdit";
import { robloxGroupJoinRequestRespond } from "./robloxGroupJoinRequestRespond";
import { valueLookup } from "./valueLookup";
import { variableDelete } from "./variableDelete";
import { variableGet } from "./variableGet";
import { variableList } from "./variableList";
import { variableSet } from "./variableSet";
import { webhookResponseCreate } from "./webhookResponseCreate";
import { integrationApis } from "../integrations/apis";
import { ApiOperation } from "../integrations/api";

// Every block, in the order of the block explorer, then the blocks that aren't
// in it, like entries and the branches of conditions. The flow AI's catalog
// follows this order. File
// names start with the integration a block mainly acts on, if any.
export const blockDefinitions: BlockDefinition[] = [
  discordOptionCommandArgument,
  discordOptionCommandPermissions,
  discordOptionCommandContexts,
  discordOptionCommandCooldown,
  discordOptionEventFilter,
  discordResponseCreate,
  discordResponseEdit,
  discordResponseDelete,
  discordResponseDefer,
  discordSuspendResponseModal,
  webhookResponseCreate,
  discordMessageCreate,
  discordPersonaMessageCreate,
  discordMessageEdit,
  discordMessageDelete,
  discordMessageGet,
  discordMessageForward,
  discordPrivateMessageCreate,
  discordTypingTrigger,
  discordMessageReactionCreate,
  discordMessageReactionDelete,
  discordMessagePin,
  discordMessageUnpin,
  discordMessagePublish,
  discordPollCreate,
  discordPollEnd,
  discordMessageList,
  discordMessageBulkDelete,
  discordMemberBan,
  discordMemberUnban,
  discordMemberKick,
  discordMemberTimeout,
  discordMemberEdit,
  discordMemberGet,
  discordUserGet,
  discordMemberRoleAdd,
  discordMemberRoleRemove,
  discordRoleGet,
  discordRoleCreate,
  discordRoleEdit,
  discordRoleDelete,
  discordGuildGet,
  discordGuildEdit,
  discordChannelCreate,
  discordChannelEdit,
  discordChannelDelete,
  discordChannelGet,
  discordThreadCreate,
  discordForumPostCreate,
  discordThreadMemberAdd,
  discordThreadMemberRemove,
  discordInviteCreate,
  discordInviteDelete,
  discordVoiceChannelJoin,
  discordVoiceChannelLeave,
  discordMemberVoiceEdit,
  discordVoiceAudioPlay,
  discordVoiceAudioStop,
  discordSoundboardSoundPlay,
  discordStatusSet,
  discordServerProfileEdit,
  discordServerLeave,
  variableSet,
  variableDelete,
  variableGet,
  variableList,
  robloxUserGet,
  bloxlinkUserGet,
  bloxlinkMemberList,
  bloxlinkUserUpdate,
  robloxGroupMemberGet,
  robloxGroupMemberRoleEdit,
  robloxGroupJoinRequestRespond,
  cookieApiTranscriptCreate,
  cookieApiCardCreate,
  cookieApiQrCodeCreate,
  cookieApiCaptchaCreate,
  cookieApiCaptchaGet,
  cookieApiMinecraftUserGet,
  erlcServerGet,
  erlcCommandRun,
  aiChatCompletion,
  aiWebSearch,
  controlConditionAiChoice,
  controlAiCheck,
  aiScore,
  aiTranslate,
  httpRequest,
  discordApiRequest,
  expressionEvaluate,
  javascriptRun,
  randomGenerate,
  valueLookup,
  log,
  controlIf,
  controlConditionCompare,
  controlConditionUser,
  controlConditionChannel,
  controlConditionRole,
  controlWebhookVerify,
  controlLoop,
  controlLoopExit,
  controlErrorHandler,
  controlSleep,
  discordSuspendWaitMessage,
  discordSuspendWaitReaction,
  controlFlowEnd,
  discordEntryCommand,
  discordEntryEvent,
  discordEntryComponentButton,
  controlConditionItemCompare,
  controlConditionItemUser,
  controlConditionItemChannel,
  controlConditionItemRole,
  controlConditionItemAiChoice,
  controlConditionItemElse,
  controlLoopEach,
  controlLoopEnd,
].map(withOperation);

// Request blocks get what the spec knows from their operation in the
// integration's api.json: their credits, the same as a call of it from code,
// and where each field goes, its type and whether it's required.
function withOperation(block: BlockDefinition): BlockDefinition {
  const op = blockOperation(block);
  if (block.run.kind !== "request" || !op) return block;
  if (block.credits !== undefined) {
    throw new Error(`${block.type} gets its credits from its operation`);
  }
  return {
    ...block,
    credits: op.credits,
    fields: block.fields?.map((field) => withParam(block, op, field)),
  };
}

function withParam(
  block: BlockDefinition,
  op: ApiOperation,
  field: BlockField
): BlockField {
  const fail = (message: string) => {
    throw new Error(`${block.type}.${field.name} ${message}`);
  };
  if (field.in) fail("gets where it goes from its operation");

  // A JSON object's properties are those of the body.
  if (field.type === "json_object") return { ...field, in: "body" };

  const name = field.target ?? field.name;
  const locations = [
    ["path", op.path_params],
    ["query", op.query_params],
    ["body", op.body_params ?? []],
  ] as const;
  const [location, param] =
    locations
      .map(
        ([location, params]) =>
          [location, params.find((p) => p.name === name)] as const
      )
      .find(([, param]) => param) ?? [];
  // Bodies that are lists or unions don't list their parameters.
  if (!location && !(op.has_body && !op.body_params)) {
    fail(`has no parameter ${name} in ${op.id}`);
  }
  const paramTypes = ["snowflake", "integer", "boolean", "string"];
  if (!field.type && !paramTypes.includes(param?.type ?? "")) {
    fail(`needs a type, ${name} is ${param?.type ?? "unknown"}`);
  }

  return {
    ...field,
    in: location ?? "body",
    type: field.type ?? (param!.type as BlockFieldType),
    required: field.required || (!!param?.required && !field.fallback),
  };
}

// The operation a request block sends, from its integration's api.json.
export function blockOperation(block: BlockDefinition | undefined) {
  if (block?.run.kind !== "request") return undefined;
  const { integration, operation } = block.run;
  return integrationApis[integration]?.operations.find(
    (o) => o.id === operation
  );
}

const definitionsByType = new Map(blockDefinitions.map((b) => [b.type, b]));

export function getBlockDefinition(type: string | undefined) {
  return type ? definitionsByType.get(type) : undefined;
}

// The integrations a block needs: the one its request goes to and the ones
// it requires.
export function blockIntegrations(block: BlockDefinition) {
  const ids = [...(block.requires ?? [])];
  if (block.run.kind === "request" && !ids.includes(block.run.integration)) {
    ids.unshift(block.run.integration);
  }
  return ids;
}

// The blocks that send a request to an integration.
export function requestBlocks() {
  return blockDefinitions.filter(isRequestBlock);
}

// A test checks that every block with a request run has fields and credits.
export function isRequestBlock(
  block: BlockDefinition
): block is RequestBlockDefinition {
  return block.run.kind === "request";
}

// A URL, custom emoji or "none", or a standard emoji, which is never only
// ASCII. The service checks the same, see role_icon.go.
const roleIconRegex =
  /^\s*(none|https?:\/\/\S+|<a?:\w+:[0-9]+>|(?=\S*[^\x00-\x7f])\S+)\s*$/;

const formats: Record<BlockFieldType, [RegExp, string] | null> = {
  snowflake: discordApiParamFormats.snowflake,
  snowflake_list: [
    /^[0-9]+([,\s]+[0-9]+)*$/,
    "Must be IDs separated by commas",
  ],
  integer: discordApiParamFormats.integer,
  color: [colorRegex, "Must be a number or a hex color like #ff0000"],
  boolean: discordApiParamFormats.boolean,
  string: null,
  emoji: null,
  role_icon: [roleIconRegex, "Must be an image URL, an emoji or none"],
  seconds: [decimalRegex, "Must be a number of seconds"],
  seconds_until: [decimalRegex, "Must be a number of seconds"],
  invite_code: null,
  json_object: null,
};

const numberTypes: BlockFieldType[] = [
  "integer",
  "color",
  "seconds",
  "seconds_until",
];

function fieldSchema(field: BlockField) {
  // Emojis are objects, which only a block's own schema describes.
  if (!field.type || field.type === "emoji") {
    throw new Error(`Field ${field.name} needs its own schema`);
  }
  const type = field.type;

  let text = z.string();
  if (field.max_length) text = text.max(field.max_length);

  const withChecks = text.superRefine((value, ctx) => {
    if (!value) {
      if (field.required) {
        ctx.addIssue({ code: z.ZodIssueCode.custom, message: "Required" });
      }
      return;
    }

    // Placeholders in JSON go in its strings, so it's checked either way.
    if (type === "json_object" && !isJSONObject(value)) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: "Must be a JSON object",
      });
      return;
    }

    const [format, message] = formats[type] ?? [];
    // Placeholders are only checked when the flow runs.
    if (value.includes("{{")) {
      // Text and icon URLs can have placeholders anywhere.
      if (
        format &&
        !placeholderRegex.test(value) &&
        field.type !== "string" &&
        field.type !== "role_icon"
      ) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          message: `${message}, or a single {{ }} placeholder`,
        });
      }
      return;
    }
    if (format && !format.test(value)) {
      ctx.addIssue({ code: z.ZodIssueCode.custom, message });
      return;
    }
    if (field.options && !field.options.some((o) => o.value === value)) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: `Must be one of ${optionValues(field)}`,
      });
    }

    if (numberTypes.includes(type)) {
      const n =
        type === "color" ? parseColorValue(value) ?? NaN : Number(value);
      if (field.min !== undefined && n < field.min) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          message: `Must be at least ${field.min}`,
        });
      }
      if (field.max !== undefined && n > field.max) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          message: `Must be at most ${field.max}`,
        });
      }
    }
    if (field.type === "snowflake_list") {
      const count = value.split(/[,\s]+/).filter(Boolean).length;
      if (field.min !== undefined && count < field.min) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          message: `Must be at least ${field.min} IDs`,
        });
      }
      if (field.max !== undefined && count > field.max) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          message: `Must be at most ${field.max} IDs`,
        });
      }
    }
  });

  // Lists of IDs can also be stored as a list, whose items can be
  // placeholders.
  const listOrText =
    field.type === "snowflake_list"
      ? withChecks.or(
          z
            .array(
              z
                .string()
                .regex(
                  /^([0-9]+|\{\{[^{}]+\}\})$/,
                  "Must be IDs or single {{ }} placeholders"
                )
            )
            .min(field.min ?? 0)
            .max(field.max ?? Infinity)
        )
      : withChecks;

  // Values are stored as text, so the flow AI needs to know the format.
  let description = field.description!;
  if (field.type === "boolean") {
    description += ' Either "true" or "false".';
  } else if (field.options) {
    description += ` One of ${optionValues(field)}.`;
  }
  const described = templated(listOrText, description);
  // Numbers and booleans work too, as long as they have the right format.
  const schema = z.preprocess(
    (v) => (typeof v === "number" || typeof v === "boolean" ? String(v) : v),
    described
  );
  return field.required ? schema : schema.optional();
}

function isJSONObject(value: string) {
  try {
    const parsed = JSON.parse(value);
    return (
      typeof parsed === "object" && parsed !== null && !Array.isArray(parsed)
    );
  } catch {
    return false;
  }
}

function optionValues(field: BlockField) {
  return field.options!.map((o) => `"${o.value}"`).join(", ");
}

// The schema of a block, generated from its fields.
export function blockDataSchema(block: BlockDefinition) {
  const fields = block.fields ?? [];
  const names = fields.map((f) => f.name).join(", ");

  let base: z.ZodObject =
    block.custom_label === false ? z.object({}) : nodeBaseDataSchema;
  if (block.strict_settings) {
    base = base.catchall(
      z.never({
        error: `Unknown setting. This block's settings are: ${names}`,
      })
    );
  }

  const schema = base.extend({
    ...Object.fromEntries(fields.map((f) => [f.name, settingSchema(f)])),
    ...(block.audit_log_reason && { audit_log_reason: auditLogReasonSchema }),
    ...(block.result && { temporary_name: temporaryNameSchema }),
  });
  return block.refine ? block.refine(schema) : schema;
}

function settingSchema(field: BlockField) {
  if (typeof field.schema === "function") return field.schema();
  return field.schema ?? fieldSchema(field);
}

// The editor inputs of a block. Fields without a schema are edited by a
// generic input, named "field:" and the field's name.
export function blockDataFields(block: BlockDefinition) {
  const inputs = (block.fields ?? []).map((f) =>
    f.schema ? f.input ?? f.name : `field:${f.name}`
  );
  return [
    ...new Set(inputs),
    ...(block.audit_log_reason ? ["audit_log_reason"] : []),
    ...(block.result ? ["temporary_name"] : []),
    ...(block.custom_label === false ? [] : ["custom_label"]),
  ];
}
