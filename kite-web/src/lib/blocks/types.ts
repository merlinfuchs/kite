import { z } from "zod";
import { FlowContextType } from "../flow/context";
import { ThingType } from "../flow/expressionTypes";
import { NodeData } from "../flow/dataSchema";
import { Features } from "../types/wire.gen";
import { PermissionFlag } from "../discord/permissions";

// Every block is defined here: its settings, how it runs, what it returns and
// how it connects to other blocks. The service runs request blocks from the
// JSON that blocks.test.ts writes to kite-service/pkg/flow/block_definitions.json,
// and custom blocks with the Go handler registered under their type. See
// design/integrations.md.

export type BlockFieldType =
  | "snowflake"
  // A list placeholder, or IDs separated by commas or spaces.
  | "snowflake_list"
  | "integer"
  // A color, sent as a number. Also takes a hex code like #ff0000, and is
  // edited with a color picker.
  | "color"
  // A number of seconds. Fractions are dropped, like before these blocks were
  // requests.
  | "seconds"
  | "boolean"
  | "string"
  // An emoji setting like emoji_data, sent as its name or "name:id".
  | "emoji"
  // The icon of a role: an image URL, an emoji or "none", sent as the role's
  // icon or unicode_emoji.
  | "role_icon"
  // A number of seconds, sent as the timestamp that many seconds from now.
  | "seconds_until"
  // An invite code, which can also be its link, like discord.gg/code.
  | "invite_code"
  // A JSON object whose properties are sent as those of the body, with the
  // placeholders in its strings filled in.
  | "json_object";

export interface BlockField {
  // Setting in the node's data, like "channel_target" or "max_age". Settings
  // other blocks have too keep their meaning, e.g. channel_target is a channel.
  name: string;
  // Where a request block sends the setting, from the parameter of its
  // operation with the field's target. Not written in definitions, see
  // withOperation in index.ts. Settings of custom blocks have none.
  in?: "path" | "query" | "body";
  // Name in the request, if it differs from name.
  target?: string;
  // How a request sends the setting, and the generated schema and input of a
  // setting without a schema. Request blocks default to the type of the
  // parameter, so it's only needed for what Kite converts, like seconds.
  type?: BlockFieldType;
  // The setting's zod schema, for settings that need more than their type
  // gives, like objects or IDs that can be placeholders. It's generated from
  // the type otherwise. A function for schemas that depend on other blocks.
  schema?: z.ZodType | (() => z.ZodType);
  // The editor input of a setting with a schema, one of those registered in
  // FlowNodeEditor.tsx, if it isn't registered under the setting's name. An
  // input several fields name, which edits all of them, is shown once.
  // Settings without a schema get a generic input.
  input?: string;
  // Only needed without a schema, which describes the setting otherwise.
  label?: string;
  description?: string;
  // Request blocks require what their operation requires, unless the field
  // has a fallback. Set it to require more.
  required?: boolean;
  // Used when the field is left empty.
  fallback?: "guild" | "channel";
  // Range of a number, or length of a list. With a schema of their own,
  // fields are only checked against these and required when the request is
  // sent, not in the editor.
  min?: number;
  max?: number;
  max_length?: number;
  // The values a string field can have, picked from a list in the editor.
  options?: { value: string; label: string }[];
  widget?: "permissions";
  // The setting can use the app's secrets, like {{secrets.API_KEY}}. Its
  // handler has to evaluate it with them, see flowSecrets in the service. The
  // name of a property for settings where only it can, like the code of Run
  // JavaScript and not its inputs.
  secrets?: boolean | string;
  // Left out of the flow catalog, so the flow AI doesn't set it. For settings
  // it can't get right, like IDs of blocks, which it only knows by ref for the
  // blocks it adds.
  hidden_from_ai?: boolean;
}

// A request to an integration's API, with the bot's token or the app's
// credential for the integration.
export interface BlockRequest {
  kind: "request";
  // ID of the integration, see ../integrations.
  integration: string;
  // operationId in the integration's spec. The service sends the request
  // with the operation's method and path from
  // kite-service/pkg/flow/operations.json.
  operation: string;
  // Values Kite adds to the request, which aren't settings.
  inject?: BlockRequestInject[];
  // The block does one of several things the endpoint does, like a timeout
  // is one way of editing a member, so it doesn't replace the raw request.
  partial?: boolean;
}

export interface BlockRequestInject {
  in: "body";
  // Name of the parameter.
  name: string;
  // "discord_bot_token" is the app's bot token, for services that call
  // Discord for the app. The block needs Discord too.
  value: "discord_bot_token";
}

// Runs the Go handler registered under the block's type.
export interface BlockCustomRun {
  kind: "custom";
}

// Canvas components, see components.ts. Blocks without one use "action".
export type BlockComponent =
  | "action"
  | "action_message"
  | "option"
  | "option_command_argument"
  | "entry_command"
  | "entry_event"
  | "entry_component_button"
  // A condition, whose plus button adds the branch type it owns.
  | "condition"
  | "condition_item"
  | "control_loop"
  | "control_loop_each"
  | "control_loop_end"
  | "control_sleep"
  // An input and no outputs.
  | "terminal"
  // A labeled handle for each output, see output_labels.
  | "branches"
  | "suspend";

export interface BlockDefinition {
  // Node type, namespaced by the integration it acts on except for Discord.
  type: string;
  // Start of the IDs of new blocks, like "message" for message_k3f. Short, so
  // placeholders like result('message_k3f') stay short.
  id_prefix: string;
  title: string;
  description: string;
  icon: string;
  // Defaults to the color of the block's kind, e.g. actions are blue.
  color?: string;
  // Title of the block explorer section. Blocks without one are only created
  // with other blocks, like the branches of a condition.
  category?: string;
  // Flow types the block can be used in, otherwise those of its section.
  contexts?: FlowContextType[];
  // Responds to the interaction the flow runs with, which event listeners
  // only have after a button or select menu is used.
  needs_interaction?: boolean;
  // Output handles, defaults to ["default"].
  outputs?: string[];
  // Labels of the outputs of blocks drawn as "branches", and their color if
  // it isn't the default.
  output_labels?: Record<string, { label: string; color?: string }>;
  // Blocks created together with this one and connected to it with fixed
  // edges, like the else branch of a condition.
  owns?: string[];
  // For blocks without outputs, the owned block the flow continues from when
  // the block is inserted into a connection, like After loop.
  continues_from?: string;
  // Can't be deleted or duplicated, like the entry block.
  fixed?: boolean;
  component?: BlockComponent;
  // Integrations the block needs besides the one its request goes to.
  requires?: string[];
  // The block fails when the app doesn't have this feature.
  premium_feature?: keyof Features;
  // Request blocks leave it out, they cost the credits of their operation.
  credits?: number | ((data: NodeData) => number);
  permissions?: PermissionFlag[] | ((data: NodeData) => PermissionFlag[]);
  // The block's settings, from which its schema and editor are generated.
  fields?: BlockField[];
  // Adds rules over several settings to the generated schema, which the
  // fields' own schemas can't express.
  refine?: (schema: SettingsSchema) => z.ZodType;
  // Rejects settings the block doesn't know, so a misnamed one isn't lost.
  // Blocks that had a hand-written schema ignore them instead, as saved flows
  // can have settings it ignored.
  strict_settings?: boolean;
  // Blocks whose title isn't shown, like the branches of a condition, have no
  // custom label.
  custom_label?: false;
  audit_log_reason?: boolean;
  run: BlockRequest | BlockCustomRun;
  result?: BlockResult;
}

// The generated schema of a block's settings. Its refine functions read them
// untyped, like the settings of saved flows.
export type SettingsSchema = z.ZodType<Record<string, any>>;

export type BlockResult =
  | {
      // The type of the result, whose fields come from the service. Requests
      // are wrapped in it like the results of built-in blocks, so e.g.
      // {{result('id').mention}} works.
      thing: ThingType;
      list?: boolean;
      description?: string;
      schema?: undefined;
    }
  | { thing?: undefined; list?: undefined; schema: z.ZodType };

// A block that sends a request.
export type RequestBlockDefinition = BlockDefinition & {
  run: BlockRequest;
  fields: BlockField[];
  // From the operation, see withOperationCredits in index.ts.
  credits: number;
};
