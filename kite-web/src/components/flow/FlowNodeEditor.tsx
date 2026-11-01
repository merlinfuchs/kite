import { discordEmojiUrl } from "@/tools/common/utils/discordCdn";
import { discordEventTypes } from "@/lib/flow/eventTypes";
import { auditLogActions } from "@/lib/flow/auditLogActions";
import { voiceStateActions } from "@/lib/flow/voiceStateActions";
import {
  decodePermissionsBitset,
  encodePermissionsBitset,
  permissionBits,
} from "@/lib/discord/permissions";
import { getNodeCreditsCost, useNodeValues } from "@/lib/flow/nodes";
import { duplicateFlowNodes } from "@/lib/flow/clipboard";
import { activityTypeOptions, statusOptions } from "@/lib/discord/presence";
import {
  useAppFeature,
  useAppStateGuilds,
  useBundleInstalls,
  useFeaturePlan,
} from "@/lib/hooks/api";
import {
  formatMissingPermissions,
  missingGuildPermissions,
  nodeNeedsRoleHierarchy,
  nodePermissions,
  permissionLabel,
} from "@/lib/flow/templatePermissions";
import { getFlowCredits } from "@/lib/flow/credits";
import { describeList } from "@/lib/flow/list";
import {
  commandTypeOptions,
  isContextMenuCommand,
} from "@/lib/flow/commandTypes";
import {
  getCommandArguments,
  moveCommandArgument,
} from "@/lib/flow/commandArguments";
import { insertAtCursor } from "@/lib/insertText";
import {
  aiAnswerLimits,
  aiModelTiers,
  aiOutputStepTokens,
  aiPromptLimits,
  getAiModelTier,
} from "@/lib/flow/aiModels";
import {
  blockIntegrations,
  blockOperation,
  getBlockDefinition,
} from "@/lib/blocks";
import { parseColorValue } from "@/tools/common/utils/color";
import { aiScoreMaxLevels } from "@/lib/blocks/aiScore";
import { aiTranslateLimits } from "@/lib/blocks/aiTranslate";
import { translateLanguages } from "@/lib/flow/translateLanguages";
import {
  colorsForEffect,
  defaultNameStyleColors,
  nameStyleEffects,
  nameStyleFonts,
} from "@/lib/nameStyle";
import {
  javascriptMaxInputs,
  javascriptMaxVariables,
} from "@/lib/blocks/javascriptRun";
import { randomModes } from "@/lib/blocks/randomGenerate";
import { variableListSorts } from "@/lib/blocks/variableList";
import {
  lookupMaxRows,
  lookupModes,
  parseLookupLines,
} from "@/lib/blocks/valueLookup";
import ColorPicker from "@/tools/common/components/ColorPicker";
import {
  getIntegration,
  integrations,
  needsCredential,
} from "@/lib/integrations";
import { useMissingIntegrations } from "@/lib/integrations/hooks";
import { AppIntegrationEnableButton } from "../app/AppIntegrationList";
import { CredentialIntegration } from "@/lib/integrations/types";
import {
  discordApiOperationLabel,
  discordApiOperations,
  getDiscordApiOperation,
} from "@/lib/flow/discordApi";
import { EventTypeScheduleCron, EventTypeWebhook } from "@/lib/types/flow.gen";
import { useAppId } from "@/lib/hooks/params";
import { useAssetQuery } from "@/lib/api/queries";
import { useAssetCreateMutation } from "@/lib/api/mutations";
import { toast } from "sonner";
import {
  CommandArgumentChoiceData,
  DiscordAPIRequestData,
  EmojiData,
  HTTPRequestData,
  LookupRow,
  MaxEventFilterValues,
  PermissionOverwriteData,
  PollAnswerData,
  PollData,
  ServerProfileData,
  StatusData,
} from "@/lib/types/flow.gen";
import {
  Node,
  useEdges,
  useNodes,
  useReactFlow,
  useStoreApi,
} from "@xyflow/react";
import {
  booleanEventFilterTargets,
  eventFilterTargetLabels,
  getEventFilterModes,
  getEventFilterTargets,
  isPickedEventFilterTarget,
} from "@/lib/flow/eventFilterTargets";
import {
  CheckIcon,
  ChevronDownIcon,
  ChevronRightIcon,
  ChevronUpIcon,
  CircleAlertIcon,
  CopyIcon,
  HelpCircleIcon,
  MinusIcon,
  PencilIcon,
  PlusIcon,
  SmileIcon,
  TrashIcon,
  XIcon,
  PlugIcon,
  ShieldIcon,
  ShieldAlertIcon,
} from "lucide-react";
import Link from "next/link";
import {
  ChangeEvent,
  ReactNode,
  memo,
  useCallback,
  useContext,
  useMemo,
  useRef,
  useState,
} from "react";
import {
  EditOnly,
  FlowReadOnlyContext,
  PreviewInert,
  useFlowMessages,
  useFlowVariables,
} from "@/lib/flow/context";
import { NodeData, NodeProps } from "../../lib/flow/dataSchema";
import FlowMessageViewDialog from "./FlowMessageViewDialog";
import MessageCreateDialog from "../app/MessageCreateDialog";
import VariableCreateDialog from "../app/VariableCreateDialog";
import EmojiInsertButton from "../common/EmojiInsertButton";
import EmojiPicker from "../common/EmojiPicker";
import ConfirmDialog from "../common/ConfirmDialog";
import EntitySelect from "../common/EntitySelect";
import { GroupableItem, itemGroup, sortByGroup } from "@/lib/flow/itemGroups";
import JsonEditor from "../common/JsonEditor";
import HttpRequestTestDialog from "./HttpRequestTestDialog";
import PlaceholderInput from "../common/PlaceholderInput";
import WebhookUrlInput from "../common/WebhookUrlInput";
import {
  webhookVerifyAlgorithms,
  webhookVerifyEncodings,
  webhookVerifyPresets,
} from "@/lib/blocks/controlWebhookVerify";
import {
  waitFromOptions,
  waitLocationOptions,
} from "@/lib/blocks/discordSuspendWaitMessage";
import { robloxGroupRoleModes } from "@/lib/blocks/robloxGroupMemberRoleEdit";
import { robloxJoinRequestActions } from "@/lib/blocks/robloxGroupJoinRequestRespond";
import ScheduleCronPreview, {
  ScheduleCronHelp,
} from "../common/ScheduleCronPreview";
import Twemoji from "../common/Twemoji";
import MessageEditorDialog from "../message/MessageEditorDialog";
import { hasComponentsV2Flag } from "@/lib/message/schema";
import { channelTypeOptions } from "@/lib/message/selectMenu";
import { z } from "zod";
import { Button } from "../ui/button";
import { Card } from "../ui/card";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "../ui/dialog";
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuTrigger,
} from "../ui/dropdown-menu";
import { Input } from "../ui/input";
import { Popover, PopoverContent, PopoverTrigger } from "../ui/popover";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "../ui/command";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectSeparator,
  SelectTrigger,
  SelectValue,
} from "../ui/select";
import { Switch } from "../ui/switch";
import { Textarea } from "../ui/textarea";
import { Tooltip, TooltipContent, TooltipTrigger } from "../ui/tooltip";
import { GuildChoiceSetting, guildChoiceSettings } from "@/lib/guildSettings";
import FlowDialogTrigger from "./FlowDialogTrigger";
import FlowJsonInput from "./FlowJsonInput";
import FlowCodeInput from "./FlowCodeInput";
import FlowPlaceholderExplorer from "./FlowPlaceholderExplorer";
import ModalEditorDialog from "./modal/ModalEditorDialog";
import env from "@/lib/env/client";
import { ScrollArea } from "../ui/scroll-area";
import MessageCollapsibleSection from "../message/MessageCollapsibleSection";
import { cn } from "@/lib/utils";
import ImageUploadButton from "@/tools/common/components/ImageUploadButton";

interface Props {
  nodeId: string;
  className?: string;
  hideTitle?: boolean;
}

interface InputProps {
  id: string;
  type: string;
  // The setting a generic input of a block's field edits.
  name?: string;
  data: NodeData;
  updateData: (newData: Partial<NodeData>) => void;
  errors: Record<string, string>;
}

// The editor inputs of block settings, by the names blocks use in their
// fields. A test checks every block's inputs exist.
export const settingInputs: Record<string, any> = {
  custom_label: CustomLabelInput,
  temporary_name: TemporaryNameInput,
  name: NameInput,
  description: DescriptionInput,
  command_type: CommandTypeInput,
  command_argument_order: CommandArgumentOrderInput,
  command_argument_type: CommandArgumentTypeInput,
  command_argument_required: CommandArgumentRequiredInput,
  command_argument_min_value: CommandArgumentMinValueInput,
  command_argument_max_value: CommandArgumentMaxValueInput,
  command_argument_max_length: CommandArgumentMaxLengthInput,
  command_argument_choices: CommandArgumentChoicesInput,
  command_disabled_contexts: CommandContextsInput,
  command_disabled_integrations: CommandIntegrationsInput,
  command_permissions: CommandPermissionsInput,
  cooldown_scope: CooldownScopeInput,
  cooldown_duration_seconds: CooldownDurationSecondsInput,
  cooldown_message: CooldownMessageInput,
  event_type: EventTypeInput,
  event_schedule_cron: EventScheduleCronInput,
  event_filter_target: EventFilterTargetInput,
  event_filter_mode: EventFilterModeInput,
  event_filter_value: EventFilterValueInput,
  event_filter_values: EventFilterValuesInput,
  event_filter_ignore_case: EventFilterIgnoreCaseInput,
  message_data: MessageDataInput,
  message_template_id: MessageTemplateInput,
  message_target: MessageTargetInput,
  emoji_data: EmojiDataInput,
  poll_data: PollDataInput,
  response_target: ResponseTargetInput,
  reply_target: ReplyTargetInput,
  message_ephemeral: MessageEphemeralInput,
  modal_data: ModalDataInput,
  channel_data: ChannelDataInput,
  channel_edit_data: ChannelEditDataInput,
  thread_data: ThreadDataInput,
  forum_post_data: ForumPostDataInput,
  channel_target: ChannelTargetInput,
  forward_source_channel_target: ForwardSourceChannelTargetInput,
  forward_channel_target: ForwardChannelTargetInput,
  persona_name: PersonaNameInput,
  persona_avatar_url: PersonaAvatarUrlInput,
  voice_self_mute: VoiceSelfMuteInput,
  voice_self_deaf: VoiceSelfDeafInput,
  member_voice_mute: MemberVoiceMuteInput,
  member_voice_deaf: MemberVoiceDeafInput,
  audio_channel_target: AudioChannelTargetInput,
  audio_asset_id: AudioAssetInput,
  audio_leave_after: AudioLeaveAfterInput,
  status_data: StatusDataInput,
  server_profile_data: ServerProfileDataInput,
  verification_level: guildChoiceInput("verification_level"),
  default_message_notifications: guildChoiceInput(
    "default_message_notifications"
  ),
  explicit_content_filter: guildChoiceInput("explicit_content_filter"),
  afk_timeout: guildChoiceInput("afk_timeout"),
  role_data: RoleDataInput,
  role_target: RoleTargetInput,
  variable_id: VariableIdInput,
  variable_scope: VariableScopeInput,
  variable_operation: VariableOperationInput,
  variable_list: VariableListInput,
  variable_value: VariableValueInput,
  http_request_data: HttpRequestDataInput,
  discord_api_request_data: DiscordApiRequestDataInput,
  webhook_verify: WebhookVerifyInput,
  webhook_response_status: WebhookResponseStatusInput,
  webhook_response_content_type: WebhookResponseContentTypeInput,
  webhook_response_body: WebhookResponseBodyInput,
  ai_chat_completion_data: AiChatCompletionDataInput,
  ai_web_search_data: AiWebSearchDataInput,
  ai_choice_data: AiChoiceDataInput,
  ai_check_data: AiCheckDataInput,
  ai_score_data: AiScoreDataInput,
  ai_translate_data: AiTranslateDataInput,
  ai_choice_name: AiChoiceNameInput,
  ai_choice_description: AiChoiceDescriptionInput,
  expression: ExpressionInput,
  javascript_data: JavaScriptDataInput,
  random: RandomInput,
  lookup_value: LookupValueInput,
  lookup_mode: LookupModeInput,
  lookup_ignore_case: LookupIgnoreCaseInput,
  lookup_rows: LookupRowsInput,
  lookup_default: LookupDefaultInput,
  audit_log_reason: AuditLogReasonInput,
  user_target: UserTargetInput,
  guild_target: GuildTargetInput,
  member_ban_delete_message_duration_seconds:
    MemberBanDeleteMessageDurationInput,
  member_timeout_duration_seconds: MemberTimeoutDurationInput,
  member_data: MemberNickInput,
  roblox_user_target: RobloxUserTargetInput,
  roblox_lookup_mode: RobloxLookupModeInput,
  roblox_group_id: RobloxGroupIdInput,
  roblox_group_role: RobloxGroupRoleInput,
  roblox_group_role_mode: RobloxGroupRoleModeInput,
  roblox_join_request_action: RobloxJoinRequestActionInput,
  log_level: LogLevelInput,
  log_message: LogMessageInput,
  condition_compare_base_value: ConditionCompareBaseValueInput,
  condition_item_compare_mode: ConditionItemCompareModeInput,
  condition_item_compare_value: ConditionItemCompareValueInput,
  condition_item_ignore_case: ConditionItemIgnoreCaseInput,
  condition_user_base_value: ConditionUserBaseValueInput,
  condition_item_user_mode: ConditionItemUserModeInput,
  condition_item_user_value: ConditionItemUserValueInput,
  condition_channel_base_value: ConditionChannelBaseValueInput,
  condition_item_channel_mode: ConditionItemChannelModeInput,
  condition_item_channel_value: ConditionItemChannelValueInput,
  condition_role_base_value: ConditionRoleBaseValueInput,
  condition_item_role_mode: ConditionItemRoleModeInput,
  condition_item_role_value: ConditionItemRoleValueInput,
  condition_allow_multiple: ConditionAllowMultipleInput,
  loop_count: ControlLoopCountInput,
  sleep_duration_seconds: ControlSleepDurationInput,
  wait_reply: WaitReplyInput,
};

// A setting that fails every option of a union, like an ID or a placeholder,
// only says "Invalid input". Its options usually share one message that says
// what's allowed, so that is shown instead.
function issueMessage(issue: z.core.$ZodIssue) {
  if (issue.code === "invalid_union") {
    const messages = new Set(issue.errors.flat().map((i) => i.message));
    if (messages.size === 1) return [...messages][0];
  }
  return issue.message;
}

function nodeTypeDocsPage(nodeType: string) {
  let group: string | null = null;
  if (nodeType.startsWith("action_")) {
    group = "actions";
  } else if (
    nodeType.startsWith("control_") ||
    nodeType.startsWith("suspend_wait_")
  ) {
    group = "controls";
  } else if (nodeType.startsWith("option_")) {
    group = "options";
  } else if (nodeType.startsWith("entry_")) {
    group = "entries";
  }

  if (!group) {
    return null;
  }

  return (
    env.NEXT_PUBLIC_DOCS_LINK + "/reference/blocks/" + group + "/" + nodeType
  );
}

export default function FlowNodeEditor({
  nodeId,
  className,
  hideTitle,
}: Props) {
  const { setNodes, setEdges, getNodes, getEdges, deleteElements } =
    useReactFlow<Node<NodeData>>();
  const store = useStoreApi();

  function close() {
    store.getState().addSelectedNodes([]);
  }

  const nodes = useNodes<Node<NodeData>>();
  // Flows that are only shown, like the ones of a template, show the settings
  // of their blocks without letting them change.
  const readOnly = useContext(FlowReadOnlyContext);

  const node = nodes.find((n) => n.id === nodeId);
  const data = node?.data;

  const updateData = useCallback(
    (newData: Partial<NodeData>) => {
      // Nothing in a preview changes, even where an input misses it.
      if (readOnly) return;
      setNodes((nodes) =>
        nodes.map((n) => {
          if (n.id === nodeId) {
            return {
              ...n,
              data: {
                ...n.data,
                ...newData,
              },
            };
          }
          return n;
        })
      );
    },
    [setNodes, nodeId, readOnly]
  );

  function deleteNode() {
    deleteElements({
      nodes: [node!],
    });
  }

  function duplicateNode() {
    if (!node) return;

    const [newNodes, newEdges] = duplicateFlowNodes(
      [node.id],
      getNodes(),
      getEdges()
    );
    setNodes((nodes) =>
      nodes.concat(newNodes.map((n) => ({ ...n, selected: false })))
    );
    setEdges((edges) => edges.concat(newEdges));
  }

  const values = useNodeValues(node?.type!);

  const appId = useAppId();
  const premiumFeature = values.premiumFeature;
  const hasPremiumFeature = useAppFeature((f) =>
    premiumFeature ? !!f[premiumFeature] : true
  );
  const premiumPlan = useFeaturePlan(premiumFeature);
  const missingIntegrations = useMissingIntegrations(node?.type);
  const guilds = useAppStateGuilds();

  const requiredPermissions = useMemo(
    () => (node ? nodePermissions(node) : []),
    [node]
  );
  const needsRoleHierarchy = nodeNeedsRoleHierarchy(node?.type);
  const missingPermissions = useMemo(
    () => missingGuildPermissions(requiredPermissions, guilds),
    [requiredPermissions, guilds]
  );

  const errors: Record<string, string> = useMemo(() => {
    if (!values.dataSchema) return {};

    const res = values.dataSchema.safeParse(data);
    if (res.success) {
      return {};
    }

    return Object.fromEntries(
      res.error.issues.map((issue) => [
        issue.path.join("."),
        issueMessage(issue),
      ])
    );
  }, [values.dataSchema, data]);

  if (!node || !data) return null;

  const creditsCost = getNodeCreditsCost(values, data);
  // The services other than Discord the block talks to, like Cookie API.
  const block = getBlockDefinition(node.type);
  const blockServices = (block ? blockIntegrations(block) : [])
    .filter((id) => id !== "discord")
    .map((id) => getIntegration(id)?.name ?? id);

  const docsPage = nodeTypeDocsPage(node.type!);

  return (
    <div
      className={cn(
        "bg-background flex flex-col min-h-0 overflow-hidden",
        // Above the panel it covers, whose content can stack, like the
        // avatars of message previews in test results.
        className ?? "absolute top-0 left-0 w-96 h-full z-10"
      )}
    >
      <ScrollArea className="flex-1 min-h-0 w-full">
        <div className="p-5">
          <div className="flex-none">
            {!hideTitle && (
              <div className="flex items-start justify-between mb-5">
                <div className="text-xl font-bold text-foreground">
                  Block settings
                </div>
                <XIcon
                  className="h-6 w-6 text-muted-foreground hover:text-foreground cursor-pointer"
                  onClick={close}
                />
              </div>
            )}
            <div className="mb-5">
              <div className="flex items-center gap-1.5">
                <div className="text-lg font-bold text-foreground mb-1">
                  {values.defaultTitle}
                </div>
                {docsPage && (
                  <Link href={docsPage} target="_blank">
                    <HelpCircleIcon className="h-5 w-5 text-muted-foreground hover:text-foreground" />
                  </Link>
                )}
              </div>
              <div className="text-muted-foreground mb-3">
                {values.defaultDescription}
              </div>
              <div className="flex gap-2 flex-wrap">
                <div className="bg-muted rounded px-2 py-1 text-xs">
                  {nodeId}
                </div>
                {!!creditsCost && (
                  <div className="bg-muted rounded px-2 py-1 text-xs flex gap-1">
                    {creditsCost}
                    <div>credit{creditsCost === 1 ? "" : "s"}</div>
                  </div>
                )}
                {blockServices.map((name) => (
                  <div
                    key={name}
                    className="bg-muted rounded px-2 py-1 text-xs flex items-center gap-1"
                  >
                    <PlugIcon className="h-3 w-3" />
                    {name}
                  </div>
                ))}
                {requiredPermissions.map((perm) => (
                  <div
                    key={perm}
                    className="bg-muted rounded px-2 py-1 text-xs flex items-center gap-1"
                  >
                    <ShieldIcon className="h-3 w-3" />
                    {permissionLabel(perm)}
                  </div>
                ))}
              </div>
            </div>
          </div>
          <div className="space-y-3 flex-auto">
            {hasPremiumFeature === false && (
              <div className="text-sm text-muted-foreground bg-muted rounded p-3">
                This block requires{" "}
                <Link
                  href={`/apps/${appId}/premium`}
                  target="_blank"
                  className="text-primary hover:underline"
                >
                  {premiumPlan ? `Kite ${premiumPlan.title}` : "a paid plan"}
                </Link>{" "}
                and fails without it.
              </div>
            )}
            {!readOnly &&
              missingIntegrations.map((integration) => (
                <div
                  key={integration.id}
                  className="flex items-center gap-3 rounded-md border p-3 text-sm"
                >
                  <PlugIcon className="h-4 w-4 flex-none text-muted-foreground" />
                  <div className="flex-1 text-muted-foreground">
                    Uses {integration.name}, which isn&apos;t enabled in your
                    app. This block fails until you enable it.
                  </div>
                  <AppIntegrationEnableButton integration={integration} />
                </div>
              ))}
            {!readOnly && missingPermissions.permissions.length > 0 && (
              <div className="flex gap-2.5 rounded-lg border border-amber-500/50 bg-amber-500/10 p-3 text-xs text-amber-600 dark:text-amber-500">
                <CircleAlertIcon className="h-4 w-4 flex-none mt-0.5" />
                <div>
                  <span className="font-semibold">Missing permissions: </span>
                  {formatMissingPermissions(missingPermissions)}
                </div>
              </div>
            )}
            {needsRoleHierarchy && (
              <div className="flex gap-2.5 rounded-lg border border-border bg-muted/40 p-3 text-xs text-muted-foreground">
                <ShieldAlertIcon className="h-4 w-4 flex-none mt-0.5 text-muted-foreground" />
                <div>
                  <span className="font-semibold text-foreground">
                    Role hierarchy:{" "}
                  </span>
                  Put your bot&apos;s role above the roles of the members it
                  acts on so it can manage them.
                </div>
              </div>
            )}
            {values.dataFields.map((field) => {
              // Fields of a block's definition without an input of their own.
              const name = field.startsWith("field:")
                ? field.slice("field:".length)
                : undefined;
              const Input = name ? BlockFieldInput : settingInputs[field];
              if (!Input) return null;

              return (
                <Input
                  key={`${nodeId}-${field}`}
                  id={nodeId}
                  type={node.type}
                  name={name}
                  data={data}
                  updateData={updateData}
                  errors={errors}
                />
              );
            })}
          </div>
          <div className="flex-none space-y-3 mt-5">
            {!values.fixed && !readOnly && (
              <>
                <Button
                  variant="destructive"
                  onClick={deleteNode}
                  className="w-full flex gap-2"
                >
                  <TrashIcon className="h-5 w-5" />
                  <div>Delete block</div>
                </Button>
                <Button
                  variant="secondary"
                  onClick={duplicateNode}
                  className="w-full flex gap-2"
                >
                  <CopyIcon className="h-5 w-5" />
                  <div>Duplicate block</div>
                </Button>
              </>
            )}
          </div>
        </div>
      </ScrollArea>
    </div>
  );
}

function CustomLabelInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      field="custom_label"
      title="Custom label"
      description="Set a custom label for this block so it's easier to recognize. This is optional."
      value={data.custom_label || ""}
      updateValue={(v) => updateData({ custom_label: v || undefined })}
      errors={errors}
    />
  );
}

function TemporaryNameInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      field="temporary_name"
      title="Temporary variable"
      description="Store the result of this block in a temporary variable to use later."
      value={data.temporary_name || ""}
      updateValue={(v) => updateData({ temporary_name: v || undefined })}
      errors={errors}
    />
  );
}

function NameInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      field="name"
      title="Name"
      value={data.name || ""}
      updateValue={(v) => updateData({ name: v || undefined })}
      errors={errors}
    />
  );
}

function DescriptionInput({ type, data, updateData, errors }: InputProps) {
  // Only slash commands have a description in Discord.
  if (type === "entry_command" && isContextMenuCommand(data)) return null;

  return (
    <BaseInput
      field="description"
      title="Description"
      value={data.description || ""}
      updateValue={(v) => updateData({ description: v || undefined })}
      errors={errors}
    />
  );
}

function CommandArgumentOrderInput({ id, updateData }: InputProps) {
  const nodes = useNodes<Node<NodeData>>();
  const edges = useEdges();

  const args = useMemo(() => {
    const entry = nodes.find((n) => n.id === id);
    return entry ? getCommandArguments(entry, nodes, edges) : [];
  }, [id, nodes, edges]);

  if (args.length < 2) return null;

  function move(index: number, direction: -1 | 1) {
    const order = moveCommandArgument(args, index, direction);
    if (order) {
      updateData({ command_argument_order: order });
    }
  }

  return (
    <div>
      <div className="font-medium text-foreground mb-2">Argument order</div>
      <div className="text-muted-foreground text-sm mb-2">
        The order of the arguments in Discord. Required arguments always come
        before optional ones.
      </div>
      <div className="flex flex-col gap-2">
        {args.map((arg, i) => (
          <div
            className="flex items-center gap-2 border rounded-md pl-3 pr-1 py-1"
            key={arg.id}
          >
            <div className="text-sm text-muted-foreground w-4 flex-none">
              {i + 1}
            </div>
            <div className="text-sm text-foreground truncate flex-auto">
              {arg.data.name || "unnamed"}
            </div>
            <div className="text-xs text-muted-foreground flex-none">
              {arg.data.command_argument_required ? "Required" : "Optional"}
            </div>
            <EditOnly>
              <div className="flex flex-none">
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  className="h-8 w-8"
                  disabled={!moveCommandArgument(args, i, -1)}
                  onClick={() => move(i, -1)}
                  aria-label="Move up"
                >
                  <ChevronUpIcon className="h-5 w-5" />
                </Button>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  className="h-8 w-8"
                  disabled={!moveCommandArgument(args, i, 1)}
                  onClick={() => move(i, 1)}
                  aria-label="Move down"
                >
                  <ChevronDownIcon className="h-5 w-5" />
                </Button>
              </div>
            </EditOnly>
          </div>
        ))}
      </div>
    </div>
  );
}

function CommandArgumentTypeInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      field="command_argument_type"
      title="Argument type"
      type="select"
      options={[
        { value: "string", label: "Text" },
        { value: "integer", label: "Whole number" },
        { value: "number", label: "Decimal number" },
        { value: "boolean", label: "True/False" },
        { value: "user", label: "User" },
        { value: "channel", label: "Channel" },
        { value: "role", label: "Role" },
        { value: "mentionable", label: "Mentionable" },
        { value: "attachment", label: "Attachment" },
      ]}
      value={data.command_argument_type || ""}
      updateValue={(v) => updateData({ command_argument_type: v || undefined })}
      errors={errors}
    />
  );
}

function CommandTypeInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      field="command_type"
      title="Type"
      description="User and Message commands show in the Apps menu when someone right-clicks a user or message."
      type="select"
      options={commandTypeOptions}
      value={data.command_type || "chat_input"}
      updateValue={(v) => updateData({ command_type: v || undefined })}
      errors={errors}
    />
  );
}

function CommandArgumentRequiredInput({
  data,
  updateData,
  errors,
}: InputProps) {
  return (
    <BaseCheckbox
      field="command_argument_required"
      title="Argument required"
      value={!!data.command_argument_required}
      updateValue={(v) =>
        updateData({ command_argument_required: v || undefined })
      }
      errors={errors}
    />
  );
}

function CommandArgumentMinValueInput({
  data,
  updateData,
  errors,
}: InputProps) {
  if (
    data.command_argument_type !== "number" &&
    data.command_argument_type !== "integer"
  )
    return null;

  return (
    <BaseInput
      type="text"
      field="command_argument_min_value"
      title="Minimum value"
      value={data.command_argument_min_value?.toString() || ""}
      updateValue={(v) =>
        updateData({
          command_argument_min_value: parseFloat(v) || undefined,
        })
      }
      errors={errors}
    />
  );
}

function CommandArgumentMaxValueInput({
  data,
  updateData,
  errors,
}: InputProps) {
  if (
    data.command_argument_type !== "number" &&
    data.command_argument_type !== "integer"
  )
    return null;

  return (
    <BaseInput
      type="text"
      field="command_argument_max_value"
      title="Maximum value"
      value={data.command_argument_max_value?.toString() || ""}
      updateValue={(v) =>
        updateData({
          command_argument_max_value: parseFloat(v) || undefined,
        })
      }
      errors={errors}
    />
  );
}

function CommandArgumentMaxLengthInput({
  data,
  updateData,
  errors,
}: InputProps) {
  if (data.command_argument_type !== "string") return null;

  return (
    <BaseInput
      type="text"
      field="command_argument_max_length"
      title="Maximum length"
      value={data.command_argument_max_length?.toString() || ""}
      updateValue={(v) =>
        updateData({ command_argument_max_length: parseInt(v) || undefined })
      }
      errors={errors}
    />
  );
}

function CommandArgumentChoicesInput({ data, updateData, errors }: InputProps) {
  const readOnly = useContext(FlowReadOnlyContext);
  const addChoice = useCallback(() => {
    updateData({
      command_argument_choices: [
        ...(data.command_argument_choices || []),
        { name: "", value: "" },
      ],
    });
  }, [updateData, data]);

  const clearChoices = useCallback(() => {
    updateData({
      command_argument_choices: [],
    });
  }, [updateData]);

  const removeChoice = useCallback(
    (i: number) => {
      updateData({
        command_argument_choices: data.command_argument_choices?.filter(
          (_, j) => j !== i
        ),
      });
    },
    [updateData, data]
  );

  const updateChoice = useCallback(
    (i: number, newData: Partial<CommandArgumentChoiceData>) => {
      updateData({
        command_argument_choices: data.command_argument_choices?.map((c, j) =>
          j === i ? { ...c, ...newData } : c
        ),
      });
    },
    [updateData, data]
  );

  if (
    data.command_argument_type !== "string" &&
    data.command_argument_type !== "integer" &&
    data.command_argument_type !== "number"
  )
    return null;

  return (
    <div>
      <div className="font-medium text-foreground mb-2">Choices</div>
      <div className="text-muted-foreground text-sm mb-2">
        Let users choose from a list of options. Leave this blank to allow any
        value.
      </div>
      <div className="flex flex-col gap-3 mb-3">
        {data.command_argument_choices?.map((choice, i) => (
          <div className="flex gap-2" key={i}>
            <Input
              type="text"
              placeholder="Name"
              value={choice.name || ""}
              onChange={(e) => updateChoice(i, { name: e.target.value })}
              readOnly={readOnly}
            />
            <Input
              type="text"
              placeholder="Value"
              value={choice.value || ""}
              onChange={(e) => updateChoice(i, { value: e.target.value })}
              readOnly={readOnly}
            />
            <EditOnly>
              <Button
                variant="outline"
                size="icon"
                className="flex-none"
                aria-label="Remove choice"
                onClick={() => removeChoice(i)}
              >
                <MinusIcon className="h-5 w-5" />
              </Button>
            </EditOnly>
          </div>
        ))}
      </div>
      <EditOnly>
        <div className="flex space-x-2">
          <Button variant="outline" size="icon" onClick={addChoice}>
            <PlusIcon className="h-5 w-5" />
          </Button>
          <Button variant="outline" size="icon" onClick={clearChoices}>
            <TrashIcon className="h-5 w-5" />
          </Button>
        </div>
      </EditOnly>
    </div>
  );
}

function CommandPermissionsInput({ data, updateData, errors }: InputProps) {
  return (
    <BasePermissionInput
      field="command_permissions"
      title="Required permissions"
      value={data.command_permissions || "0"}
      updateValue={(v) =>
        updateData({
          command_permissions: v === "0" ? undefined : v,
        })
      }
      errors={errors}
      searchable
    />
  );
}

function CooldownScopeInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      field="cooldown_scope"
      title="Cooldown scope"
      description="Who the cooldown applies to."
      type="select"
      options={[
        { value: "user", label: "Per user" },
        { value: "guild", label: "Per server" },
        { value: "global", label: "Global" },
      ]}
      value={data.cooldown_scope || "user"}
      updateValue={(v) => updateData({ cooldown_scope: v || undefined })}
      errors={errors}
    />
  );
}

function CooldownDurationSecondsInput({
  data,
  updateData,
  errors,
}: InputProps) {
  return (
    <BaseInput
      field="cooldown_duration_seconds"
      title="Cooldown duration"
      description="How many seconds the command is on cooldown for after it's used, up to 3600 (1 hour). Cooldowns reset when Kite restarts, so use stored variables for longer ones."
      value={data.cooldown_duration_seconds || ""}
      updateValue={(v) =>
        updateData({
          cooldown_duration_seconds: v || undefined,
        })
      }
      errors={errors}
      placeholders
    />
  );
}

function CooldownMessageInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="textarea"
      field="cooldown_message"
      title="Cooldown message"
      description="Shown when someone uses the command while it's on cooldown. Use {{var('cooldown_remaining')}} to show how many seconds are left. Leave empty for a default message."
      value={data.cooldown_message || ""}
      updateValue={(v) => updateData({ cooldown_message: v || undefined })}
      errors={errors}
      placeholders
      emojis
    />
  );
}

const availableCommandContextsValues = ["guild", "bot_dm", "private_channel"];

function CommandContextsInput({ data, updateData, errors }: InputProps) {
  const values = useMemo(() => {
    return availableCommandContextsValues.filter(
      (v) => !data.command_disabled_contexts?.includes(v)
    );
  }, [data.command_disabled_contexts]);

  const updateValues = useCallback(
    (values: string[]) => {
      const newValues = availableCommandContextsValues.filter(
        (v) => !values.includes(v)
      );

      updateData({
        command_disabled_contexts: newValues.length > 0 ? newValues : undefined,
      });
    },
    [updateData]
  );

  return (
    <>
      <BaseMultiSelect
        field="command_disabled_contexts"
        title="Contexts"
        values={values}
        options={[
          { value: "guild", label: "In servers" },
          { value: "bot_dm", label: "In bot DMs" },
          { value: "private_channel", label: "In other DMs" },
        ]}
        updateValues={updateValues}
        errors={errors}
      />
    </>
  );
}

const availableCommandIntegrationsValues = ["guild_install", "user_install"];

function CommandIntegrationsInput({ data, updateData, errors }: InputProps) {
  const values = useMemo(() => {
    return availableCommandIntegrationsValues.filter(
      (v) => !data.command_disabled_integrations?.includes(v)
    );
  }, [data.command_disabled_integrations]);

  const updateValues = useCallback(
    (values: string[]) => {
      const newValues = availableCommandIntegrationsValues.filter(
        (v) => !values.includes(v)
      );

      updateData({
        command_disabled_integrations:
          newValues.length > 0 ? newValues : undefined,
      });
    },
    [updateData]
  );

  return (
    <BaseMultiSelect
      field="command_disabled_integrations"
      title="Integration types"
      values={values}
      options={[
        { value: "guild_install", label: "Server install" },
        { value: "user_install", label: "User install" },
      ]}
      updateValues={updateValues}
      errors={errors}
    />
  );
}

function EventTypeInput({ data, updateData, errors }: InputProps) {
  const readOnly = useContext(FlowReadOnlyContext);

  // Scheduled and webhook listeners can't become Discord listeners or the
  // other way around.
  if (data.event_type === EventTypeScheduleCron) return null;
  // The URL belongs to the listener being edited, not to a previewed flow.
  if (data.event_type === EventTypeWebhook) {
    return readOnly ? null : <WebhookUrlInput />;
  }

  return (
    <BaseInput
      type="select"
      field="event_type"
      title="Event"
      options={discordEventTypes.map((t) => ({
        value: t.value,
        label: t.label,
      }))}
      value={data.event_type || ""}
      updateValue={(v) => updateData({ event_type: v || undefined })}
      errors={errors}
    />
  );
}

function EventScheduleCronInput(props: InputProps) {
  if (props.data.event_type !== EventTypeScheduleCron) return null;
  return <ScheduleCronInput {...props} />;
}

function ScheduleCronInput({ data, updateData, errors }: InputProps) {
  const nodes = useNodes<Node<NodeData>>();
  const edges = useEdges();

  const cron = data.event_schedule_cron || "";
  const creditsPerRun = useMemo(
    () => getFlowCredits(nodes, edges).max,
    [nodes, edges]
  );

  return (
    <div className="space-y-2">
      <BaseInput
        field="event_schedule_cron"
        title="Schedule"
        description={
          <>
            <ScheduleCronHelp /> Add a leading seconds field for sub-minute
            schedules.
          </>
        }
        value={cron}
        updateValue={(v) => updateData({ event_schedule_cron: v || undefined })}
        errors={errors}
        placeholder="*/5 * * * *"
      />
      <ScheduleCronPreview cron={cron} creditsPerRun={creditsPerRun} />
    </div>
  );
}

// useConnectedEventType returns the event type of the listener an event
// filter is connected to, if any.
function useConnectedEventType(filterId: string) {
  const edges = useEdges();
  const nodes = useNodes<Node<NodeData>>();

  return useMemo(() => {
    const edge = edges.find((e) => e.source === filterId);
    const entry = edge && nodes.find((n) => n.id === edge.target);
    return entry?.type === "entry_event" ? entry.data.event_type : undefined;
  }, [edges, nodes, filterId]);
}

function EventFilterTargetInput({ id, data, updateData, errors }: InputProps) {
  const eventType = useConnectedEventType(id);
  const targets = getEventFilterTargets(eventType);
  const target = data.event_filter_target || "";

  const targetErrors =
    target && eventType && !targets.includes(target)
      ? {
          ...errors,
          event_filter_target: `${
            eventFilterTargetLabels[target] || target
          } isn't available for ${eventType
            .split("_")
            .join(" ")} events, so the listener would never run.`,
        }
      : errors;

  return (
    <BaseInput
      type="select"
      field="event_filter_target"
      title="Filter target"
      options={targets.map((t) => ({
        value: t,
        label: eventFilterTargetLabels[t] || t,
      }))}
      value={target}
      updateValue={(v) => {
        // Some targets only take some modes, and yes or no filters start as
        // "yes". Yes or no filters have no value, emojis and actions are
        // picked, so no other value carries over to or from them.
        const picked =
          isPickedEventFilterTarget(v) || isPickedEventFilterTarget(target);

        const modes = getEventFilterModes(v);
        const mode =
          modes && !modes.includes(data.event_filter_mode || "")
            ? modes[0]
            : data.event_filter_mode;

        updateData({
          event_filter_target: v || undefined,
          event_filter_mode: mode,
          event_filter_value: picked ? undefined : data.event_filter_value,
          event_filter_values: picked ? undefined : data.event_filter_values,
          event_filter_ignore_case:
            v === "message_content" ? data.event_filter_ignore_case : undefined,
        });
      }}
      errors={targetErrors}
    />
  );
}

const oneOfModes = [
  { value: "one_of", label: "Is one of" },
  { value: "not_one_of", label: "Is not one of" },
];

function EventFilterModeInput({ data, updateData, errors }: InputProps) {
  const target = data.event_filter_target || "";
  const isBoolean = booleanEventFilterTargets.includes(target);

  const options = isBoolean
    ? [
        { value: "equal", label: "Yes" },
        { value: "not_equal", label: "No" },
      ]
    : target === "role_id"
    ? [
        { value: "equal", label: "Has role" },
        { value: "not_equal", label: "Doesn't have role" },
      ]
    : target === "emoji"
    ? [
        { value: "equal", label: "Is" },
        { value: "not_equal", label: "Is not" },
      ]
    : target === "audit_log_action" || target === "voice_state_action"
    ? oneOfModes
    : [
        { value: "equal", label: "Equal" },
        { value: "not_equal", label: "Not equal" },
        { value: "contains", label: "Contains" },
        { value: "starts_with", label: "Starts with" },
        { value: "ends_with", label: "Ends with" },
        ...oneOfModes,
      ];

  return (
    <BaseInput
      type="select"
      field="event_filter_mode"
      title={isBoolean ? eventFilterTargetLabels[target] : "Filter mode"}
      description={
        target === "user_is_bot"
          ? "Choose No to ignore bots."
          : target === "message_mentions_bot"
          ? "Whether the message pings your bot."
          : undefined
      }
      options={options}
      value={data.event_filter_mode || ""}
      updateValue={(v) => updateData({ event_filter_mode: v || undefined })}
      errors={errors}
    />
  );
}

function EventFilterValueInput({ data, updateData, errors }: InputProps) {
  const target = data.event_filter_target || "";

  // Yes or no filters pick yes or no as their mode instead.
  if (booleanEventFilterTargets.includes(target)) return null;

  if (target === "audit_log_action") {
    return (
      <BaseMultiSelect
        field="event_filter_value"
        title="Actions"
        values={
          data.event_filter_value
            ?.split(",")
            .map((v) => v.trim())
            .filter(Boolean) ?? []
        }
        options={auditLogActions}
        updateValues={(v) =>
          updateData({ event_filter_value: v.join(",") || undefined })
        }
        errors={errors}
        searchable
      />
    );
  }

  if (target === "voice_state_action") {
    return (
      <BaseMultiSelect
        field="event_filter_value"
        title="Actions"
        values={
          data.event_filter_value
            ?.split(",")
            .map((v) => v.trim())
            .filter(Boolean) ?? []
        }
        options={voiceStateActions}
        updateValues={(v) =>
          updateData({ event_filter_value: v.join(",") || undefined })
        }
        errors={errors}
      />
    );
  }

  if (target === "emoji") {
    return (
      <BaseEmojiPicker
        title="Emoji"
        field="event_filter_value"
        errors={errors}
        emoji={emojiFilterData(data.event_filter_value)}
        onChange={(emoji) =>
          updateData({
            event_filter_value: emoji ? emoji.id || emoji.name : undefined,
          })
        }
      />
    );
  }

  const isRole = target === "role_id";
  const several = !!data.event_filter_values?.length;

  return (
    <BaseInput
      field="event_filter_value"
      title={(isRole ? "Role ID" : "Filter value") + (several ? "s" : "")}
      description={
        isRole
          ? "The ID of the role, or the role mention."
          : data.event_filter_mode === "one_of" ||
            data.event_filter_mode === "not_one_of"
          ? "Separate the values with commas."
          : undefined
      }
      value={data.event_filter_value || ""}
      updateValue={(v) =>
        updateData({
          event_filter_value: v || undefined,
        })
      }
      errors={errors}
      placeholders="parameters"
    />
  );
}

// More values of an event filter, under its first value. The event passes if
// it matches any of them, so one filter can look for several words or links.
function EventFilterValuesInput({ data, updateData, errors }: InputProps) {
  const readOnly = useContext(FlowReadOnlyContext);
  const target = data.event_filter_target || "";
  const values = data.event_filter_values || [];

  if (!target || isPickedEventFilterTarget(target)) return null;

  const setValues = (v: string[]) =>
    updateData({ event_filter_values: v.length ? v : undefined });

  const mode = data.event_filter_mode;
  const negated = mode === "not_equal" || mode === "not_one_of";
  // One of already takes several values separated by commas.
  const oneOf = mode === "one_of" || mode === "not_one_of";
  const hint =
    target === "role_id"
      ? negated
        ? "The member can't have any of these roles."
        : "The member needs at least one of these roles."
      : negated
      ? "The flow runs when the event matches none of these values."
      : "The flow runs when the event matches any of these values.";

  return (
    <div>
      {values.length > 0 && (
        <div className="flex flex-col gap-3 mb-3">
          {values.map((value, i) => (
            <BaseInput
              key={i}
              field={`event_filter_values.${i}`}
              value={value}
              updateValue={(v) =>
                setValues(values.map((old, j) => (j === i ? v : old)))
              }
              errors={errors}
              placeholders="parameters"
              beside={
                <EditOnly>
                  <Button
                    variant="outline"
                    size="icon"
                    className="flex-none"
                    aria-label="Remove value"
                    onClick={() => setValues(values.filter((_, j) => j !== i))}
                  >
                    <MinusIcon className="h-5 w-5" />
                  </Button>
                </EditOnly>
              }
            />
          ))}
        </div>
      )}
      {!readOnly && !oneOf && values.length < MaxEventFilterValues - 1 && (
        <Button
          variant="outline"
          size="sm"
          onClick={() => setValues([...values, ""])}
        >
          <PlusIcon className="h-4 w-4 mr-1" />
          Add value
        </Button>
      )}
      <FieldDescription>
        {values.length > 0 ? hint : undefined}
      </FieldDescription>
      {errors["event_filter_values"] && (
        <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
          <CircleAlertIcon className="h-5 w-5 flex-none" />
          <div>{errors["event_filter_values"]}</div>
        </div>
      )}
    </div>
  );
}

// The value of an emoji filter is the ID of a custom emoji or a unicode emoji.
// Filters saved before the picker can also hold a custom emoji's mention.
function emojiFilterData(value?: string): EmojiData | undefined {
  if (!value) return undefined;
  const id =
    /^<a?:\w+:(\d+)>$/.exec(value)?.[1] ??
    (/^\d+$/.test(value) ? value : undefined);
  return id ? { id } : { name: value };
}

function EventFilterIgnoreCaseInput({ data, updateData, errors }: InputProps) {
  if (data.event_filter_target !== "message_content") return null;

  return (
    <BaseCheckbox
      field="event_filter_ignore_case"
      title="Ignore case"
      description="If enabled, upper and lower case don't matter, so !help also matches !Help."
      value={!!data.event_filter_ignore_case}
      updateValue={(v) =>
        updateData({ event_filter_ignore_case: v || undefined })
      }
      errors={errors}
    />
  );
}

function LogLevelInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      field="log_level"
      title="Log level"
      type="select"
      options={[
        { value: "debug", label: "Debug" },
        { value: "info", label: "Info" },
        { value: "warn", label: "Warn" },
        { value: "error", label: "Error" },
      ]}
      value={data.log_level || ""}
      updateValue={(v) => updateData({ log_level: v || undefined })}
      errors={errors}
    />
  );
}

function LogMessageInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="textarea"
      field="log_message"
      title="Log message"
      value={data.log_message || ""}
      updateValue={(v) => updateData({ log_message: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function WebhookVerifyInput({ data, updateData, errors }: InputProps) {
  const preset = webhookVerifyPresets.find(
    (p) => p.value === data.webhook_verify_preset
  );

  return (
    <>
      <BaseInput
        type="select"
        field="webhook_verify_preset"
        title="Service"
        description="The service that sends the requests. Pick Custom for one that isn't listed."
        options={[...webhookVerifyPresets]}
        value={preset?.value ?? ""}
        updateValue={(v) =>
          updateData({ webhook_verify_preset: v || undefined })
        }
        errors={errors}
      />
      {preset && "key" in preset && (
        <BaseInput
          field="webhook_verify_key"
          title="Key"
          description={preset.key}
          value={data.webhook_verify_key || ""}
          updateValue={(v) =>
            updateData({ webhook_verify_key: v || undefined })
          }
          errors={errors}
          placeholders
        />
      )}
      {preset?.value === "custom" && (
        <>
          <BaseInput
            type="select"
            field="webhook_verify_algorithm"
            title="Algorithm"
            options={[...webhookVerifyAlgorithms]}
            value={data.webhook_verify_algorithm || "hmac_sha256"}
            updateValue={(v) =>
              updateData({ webhook_verify_algorithm: v || undefined })
            }
            errors={errors}
          />
          <BaseInput
            type="textarea"
            field="webhook_verify_message"
            title="Signed message"
            description="What the service signs, usually the body, sometimes with a timestamp header before it. Spaces count."
            value={data.webhook_verify_message || ""}
            updateValue={(v) =>
              updateData({ webhook_verify_message: v || undefined })
            }
            errors={errors}
            placeholders
          />
          <BaseInput
            field="webhook_verify_signature"
            title="Signature"
            description="The header with the signature. Remove a prefix with an expression, like {{ trimPrefix(webhook.headers['x-signature'], 'sha256=') }}."
            value={data.webhook_verify_signature || ""}
            updateValue={(v) =>
              updateData({ webhook_verify_signature: v || undefined })
            }
            errors={errors}
            placeholders
          />
          <BaseInput
            type="select"
            field="webhook_verify_signature_encoding"
            title="Signature encoding"
            options={[...webhookVerifyEncodings]}
            value={data.webhook_verify_signature_encoding || "hex"}
            updateValue={(v) =>
              updateData({ webhook_verify_signature_encoding: v || undefined })
            }
            errors={errors}
          />
        </>
      )}
    </>
  );
}

function WebhookResponseStatusInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      field="webhook_response_status"
      title="Status code"
      description="The HTTP status code, like 200 for success or 401 when a signature is invalid. Must be between 200 and 299 or between 400 and 599."
      value={data.webhook_response_status || ""}
      updateValue={(v) =>
        updateData({ webhook_response_status: v || undefined })
      }
      errors={errors}
      placeholders
    />
  );
}

function WebhookResponseContentTypeInput({
  data,
  updateData,
  errors,
}: InputProps) {
  return (
    <BaseInput
      field="webhook_response_content_type"
      title="Content type"
      type="select"
      options={[
        { value: "text/plain", label: "Text" },
        { value: "application/json", label: "JSON" },
      ]}
      value={data.webhook_response_content_type || "text/plain"}
      updateValue={(v) =>
        updateData({ webhook_response_content_type: v || undefined })
      }
      errors={errors}
    />
  );
}

function WebhookResponseBodyInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="textarea"
      field="webhook_response_body"
      title="Body"
      description="Respond within 10 seconds of the request, and before any wait that ends the run. Otherwise the request is answered with status 202."
      value={data.webhook_response_body || ""}
      updateValue={(v) => updateData({ webhook_response_body: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function AuditLogReasonInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="audit_log_reason"
      title="Audit log reason"
      description="This will appear in the Discord audit log."
      value={data.audit_log_reason || ""}
      updateValue={(v) => updateData({ audit_log_reason: v || undefined })}
      errors={errors}
      placeholders
      emojis="native"
    />
  );
}

function HttpRequestDataInput({ data, updateData, errors }: InputProps) {
  const readOnly = useContext(FlowReadOnlyContext);
  // TODO: top level errors aren't displayed ...

  const updateField = useCallback(
    (newData: Partial<HTTPRequestData>) => {
      updateData({
        http_request_data: {
          ...data.http_request_data,
          ...newData,
        },
      });
    },
    [updateData, data]
  );

  const addHeader = useCallback(() => {
    updateData({
      http_request_data: {
        ...data.http_request_data,
        headers: [
          ...(data.http_request_data?.headers || []),
          { key: "", value: "" },
        ],
      },
    });
  }, [data, updateData]);

  const updateHeader = useCallback(
    (index: number, key: string, value: string) => {
      updateData({
        http_request_data: {
          ...data.http_request_data,
          headers: data.http_request_data?.headers?.map((h, i) =>
            i === index ? { key, value } : h
          ),
        },
      });
    },
    [data, updateData]
  );

  const removeHeader = useCallback(
    (index: number) => {
      updateData({
        http_request_data: {
          ...data.http_request_data,
          headers: data.http_request_data?.headers?.filter(
            (_, i) => i !== index
          ),
        },
      });
    },
    [data, updateData]
  );

  const credentialIntegration = urlCredentialIntegration(
    data.http_request_data?.url || ""
  );

  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button className="w-full" variant="secondary">
          Configure request
        </Button>
      </DialogTrigger>
      <DialogContent className="overflow-y-auto max-h-[90dvh] max-w-2xl">
        <DialogHeader>
          <DialogTitle>Configure HTTP Request</DialogTitle>
          <DialogDescription>
            Configure your HTTP request here to make an API call to a 3rd party
            service.
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-3">
          <BaseInput
            type="select"
            field="http_request_data.method"
            title="Method"
            description="The HTTP method to use for the request."
            options={[
              { value: "GET", label: "GET" },
              { value: "POST", label: "POST" },
              { value: "PUT", label: "PUT" },
              { value: "PATCH", label: "PATCH" },
              { value: "DELETE", label: "DELETE" },
            ]}
            value={data.http_request_data?.method || ""}
            updateValue={(v) => updateField({ method: v })}
            errors={errors}
          />
          <BaseInput
            type="text"
            field="http_request_data.url"
            title="URL"
            description="The URL to send the request to."
            value={data.http_request_data?.url || ""}
            updateValue={(v) => updateField({ url: v })}
            errors={errors}
            placeholders
          />
          {isDiscordApiUrl(data.http_request_data?.url || "") && (
            <div className="text-sm text-muted-foreground bg-muted rounded p-3">
              Use the Discord API Request block to call the Discord API. It
              sends your bot&apos;s token for you, so you don&apos;t have to
              paste it into a header.
            </div>
          )}
          {credentialIntegration && (
            <div className="text-sm text-muted-foreground bg-muted rounded p-3">
              Use the {credentialIntegration.name} blocks instead. Enable{" "}
              {credentialIntegration.name} under Integrations and they send your{" "}
              {credentialIntegration.auth.label} for you, so you don&apos;t have
              to paste it into a header.
            </div>
          )}
          <div>
            <div className="font-medium text-foreground mb-1">Headers</div>
            <div className="text-muted-foreground text-sm mb-2">
              The headers to send with the request.
            </div>
            <div className="flex flex-col gap-3">
              {data.http_request_data?.headers?.map((h, i) => (
                <div className="flex gap-2" key={i}>
                  <div className="grid grid-cols-2 gap-2 flex-auto">
                    <Input
                      type="text"
                      placeholder="Key"
                      value={h.key || ""}
                      onChange={(e) => updateHeader(i, e.target.value, h.value)}
                      readOnly={readOnly}
                    />
                    <BaseInput
                      type="text"
                      field={`http_request_data.headers.${i}.value`}
                      placeholder="Value"
                      value={h.value || ""}
                      updateValue={(v) => updateHeader(i, h.key, v)}
                      errors={errors}
                      placeholders
                    />
                  </div>
                  <EditOnly>
                    <Button
                      variant="outline"
                      size="icon"
                      className="flex-none"
                      onClick={() => removeHeader(i)}
                    >
                      <MinusIcon className="h-5 w-5" />
                    </Button>
                  </EditOnly>
                </div>
              ))}

              <EditOnly>
                <div className="flex">
                  <Button variant="outline" size="icon" onClick={addHeader}>
                    <PlusIcon className="h-5 w-5" />
                  </Button>
                </div>
              </EditOnly>
            </div>
          </div>
          <div>
            <div className="flex items-center justify-between mb-2">
              <div className="font-medium text-foreground">JSON body</div>
              <PreviewInert>
                <Switch
                  checked={!!data.http_request_data?.body_json}
                  onCheckedChange={(checked) =>
                    updateField({
                      body_json: checked ? {} : undefined,
                    })
                  }
                />
              </PreviewInert>
            </div>
            {!!data.http_request_data?.body_json && (
              <JsonEditor
                src={data.http_request_data?.body_json || {}}
                onChange={(v) => updateField({ body_json: v })}
                readOnly={readOnly}
              />
            )}
          </div>
        </div>
        <EditOnly>
          <DialogFooter>
            <HttpRequestTestDialog data={data.http_request_data || {}} />
          </DialogFooter>
        </EditOnly>
      </DialogContent>
    </Dialog>
  );
}

const discordApiOperationItems = discordApiOperations.map((o) => ({
  id: o.id,
  name: discordApiOperationLabel(o.id),
  description: `${o.method} ${o.path}`,
}));

// Links in a field's description, like to a card builder, can be opened.
function linkify(text: string) {
  return text.split(/(https?:\/\/\S*[^\s.,)])/).map((part, i) =>
    i % 2 ? (
      <a
        key={i}
        href={part}
        target="_blank"
        rel="noreferrer"
        className="text-primary hover:underline break-all"
      >
        {part}
      </a>
    ) : (
      part
    )
  );
}

function BlockFieldInput({
  id,
  type,
  name,
  data,
  updateData,
  errors,
}: InputProps) {
  const definition = getBlockDefinition(type);
  const field = definition?.fields?.find((f) => f.name === name);
  if (!field) return null;

  const key = field.name;
  const value = String(data[key] ?? "");
  // Fields without a schema are described, a test checks it.
  const title = field.label ?? field.name;
  const description = field.description ?? "";

  function setValue(value: string) {
    updateData({ [key]: value || undefined });
  }

  if (field.widget === "permissions") {
    return (
      <BasePermissionInput
        field={key}
        title={title}
        description={description}
        value={value || "0"}
        updateValue={(v) => setValue(v === "0" ? "" : v)}
        errors={errors}
      />
    );
  }
  if (field.options) {
    return (
      <BaseInput
        type="select"
        field={key}
        title={title}
        description={linkify(description)}
        options={field.options}
        value={value}
        updateValue={setValue}
        errors={errors}
        clearable
      />
    );
  }
  if (field.type === "color") {
    return (
      <BaseColorInput
        // Text mode is per block.
        key={id}
        field={key}
        title={title}
        description={description}
        value={value}
        updateValue={setValue}
        errors={errors}
      />
    );
  }
  // Edits keep what's left out, so they need "No" besides leaving it empty.
  if (
    field.type === "boolean" &&
    blockOperation(definition)?.method === "PATCH"
  ) {
    return (
      <BaseKeepSelect
        field={key}
        title={title}
        description={description}
        value={value}
        updateValue={setValue}
        errors={errors}
      />
    );
  }
  // Stored as text like the other fields. Off leaves the setting out, which
  // the APIs these blocks call treat as false.
  if (field.type === "boolean") {
    return (
      <BaseCheckbox
        field={key}
        title={title}
        description={description}
        value={value === "true"}
        updateValue={(v) => setValue(v ? "true" : "")}
        errors={errors}
      />
    );
  }
  return (
    <BaseInput
      type={field.type === "json_object" ? "textarea" : "text"}
      field={key}
      title={title}
      description={linkify(description)}
      value={value}
      updateValue={setValue}
      errors={errors}
      placeholders
    />
  );
}

// Webhooks with a token in the URL don't need the bot's token, and the Discord
// API Request block can't call them.
function isDiscordApiUrl(url: string) {
  return (
    /^\s*(https?:\/\/)?((ptb|canary)\.)?discord(app)?\.com(\/|$)/i.test(url) &&
    !/\/webhooks\//i.test(url)
  );
}

// The integration with a credential whose blocks replace the endpoint an
// HTTP block's URL goes to, if any. The longest matching path wins.
function urlCredentialIntegration(url: string) {
  let parsed: URL;
  try {
    const trimmed = url.trim();
    parsed = new URL(
      /^https?:\/\//i.test(trimmed) ? trimmed : `https://${trimmed}`
    );
  } catch {
    return;
  }

  let match: { integration: CredentialIntegration; path: string } | undefined;
  for (const integration of integrations.filter(needsCredential)) {
    const base = integration.base_url?.replace(/^https?:\/\//, "");
    const urls = [
      ...(base
        ? (integration.hint_paths ?? [""]).map((path) => base + path)
        : []),
      ...(integration.other_urls ?? []),
    ];
    for (const u of urls) {
      const slash = u.indexOf("/");
      const host = slash === -1 ? u : u.slice(0, slash);
      const path = slash === -1 ? "/" : u.slice(slash);
      if (
        host === parsed.host &&
        parsed.pathname.startsWith(path) &&
        path.length > (match?.path.length ?? -1)
      ) {
        match = { integration, path };
      }
    }
  }
  return match?.integration;
}

function DiscordApiRequestDataInput({ data, updateData, errors }: InputProps) {
  const request = data.discord_api_request_data;
  const op = getDiscordApiOperation(request?.operation);

  function updateRequest(newData: Partial<DiscordAPIRequestData>) {
    updateData({ discord_api_request_data: { ...request, ...newData } });
  }

  function selectOperation(id: string) {
    const newOp = getDiscordApiOperation(id);
    if (!newOp) return;

    // Keeps the values of parameters both endpoints have, like channel_id.
    const pathValues = new Map(
      request?.path_params?.map((p) => [p.key, p.value])
    );
    updateRequest({
      operation: id,
      path_params: newOp.path_params.map((p) => ({
        key: p.name,
        value: pathValues.get(p.name) ?? "",
      })),
      query: request?.query?.filter((q) =>
        newOp.query_params.some((p) => p.name === q.key)
      ),
      body_json: newOp.has_body ? request?.body_json : undefined,
    });
  }

  function setParam(
    field: "path_params" | "query",
    key: string,
    value: string
  ) {
    const params = request?.[field] ?? [];
    updateRequest({
      [field]: params.some((p) => p.key === key)
        ? params.map((p) => (p.key === key ? { key, value } : p))
        : [...params, { key, value }],
    });
  }

  const unusedQueryParams =
    op?.query_params.filter(
      (p) => !request?.query?.some((q) => q.key === p.name)
    ) ?? [];

  const operationError = errors["discord_api_request_data.operation"];
  const bodyError = errors["discord_api_request_data.body_json"];

  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button className="w-full" variant="secondary">
          Configure request
        </Button>
      </DialogTrigger>
      <DialogContent className="overflow-y-auto max-h-[90dvh] max-w-2xl">
        <DialogHeader>
          <DialogTitle>Configure Discord API Request</DialogTitle>
          <DialogDescription>
            Call an endpoint of the Discord API as your bot. Kite adds the
            bot&apos;s token, so never paste it into a flow. See{" "}
            <Link
              href="https://discord.com/developers/docs/reference"
              target="_blank"
              className="text-primary hover:underline"
            >
              Discord&apos;s API docs
            </Link>{" "}
            for what each endpoint takes and returns, and{" "}
            <Link
              href={nodeTypeDocsPage("action_discord_api_request")!}
              target="_blank"
              className="text-primary hover:underline"
            >
              how to use this block
            </Link>
            .
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-3">
          <div>
            <div className="font-medium text-foreground mb-2">Endpoint</div>
            <EntitySelect
              items={discordApiOperationItems}
              value={request?.operation ?? null}
              onChange={(id) => id && selectOperation(id)}
              placeholder="Select an endpoint"
              searchPlaceholder="Search endpoints..."
              emptyText="No endpoint found."
              wide
              modal
            />
            {op && (
              <div className="text-muted-foreground text-sm font-mono mt-2 break-all">
                {op.method} {op.path}
              </div>
            )}
            {op?.interaction && (
              <div className="text-muted-foreground text-sm mt-2">
                Kite fills in the app&apos;s ID and the token of the interaction
                that started the flow, like a command or button click.
              </div>
            )}
            {operationError && (
              <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
                <CircleAlertIcon className="h-5 w-5 flex-none" />
                <div>{operationError}</div>
              </div>
            )}
          </div>
          {op?.path_params.map((p) => (
            <BaseInput
              key={p.name}
              type="text"
              field={`discord_api_request_data.path_params.${p.name}`}
              title={p.name}
              description={p.type === "snowflake" ? "An ID" : undefined}
              value={
                request?.path_params?.find((v) => v.key === p.name)?.value || ""
              }
              updateValue={(v) => setParam("path_params", p.name, v)}
              errors={errors}
              placeholders
            />
          ))}
          {request?.query?.map((q) => (
            <BaseInput
              key={q.key}
              type="text"
              field={`discord_api_request_data.query.${q.key}`}
              title={q.key}
              description="Query parameter"
              value={q.value}
              updateValue={(v) => setParam("query", q.key, v)}
              errors={errors}
              placeholders
              beside={
                <EditOnly>
                  <Button
                    variant="outline"
                    size="icon"
                    className="flex-none"
                    onClick={() =>
                      updateRequest({
                        query: request.query?.filter((v) => v.key !== q.key),
                      })
                    }
                  >
                    <MinusIcon className="h-5 w-5" />
                  </Button>
                </EditOnly>
              }
            />
          ))}
          {unusedQueryParams.length > 0 && (
            <EditOnly>
              <Select
                value=""
                onValueChange={(key) =>
                  updateRequest({
                    query: [...(request?.query ?? []), { key, value: "" }],
                  })
                }
              >
                <SelectTrigger>
                  <SelectValue placeholder="Add query parameter" />
                </SelectTrigger>
                <SelectContent>
                  {unusedQueryParams.map((p) => (
                    <SelectItem key={p.name} value={p.name}>
                      {p.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </EditOnly>
          )}
          {op?.has_body && (
            <div>
              <div className="flex items-center justify-between mb-2">
                <div className="font-medium text-foreground">JSON body</div>
                <PreviewInert>
                  <Switch
                    checked={!!request?.body_json}
                    onCheckedChange={(checked) =>
                      updateRequest({ body_json: checked ? {} : undefined })
                    }
                  />
                </PreviewInert>
              </div>
              {!!request?.body_json && (
                <FlowJsonInput
                  value={request.body_json}
                  // Some endpoints take a list, which the generated type
                  // doesn't allow for.
                  onChange={(v) =>
                    updateRequest({
                      body_json: v as DiscordAPIRequestData["body_json"],
                    })
                  }
                />
              )}
              {bodyError && (
                <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
                  <CircleAlertIcon className="h-5 w-5 flex-none" />
                  <div>{bodyError}</div>
                </div>
              )}
            </div>
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}

function AiModelInput({
  data,
  updateData,
  errors,
}: Pick<InputProps, "data" | "updateData" | "errors">) {
  return (
    <BaseInput
      type="select"
      field="ai_chat_completion_data.model"
      title="Model"
      description="How capable the AI is. More capable models cost more credits."
      options={aiModelTiers.map((t) => ({
        value: t.value,
        label: `${t.label} (${t.model})`,
      }))}
      value={getAiModelTier(data.ai_chat_completion_data?.model)?.value ?? ""}
      updateValue={(v) =>
        updateData({
          ai_chat_completion_data: {
            ...data.ai_chat_completion_data,
            model: v || undefined,
          },
        })
      }
      errors={errors}
    />
  );
}

function AiChatCompletionDataInput({ data, updateData, errors }: InputProps) {
  // TODO: top level errors aren't displayed ...

  return (
    <>
      <AiModelInput data={data} updateData={updateData} errors={errors} />
      <BaseInput
        type="textarea"
        field="ai_chat_completion_data.system_prompt"
        title="System prompt"
        description="Tell the AI how to behave. (optional)"
        value={data.ai_chat_completion_data?.system_prompt || ""}
        updateValue={(v) =>
          updateData({
            ai_chat_completion_data: {
              ...data.ai_chat_completion_data,
              system_prompt: v || undefined,
            },
          })
        }
        errors={errors}
        placeholders
      />
      <BaseInput
        type="textarea"
        field="ai_chat_completion_data.prompt"
        title="Prompt"
        description={`The message to send to the AI which it will respond to. ${aiPromptLimits}`}
        value={data.ai_chat_completion_data?.prompt || ""}
        updateValue={(v) =>
          updateData({
            ai_chat_completion_data: {
              ...data.ai_chat_completion_data,
              prompt: v || undefined,
            },
          })
        }
        errors={errors}
        placeholders
      />
      <AiMaxCompletionTokensInput
        data={data}
        updateData={updateData}
        errors={errors}
      />
    </>
  );
}

function AiMaxCompletionTokensInput({
  data,
  updateData,
  errors,
}: Pick<InputProps, "data" | "updateData" | "errors">) {
  return (
    <BaseInput
      field="ai_chat_completion_data.max_completion_tokens"
      title="Max answer length"
      description={`The most tokens the answer can have. A token is about 4 characters of English. ${aiAnswerLimits}`}
      placeholder={aiOutputStepTokens.toString()}
      value={data.ai_chat_completion_data?.max_completion_tokens || ""}
      updateValue={(v) =>
        updateData({
          ai_chat_completion_data: {
            ...data.ai_chat_completion_data,
            max_completion_tokens: v || undefined,
          },
        })
      }
      errors={errors}
      placeholders
    />
  );
}

function AiWebSearchDataInput({ data, updateData, errors }: InputProps) {
  // TODO: top level errors aren't displayed ...

  return (
    <>
      <AiModelInput data={data} updateData={updateData} errors={errors} />
      <BaseInput
        type="textarea"
        field="ai_chat_completion_data.prompt"
        title="Query"
        description={`The search query to send to the AI. ${aiPromptLimits}`}
        value={data.ai_chat_completion_data?.prompt || ""}
        updateValue={(v) =>
          updateData({
            ai_chat_completion_data: {
              ...data.ai_chat_completion_data,
              prompt: v || undefined,
            },
          })
        }
        errors={errors}
        placeholders
      />
      <AiMaxCompletionTokensInput
        data={data}
        updateData={updateData}
        errors={errors}
      />
    </>
  );
}

// The settings AI Choice, Check and Score share.
function AiDecisionInput({
  data,
  updateData,
  errors,
  field,
  title,
  description,
  textarea,
}: Pick<InputProps, "data" | "updateData" | "errors"> & {
  field:
    | "question"
    | "input"
    | "min_confidence"
    | "yes_threshold"
    | "no_threshold";
  title: string;
  description: string;
  textarea?: boolean;
}) {
  return (
    <BaseInput
      type={textarea ? "textarea" : "text"}
      field={`ai_decision_data.${field}`}
      title={title}
      description={description}
      value={data.ai_decision_data?.[field] || ""}
      updateValue={(v) =>
        updateData({
          ai_decision_data: {
            ...data.ai_decision_data,
            [field]: v || undefined,
          },
        })
      }
      errors={errors}
      placeholders
    />
  );
}

function AiDecisionQuestionInputs(
  props: Pick<InputProps, "data" | "updateData" | "errors">
) {
  return (
    <>
      <AiDecisionInput
        {...props}
        textarea
        field="question"
        title="Question"
        description="What the AI decides, like 'Is this message spam?'."
      />
      <AiDecisionInput
        {...props}
        textarea
        field="input"
        title="Input"
        description="What the AI decides about, like the content of a message."
      />
    </>
  );
}

function AiChoiceDataInput(props: InputProps) {
  return (
    <>
      <AiDecisionQuestionInputs {...props} />
      <AiDecisionInput
        {...props}
        field="min_confidence"
        title="Min confidence"
        description="How confident the AI has to be, from 0 to 1. Below it, the else branch runs instead. (optional)"
      />
    </>
  );
}

function AiCheckDataInput(props: InputProps) {
  return (
    <>
      <AiDecisionQuestionInputs {...props} />
      <AiDecisionInput
        {...props}
        field="yes_threshold"
        title="Yes threshold"
        description="How likely yes has to be, from 0 to 1, for the yes branch to run. Defaults to the no threshold, or 0.5."
      />
      <AiDecisionInput
        {...props}
        field="no_threshold"
        title="No threshold"
        description="Below this likelihood of yes, the no branch runs. In between the two thresholds, the unsure branch runs. Defaults to the yes threshold, or 0.5."
      />
    </>
  );
}

function AiScoreDataInput(props: InputProps) {
  const { data, updateData, errors } = props;
  const levels = data.ai_decision_data?.levels || [];

  function updateLevels(levels: string[]) {
    updateData({
      ai_decision_data: { ...data.ai_decision_data, levels },
    });
  }

  return (
    <>
      <AiDecisionQuestionInputs {...props} />
      <div>
        <div className="font-medium text-foreground mb-2">Levels</div>
        <div className="text-muted-foreground text-sm mb-2">
          What each level of the scale means, lowest first. The result is the
          level, from 1 to the number of levels.
        </div>
        <div className="flex flex-col gap-3 mb-3">
          {levels.map((level, i) => (
            <div className="flex gap-2" key={i}>
              <BaseInput
                field={`ai_decision_data.levels.${i}`}
                placeholder={`Level ${i + 1}`}
                value={level}
                updateValue={(v) =>
                  updateLevels(levels.map((l, j) => (j === i ? v : l)))
                }
                errors={errors}
              />
              <EditOnly>
                <Button
                  variant="outline"
                  size="icon"
                  className="flex-none"
                  aria-label="Remove level"
                  onClick={() => updateLevels(levels.filter((_, j) => j !== i))}
                >
                  <MinusIcon className="h-5 w-5" />
                </Button>
              </EditOnly>
            </div>
          ))}
        </div>
        <EditOnly>
          <Button
            variant="outline"
            size="icon"
            aria-label="Add level"
            disabled={levels.length >= aiScoreMaxLevels}
            onClick={() => updateLevels([...levels, ""])}
          >
            <PlusIcon className="h-5 w-5" />
          </Button>
        </EditOnly>
        {errors["ai_decision_data.levels"] && (
          <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
            <CircleAlertIcon className="h-5 w-5 flex-none" />
            <div>{errors["ai_decision_data.levels"]}</div>
          </div>
        )}
      </div>
    </>
  );
}

function AiTranslateDataInput({ data, updateData, errors }: InputProps) {
  const language = data.ai_translate_data?.language || "";
  const isLanguage = translateLanguages.some((l) => l.value === language);
  // A placeholder is picked before it's typed in, so it can't be told apart
  // from an unset language by the value alone.
  const [placeholderPicked, setPlaceholderPicked] = useState(false);
  const fromPlaceholder = placeholderPicked || (language !== "" && !isLanguage);

  function updateLanguage(language: string) {
    updateData({
      ai_translate_data: {
        ...data.ai_translate_data,
        language: language || undefined,
      },
    });
  }

  return (
    <>
      <BaseInput
        type="textarea"
        field="ai_translate_data.text"
        title="Text"
        description={`What to translate, like {{message.content}}. ${aiTranslateLimits}`}
        value={data.ai_translate_data?.text || ""}
        updateValue={(v) =>
          updateData({
            ai_translate_data: {
              ...data.ai_translate_data,
              text: v || undefined,
            },
          })
        }
        errors={errors}
        placeholders
      />
      <BaseInput
        type="select"
        field="ai_translate_data.language"
        title="Language"
        description="The language to translate to."
        options={[
          ...translateLanguages,
          { value: "placeholder", label: "From a placeholder" },
        ]}
        value={fromPlaceholder ? "placeholder" : isLanguage ? language : ""}
        updateValue={(v) => {
          setPlaceholderPicked(v === "placeholder");
          updateLanguage(v === "placeholder" ? "" : v);
        }}
        errors={fromPlaceholder ? {} : errors}
      />
      {fromPlaceholder && (
        <BaseInput
          field="ai_translate_data.language"
          description="A single placeholder that becomes the code of a language, like es or pt-BR."
          value={language}
          updateValue={updateLanguage}
          errors={errors}
          placeholders
        />
      )}
    </>
  );
}

function AiChoiceNameInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      field="ai_choice_name"
      title="Name"
      description="The AI Choice block returns the name of the option it picked."
      value={data.ai_choice_name || ""}
      updateValue={(v) => updateData({ ai_choice_name: v || undefined })}
      errors={errors}
    />
  );
}

function AiChoiceDescriptionInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="textarea"
      field="ai_choice_description"
      title="Description"
      description="When to pick this option, if the name doesn't say. (optional)"
      value={data.ai_choice_description || ""}
      updateValue={(v) => updateData({ ai_choice_description: v || undefined })}
      errors={errors}
    />
  );
}

function ExpressionInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="textarea"
      field="expression"
      title="Expression"
      description="The expression to evaluate without the double curly brackets"
      value={data.expression || ""}
      updateValue={(v) =>
        updateData({
          expression: v || undefined,
        })
      }
      errors={errors}
      placeholders
      disablePlaceholderBrackets
    />
  );
}

function JavaScriptDataInput({ data, updateData, errors }: InputProps) {
  const inputs = data.javascript_data?.inputs || [];
  const inputNames = inputs.flatMap((input) =>
    input.name ? [input.name] : []
  );
  const codeVariables = data.javascript_data?.variables || [];
  const appVariables = useFlowVariables();

  function update(patch: Partial<NonNullable<typeof data.javascript_data>>) {
    updateData({ javascript_data: { ...data.javascript_data, ...patch } });
  }

  function updateInput(i: number, name: string, value: string) {
    update({
      inputs: inputs.map((input, j) =>
        i === j ? { name, value: value || undefined } : input
      ),
    });
  }

  function updateVariable(i: number, name: string, variableId: string) {
    // Named after the variable until the user names it.
    const variable = appVariables?.find((v) => v?.id === variableId);
    if (!name && variable) {
      name = variable.name.replace(/[^A-Za-z0-9_]/g, "_").replace(/^\d/, "_$&");
    }
    update({
      variables: codeVariables.map((v, j) =>
        i === j ? { name, variable_id: variableId || undefined } : v
      ),
    });
  }

  return (
    <>
      <FlowCodeInput
        title="Code"
        description="Use return to pass the result to later blocks. Read inputs as input.name, like input.amount. The code can run for 25 ms."
        value={data.javascript_data?.code || ""}
        onChange={(v) => update({ code: v || undefined })}
        placeholder="return input.amount * 2"
        error={errors["javascript_data.code"]}
        hint={
          inputNames.length > 0
            ? `The inputs are ${inputNames
                .map((name) => `input.${name}`)
                .join(", ")}.`
            : undefined
        }
        names={{
          inputs: inputNames,
          variables: codeVariables.flatMap((v) => (v.name ? [v.name] : [])),
        }}
      />
      <div>
        <div className="font-medium text-foreground mb-1">Inputs</div>
        <div className="text-muted-foreground text-sm mb-2">
          Values the code gets from the flow, like {"{{arg('amount')}}"}.
          Placeholders don&apos;t work in the code itself.
        </div>
        <div className="flex flex-col gap-3">
          {inputs.map((input, i) => (
            <div className="flex gap-2" key={i}>
              <div className="grid grid-cols-2 gap-2 flex-auto">
                <BaseInput
                  field={`javascript_data.inputs.${i}.name`}
                  placeholder="Name"
                  value={input.name || ""}
                  updateValue={(v) => updateInput(i, v, input.value || "")}
                  errors={errors}
                />
                <BaseInput
                  field={`javascript_data.inputs.${i}.value`}
                  placeholder="Value"
                  value={input.value || ""}
                  updateValue={(v) => updateInput(i, input.name, v)}
                  errors={errors}
                  placeholders
                />
              </div>
              <EditOnly>
                <Button
                  variant="outline"
                  size="icon"
                  className="flex-none"
                  onClick={() =>
                    update({ inputs: inputs.filter((_, j) => i !== j) })
                  }
                >
                  <MinusIcon className="h-5 w-5" />
                </Button>
              </EditOnly>
            </div>
          ))}
          {inputs.length < javascriptMaxInputs && (
            <EditOnly>
              <div className="flex">
                <Button
                  variant="outline"
                  size="icon"
                  onClick={() =>
                    update({ inputs: [...inputs, { name: "", value: "" }] })
                  }
                >
                  <PlusIcon className="h-5 w-5" />
                </Button>
              </div>
            </EditOnly>
          )}
        </div>
      </div>
      <div>
        <div className="font-medium text-foreground mb-1">Stored variables</div>
        <div className="text-muted-foreground text-sm mb-2">
          Variables the code can read and change by name, like{" "}
          {'variables.get({ name: "xp", scope: input.user.id })'}.
        </div>
        <div className="flex flex-col gap-3">
          {codeVariables.map((v, i) => (
            <div className="flex gap-2" key={i}>
              <div className="grid grid-cols-2 gap-2 flex-auto">
                <BaseInput
                  field={`javascript_data.variables.${i}.name`}
                  placeholder="Name"
                  value={v.name || ""}
                  updateValue={(name) =>
                    updateVariable(i, name, v.variable_id || "")
                  }
                  errors={errors}
                />
                <BaseInput
                  type="select"
                  field={`javascript_data.variables.${i}.variable_id`}
                  placeholder="Variable"
                  options={appVariables?.map((av) => ({
                    value: av!.id,
                    label: av!.name,
                  }))}
                  value={v.variable_id || ""}
                  updateValue={(id) => updateVariable(i, v.name, id)}
                  errors={errors}
                />
              </div>
              <EditOnly>
                <Button
                  variant="outline"
                  size="icon"
                  className="flex-none"
                  onClick={() =>
                    update({
                      variables: codeVariables.filter((_, j) => i !== j),
                    })
                  }
                >
                  <MinusIcon className="h-5 w-5" />
                </Button>
              </EditOnly>
            </div>
          ))}
          {codeVariables.length < javascriptMaxVariables && (
            <EditOnly>
              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="icon"
                  onClick={() =>
                    update({ variables: [...codeVariables, { name: "" }] })
                  }
                >
                  <PlusIcon className="h-5 w-5" />
                </Button>
                <VariableCreateDialog
                  onVariableCreated={(id) =>
                    update({
                      variables: [
                        ...codeVariables,
                        { name: "", variable_id: id },
                      ],
                    })
                  }
                >
                  <Button variant="outline">New variable</Button>
                </VariableCreateDialog>
              </div>
            </EditOnly>
          )}
        </div>
      </div>
    </>
  );
}

function RandomInput({ data, updateData, errors }: InputProps) {
  const mode = data.random_mode || "number";

  return (
    <>
      <BaseInput
        type="select"
        field="random_mode"
        title="Mode"
        options={[...randomModes]}
        value={mode}
        updateValue={(v) => updateData({ random_mode: v || undefined })}
        errors={errors}
      />
      {mode === "item" || mode === "items" ? (
        <>
          <ListInput
            field="random_items"
            title="Items"
            noun="item"
            value={data.random_items || ""}
            updateValue={(v) => updateData({ random_items: v || undefined })}
            errors={errors}
          />
          {mode === "items" && (
            <BaseInput
              field="random_count"
              title="Count"
              description="How many different items to pick, from 1 to 100."
              value={data.random_count || ""}
              updateValue={(v) => updateData({ random_count: v || undefined })}
              errors={errors}
            />
          )}
        </>
      ) : (
        <>
          <BaseInput
            field="random_min"
            title="Min"
            value={data.random_min || ""}
            updateValue={(v) => updateData({ random_min: v || undefined })}
            errors={errors}
          />
          <BaseInput
            field="random_max"
            title="Max"
            value={data.random_max || ""}
            updateValue={(v) => updateData({ random_max: v || undefined })}
            errors={errors}
          />
        </>
      )}
    </>
  );
}

function LookupValueInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      field="lookup_value"
      title="Value"
      description="The value to look up in the table, like {{message.content}}."
      value={data.lookup_value || ""}
      updateValue={(v) => updateData({ lookup_value: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function LookupModeInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="select"
      field="lookup_mode"
      title="Match mode"
      description="How the key of a row has to match the value."
      options={[...lookupModes]}
      value={data.lookup_mode || "equal"}
      updateValue={(v) => updateData({ lookup_mode: v || undefined })}
      errors={errors}
    />
  );
}

function LookupIgnoreCaseInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseCheckbox
      field="lookup_ignore_case"
      title="Ignore case"
      description="If enabled, upper and lower case don't matter, so hello also matches Hello."
      value={!!data.lookup_ignore_case}
      updateValue={(v) => updateData({ lookup_ignore_case: v || undefined })}
      errors={errors}
    />
  );
}

function LookupRowsInput({ data, updateData, errors }: InputProps) {
  const rows = data.lookup_rows || [];
  const [pasted, setPasted] = useState("");
  const [pasteError, setPasteError] = useState("");

  const setRows = (newRows: LookupRow[]) =>
    updateData({ lookup_rows: newRows.length ? newRows : undefined });

  // Rows are memoized with stable callbacks, so typing in a cell only
  // re-renders its row, which matters with hundreds of them.
  const latest = useRef({ rows, setRows });
  latest.current = { rows, setRows };
  const updateRow = useCallback(
    (index: number, newData: Partial<LookupRow>) => {
      const { rows, setRows } = latest.current;
      setRows(rows.map((r, i) => (i === index ? { ...r, ...newData } : r)));
    },
    []
  );
  const removeRow = useCallback((index: number) => {
    const { rows, setRows } = latest.current;
    setRows(rows.filter((_, i) => i !== index));
  }, []);

  function addPasted(replace: boolean) {
    const pastedRows = parseLookupLines(pasted);
    if (!pastedRows.length) return;
    const newRows = replace ? pastedRows : [...rows, ...pastedRows];
    if (newRows.length > lookupMaxRows) {
      setPasteError(
        `The table can have up to ${lookupMaxRows} rows, this would make it ${newRows.length}.`
      );
      return;
    }
    setRows(newRows);
    setPasted("");
    setPasteError("");
  }

  const rowError = (i: number) =>
    errors[`lookup_rows.${i}.key`] || errors[`lookup_rows.${i}.value`];
  const rowErrors = rows.filter((_, i) => rowError(i)).length;
  const error =
    errors["lookup_rows"] ||
    (rowErrors > 0 &&
      `${rowErrors} ${rowErrors === 1 ? "row has" : "rows have"} an error`);

  return (
    <div>
      <div className="font-medium text-foreground mb-1">Table</div>
      <div className="text-muted-foreground text-sm mb-2">
        The block returns the value of the first row whose key matches.
      </div>
      <Dialog>
        <DialogTrigger asChild>
          <Button className="w-full" variant="secondary">
            Edit Table ({rows.length} {rows.length === 1 ? "row" : "rows"})
          </Button>
        </DialogTrigger>
        <DialogContent className="overflow-y-auto max-h-[90dvh] max-w-2xl">
          <DialogHeader>
            <DialogTitle>Edit table</DialogTitle>
            <DialogDescription>
              Up to {lookupMaxRows} rows. Keys and values can use placeholders,
              like {"{{user.id}}"}.
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-5">
            <div>
              {rows.length > 0 && (
                <div className="flex gap-2 mb-2 text-sm font-medium text-foreground">
                  <div className="grid grid-cols-2 gap-2 flex-auto">
                    <div>Key</div>
                    <div>Value</div>
                  </div>
                  {/* Room for the remove buttons. */}
                  <EditOnly>
                    <div className="w-10 flex-none" />
                  </EditOnly>
                </div>
              )}
              <div className="flex flex-col gap-2">
                {rows.map((row, i) => (
                  <LookupRowInput
                    key={i}
                    index={i}
                    row={row}
                    error={rowError(i)}
                    onChange={updateRow}
                    onRemove={removeRow}
                  />
                ))}
                <EditOnly>
                  <div className="flex">
                    <Button
                      variant="outline"
                      size="icon"
                      aria-label="Add row"
                      onClick={() => setRows([...rows, { key: "", value: "" }])}
                      disabled={rows.length >= lookupMaxRows}
                    >
                      <PlusIcon className="h-5 w-5" />
                    </Button>
                  </div>
                </EditOnly>
              </div>
            </div>
            <EditOnly>
              <div>
                <div className="font-medium text-foreground mb-1">
                  Paste rows
                </div>
                <div className="text-muted-foreground text-sm mb-2">
                  One row per line, as key = value, or copy two columns from a
                  spreadsheet.
                </div>
                <Textarea
                  value={pasted}
                  onChange={(e) => setPasted(e.target.value)}
                  placeholder={"hello = Hi there!\nbye = See you later!"}
                  className="min-h-24"
                />
                <div className="flex gap-2 mt-2">
                  <Button
                    variant="secondary"
                    onClick={() => addPasted(false)}
                    disabled={!pasted.trim()}
                  >
                    Add rows
                  </Button>
                  <ConfirmDialog
                    title="Replace all rows?"
                    description="This removes the rows of the table and adds the pasted ones instead."
                    onConfirm={() => addPasted(true)}
                  >
                    <Button variant="outline" disabled={!pasted.trim()}>
                      Replace all rows
                    </Button>
                  </ConfirmDialog>
                </div>
                {pasteError && (
                  <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
                    <CircleAlertIcon className="h-5 w-5 flex-none" />
                    <div>{pasteError}</div>
                  </div>
                )}
              </div>
            </EditOnly>
          </div>
        </DialogContent>
      </Dialog>
      {error && (
        <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
          <CircleAlertIcon className="h-5 w-5 flex-none" />
          <div>{error}</div>
        </div>
      )}
    </div>
  );
}

const LookupRowInput = memo(function LookupRowInput({
  index,
  row,
  error,
  onChange,
  onRemove,
}: {
  index: number;
  row: LookupRow;
  error?: string;
  onChange: (index: number, newData: Partial<LookupRow>) => void;
  onRemove: (index: number) => void;
}) {
  const readOnly = useContext(FlowReadOnlyContext);

  return (
    <div>
      <div className="flex gap-2">
        <div className="grid grid-cols-2 gap-2 flex-auto">
          <Input
            type="text"
            placeholder="Key"
            value={row.key}
            onChange={(e) => onChange(index, { key: e.target.value })}
            readOnly={readOnly}
          />
          <Input
            type="text"
            placeholder="Value"
            value={row.value}
            onChange={(e) => onChange(index, { value: e.target.value })}
            readOnly={readOnly}
          />
        </div>
        <EditOnly>
          <Button
            variant="outline"
            size="icon"
            className="flex-none"
            aria-label="Remove row"
            onClick={() => onRemove(index)}
          >
            <MinusIcon className="h-5 w-5" />
          </Button>
        </EditOnly>
      </div>
      {error && (
        <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
          <CircleAlertIcon className="h-5 w-5 flex-none" />
          <div>{error}</div>
        </div>
      )}
    </div>
  );
});

function LookupDefaultInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="textarea"
      field="lookup_default"
      title="Default value"
      description="The result when no row matches. Leave empty to return nothing, which a Comparison Condition can check for."
      value={data.lookup_default || ""}
      updateValue={(v) => updateData({ lookup_default: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function UserTargetInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="user_target"
      title="Target user"
      value={data.user_target || ""}
      updateValue={(v) => updateData({ user_target: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function GuildTargetInput({ type, data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="guild_target"
      title="Target server"
      description={
        type === "action_guild_get"
          ? undefined
          : "Leave empty to use the server the flow runs in. Required in scheduled and webhook event listeners."
      }
      value={data.guild_target || ""}
      updateValue={(v) => updateData({ guild_target: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function MemberBanDeleteMessageDurationInput({
  data,
  updateData,
  errors,
}: InputProps) {
  return (
    <BaseInput
      type="text"
      field="member_ban_delete_message_duration_seconds"
      title="Delete message duration"
      description="Number of seconds to delete messages for."
      value={data.member_ban_delete_message_duration_seconds || ""}
      updateValue={(v) =>
        updateData({
          member_ban_delete_message_duration_seconds: v || undefined,
        })
      }
      errors={errors}
      placeholders
    />
  );
}

function MemberTimeoutDurationInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="member_timeout_duration_seconds"
      title="Timeout duration"
      description="Number of seconds to timeout the user for."
      value={data.member_timeout_duration_seconds || ""}
      updateValue={(v) =>
        updateData({ member_timeout_duration_seconds: v || undefined })
      }
      errors={errors}
      placeholders
    />
  );
}

function MemberNickInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="member_data"
      title="Member nickname"
      value={data.member_data?.nick || ""}
      updateValue={(v) =>
        updateData({ member_data: v ? { nick: v } : undefined })
      }
      errors={errors}
      placeholders
      emojis="native"
    />
  );
}

function RobloxUserTargetInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="roblox_user_target"
      title="Roblox user target"
      description="The Roblox ID or username of the user. Discord users and IDs don't work here."
      value={data.roblox_user_target || ""}
      updateValue={(v) => updateData({ roblox_user_target: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function RobloxLookupModeInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="select"
      field="roblox_lookup_mode"
      title="Roblox lookup mode"
      value={data.roblox_lookup_mode || "id"}
      options={[
        { label: "ID", value: "id" },
        { label: "Username", value: "username" },
      ]}
      updateValue={(v) => updateData({ roblox_lookup_mode: v || undefined })}
      errors={errors}
    />
  );
}

function RobloxGroupIdInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="roblox_group_id"
      title="Roblox group ID"
      description="The number in your group's link, like 123456 in roblox.com/communities/123456/name. The API key's owner needs permission to manage it."
      value={data.roblox_group_id || ""}
      updateValue={(v) => updateData({ roblox_group_id: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function RobloxGroupRoleInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="roblox_group_role"
      title="Role"
      description="The name, rank (1 to 255) or ID of the role."
      value={data.roblox_group_role || ""}
      updateValue={(v) => updateData({ roblox_group_role: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function RobloxGroupRoleModeInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="select"
      field="roblox_group_role_mode"
      title="Mode"
      value={data.roblox_group_role_mode || "set"}
      options={[...robloxGroupRoleModes]}
      updateValue={(v) =>
        updateData({ roblox_group_role_mode: v || undefined })
      }
      errors={errors}
    />
  );
}

function RobloxJoinRequestActionInput({
  data,
  updateData,
  errors,
}: InputProps) {
  return (
    <BaseInput
      type="select"
      field="roblox_join_request_action"
      title="Answer"
      value={data.roblox_join_request_action || "accept"}
      options={[...robloxJoinRequestActions]}
      updateValue={(v) =>
        updateData({ roblox_join_request_action: v || undefined })
      }
      errors={errors}
    />
  );
}

function MessageTemplateInput({ data, updateData, errors }: InputProps) {
  const messages = useFlowMessages();
  const installs = useBundleInstalls();
  const readOnly = useContext(FlowReadOnlyContext);
  const template = data.message_template_id
    ? messages?.find((m) => m.id === data.message_template_id)
    : undefined;

  const appId = useAppId();

  // Grouped like the list of message templates: by folder, or else by the
  // template they were added with.
  const options = sortByGroup(
    messages?.map((m) => ({
      value: m.id,
      label: m.name,
      group: itemGroup(m as GroupableItem, installs)?.name,
    })) ?? [],
    (o) => o.group
  );

  return (
    <>
      <BaseInput
        type="combobox"
        field="message_template_id"
        title="Message template"
        description="Select a message template to use for the response."
        placeholder="Select a message template"
        options={options}
        value={data.message_template_id || ""}
        updateValue={(v) => updateData({ message_template_id: v || undefined })}
        errors={errors}
        clearable
        beside={
          !readOnly &&
          (data.message_template_id ? (
            <Tooltip>
              <TooltipTrigger asChild>
                <Button variant="outline" size="icon" asChild>
                  <Link
                    href={{
                      pathname: "/apps/[appId]/messages/[messageId]",
                      query: {
                        appId: appId,
                        messageId: data.message_template_id,
                      },
                    }}
                    target="_blank"
                  >
                    <PencilIcon className="h-5 w-5" />
                  </Link>
                </Button>
              </TooltipTrigger>
              <TooltipContent>Edit message template</TooltipContent>
            </Tooltip>
          ) : (
            <MessageCreateDialog
              onMessageCreated={(v) => updateData({ message_template_id: v })}
            >
              <Button variant="outline" size="icon">
                <PlusIcon className="h-5 w-5" />
              </Button>
            </MessageCreateDialog>
          ))
        }
      />
      {readOnly && template && (
        <FlowMessageViewDialog name={template.name} message={template.data} />
      )}
    </>
  );
}

function MessageDataInput({ data, updateData, errors }: InputProps) {
  const readOnly = useContext(FlowReadOnlyContext);

  if (data.message_template_id) {
    return null;
  }

  // Components v2 messages have no content, their text lives in the components.
  const componentsV2 = hasComponentsV2Flag(data.message_data?.flags);

  return (
    <>
      {!componentsV2 && (
        <BaseInput
          type="textarea"
          field="message_data"
          title="Text"
          description="Edit the message content here or click below to have a full message editor with support for embeds and components."
          value={data.message_data?.content || ""}
          updateValue={(v) =>
            updateData({
              message_data: {
                ...data.message_data,
                content: v || undefined,
              },
            })
          }
          errors={errors}
          placeholders
          emojis
        />
      )}

      {readOnly ? (
        <FlowMessageViewDialog message={data.message_data} />
      ) : (
        <MessageEditorDialog
          onClose={(v, changed) => {
            // Opening the editor and backing out must not count as an edit of
            // the flow, otherwise the command shows unsaved changes.
            if (!changed) return;
            updateData({ message_data: v });
          }}
          message={data.message_data || {}}
        >
          <Button className="w-full">Edit message</Button>
        </MessageEditorDialog>
      )}

      <AllowedMentionsDialog
        data={data}
        updateData={updateData}
        errors={errors}
      />
    </>
  );
}

const mentionKinds = [
  {
    value: "users",
    title: "Users",
    description: "Mentioned users get a notification.",
  },
  {
    value: "roles",
    title: "Roles",
    description: "Members of mentioned roles get a notification.",
  },
  {
    value: "everyone",
    title: "@everyone and @here",
    description: "Everyone in the channel gets a notification.",
  },
];

function AllowedMentionsDialog({
  data,
  updateData,
  errors,
}: Omit<InputProps, "id" | "type">) {
  const mentions = data.message_data?.allowed_mentions;
  // Unset only pings users.
  const parse = mentions ? mentions.parse || [] : ["users"];
  const repliedUser = !!mentions?.replied_user;
  // Shown below the button, as the dialog is usually closed.
  const error = Object.entries(errors).find(([k]) =>
    k.startsWith("message_data.allowed_mentions")
  )?.[1];

  function update(newParse: string[], newRepliedUser: boolean) {
    updateData({
      message_data: {
        ...data.message_data,
        allowed_mentions: {
          parse: mentionKinds
            .map((k) => k.value)
            .filter((k) => newParse.includes(k)),
          replied_user: newRepliedUser || undefined,
        },
      },
    });
  }

  return (
    <Dialog>
      <div>
        <DialogTrigger asChild>
          <Button className="w-full" variant="secondary">
            Configure pings
          </Button>
        </DialogTrigger>
        {error && (
          <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
            <CircleAlertIcon className="h-5 w-5 flex-none" />
            <div>{error}</div>
          </div>
        )}
      </div>
      <DialogContent className="overflow-y-auto max-h-[90dvh]">
        <DialogHeader>
          <DialogTitle>Configure pings</DialogTitle>
          <DialogDescription>
            Choose which mentions in the message notify people. Mentions without
            a ping are still shown.
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-5">
          {mentionKinds.map((k) => (
            <BaseCheckbox
              key={k.value}
              field="message_data.allowed_mentions"
              title={k.title}
              description={k.description}
              value={parse.includes(k.value)}
              updateValue={(v) =>
                update(
                  v ? [...parse, k.value] : parse.filter((p) => p !== k.value),
                  repliedUser
                )
              }
              errors={{}}
            />
          ))}
          {data.reply_target && (
            <BaseCheckbox
              field="message_data.allowed_mentions.replied_user"
              title="Reply author"
              description="The author of the message this replies to gets a notification."
              value={repliedUser}
              updateValue={(v) => update(parse, v)}
              errors={{}}
            />
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}

function MessageTargetInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="message_target"
      title="Target message"
      value={data.message_target || ""}
      updateValue={(v) => updateData({ message_target: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function ReplyTargetInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="reply_target"
      title="Reply to"
      description="The message to reply to, in the same channel. Leave blank to not reply."
      value={data.reply_target || ""}
      updateValue={(v) => updateData({ reply_target: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function ResponseTargetInput({ data, updateData, errors }: InputProps) {
  // Picking Other clears the target, so it has to be remembered until an ID
  // is entered.
  const [pickedOther, setPickedOther] = useState(false);
  const other =
    pickedOther ||
    (!!data.message_target && data.message_target !== "@original");

  return (
    <>
      <BaseInput
        type="select"
        field="message_target"
        title="Target response"
        value={other ? "other" : data.message_target || ""}
        options={[
          { label: "Original response", value: "@original" },
          { label: "Other response", value: "other" },
        ]}
        updateValue={(v) => {
          setPickedOther(v === "other");
          updateData({ message_target: v === "other" ? undefined : v });
        }}
        errors={other ? {} : errors}
      />
      {other && (
        <BaseInput
          type="text"
          field="message_target"
          title="Response ID"
          description="ID of a response this interaction created after the first one, like the result of another Create Response Message block."
          value={data.message_target || ""}
          updateValue={(v) => updateData({ message_target: v || undefined })}
          errors={errors}
          placeholders
        />
      )}
    </>
  );
}

function MessageEphemeralInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseCheckbox
      field="message_ephemeral"
      title="Public response"
      description="If enabled, the response will be visible to everyone. If disabled, the response will only be visible to the user who triggered the flow."
      value={!data.message_ephemeral}
      updateValue={(v) => updateData({ message_ephemeral: !v || undefined })}
      errors={errors}
    />
  );
}

function EmojiDataInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseEmojiPicker
      title="Emoji"
      field="emoji_data"
      errors={errors}
      emoji={data.emoji_data}
      onChange={(emoji) =>
        updateData({
          emoji_data: emoji,
        })
      }
    />
  );
}

const pollMaxAnswers = 10;

function PollDataInput({ data, updateData, errors }: InputProps) {
  const readOnly = useContext(FlowReadOnlyContext);
  const updateField = useCallback(
    (newData: Partial<PollData>) => {
      updateData({ poll_data: { ...data.poll_data, ...newData } });
    },
    [updateData, data]
  );

  const answers = useMemo(
    () => data.poll_data?.answers || [],
    [data.poll_data?.answers]
  );

  const addAnswer = useCallback(() => {
    if (answers.length >= pollMaxAnswers) return;
    updateField({ answers: [...answers, { text: "" }] });
  }, [updateField, answers]);

  const updateAnswer = useCallback(
    (index: number, newData: Partial<PollAnswerData>) => {
      updateField({
        answers: answers.map((a, i) =>
          i === index ? { ...a, ...newData } : a
        ),
      });
    },
    [updateField, answers]
  );

  const removeAnswer = useCallback(
    (index: number) => {
      updateField({ answers: answers.filter((_, i) => i !== index) });
    },
    [updateField, answers]
  );

  const answersError = errors["poll_data.answers"];

  return (
    <>
      <BaseInput
        type="textarea"
        field="poll_data.question"
        title="Question"
        description="The question shown at the top of the poll. Up to 300 characters."
        value={data.poll_data?.question || ""}
        updateValue={(v) => updateField({ question: v || undefined })}
        errors={errors}
        placeholders
        emojis="native"
      />
      <div>
        <div className="font-medium text-foreground mb-1">Answers</div>
        <div className="text-muted-foreground text-sm mb-2">
          Up to {pollMaxAnswers} answers of 55 characters each. Answers that are
          empty after placeholders are filled in are skipped.
        </div>
        <div className="flex flex-col gap-3">
          {answers.map((answer, i) => {
            const error = errors[`poll_data.answers.${i}.text`];

            return (
              <div key={i}>
                <div className="flex gap-2">
                  <PreviewInert className="flex-none">
                    <EmojiPicker
                      onEmojiSelect={(emoji) =>
                        updateAnswer(i, {
                          emoji: emoji.native
                            ? { name: emoji.name }
                            : { id: emoji.id, name: emoji.name },
                        })
                      }
                    >
                      <Button
                        size="icon"
                        variant="outline"
                        className="flex-none"
                      >
                        {answer.emoji?.id ? (
                          <img
                            src={discordEmojiUrl(answer.emoji.id)}
                            alt=""
                            className="h-6 w-6"
                          />
                        ) : answer.emoji ? (
                          <Twemoji options={{ className: "h-6 w-6" }}>
                            {answer.emoji.name}
                          </Twemoji>
                        ) : (
                          <SmileIcon className="h-6 w-6 text-foreground/80" />
                        )}
                      </Button>
                    </EmojiPicker>
                  </PreviewInert>
                  {answer.emoji && (
                    <EditOnly>
                      <div
                        className="flex items-center cursor-pointer text-muted-foreground hover:text-foreground"
                        onClick={() => updateAnswer(i, { emoji: undefined })}
                      >
                        <XIcon className="h-5 w-5" />
                      </div>
                    </EditOnly>
                  )}
                  <div className="flex-auto">
                    <PlaceholderInput
                      value={answer.text || ""}
                      onChange={(v) => updateAnswer(i, { text: v })}
                      placeholder={`Answer ${i + 1}`}
                      readOnly={readOnly}
                    />
                  </div>
                  <EditOnly>
                    <Button
                      variant="outline"
                      size="icon"
                      className="flex-none"
                      onClick={() => removeAnswer(i)}
                    >
                      <MinusIcon className="h-5 w-5" />
                    </Button>
                  </EditOnly>
                </div>
                {error && (
                  <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
                    <CircleAlertIcon className="h-5 w-5 flex-none" />
                    <div>{error}</div>
                  </div>
                )}
              </div>
            );
          })}

          <EditOnly>
            <div className="flex">
              <Button
                variant="outline"
                size="icon"
                onClick={addAnswer}
                disabled={answers.length >= pollMaxAnswers}
              >
                <PlusIcon className="h-5 w-5" />
              </Button>
            </div>
          </EditOnly>
        </div>
        {answersError && (
          <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
            <CircleAlertIcon className="h-5 w-5 flex-none" />
            <div>{answersError}</div>
          </div>
        )}
      </div>
      <BaseInput
        type="text"
        field="poll_data.duration_hours"
        title="Duration"
        description="Number of hours the poll is open for, between 1 and 768 (32 days). Leave empty for 24 hours."
        value={data.poll_data?.duration_hours || ""}
        updateValue={(v) => updateField({ duration_hours: v || undefined })}
        errors={errors}
        placeholders
      />
      <BaseCheckbox
        field="poll_data.allow_multiselect"
        title="Allow multiple answers"
        description="If enabled, people can vote for more than one answer."
        value={!!data.poll_data?.allow_multiselect}
        updateValue={(v) => updateField({ allow_multiselect: v || undefined })}
        errors={errors}
      />
    </>
  );
}

function ModalDataInput({ data, updateData, errors }: InputProps) {
  return (
    <ModalEditorDialog
      modal={data.modal_data}
      onChange={(modal_data) => updateData({ modal_data })}
      errors={errors}
    />
  );
}

// Which of the optional channel fields Discord accepts for a given channel
// type. An unset type means "Text", matching the select's default.
//
// These must stay in sync with channelTypeSupportsTopic/Voice/RateLimitPerUser in
// kite-service/pkg/flow/data.go, which drops the same fields before sending
// them to Discord. Hidden here but sent there just means a confusing error.
function channelTypeSupportsNSFW(type = 0) {
  return type === 0;
}

function channelTypeSupportsTopic(type = 0) {
  // Forum (15) and media (16) use the topic as their post guidelines.
  return type === 0 || type === 5 || type === 15 || type === 16;
}

function channelTypeSupportsVoice(type = 0) {
  return type === 2 || type === 13;
}

function channelTypeSupportsRateLimitPerUser(type = 0) {
  // Everything but announcement (5) and category (4) channels.
  return type === 0 || type === 2 || type === 13 || type === 15 || type === 16;
}

// Public first, it's the default.
const threadTypes = ["11", "12", "10"];
const channelOnlyTypeOptions = channelTypeOptions.filter(
  (o) => !threadTypes.includes(o.value)
);
const threadTypeOptions = threadTypes.map(
  (value) => channelTypeOptions.find((o) => o.value === value)!
);

function channelTypeLabel(type: number) {
  return channelTypeOptions.find((o) => o.value === type.toString())?.label;
}

// How many errors the settings with one of the prefixes have.
function countErrors(errors: Record<string, string>, ...prefixes: string[]) {
  return Object.keys(errors).filter((k) =>
    prefixes.some((p) => k.startsWith(p))
  ).length;
}

// The indexes of the permission overwrites that have an error.
function overwriteErrorIndexes(errors: Record<string, string>) {
  const res = new Set<number>();
  for (const key of Object.keys(errors)) {
    const m = key.match(/^channel_data\.permission_overwrites\.(\d+)/);
    if (m) res.add(parseInt(m[1]));
  }
  return res;
}

function plural(n: number, word: string) {
  return `${n} ${word}${n === 1 ? "" : "s"}`;
}

// The dialog of the channel and thread blocks.
function ChannelDialog({
  title,
  description,
  summary,
  errorCount,
  children,
}: {
  title: string;
  description: string;
  // The parts that are set, joined with dots.
  summary: (string | false | undefined)[];
  errorCount: number;
  children: ReactNode;
}) {
  return (
    <Dialog>
      <FlowDialogTrigger
        label={title}
        summary={summary.filter(Boolean).join(" · ")}
        errorCount={errorCount}
      />
      <DialogContent className="overflow-y-auto max-h-[90dvh] max-w-2xl">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>{description}</DialogDescription>
        </DialogHeader>
        {/* min-w-0 lets long IDs truncate instead of widening the dialog. */}
        <div className="space-y-6 min-w-0">{children}</div>
      </DialogContent>
    </Dialog>
  );
}

// Placeholders aren't counted, they're only known when the block runs.
function permissionCount(bitset?: string) {
  const value = bitset || "0";
  if (!/^[0-9]+$/.test(value)) return "?";
  return decodePermissionsBitset(value).length;
}

// The @everyone role has the ID of the server. Saving "Everyone" as a role
// with the placeholder keeps the data as it was, so older flows that use the
// placeholder show up as Everyone too.
const everyoneOverwriteId = "{{guild.id}}";

function isEveryoneOverwrite(overwrite: PermissionOverwriteData) {
  return (
    overwrite.type !== 1 && /^\{\{\s*guild\.id\s*\}\}$/.test(overwrite.id ?? "")
  );
}

const overwriteKindOptions = [
  { label: "Role", value: "role" },
  { label: "User", value: "user" },
  { label: "Everyone", value: "everyone" },
];

// One permission overwrite. Closed it shows who it's for and how many
// permissions it allows and denies, like the cards of the modal editor.
function OverwriteCard({
  index,
  overwrite,
  open,
  hasError,
  onToggle,
  onRemove,
  onChange,
  errors,
}: {
  index: number;
  overwrite: PermissionOverwriteData;
  open: boolean;
  hasError: boolean;
  onToggle: () => void;
  onRemove: () => void;
  onChange: (data: Partial<PermissionOverwriteData>) => void;
  errors: Record<string, string>;
}) {
  const field = `channel_data.permission_overwrites.${index}`;
  const kind = isEveryoneOverwrite(overwrite)
    ? "everyone"
    : overwrite.type === 1
    ? "user"
    : "role";
  const label = overwriteKindOptions.find((o) => o.value === kind)!.label;

  return (
    <Card className="px-4 py-3">
      <div className="flex items-center">
        <button
          type="button"
          className="flex items-center space-x-1 flex-auto min-w-0 text-lg text-foreground/90 text-left"
          onClick={onToggle}
          aria-expanded={open}
        >
          <ChevronRightIcon
            className={cn(
              "h-6 w-6 flex-none transition-transform text-muted-foreground",
              open && "rotate-90"
            )}
          />
          <div className="flex-none">{label}</div>
          {kind !== "everyone" && (
            <div className="pl-1 text-sm italic font-light text-muted-foreground truncate">
              {overwrite.id || "No ID yet"}
            </div>
          )}
          {!open && (
            <div className="pl-2 flex-none text-sm space-x-2">
              <span className="text-green-600 dark:text-green-400">
                +{permissionCount(overwrite.allow)}
              </span>
              <span className="text-red-600 dark:text-red-400">
                −{permissionCount(overwrite.deny)}
              </span>
            </div>
          )}
          {hasError && (
            <div className="pl-1 flex-none">
              <CircleAlertIcon className="h-5 w-5 text-red-600 dark:text-red-400" />
            </div>
          )}
        </button>
        <EditOnly>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="h-9 w-9 flex-none"
            onClick={onRemove}
            aria-label="Remove overwrite"
          >
            <TrashIcon className="h-5 w-5" />
          </Button>
        </EditOnly>
      </div>

      {open && (
        <div className="mt-3 space-y-4">
          <div className="flex flex-col gap-3 sm:flex-row">
            <div className="flex-none sm:w-40">
              <BaseInput
                type="select"
                field={`${field}.type`}
                title="Type"
                value={kind}
                options={overwriteKindOptions}
                updateValue={(v) => {
                  if (v === "everyone") {
                    onChange({ type: 0, id: everyoneOverwriteId });
                  } else {
                    // The server ID is neither a role nor a user to keep.
                    onChange({
                      type: v === "user" ? 1 : 0,
                      id: kind === "everyone" ? undefined : overwrite.id,
                    });
                  }
                }}
                errors={errors}
              />
            </div>
            {kind === "everyone" ? (
              <div className="flex-auto text-sm text-muted-foreground sm:pt-9">
                Applies to every member of the server.
              </div>
            ) : (
              <BaseInput
                type="text"
                field={`${field}.id`}
                title={label}
                value={overwrite.id || ""}
                updateValue={(v) => onChange({ id: v || undefined })}
                errors={errors}
                placeholders
              />
            )}
          </div>
          <BasePermissionInput
            field={`${field}.allow`}
            title="Allow"
            value={overwrite.allow || ""}
            updateValue={(v) => onChange({ allow: v || undefined })}
            errors={errors}
            searchable
          />
          <BasePermissionInput
            field={`${field}.deny`}
            title="Deny"
            value={overwrite.deny || ""}
            updateValue={(v) => onChange({ deny: v || undefined })}
            errors={errors}
            searchable
          />
        </div>
      )}
    </Card>
  );
}

function ChannelDataInput({
  data,
  updateData,
  errors,
  children,
  edit,
}: InputProps & { children?: ReactNode; edit?: boolean }) {
  const channel = data.channel_data;
  const overwrites = channel?.permission_overwrites ?? [];
  const type = channel?.type ?? 0;

  // The overwrite that is open. They start closed, the list can get long.
  const [openIndex, setOpenIndex] = useState<number | null>(null);
  const errorIndexes = overwriteErrorIndexes(errors);

  const updateChannel = (newData: Partial<NonNullable<typeof channel>>) =>
    updateData({ channel_data: { ...channel, ...newData } });

  const setOverwrites = (permission_overwrites: PermissionOverwriteData[]) =>
    updateChannel({ permission_overwrites });

  const addOverwrite = () => {
    setOverwrites([...overwrites, { type: 0, allow: "0", deny: "0" }]);
    setOpenIndex(overwrites.length);
  };

  const clearOverwrites = () => {
    setOverwrites([]);
    setOpenIndex(null);
  };

  const removeOverwrite = (i: number) => {
    setOverwrites(overwrites.filter((_, j) => j !== i));
    setOpenIndex((open) =>
      open === null || open === i ? null : open > i ? open - 1 : open
    );
  };

  const updateOverwrite = (
    i: number,
    newData: Partial<PermissionOverwriteData>
  ) =>
    setOverwrites(
      overwrites.map((o, j) => (j === i ? { ...o, ...newData } : o))
    );

  // Changing the type only hides the inputs that don't apply to it. Without
  // also dropping their values, a topic entered while the type was "Text"
  // would still be sent for a voice channel, which Discord rejects.
  const updateType = (newType: number) => {
    const channelData = { ...channel, type: newType };

    if (!channelTypeSupportsNSFW(newType)) channelData.nsfw = undefined;
    if (!channelTypeSupportsTopic(newType)) channelData.topic = undefined;
    if (!channelTypeSupportsRateLimitPerUser(newType))
      channelData.rate_limit_per_user = undefined;
    if (!channelTypeSupportsVoice(newType)) {
      channelData.bitrate = undefined;
      channelData.user_limit = undefined;
    }
    // Categories can't be in a category.
    if (newType === 4) channelData.parent = undefined;

    updateData({ channel_data: channelData });
  };

  const summary = [
    // Edits don't change the type, it only picks the settings to show.
    (!edit || channel?.type !== undefined) &&
      (channelTypeLabel(type) ?? "Channel"),
    channel?.name,
    overwrites.length > 0 && plural(overwrites.length, "overwrite"),
  ];

  return (
    <ChannelDialog
      title="Configure channel"
      description={
        edit
          ? "All settings are optional."
          : "A channel needs a type and a name. Everything else is optional."
      }
      summary={summary}
      errorCount={countErrors(errors, "channel_data")}
    >
      <MessageCollapsibleSection
        title="General"
        className="space-y-4"
        animate={false}
      >
        <div className="flex flex-col gap-3 sm:flex-row">
          <div className="flex-none sm:w-56">
            <BaseInput
              type="select"
              field="channel_data.type"
              title="Type"
              value={type.toString()}
              options={channelOnlyTypeOptions}
              updateValue={(v) => updateType(parseInt(v) || 0)}
              errors={errors}
            />
          </div>
          <BaseInput
            type="text"
            field="channel_data.name"
            title="Name"
            value={channel?.name || ""}
            updateValue={(v) => updateChannel({ name: v || undefined })}
            errors={errors}
            placeholders
            emojis="native"
          />
        </div>

        {channelTypeSupportsTopic(type) && (
          <div className="flex flex-col gap-3 sm:flex-row">
            <BaseInput
              type="text"
              field="channel_data.topic"
              title="Topic"
              description="The topic for the channel."
              value={channel?.topic || ""}
              updateValue={(v) => updateChannel({ topic: v || undefined })}
              errors={errors}
              placeholders
              emojis="native"
            />
            {channelTypeSupportsNSFW(type) && (
              <BaseCheckbox
                field="channel_data.nsfw"
                title="NSFW"
                description="Age-restricted."
                value={channel?.nsfw || false}
                updateValue={(v) => updateChannel({ nsfw: v })}
                errors={errors}
              />
            )}
          </div>
        )}
      </MessageCollapsibleSection>

      <MessageCollapsibleSection
        title="Placement and limits"
        className="space-y-4"
        animate={false}
      >
        {type !== 4 && (
          <BaseInput
            type="text"
            field="channel_data.parent"
            title="Category"
            description={
              edit
                ? "The category to move the channel to. Leave empty to keep its current category."
                : "The category to create the channel in. Leave empty for no category."
            }
            value={channel?.parent || ""}
            updateValue={(v) => updateChannel({ parent: v || undefined })}
            errors={errors}
            placeholders
          />
        )}

        <BaseInput
          type="text"
          field="channel_data.position"
          title="Position"
          description="Where the channel sits in its category, from 0 at the top. Text and voice channels are counted separately."
          placeholder="e.g. 0"
          value={channel?.position?.toString() || ""}
          updateValue={(v) => updateChannel({ position: v || undefined })}
          errors={errors}
          placeholders
        />

        {channelTypeSupportsRateLimitPerUser(type) && (
          <BaseInput
            type="text"
            field="channel_data.rate_limit_per_user"
            title="Slowmode"
            description="How many seconds users must wait between messages (0-21600, max 6 hours). 0 turns slowmode off. Leave empty to skip it."
            value={channel?.rate_limit_per_user || ""}
            updateValue={(v) =>
              updateChannel({ rate_limit_per_user: v || undefined })
            }
            errors={errors}
            placeholders
          />
        )}

        {channelTypeSupportsVoice(type) && (
          <div className="flex flex-col gap-3 sm:flex-row">
            <BaseInput
              type="text"
              field="channel_data.bitrate"
              title="Bitrate"
              description="The bitrate for the channel."
              value={channel?.bitrate || ""}
              updateValue={(v) => updateChannel({ bitrate: v || undefined })}
              errors={errors}
              placeholders
            />
            <BaseInput
              type="text"
              field="channel_data.user_limit"
              title="User limit"
              description="The user limit for the channel."
              value={channel?.user_limit?.toString() || ""}
              updateValue={(v) => updateChannel({ user_limit: v || undefined })}
              errors={errors}
              placeholders
            />
          </div>
        )}
      </MessageCollapsibleSection>

      {children}

      <MessageCollapsibleSection
        title="Permission overwrites"
        defaultOpen={false}
        className="space-y-4"
        animate={false}
        count={
          <span className="inline-flex items-center gap-1">
            {overwrites.length}
            {errorIndexes.size > 0 && (
              <CircleAlertIcon className="h-4 w-4 text-red-600 dark:text-red-400" />
            )}
          </span>
        }
      >
        {edit && (
          <div className="text-sm text-muted-foreground">
            Leave empty to keep the channel&apos;s overwrites. The ones you add
            replace all of them.
          </div>
        )}

        {overwrites.map((overwrite, i) => (
          <OverwriteCard
            key={i}
            index={i}
            overwrite={overwrite}
            open={openIndex === i}
            hasError={errorIndexes.has(i)}
            onToggle={() => setOpenIndex(openIndex === i ? null : i)}
            onRemove={() => removeOverwrite(i)}
            onChange={(d) => updateOverwrite(i, d)}
            errors={errors}
          />
        ))}

        <EditOnly>
          <div className="space-x-3">
            <Button onClick={addOverwrite}>Add overwrite</Button>
            {overwrites.length > 0 && (
              <ConfirmDialog
                title="Are you sure that you want to clear the overwrites?"
                description="This removes all permission overwrites of the channel."
                onConfirm={clearOverwrites}
              >
                <Button variant="outline">Clear overwrites</Button>
              </ConfirmDialog>
            )}
          </div>
        </EditOnly>
      </MessageCollapsibleSection>
    </ChannelDialog>
  );
}

function ForumPostDataInput({ data, updateData, errors }: InputProps) {
  return (
    <>
      <BaseInput
        type="text"
        field="channel_data.name"
        title="Post title"
        value={data.channel_data?.name || ""}
        updateValue={(v) =>
          updateData({
            channel_data: { ...data.channel_data, name: v || undefined },
          })
        }
        errors={errors}
        placeholders
      />
      <BaseInput
        type="text"
        field="channel_data.applied_tags"
        title="Tags"
        description="Names of up to 5 of the forum's tags, separated by commas."
        value={data.channel_data?.applied_tags || ""}
        updateValue={(v) =>
          updateData({
            channel_data: {
              ...data.channel_data,
              applied_tags: v || undefined,
            },
          })
        }
        errors={errors}
        placeholders
      />
    </>
  );
}

const threadEditSettings = [
  {
    field: "archived",
    title: "Archive thread",
    description:
      "Only for threads. A new message unarchives it unless it's locked.",
  },
  {
    field: "locked",
    title: "Lock thread",
    description:
      "Only for threads. Only moderators can unarchive a locked thread.",
  },
] as const;

// Edit channel can also archive and lock threads.
function ChannelEditDataInput(props: InputProps) {
  const { data, updateData, errors } = props;
  return (
    <ChannelDataInput {...props} edit>
      <MessageCollapsibleSection
        title="Threads and posts"
        defaultOpen={false}
        className="space-y-4"
        animate={false}
        count={
          countErrors(
            errors,
            "channel_data.archived",
            "channel_data.locked",
            "channel_data.applied_tags"
          ) > 0 ? (
            <CircleAlertIcon className="h-4 w-4 text-red-600 dark:text-red-400" />
          ) : undefined
        }
      >
        <div className="flex flex-col gap-3 sm:flex-row">
          {threadEditSettings.map(({ field, title, description }) => (
            <BaseKeepSelect
              key={field}
              field={`channel_data.${field}`}
              title={title}
              description={description}
              value={data.channel_data?.[field]?.toString() ?? ""}
              updateValue={(v) =>
                updateData({
                  channel_data: {
                    ...data.channel_data,
                    [field]: v ? v === "true" : undefined,
                  },
                })
              }
              errors={errors}
            />
          ))}
        </div>
        <BaseInput
          type="text"
          field="channel_data.applied_tags"
          title="Post tags"
          description="Only for forum and media posts. Names or IDs of up to 5 of the forum's tags, separated by commas. Leave empty to keep the post's current tags."
          value={data.channel_data?.applied_tags || ""}
          updateValue={(v) =>
            updateData({
              channel_data: {
                ...data.channel_data,
                applied_tags: v || undefined,
              },
            })
          }
          errors={errors}
          placeholders
        />
      </MessageCollapsibleSection>
    </ChannelDataInput>
  );
}

function ThreadDataInput({ data, updateData, errors }: InputProps) {
  const channel = data.channel_data;
  // The service creates a public thread without a type.
  const type = channel?.type || 11;
  const updateChannel = (newData: Partial<NonNullable<typeof channel>>) =>
    updateData({ channel_data: { ...channel, ...newData } });

  // A thread started from a message takes its type from the message's channel.
  const summary = [
    data.message_target
      ? "Thread from a message"
      : channelTypeLabel(type) ?? "Thread",
    channel?.name,
  ];

  return (
    <ChannelDialog
      title="Configure thread"
      description="A thread needs a name. It can start from a message or on its own."
      summary={summary}
      errorCount={countErrors(errors, "channel_data", "message_target")}
    >
      <MessageCollapsibleSection
        title="General"
        className="space-y-4"
        animate={false}
      >
        <div className="flex flex-col gap-3 sm:flex-row">
          {!data.message_target && (
            <div className="flex-none sm:w-56">
              <BaseInput
                type="select"
                field="channel_data.type"
                title="Type"
                value={type.toString()}
                options={threadTypeOptions}
                updateValue={(v) => {
                  const newType = parseInt(v) || undefined;
                  updateChannel({
                    type: newType,
                    // Only private threads can be invitable.
                    invitable: newType === 12 ? channel?.invitable : undefined,
                  });
                }}
                errors={errors}
              />
            </div>
          )}
          <BaseInput
            type="text"
            field="channel_data.name"
            title="Name"
            value={channel?.name || ""}
            updateValue={(v) => updateChannel({ name: v || undefined })}
            errors={errors}
            placeholders
            emojis="native"
          />
        </div>

        <BaseInput
          type="text"
          field="channel_data.parent"
          title="Parent channel"
          description="The channel to create the thread in."
          value={channel?.parent || ""}
          updateValue={(v) => updateChannel({ parent: v || undefined })}
          errors={errors}
          placeholders
        />

        {type === 12 && !data.message_target && (
          <BaseCheckbox
            field="channel_data.invitable"
            title="Invitable"
            description="Members who aren't moderators can add others to the thread."
            value={channel?.invitable ?? true}
            updateValue={(v) => updateChannel({ invitable: v })}
            errors={errors}
          />
        )}
      </MessageCollapsibleSection>

      <MessageCollapsibleSection
        title="Starter message"
        className="space-y-4"
        animate={false}
      >
        <BaseInput
          type="text"
          field="message_target"
          title="Message target"
          description="The message to start the thread from. Leave empty to create a thread on its own."
          value={data.message_target || ""}
          updateValue={(v) => updateData({ message_target: v || undefined })}
          errors={errors}
          placeholders
        />
      </MessageCollapsibleSection>
    </ChannelDialog>
  );
}

function ChannelTargetInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="channel_target"
      title="Target channel"
      value={data.channel_target || ""}
      updateValue={(v) => updateData({ channel_target: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function PersonaNameInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="persona_name"
      title="Name"
      description="The name the message is sent with instead of the bot's."
      value={data.persona_name || ""}
      updateValue={(v) => updateData({ persona_name: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function PersonaAvatarUrlInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="persona_avatar_url"
      title="Avatar URL"
      description="URL of the avatar the message is sent with. Leave empty for Discord's default avatar."
      value={data.persona_avatar_url || ""}
      updateValue={(v) => updateData({ persona_avatar_url: v || undefined })}
      errors={errors}
      placeholders
      imageUpload
    />
  );
}

function ForwardSourceChannelTargetInput({
  data,
  updateData,
  errors,
}: InputProps) {
  return (
    <BaseInput
      type="text"
      field="channel_target"
      title="Message channel"
      description="The channel the message to forward is in. Leave blank to use the channel the flow runs in."
      value={data.channel_target || ""}
      updateValue={(v) => updateData({ channel_target: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function ForwardChannelTargetInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="forward_channel_target"
      title="Forward to"
      description="The channel to forward the message to."
      value={data.forward_channel_target || ""}
      updateValue={(v) =>
        updateData({ forward_channel_target: v || undefined })
      }
      errors={errors}
      placeholders
    />
  );
}

function VoiceSelfMuteInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseCheckbox
      field="voice_self_mute"
      title="Mute self"
      description="If enabled, the bot joins the voice channel muted."
      value={!!data.voice_self_mute}
      updateValue={(v) => updateData({ voice_self_mute: v || undefined })}
      errors={errors}
    />
  );
}

function VoiceSelfDeafInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseCheckbox
      field="voice_self_deaf"
      title="Deafen self"
      description="If enabled, the bot joins the voice channel deafened."
      value={!!data.voice_self_deaf}
      updateValue={(v) => updateData({ voice_self_deaf: v || undefined })}
      errors={errors}
    />
  );
}

const voiceStateChangeOptions = [
  { label: "Unchanged", value: "unchanged" },
  { label: "On", value: "true" },
  { label: "Off", value: "false" },
];

function MemberVoiceMuteInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="select"
      field="member_voice_mute"
      title="Server Mute"
      value={String(data.member_voice_mute ?? "") || "unchanged"}
      options={voiceStateChangeOptions}
      updateValue={(v) =>
        updateData({
          member_voice_mute: v && v !== "unchanged" ? v : undefined,
        })
      }
      errors={errors}
    />
  );
}

function MemberVoiceDeafInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="select"
      field="member_voice_deaf"
      title="Server Deafen"
      value={String(data.member_voice_deaf ?? "") || "unchanged"}
      options={voiceStateChangeOptions}
      updateValue={(v) =>
        updateData({
          member_voice_deaf: v && v !== "unchanged" ? v : undefined,
        })
      }
      errors={errors}
    />
  );
}

function AudioChannelTargetInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="channel_target"
      title="Voice channel"
      description="The voice channel to play the audio in. The bot joins it, or moves there from another channel of the server."
      value={data.channel_target || ""}
      updateValue={(v) => updateData({ channel_target: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function AudioAssetInput({ data, updateData, errors }: InputProps) {
  const appId = useAppId();
  const assetId = data.audio_asset_id || "";
  const { data: asset } = useAssetQuery(appId, assetId);
  const sound = asset?.success ? asset.data : undefined;

  const createMutation = useAssetCreateMutation(appId, "sounds");
  const inputRef = useRef<HTMLInputElement>(null);
  const error = errors.audio_asset_id;

  const onFileUpload = (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    const toastId = toast.loading("Uploading sound...");
    createMutation.mutate(file, {
      onSuccess: (res) => {
        if (res.success) {
          updateData({ audio_asset_id: res.data.id });
        } else {
          toast.error(
            `Failed to upload sound: ${res.error.message} (${res.error.code})`
          );
        }
      },
      onError: (err) => {
        toast.error(`Failed to upload sound: ${err.message}`);
      },
      onSettled: () => {
        toast.dismiss(toastId);
        e.target.value = "";
      },
    });
  };

  return (
    <div>
      <div className="font-medium text-foreground mb-2">Sound</div>
      <div className="text-muted-foreground text-sm mb-2">
        The sound to play. Upload an audio file like an MP3, M4A, WAV or OGG
        file, up to 2 minutes long and 8 MB. Its volume is evened out on upload.
      </div>
      {sound && (
        <div className="mb-2 space-y-2">
          <div className="text-sm truncate">{sound.name}</div>
          <audio controls src={sound.url} className="w-full" />
        </div>
      )}
      <EditOnly>
        <Button
          variant="outline"
          className="w-full"
          disabled={createMutation.isPending}
          onClick={() => inputRef.current?.click()}
        >
          {assetId ? "Replace sound" : "Upload sound"}
        </Button>
        <input
          type="file"
          accept="audio/*"
          className="hidden"
          ref={inputRef}
          onChange={onFileUpload}
        />
      </EditOnly>
      {error && (
        <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
          <CircleAlertIcon className="h-5 w-5 flex-none" />
          <div>{error}</div>
        </div>
      )}
    </div>
  );
}

function AudioLeaveAfterInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseCheckbox
      field="audio_leave_after"
      title="Leave when done"
      description="If enabled, the bot leaves the voice channel once the sound ended. Otherwise it stays until a Leave voice channel block runs."
      value={!!data.audio_leave_after}
      updateValue={(v) => updateData({ audio_leave_after: v || undefined })}
      errors={errors}
    />
  );
}

function StatusDataInput({ data, updateData, errors }: InputProps) {
  const updateField = (newData: Partial<StatusData>) =>
    updateData({ status_data: { ...data.status_data, ...newData } });

  return (
    <>
      <BaseInput
        type="select"
        field="status_data.status"
        title="Status"
        options={statusOptions}
        value={data.status_data?.status || "online"}
        updateValue={(v) => updateField({ status: v || undefined })}
        errors={errors}
      />
      <BaseInput
        type="select"
        field="status_data.activity_type"
        title="Activity type"
        options={activityTypeOptions}
        value={(data.status_data?.activity_type || 0).toString()}
        updateValue={(v) =>
          updateField({
            activity_type: parseInt(v) || undefined,
            // Custom statuses have no second line
            activity_state:
              v !== "4" ? data.status_data?.activity_state : undefined,
            // Only streaming activities have a URL
            activity_url:
              v === "1" ? data.status_data?.activity_url : undefined,
          })
        }
        errors={errors}
      />
      <BaseInput
        field="status_data.activity_name"
        title="Activity name"
        value={data.status_data?.activity_name || ""}
        updateValue={(v) => updateField({ activity_name: v || undefined })}
        errors={errors}
        placeholders
        emojis="native"
      />
      {data.status_data?.activity_type !== 4 && (
        <BaseInput
          field="status_data.activity_state"
          title="Second line"
          description="Optional text shown under the activity name."
          value={data.status_data?.activity_state || ""}
          updateValue={(v) => updateField({ activity_state: v || undefined })}
          errors={errors}
          placeholders
        />
      )}
      {data.status_data?.activity_type === 1 && (
        <BaseInput
          field="status_data.activity_url"
          title="Stream URL"
          description="Twitch or YouTube URL shown for the streaming activity."
          value={data.status_data?.activity_url || ""}
          updateValue={(v) => updateField({ activity_url: v || undefined })}
          errors={errors}
          placeholders
        />
      )}
    </>
  );
}

// A server setting picked from a list, of the Edit server block. A function
// declaration, as settingInputs calls it before this point of the file.
function guildChoiceInput(setting: GuildChoiceSetting) {
  const { title, description, options } = guildChoiceSettings[setting];

  return function GuildChoiceInput({ data, updateData, errors }: InputProps) {
    return (
      <BaseInput
        type="select"
        field={setting}
        title={title}
        description={description}
        options={options}
        value={String(data[setting] ?? "")}
        updateValue={(v) => updateData({ [setting]: v || undefined })}
        errors={errors}
        clearable
      />
    );
  };
}

function ServerProfileDataInput({ data, updateData, errors }: InputProps) {
  const updateField = (newData: Partial<ServerProfileData>) =>
    updateData({
      server_profile_data: { ...data.server_profile_data, ...newData },
    });

  const reset = !!data.server_profile_data?.reset;
  const nameStyle = data.server_profile_data?.name_style;

  return (
    <>
      <BaseCheckbox
        field="server_profile_data.reset"
        title="Reset profile"
        description="Reset the nickname, avatar, banner, about me and name style to the bot's own."
        value={reset}
        updateValue={(v) =>
          updateData({ server_profile_data: v ? { reset: true } : {} })
        }
        errors={errors}
      />
      {!reset && (
        <>
          <BaseInput
            field="server_profile_data.nick"
            title="Nickname"
            description="Leave empty to keep the current one."
            value={data.server_profile_data?.nick || ""}
            updateValue={(v) => updateField({ nick: v || undefined })}
            errors={errors}
            placeholders
          />
          <BaseInput
            field="server_profile_data.avatar_url"
            title="Avatar URL"
            description="PNG, JPEG, GIF or WebP up to 10 MB. Leave empty to keep the current one."
            value={data.server_profile_data?.avatar_url || ""}
            updateValue={(v) => updateField({ avatar_url: v || undefined })}
            errors={errors}
            placeholders
            imageUpload
          />
          <BaseInput
            field="server_profile_data.banner_url"
            title="Banner URL"
            description="PNG, JPEG, GIF or WebP up to 10 MB. Leave empty to keep the current one."
            value={data.server_profile_data?.banner_url || ""}
            updateValue={(v) => updateField({ banner_url: v || undefined })}
            errors={errors}
            placeholders
            imageUpload
          />
          <BaseInput
            type="textarea"
            field="server_profile_data.bio"
            title="About Me"
            description="Leave empty to keep the current one."
            value={data.server_profile_data?.bio || ""}
            updateValue={(v) => updateField({ bio: v || undefined })}
            errors={errors}
            placeholders
          />
          <BaseInput
            type="select"
            field="server_profile_data.name_style.font"
            title="Name font"
            description="Shows in servers and in the bot's profile."
            options={[
              { value: "keep", label: "Keep current" },
              ...nameStyleFonts,
            ]}
            value={nameStyle?.font || "keep"}
            updateValue={(font) =>
              updateField({
                name_style:
                  font === "keep"
                    ? undefined
                    : {
                        effect: "solid",
                        colors: [defaultNameStyleColors[0].toString()],
                        ...nameStyle,
                        font,
                      },
              })
            }
            errors={errors}
          />
          {nameStyle && (
            <>
              <BaseInput
                type="select"
                field="server_profile_data.name_style.effect"
                title="Name effect"
                description="Shows in the bot's profile with the colors below. Servers show the role color instead."
                options={[...nameStyleEffects]}
                value={nameStyle.effect || ""}
                updateValue={(effect) =>
                  updateField({
                    name_style: {
                      ...nameStyle,
                      effect,
                      colors: colorsForEffect(effect, nameStyle.colors, (i) =>
                        defaultNameStyleColors[i].toString()
                      ),
                    },
                  })
                }
                errors={errors}
              />
              {nameStyle.colors.map((color, i) => (
                <BaseColorInput
                  key={i}
                  field={`server_profile_data.name_style.colors.${i}`}
                  title={
                    nameStyle.colors.length > 1
                      ? `Name color ${i + 1}`
                      : "Name color"
                  }
                  value={color}
                  updateValue={(v) =>
                    updateField({
                      name_style: {
                        ...nameStyle,
                        colors: nameStyle.colors.map((c, j) =>
                          j === i ? v : c
                        ),
                      },
                    })
                  }
                  errors={errors}
                />
              ))}
            </>
          )}
        </>
      )}
    </>
  );
}

function RoleDataInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="role_data"
      title="Role name"
      value={data.role_data?.name || ""}
      updateValue={(v) =>
        updateData({ role_data: v ? { name: v } : undefined })
      }
      errors={errors}
      placeholders
      emojis="native"
    />
  );
}

function RoleTargetInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="role_target"
      title="Target role"
      value={data.role_target || ""}
      updateValue={(v) => updateData({ role_target: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function VariableIdInput({ data, updateData, errors }: InputProps) {
  const variables = useFlowVariables();
  const readOnly = useContext(FlowReadOnlyContext);

  const appId = useAppId();

  return (
    <div className="flex space-x-2 items-end">
      <BaseInput
        type="select"
        field="variable_id"
        title="Variable"
        options={variables?.map((v) => ({
          value: v!.id,
          label: v!.name,
        }))}
        value={data.variable_id || ""}
        updateValue={(v) => updateData({ variable_id: v || undefined })}
        errors={errors}
        clearable
      />
      {!readOnly &&
        (data.variable_id ? (
          <Tooltip>
            <TooltipTrigger asChild>
              <Button variant="outline" size="icon" asChild>
                <Link
                  href={{
                    pathname: "/apps/[appId]/variables/[variableId]",
                    query: { appId: appId, variableId: data.variable_id },
                  }}
                  target="_blank"
                >
                  <PencilIcon className="h-5 w-5" />
                </Link>
              </Button>
            </TooltipTrigger>
            <TooltipContent>Manage variable</TooltipContent>
          </Tooltip>
        ) : (
          <VariableCreateDialog
            onVariableCreated={(v) => updateData({ variable_id: v })}
          >
            <Button variant="outline" size="icon">
              <PlusIcon className="h-5 w-5" />
            </Button>
          </VariableCreateDialog>
        ))}
    </div>
  );
}

function VariableScopeInput({ data, updateData, errors }: InputProps) {
  const variables = useFlowVariables();
  const readOnly = useContext(FlowReadOnlyContext);

  const scoped = useMemo(() => {
    const variable = variables?.find((v) => v?.id === data.variable_id);
    return variable?.scoped;
  }, [variables, data]);

  const hasScope = !!data.variable_scope?.trim();
  // Shown for unscoped variables too while a scope is left, so it can be
  // cleared.
  if (!scoped && !hasScope) return null;

  // Previews don't show validation.
  let error: string | undefined;
  if (!readOnly && scoped === false) {
    error = "The variable isn't scoped, so the scope is ignored.";
  } else if (!readOnly && scoped && !hasScope) {
    error = "Scoped variables need a scope.";
  }

  return (
    <BaseInput
      type="text"
      field="variable_scope"
      title="Scope"
      value={data.variable_scope || ""}
      updateValue={(v) => updateData({ variable_scope: v || undefined })}
      errors={error ? { ...errors, variable_scope: error } : errors}
      placeholders
    />
  );
}

function VariableOperationInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="select"
      field="variable_operation"
      title="Operation"
      value={data.variable_operation || ""}
      updateValue={(v) => updateData({ variable_operation: v || undefined })}
      options={[
        { value: "overwrite", label: "Overwrite" },
        { value: "append", label: "Append" },
        { value: "prepend", label: "Prepend" },
        { value: "increment", label: "Increment" },
        { value: "decrement", label: "Decrement" },
      ]}
      errors={errors}
    />
  );
}

function VariableListInput({ data, updateData, errors }: InputProps) {
  const variables = useFlowVariables();
  const scoped = variables?.find((v) => v?.id === data.variable_id)?.scoped;

  return (
    <>
      <BaseInput
        type="select"
        field="variable_sort"
        title="Order"
        options={[...variableListSorts]}
        value={data.variable_sort || "value_desc"}
        updateValue={(v) => updateData({ variable_sort: v || undefined })}
        errors={errors}
      />
      {/* Unscoped variables have one value, so there's nothing to filter.
          Shown while a prefix is left, so it can be cleared. */}
      {(scoped || data.variable_scope_prefix) && (
        <BaseInput
          field="variable_scope_prefix"
          title="Scope starts with"
          description="Only values whose scope starts with this, like {{guild.id}}: for one server. All values if empty."
          value={data.variable_scope_prefix || ""}
          updateValue={(v) =>
            updateData({ variable_scope_prefix: v || undefined })
          }
          errors={errors}
          placeholders
        />
      )}
      <BaseInput
        field="variable_limit"
        title="Number of values"
        description="From 1 to 100. Defaults to 10."
        value={data.variable_limit || ""}
        updateValue={(v) => updateData({ variable_limit: v || undefined })}
        errors={errors}
        placeholders
      />
      <BaseInput
        field="variable_skip"
        title="Skip"
        description="How many values to skip first, like 10 for the second page of 10."
        value={data.variable_skip || ""}
        updateValue={(v) => updateData({ variable_skip: v || undefined })}
        errors={errors}
        placeholders
      />
    </>
  );
}

function VariableValueInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="text"
      field="variable_value"
      title="Value"
      value={data.variable_value || ""}
      updateValue={(v) => updateData({ variable_value: v || undefined })}
      errors={errors}
      placeholders
    />
  );
}

function ConditionCompareBaseValueInput({
  type,
  data,
  updateData,
  errors,
}: InputProps) {
  return (
    <BaseInput
      field="condition_base_value"
      title={type === "control_if" ? "Condition" : "Base value"}
      description={
        type === "control_if"
          ? "A placeholder that is true or false, like {{result('count') > 5}}. Yes runs if it's true, yes or 1, No otherwise."
          : undefined
      }
      value={data.condition_base_value || ""}
      updateValue={(v) =>
        updateData({
          condition_base_value: v || undefined,
        })
      }
      errors={errors}
      placeholders
    />
  );
}

const numericComparisonModes = [
  "greater_than",
  "less_than",
  "greater_than_or_equal",
  "less_than_or_equal",
];

function ConditionItemCompareModeInput({
  data,
  updateData,
  errors,
}: InputProps) {
  return (
    <BaseInput
      type="select"
      field="condition_item_mode"
      title="Comparison mode"
      options={[
        { value: "equal", label: "Equal" },
        { value: "not_equal", label: "Not equal" },
        { value: "greater_than", label: "Greater than" },
        { value: "less_than", label: "Less than" },
        { value: "greater_than_or_equal", label: "Greater than or equal" },
        { value: "less_than_or_equal", label: "Less than or equal" },
        { value: "contains", label: "Contains" },
        { value: "starts_with", label: "Starts with" },
        { value: "ends_with", label: "Ends with" },
        ...oneOfModes,
        { value: "contains_any", label: "Contains any of" },
      ]}
      value={data.condition_item_mode || ""}
      updateValue={(v) =>
        updateData({
          condition_item_mode: v || undefined,
          // Number modes hide Ignore Case, so it can't stay set unseen.
          condition_item_ignore_case: numericComparisonModes.includes(v)
            ? undefined
            : data.condition_item_ignore_case,
        })
      }
      errors={errors}
    />
  );
}

const conditionListModes = ["one_of", "not_one_of", "contains_any"];

function ConditionItemCompareValueInput({
  data,
  updateData,
  errors,
}: InputProps) {
  const value = data.condition_item_value || "";
  const updateValue = (v: string) =>
    updateData({ condition_item_value: v || undefined });

  if (conditionListModes.includes(data.condition_item_mode || "")) {
    return (
      <ListInput
        field="condition_item_value"
        title="Comparison values"
        noun="value"
        value={value}
        updateValue={updateValue}
        errors={errors}
      />
    );
  }

  return (
    <BaseInput
      // A list stays multi-line after switching to another mode, so its lines
      // aren't hidden in a single-line input.
      type={value.includes("\n") ? "textarea" : "text"}
      field="condition_item_value"
      title="Comparison value"
      value={value}
      updateValue={updateValue}
      errors={errors}
      placeholders
    />
  );
}

// ListInput edits a setting that takes a list: one item per line, or a
// placeholder that holds a list.
function ListInput({
  field,
  title,
  noun,
  value,
  updateValue,
  errors,
}: {
  field: string;
  title: string;
  noun: string;
  value: string;
  updateValue: (value: string) => void;
  errors: Record<string, string>;
}) {
  return (
    <BaseInput
      type="textarea"
      field={field}
      title={title}
      description={`One ${noun} per line, or a placeholder that holds a list. ${describeList(
        value,
        noun
      )}.`}
      value={value}
      updateValue={updateValue}
      errors={errors}
      placeholders
    />
  );
}

function ConditionItemIgnoreCaseInput({
  data,
  updateData,
  errors,
}: InputProps) {
  if (numericComparisonModes.includes(data.condition_item_mode || "")) {
    return null;
  }

  return (
    <BaseCheckbox
      field="condition_item_ignore_case"
      title="Ignore case"
      description="If enabled, upper and lower case don't matter, so gtg also matches GTG."
      value={!!data.condition_item_ignore_case}
      updateValue={(v) =>
        updateData({ condition_item_ignore_case: v || undefined })
      }
      errors={errors}
    />
  );
}

function ConditionUserBaseValueInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      field="condition_base_value"
      title="Base user"
      value={data.condition_base_value || ""}
      updateValue={(v) =>
        updateData({
          condition_base_value: v || undefined,
        })
      }
      errors={errors}
      placeholders
    />
  );
}

function ConditionItemUserModeInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="select"
      field="condition_item_mode"
      title="Comparison mode"
      options={[
        { value: "equal", label: "Equal" },
        { value: "not_equal", label: "Not equal" },
        { value: "has_role", label: "Has role" },
        { value: "not_has_role", label: "Does not have role" },
        { value: "has_permission", label: "Has permission" },
        { value: "not_has_permission", label: "Does not have permission" },
      ]}
      value={data.condition_item_mode || ""}
      updateValue={(v) => updateData({ condition_item_mode: v || undefined })}
      errors={errors}
    />
  );
}

function ConditionItemUserValueInput({ data, updateData, errors }: InputProps) {
  if (
    data.condition_item_mode === "has_role" ||
    data.condition_item_mode === "not_has_role"
  ) {
    return (
      <BaseInput
        field="condition_item_value"
        title="Comparison role"
        value={data.condition_item_value || ""}
        updateValue={(v) =>
          updateData({
            condition_item_value: v || undefined,
          })
        }
        errors={errors}
        placeholders
      />
    );
  } else if (
    data.condition_item_mode === "has_permission" ||
    data.condition_item_mode === "not_has_permission"
  ) {
    return (
      <BasePermissionInput
        field="condition_item_value"
        title="Comparison permission"
        value={data.condition_item_value || "0"}
        updateValue={(v) =>
          updateData({
            condition_item_value: v === "0" ? undefined : v,
          })
        }
        errors={errors}
      />
    );
  }

  return (
    <BaseInput
      field="condition_item_value"
      title="Comparison user"
      value={data.condition_item_value || ""}
      updateValue={(v) =>
        updateData({
          condition_item_value: v || undefined,
        })
      }
      errors={errors}
      placeholders
    />
  );
}

function ConditionChannelBaseValueInput({
  data,
  updateData,
  errors,
}: InputProps) {
  return (
    <BaseInput
      field="condition_base_value"
      title="Base channel"
      value={data.condition_base_value || ""}
      updateValue={(v) =>
        updateData({
          condition_base_value: v || undefined,
        })
      }
      errors={errors}
      placeholders
    />
  );
}

function ConditionItemChannelModeInput({
  data,
  updateData,
  errors,
}: InputProps) {
  return (
    <BaseInput
      type="select"
      field="condition_item_mode"
      title="Comparison mode"
      options={[
        { value: "equal", label: "Equal" },
        { value: "not_equal", label: "Not equal" },
      ]}
      value={data.condition_item_mode || ""}
      updateValue={(v) => updateData({ condition_item_mode: v || undefined })}
      errors={errors}
    />
  );
}

function ConditionItemChannelValueInput({
  data,
  updateData,
  errors,
}: InputProps) {
  return (
    <BaseInput
      field="condition_item_value"
      title="Comparison channel"
      value={data.condition_item_value || ""}
      updateValue={(v) =>
        updateData({
          condition_item_value: v || undefined,
        })
      }
      errors={errors}
      placeholders
    />
  );
}

function ConditionRoleBaseValueInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      field="condition_base_value"
      title="Base role"
      value={data.condition_base_value || ""}
      updateValue={(v) =>
        updateData({
          condition_base_value: v || undefined,
        })
      }
      errors={errors}
      placeholders
    />
  );
}

function ConditionItemRoleModeInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      type="select"
      field="condition_item_mode"
      title="Comparison mode"
      options={[
        { value: "equal", label: "Equal" },
        { value: "not_equal", label: "Not equal" },
      ]}
      value={data.condition_item_mode || ""}
      updateValue={(v) => updateData({ condition_item_mode: v || undefined })}
      errors={errors}
    />
  );
}

function ConditionItemRoleValueInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      field="condition_item_value"
      title="Comparison role"
      value={data.condition_item_value || ""}
      updateValue={(v) =>
        updateData({
          condition_item_value: v || undefined,
        })
      }
      errors={errors}
      placeholders
    />
  );
}

function ConditionAllowMultipleInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseCheckbox
      field="condition_allow_multiple"
      title="Allow multiple"
      description="Allow multiple conditions to be met. If off, only the first condition that is met runs."
      value={data.condition_allow_multiple || false}
      updateValue={(v) =>
        updateData({ condition_allow_multiple: v || undefined })
      }
      errors={errors}
    />
  );
}

function ControlLoopCountInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      field="loop_count"
      title="Loop count"
      description="The number of times to run the loop."
      value={data.loop_count || ""}
      updateValue={(v) =>
        updateData({
          loop_count: v || undefined,
        })
      }
      errors={errors}
      placeholders
    />
  );
}

function ControlSleepDurationInput({ data, updateData, errors }: InputProps) {
  return (
    <BaseInput
      field="sleep_duration_seconds"
      title="Wait duration"
      description="The number of seconds to wait before continuing, up to 30 days. Waits over 5 seconds end the current run and continue later, so responses only work if the flow continues within 15 minutes."
      value={data.sleep_duration_seconds || ""}
      updateValue={(v) =>
        updateData({
          sleep_duration_seconds: v || undefined,
        })
      }
      errors={errors}
      placeholders
    />
  );
}

function WaitReplyInput({ type, data, updateData, errors }: InputProps) {
  const anyone = data.wait_from === "anyone";
  const dm = data.wait_location === "dm";

  return (
    <>
      <BaseInput
        type="select"
        field="wait_from"
        title="Wait for"
        description="Who has to reply: one user, or anyone but bots."
        options={[...waitFromOptions]}
        value={data.wait_from || "user"}
        updateValue={(v) =>
          updateData({ wait_from: v === "user" ? undefined : v })
        }
        errors={errors}
      />
      {!anyone && (
        <BaseInput
          field="user_target"
          title="User"
          description="Leave empty for the user the flow runs for, like the one who used the command."
          value={data.user_target || ""}
          updateValue={(v) => updateData({ user_target: v || undefined })}
          errors={errors}
          placeholders
        />
      )}
      <BaseInput
        type="select"
        field="wait_location"
        title="Wait in"
        description={
          dm
            ? "The bot's DMs with the user, like after a Send direct message block."
            : undefined
        }
        options={[...waitLocationOptions]}
        value={data.wait_location || "channel"}
        updateValue={(v) =>
          updateData({ wait_location: v === "channel" ? undefined : v })
        }
        errors={errors}
      />
      {!dm && (
        <BaseInput
          field="channel_target"
          title="Channel"
          description="Leave empty for the channel the flow runs in."
          value={data.channel_target || ""}
          updateValue={(v) => updateData({ channel_target: v || undefined })}
          errors={errors}
          placeholders
        />
      )}
      {type === "suspend_wait_reaction" && (
        <BaseInput
          field="message_target"
          title="Message"
          description="The message to react to, like the result of a Create channel message block. Leave empty for any message in the channel."
          value={data.message_target || ""}
          updateValue={(v) => updateData({ message_target: v || undefined })}
          errors={errors}
          placeholders
        />
      )}
      <BaseInput
        field="wait_timeout_seconds"
        title="Timeout"
        description="Seconds to wait before Timed out runs, up to 7 days. Leave empty for 5 minutes. Responses to the command only work for 15 minutes, so use a Create channel message block after that."
        value={data.wait_timeout_seconds || ""}
        placeholder="300"
        updateValue={(v) =>
          updateData({ wait_timeout_seconds: v || undefined })
        }
        errors={errors}
        placeholders
      />
    </>
  );
}

// A yes or no setting of a block that edits something, where "" keeps what it
// is. Select items can't have an empty value, so "keep" stands for it.
function BaseKeepSelect({
  value,
  updateValue,
  ...props
}: {
  field: string;
  title: string;
  description?: ReactNode;
  value: string;
  updateValue: (value: string) => void;
  errors: Record<string, string>;
}) {
  return (
    <BaseInput
      {...props}
      type="select"
      options={[
        { value: "keep", label: "Keep current" },
        { value: "true", label: "Yes" },
        { value: "false", label: "No" },
      ]}
      value={value || "keep"}
      updateValue={(v) => updateValue(v === "keep" ? "" : v)}
    />
  );
}

function BaseInput({
  type,
  field,
  options,
  title,
  description,
  errors,
  value,
  placeholder,
  updateValue,
  placeholders,
  disablePlaceholderBrackets,
  emojis,
  clearable,
  imageUpload,
  beside,
}: {
  // "combobox" is a select with a search, for long lists.
  type?: "text" | "textarea" | "select" | "combobox";
  field: string;
  // A group is only shown by a combobox.
  options?: { value: string; label: string; group?: string }[];
  // Left out for an input beside others, like the value of a header.
  title?: string;
  description?: ReactNode;
  errors: Record<string, string>;
  value: string;
  placeholder?: string;
  updateValue: (value: string) => void;
  // "parameters" offers only the flow's parameters.
  placeholders?: boolean | "parameters";
  disablePlaceholderBrackets?: boolean;
  // Adds an emoji picker, "native" without custom emojis for fields that
  // Discord shows as plain text.
  emojis?: boolean | "native";
  clearable?: boolean;
  // Shows a button that uploads an image as an asset and puts in its URL.
  imageUpload?: boolean;
  // Buttons next to the input, like one that creates what it selects.
  beside?: ReactNode;
}) {
  const error = errors[field];
  // Previews can still open selects and scroll through text to read them.
  const readOnly = useContext(FlowReadOnlyContext);
  const update = readOnly ? () => {} : updateValue;
  const showPlaceholders = !!placeholders && !readOnly;

  const inputRef = useRef<HTMLInputElement>(null);
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  const insertText = useCallback(
    (text: string) => {
      const element =
        type === "textarea" ? textareaRef.current : inputRef.current;

      insertAtCursor(element, text, updateValue);
    },
    [inputRef, textareaRef, type, updateValue]
  );

  const onPlaceholderSelect = useCallback(
    (placeholder: string) =>
      insertText(
        disablePlaceholderBrackets ? placeholder : `{{${placeholder}}}`
      ),
    [insertText, disablePlaceholderBrackets]
  );

  const showEmojis = !!emojis && type !== "select" && !readOnly;
  const actions = (showPlaceholders || showEmojis) && (
    <div className="flex flex-none items-center gap-1">
      {showEmojis && (
        <EmojiInsertButton
          onSelect={insertText}
          nativeOnly={emojis === "native"}
        />
      )}
      {showPlaceholders && (
        <FlowPlaceholderExplorer
          onSelect={onPlaceholderSelect}
          hideBrackets={disablePlaceholderBrackets}
          field={field}
          onlyParameters={placeholders === "parameters"}
        />
      )}
    </div>
  );

  const withUpload = imageUpload && !readOnly;
  const sideBySide = withUpload || !!beside;
  const control = (
    <div
      className={cn(
        // Without a title the buttons sit beside the input.
        !title && actions && "flex items-center gap-1",
        sideBySide ? "flex-auto" : title && "mt-2"
      )}
    >
      {type === "textarea" ? (
        <Textarea
          value={value}
          onChange={(e) => update(e.target.value)}
          ref={textareaRef}
          placeholder={placeholder}
          readOnly={readOnly}
        />
      ) : type === "combobox" ? (
        <EntitySelect
          items={options?.map((o) => ({
            id: o.value,
            name: o.label,
            group: o.group,
          }))}
          value={value || null}
          onChange={(v) => update(v ?? "")}
          placeholder={placeholder ?? "Select"}
          searchPlaceholder="Search..."
          emptyText="Nothing found."
          clearable={clearable && !readOnly}
          wide
        />
      ) : type === "select" ? (
        <Select value={value} onValueChange={(v) => update(v)}>
          <SelectTrigger>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {options?.map((o) => (
              <SelectItem key={o.value} value={o.value}>
                {o.label}
              </SelectItem>
            ))}
            {clearable && (
              <EditOnly>
                <SelectSeparator />
                <Button
                  className="w-full px-2"
                  variant="ghost"
                  size="sm"
                  onClick={(e) => {
                    updateValue("");
                  }}
                >
                  Clear selection
                </Button>
              </EditOnly>
            )}
          </SelectContent>
        </Select>
      ) : placeholders ? (
        <PlaceholderInput
          value={value}
          onChange={(v) => update(v)}
          ref={inputRef}
          placeholder={placeholder}
          readOnly={readOnly}
        />
      ) : (
        <Input
          type="text"
          value={value}
          onChange={(e) => update(e.target.value)}
          ref={inputRef}
          placeholder={placeholder}
          readOnly={readOnly}
        />
      )}
      {!title && actions}
    </div>
  );

  return (
    <div className="flex-auto">
      {title && (
        <div className="flex items-center justify-between gap-2">
          <div className="font-medium text-foreground">{title}</div>
          {actions}
        </div>
      )}
      {sideBySide ? (
        <div className={cn("flex gap-2", title && "mt-2")}>
          {control}
          {withUpload && <ImageUploadButton onImageUploaded={updateValue} />}
          {beside}
        </div>
      ) : (
        control
      )}
      <FieldDescription>{description}</FieldDescription>
      {error && (
        <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
          <CircleAlertIcon className="h-5 w-5 flex-none" />
          <div>{error}</div>
        </div>
      )}
    </div>
  );
}

// Help text of a field, under its input.
function FieldDescription({ children }: { children?: ReactNode }) {
  if (!children) return null;
  return <div className="text-muted-foreground text-sm mt-2">{children}</div>;
}

function BaseCheckbox({
  field,
  title,
  description,
  errors,
  value,
  updateValue,
}: {
  field: string;
  title: string;
  description?: string;
  errors: Record<string, string>;
  value: boolean;
  updateValue: (value: boolean) => void;
}) {
  const error = errors[field];

  return (
    <div>
      <div className="font-medium text-foreground mb-2">{title}</div>
      <PreviewInert>
        <Switch checked={value} onCheckedChange={updateValue} />
      </PreviewInert>
      <FieldDescription>{description}</FieldDescription>
      {error && (
        <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
          <CircleAlertIcon className="h-5 w-5 flex-none" />
          <div>{error}</div>
        </div>
      )}
    </div>
  );
}

function BaseMultiSelect({
  field,
  title,
  description,
  errors,
  options,
  values,
  updateValues,
  searchable,
}: {
  field: string;
  title: string;
  description?: string;
  errors: Record<string, string>;
  options: { value: string; label: string }[];
  values: string[];
  updateValues: (value: string[]) => void;
  // Shows a search bar at the top of the list, for long lists of options.
  searchable?: boolean;
}) {
  const error = errors[field];

  function toggleValue(value: string) {
    if (values.includes(value)) {
      updateValues(values.filter((val) => val !== value));
    } else {
      updateValues([...values, value]);
    }
  }

  const trigger = (
    <Button variant="outline" className="w-full flex items-center">
      <div>{values.length} selected</div>
      <ChevronDownIcon className="h-4 w-4 ml-auto" />
    </Button>
  );

  return (
    <div>
      <div className="font-medium text-foreground mb-2">{title}</div>
      {searchable ? (
        <Popover modal>
          <PopoverTrigger asChild>{trigger}</PopoverTrigger>
          <PopoverContent className="w-64 p-0">
            <Command>
              <CommandInput placeholder="Search..." />
              <CommandList>
                <CommandEmpty>No results</CommandEmpty>
                <CommandGroup>
                  {options.map((o) => (
                    <CommandItem
                      key={o.value}
                      value={o.value}
                      keywords={[o.label]}
                      onSelect={() => toggleValue(o.value)}
                      // Keeps focus in the search bar to pick several options.
                      onMouseDown={(e) => e.preventDefault()}
                    >
                      <CheckIcon
                        className={cn(
                          "mr-2 h-4 w-4 flex-none",
                          values.includes(o.value) ? "opacity-100" : "opacity-0"
                        )}
                      />
                      {o.label}
                    </CommandItem>
                  ))}
                </CommandGroup>
              </CommandList>
            </Command>
          </PopoverContent>
        </Popover>
      ) : (
        <DropdownMenu>
          <DropdownMenuTrigger asChild>{trigger}</DropdownMenuTrigger>
          <DropdownMenuContent className="w-56 max-h-[320px] overflow-y-auto">
            {options.map((o) => (
              <DropdownMenuCheckboxItem
                key={o.value}
                checked={values.includes(o.value)}
                onCheckedChange={() => toggleValue(o.value)}
              >
                {o.label}
              </DropdownMenuCheckboxItem>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
      )}
      <FieldDescription>{description}</FieldDescription>
      {error && (
        <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
          <CircleAlertIcon className="h-5 w-5 flex-none" />
          <div>{error}</div>
        </div>
      )}
    </div>
  );
}

// A color setting, picked like the color of an embed and stored as a number,
// or a placeholder.
function BaseColorInput({
  field,
  title,
  description,
  errors,
  value,
  updateValue,
}: {
  field: string;
  title: string;
  description?: string;
  errors: Record<string, string>;
  value: string;
  updateValue: (value: string) => void;
}) {
  const parsed = parseColorValue(value);
  const color = parsed !== undefined && parsed <= 0xffffff ? parsed : undefined;
  // Values that aren't colors, like placeholders, are shown as text, so they
  // can be fixed instead of being lost. Once typed in, text stays text.
  const [textMode, setTextMode] = useState(false);

  if (textMode || (!!value && color === undefined)) {
    return (
      <div>
        <BaseInput
          type="text"
          field={field}
          title={title}
          description={description}
          value={value}
          updateValue={(v) => {
            setTextMode(true);
            updateValue(v);
          }}
          errors={errors}
          placeholder="#ff0000 or {{ placeholder }}"
          placeholders
        />
        <EditOnly>
          <Button
            variant="link"
            size="sm"
            className="px-0 h-auto mt-1"
            onClick={() => {
              setTextMode(false);
              if (color === undefined) updateValue("");
            }}
          >
            Use the color picker
          </Button>
        </EditOnly>
      </div>
    );
  }

  const error = errors[field];

  return (
    <div className="flex-auto">
      <div className="font-medium text-foreground">{title}</div>
      <PreviewInert className="mt-2">
        <ColorPicker
          value={color}
          onChange={(v) => updateValue(v === undefined ? "" : v.toString())}
        />
      </PreviewInert>
      <FieldDescription>{description}</FieldDescription>
      <EditOnly>
        <Button
          variant="link"
          size="sm"
          className="px-0 h-auto mt-1"
          onClick={() => setTextMode(true)}
        >
          Use a placeholder instead
        </Button>
      </EditOnly>
      {error && (
        <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
          <CircleAlertIcon className="h-5 w-5 flex-none" />
          <div>{error}</div>
        </div>
      )}
    </div>
  );
}

function BasePermissionInput({
  field,
  title,
  description,
  errors,
  value,
  updateValue,
  searchable,
}: {
  field: string;
  title: string;
  description?: string;
  errors: Record<string, string>;
  value: string;
  updateValue: (value: string) => void;
  searchable?: boolean;
}) {
  const availablePermissions = useMemo(
    () =>
      permissionBits.map((p) => ({
        value: p.bit.toString(),
        label: p.label,
      })),
    []
  );

  const enabledPermissions = useMemo(
    () => decodePermissionsBitset(value || "0").map((p) => p.bit.toString()),
    [value]
  );

  const setPermissions = useCallback(
    (v: string[]) => {
      const newPerms = encodePermissionsBitset(v.map((p) => parseInt(p)));

      updateValue(newPerms);
    },
    [updateValue]
  );

  return (
    <BaseMultiSelect
      field={field}
      title={title}
      description={description}
      values={enabledPermissions}
      options={availablePermissions}
      updateValues={setPermissions}
      errors={errors}
      searchable={searchable}
    />
  );
}

function BaseEmojiPicker({
  title,
  description,
  field,
  errors,
  emoji,
  onChange,
}: {
  title: string;
  description?: string;
  field: string;
  errors: Record<string, string>;
  emoji: EmojiData | undefined;
  onChange: (emoji: EmojiData | undefined) => void;
}) {
  const error = errors[field];

  return (
    <div className="flex-none">
      <div className="font-medium text-foreground mb-2">{title}</div>
      <div className="flex">
        <PreviewInert>
          <EmojiPicker onEmojiSelect={onChange}>
            <Button size="icon" variant="outline">
              {emoji?.id ? (
                <img
                  src={discordEmojiUrl(emoji.id)}
                  alt=""
                  className="h-6 w-6"
                />
              ) : emoji ? (
                <Twemoji
                  options={{
                    className: "h-6 w-6",
                  }}
                >
                  {emoji.name}
                </Twemoji>
              ) : (
                <SmileIcon className="h-6 w-6 text-foreground/80" />
              )}
            </Button>
          </EmojiPicker>
        </PreviewInert>
        {emoji && (
          <EditOnly>
            <div
              className="flex items-center cursor-pointer pr-1 text-muted-foreground hover:text-foreground"
              onClick={() => onChange(undefined)}
            >
              <XIcon className="h-5 w-5" />
            </div>
          </EditOnly>
        )}
      </div>
      <FieldDescription>{description}</FieldDescription>
      {error && (
        <div className="text-red-600 dark:text-red-400 text-sm flex items-center space-x-1 pt-2">
          <CircleAlertIcon className="h-5 w-5 flex-none" />
          <div>{error}</div>
        </div>
      )}
    </div>
  );
}
