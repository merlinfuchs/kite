import { track } from "@/lib/analytics";
import { useFlowAIChatMutation } from "@/lib/api/mutations";
import { diffFlow, FlowChanges, runFlowAIPrompt } from "@/lib/flow/ai";
import { useFlowContext } from "@/lib/flow/context";
import { NodeType } from "@/lib/flow/dataSchema";
import { FlowSnapshot } from "@/lib/flow/history";
import { getNodeTitle } from "@/lib/flow/nodes";
import {
  useBillingPlans,
  useBundleInstalls,
  useFlowAIUsage,
} from "@/lib/hooks/api";
import { useAppId } from "@/lib/hooks/params";
import {
  BillingPlan,
  FlowAIChatMessage,
  FlowAIField,
  FlowAILink,
  FlowAIUsage,
} from "@/lib/types/wire.gen";
import { cn, formatMonthlyResetDate } from "@/lib/utils";
import { useReactFlow, useStoreApi } from "@xyflow/react";
import {
  ArrowRightIcon,
  CheckIcon,
  CrownIcon,
  GlobeIcon,
  LoaderCircleIcon,
  MinusIcon,
  PencilIcon,
  PlusIcon,
  SendHorizontalIcon,
  SparklesIcon,
  SquarePenIcon,
  TriangleAlertIcon,
  Undo2Icon,
  XIcon,
} from "lucide-react";
import {
  memo,
  RefObject,
  useCallback,
  useEffect,
  useRef,
  useState,
} from "react";
import Link from "next/link";
import { Button } from "../ui/button";
import { Textarea } from "../ui/textarea";
import FlowAIFieldsCard from "./FlowAIFieldsCard";
import FlowAIMarkdown from "./FlowAIMarkdown";
import { PlansLink, UpgradeButton } from "../app/PlanLimit";
import { useTemplate } from "@/lib/hooks/templates";
import TemplateDialog from "../app/TemplateDialog";
import { TemplateListEntry } from "../app/TemplateListEntry";
import { FlowEditorApi } from "./FlowEditor";

interface ChatEntry extends FlowAIChatMessage {
  // A request the user can send to make the change the answer suggests.
  buildPrompt?: string;
  // A template the answer suggests adding instead of building.
  templateId?: string;
  // What the AI asks the user to fill in.
  fields?: FlowAIField[];
  // The pages the AI read for the prompt, or couldn't.
  links?: FlowAILink[];
  // Problems left with the AI's changes.
  issues?: string[];
  repaired?: boolean;
  // The prompt failed, and content is the error.
  failed?: boolean;
  change?: AIChange;
}

// What an answer changed in the flow, without a status while it's pending.
interface AIChange extends FlowChanges {
  status?: "kept" | "undone";
}

// How the user kept or undid the changes. "editor" is its undo button or
// shortcut, "edit" any other change to the flow.
type ResolveReason =
  | "button"
  | "prompt"
  | "new_chat"
  | "save"
  | "edit"
  | "editor";

export default memo(function FlowAIChat({
  editorRef,
  saveCount,
  onClose,
}: {
  editorRef: RefObject<FlowEditorApi | null>;
  // Goes up when the flow is saved, which keeps the pending changes.
  saveCount?: number;
  onClose: () => void;
}) {
  const context = useFlowContext((c) => c.type);
  const setAIChangedNodeIds = useFlowContext((c) => c.setAIChangedNodeIds);
  const { getNodes, getEdges } = useReactFlow<NodeType>();
  const store = useStoreApi<NodeType>();
  const appId = useAppId();
  const { mutateAsync: sendChat } = useFlowAIChatMutation(appId);
  const usage = useFlowAIUsage();

  const [entries, setEntries] = useState<ChatEntry[]>([]);
  const [input, setInput] = useState("");
  const [busy, setBusy] = useState(false);

  // Stops a running prompt when the editor is closed.
  // Created in the effect, as React may unmount and mount it again.
  const abort = useRef<AbortController>(undefined);
  useEffect(() => {
    const controller = new AbortController();
    abort.current = controller;
    return () => controller.abort();
  }, []);

  // "Build this" puts the suggested request into the input, so the user can
  // fill in what only they know before it uses a prompt.
  const inputRef = useRef<HTMLTextAreaElement>(null);
  // templateId is the suggested template the user builds it instead of.
  const fillInput = useCallback((prompt: string, templateId?: string) => {
    setInput(prompt);
    inputRef.current?.focus();
    track(
      "flow_ai_build_clicked",
      templateId ? { template: templateId } : undefined
    );
  }, []);

  // The changes of the last answer stay pending, and their blocks
  // highlighted, until the user keeps or undoes them. Anything else that
  // changes the flow keeps them, so undoing can't lose the user's own edits.
  // The editor may show the changes a moment after they're applied, so edits
  // only count once it has.
  const pending = useRef<{
    change: AIChange;
    before: FlowSnapshot;
    after: FlowSnapshot;
    shown: boolean;
  } | null>(null);

  const resolve = useCallback(
    (status: "kept" | "undone", reason: ResolveReason) => {
      const p = pending.current;
      if (!p) return;
      const { change } = p;
      pending.current = null;
      setEntries((e) =>
        e.map((entry) =>
          entry.change === change
            ? { ...entry, change: { ...change, status } }
            : entry
        )
      );
      setAIChangedNodeIds([]);
      track(
        status === "kept" ? "flow_ai_changes_kept" : "flow_ai_changes_undone",
        {
          context,
          reason,
          added_blocks: change.added.length,
          changed_blocks: change.changed.length,
          removed_blocks: change.removed.length,
        }
      );
      return p;
    },
    [context, setAIChangedNodeIds]
  );

  const keep = useCallback(() => resolve("kept", "button"), [resolve]);
  // Blocks keep where the user moved them since, the others go back to where
  // they were before the changes, as the changes can lay out the whole flow.
  const undo = useCallback(() => {
    const p = resolve("undone", "button");
    if (!p) return;
    const current = new Map(getNodes().map((n) => [n.id, n]));
    const after = new Map(p.after.nodes.map((n) => [n.id, n.position]));
    const nodes = p.before.nodes.map((n) => {
      const c = current.get(n.id);
      if (!c) return n;
      const placed = after.get(n.id);
      const moved =
        !placed || placed.x !== c.position.x || placed.y !== c.position.y;
      return {
        ...n,
        position: moved ? c.position : n.position,
        selected: c.selected,
      };
    });
    editorRef.current?.replaceFlow(nodes, p.before.edges);
  }, [resolve, getNodes, editorRef]);

  // Undoing in the editor undoes the changes, any other edit keeps them.
  const checkPending = useCallback(
    (flow: FlowSnapshot) => {
      const p = pending.current;
      if (!p) return;
      if (!diffFlow(p.after, flow)) {
        p.shown = true;
      } else if (p.shown) {
        if (diffFlow(p.before, flow)) {
          resolve("kept", "edit");
        } else {
          resolve("undone", "editor");
        }
      }
    },
    [resolve]
  );
  useEffect(
    () =>
      store.subscribe((state, prev) => {
        if (state.nodes !== prev.nodes || state.edges !== prev.edges) {
          checkPending(state);
        }
      }),
    [store, checkPending]
  );

  const lastSaveCount = useRef(saveCount);
  useEffect(() => {
    if (saveCount === lastSaveCount.current) return;
    lastSaveCount.current = saveCount;
    resolve("kept", "save");
  }, [saveCount, resolve]);

  const showBlocks = useCallback(
    (ids: string[]) => editorRef.current?.showNodes(ids),
    [editorRef]
  );

  const bottomRef = useRef<HTMLDivElement>(null);
  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [entries, busy]);

  const send = useCallback(
    async (content: string) => {
      const messages: FlowAIChatMessage[] = [
        ...entries
          // A failed prompt isn't sent again, so a refused one doesn't get
          // the prompts after it refused too.
          .filter((e, i) => !e.failed && !entries[i + 1]?.failed)
          .map(({ role, content }) => ({ role, content })),
        { role: "user", content },
      ];
      resolve("kept", "prompt");
      setEntries((e) => [...e, { role: "user", content }]);
      setBusy(true);
      track("flow_ai_prompt_sent", {
        context,
        turn: messages.filter((m) => m.role === "user").length,
      });
      setAIChangedNodeIds([]);

      // The rounds of the prompt are undone together.
      const mergeKey = `ai:${Date.now()}`;
      let before: FlowSnapshot | undefined;
      let applied: FlowSnapshot | undefined;
      // The flow before the last round, until the editor shows the round.
      let unshown: FlowSnapshot | undefined;
      // The user changed the flow between rounds, so their changes are mixed
      // with the AI's.
      let edited = false;
      try {
        const res = await runFlowAIPrompt({
          context,
          messages,
          getFlow: () => ({ nodes: getNodes(), edges: getEdges() }),
          applyFlow: ({ nodes, edges }, changedNodeIds) => {
            const { nodes: currentNodes, edges: currentEdges } =
              store.getState();
            const current = { nodes: currentNodes, edges: currentEdges };
            before ??= current;
            if (
              applied &&
              !isSameFlow(current, unshown!) &&
              diffFlow(applied, current)
            ) {
              edited = true;
            }
            unshown = current;
            applied = { nodes, edges };
            editorRef.current?.replaceFlow(nodes, edges, mergeKey);
            setAIChangedNodeIds(changedNodeIds);
          },
          send: (req, signal) => sendChat({ req, signal }),
          format: usage?.format === "code" ? "code" : "edits",
          signal: abort.current?.signal,
        });
        track("flow_ai_prompt_answered", {
          context,
          changed_blocks: res.changedNodeIds.length,
          repairs: res.repairs,
          issues: res.issues.length,
          asked_fields: res.fields?.length ?? 0,
          suggested_build: !!res.buildPrompt && !res.templateId,
          suggested_template: !!res.templateId,
          read_links: res.links.filter((l) => !l.error).length,
          failed_links: res.links.filter((l) => l.error).length,
        });
        if (res.templateId) {
          track("flow_ai_template_suggested", {
            context,
            template: res.templateId,
          });
        }
        const change = before && applied && diffFlow(before, applied);
        for (const node of change ? change.added : []) {
          track("block_added", { type: node.type!, source: "ai" });
        }
        if (res.changedNodeIds.length > 0) {
          // Once the new blocks have been measured.
          setTimeout(() => showBlocks(res.changedNodeIds), 50);
        }
        setEntries((e) => [
          ...e,
          {
            role: "assistant",
            content: res.message,
            buildPrompt: res.buildPrompt,
            templateId: res.templateId,
            fields: res.fields,
            links: res.links,
            issues: res.issues,
            repaired: res.repairs > 0 && res.issues.length === 0,
            change,
          },
        ]);
        if (change) {
          const state = store.getState();
          pending.current = {
            change,
            before: before!,
            after: applied!,
            shown: !isSameFlow(state, unshown!),
          };
          if (edited) {
            resolve("kept", "edit");
          } else {
            // The user may have undone the changes while the AI was working.
            checkPending(state);
          }
        } else {
          setAIChangedNodeIds([]);
        }
      } catch (err) {
        // Not when the prompt was stopped by closing the editor.
        if (!abort.current?.signal.aborted) {
          track("flow_ai_prompt_failed", { context });
        }
        setEntries((e) => [
          ...e,
          { role: "assistant", content: (err as Error).message, failed: true },
        ]);
      } finally {
        setBusy(false);
      }
    },
    [
      entries,
      context,
      getNodes,
      getEdges,
      showBlocks,
      editorRef,
      sendChat,
      setAIChangedNodeIds,
      resolve,
      checkPending,
      store,
      usage?.format,
    ]
  );

  const submit = useCallback(() => {
    const content = input.trim();
    if (!content || busy) return;
    setInput("");
    send(content);
  }, [input, busy, send]);

  const limit = usage?.prompts_limit;
  const left = usage ? Math.max(limit! - usage.prompts_used, 0) : undefined;
  const messagesLeft = usage
    ? Math.max(usage.answers_limit - usage.answers_used, 0)
    : undefined;
  const exhausted = !!limit && (left === 0 || messagesLeft === 0);
  // Only shown when they run low, as most chats run out of prompts first.
  const showMessagesLeft = messagesLeft! <= 3;
  const runningLow = left! <= 3 || showMessagesLeft;
  const unavailable = limit === 0 || exhausted;

  // The cheapest plan with more prompts, pointed to when they run low.
  const plans = useBillingPlans();
  const morePlan = limit
    ? plans
        ?.filter(
          (p): p is BillingPlan =>
            !!p && !p.hidden && p.feature_max_ai_prompts_per_month > limit
        )
        .sort((a, b) => a.price - b.price)[0]
    : undefined;

  return (
    <div className="flex-none w-full md:w-96 h-full flex flex-col bg-background md:bg-muted/30 md:border-l">
      {/* Everything is on the left, where it doesn't cover the close button of
          dialogs the editor is shown in. */}
      <div className="flex-none flex items-center gap-2 px-4 h-12">
        <div className="flex items-center gap-2 font-medium">
          <SparklesIcon className="size-4" />
          Flow AI
        </div>
        <div className="flex items-center">
          <Button
            variant="ghost"
            size="icon"
            className="size-8"
            title="New chat"
            disabled={busy || entries.length === 0}
            onClick={() => {
              resolve("kept", "new_chat");
              setEntries([]);
            }}
          >
            <SquarePenIcon className="size-4" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            className="size-8"
            title="Close"
            onClick={onClose}
          >
            <XIcon className="size-4" />
          </Button>
        </div>
      </div>

      <div className="flex-auto overflow-y-auto px-4 py-2 space-y-3 text-sm">
        {entries.length === 0 && (
          <div className="text-muted-foreground space-y-2">
            <p>
              Describe what the flow should do, like &quot;Ban the user from the
              argument and log why&quot;. Select blocks to ask about them.
            </p>
            <p>
              Paste links to an API&apos;s docs, your rules or any other page,
              and the AI reads them to build from what they say.
            </p>
            <p>
              Changes show up in the flow right away, for you to keep or undo.
              Nothing is saved until you save.
            </p>
            <p>
              Each message that changes the flow uses one prompt. When the AI
              only answers, like when it asks you a question back, your message
              doesn&apos;t use one. The AI fixing its own changes is free too.
              {usage &&
                ` You can send ${usage.answers_limit} messages a month in total.`}{" "}
              Start a new chat for unrelated changes.
            </p>
          </div>
        )}
        {entries.map((entry, i) => (
          <ChatBubble
            key={i}
            entry={entry}
            canBuild={!unavailable}
            onBuild={fillInput}
            onKeep={keep}
            onUndo={undo}
            onShowBlocks={showBlocks}
          />
        ))}
        {!busy && !!entries.at(-1)?.fields?.length && (
          <FlowAIFieldsCard
            key={entries.length}
            fields={entries.at(-1)!.fields!}
            disabled={unavailable}
            onSend={send}
          />
        )}
        {busy && (
          <div className="flex items-center gap-2 text-muted-foreground">
            <LoaderCircleIcon className="size-4 animate-spin" />
            Working on it...
          </div>
        )}
        <div ref={bottomRef} />
      </div>

      <div className="flex-none p-4 space-y-2">
        {exhausted ? (
          <LimitNotice usage={usage!} morePlan={morePlan} />
        ) : (
          <div className="relative">
            <Textarea
              ref={inputRef}
              value={input}
              onChange={(e) => setInput(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter" && !e.shiftKey) {
                  e.preventDefault();
                  submit();
                }
              }}
              placeholder={
                limit === 0
                  ? "Your plan doesn't include Flow AI."
                  : "Ask a question or for a change..."
              }
              maxLength={4000}
              minRows={2}
              maxRows={8}
              disabled={unavailable}
              className="pr-12 resize-none"
            />
            <Button
              size="icon"
              className="absolute bottom-2 right-2 size-8"
              title="Send"
              disabled={busy || unavailable || !input.trim()}
              onClick={submit}
            >
              <SendHorizontalIcon className="size-4" />
            </Button>
          </div>
        )}
        {!!limit && (
          <div
            className={cn(
              "text-xs text-muted-foreground",
              runningLow && "text-amber-600 dark:text-amber-500"
            )}
          >
            {left} of {limit} prompts
            {showMessagesLeft &&
              ` and ${messagesLeft} of ${usage!.answers_limit} messages`}{" "}
            left this month
            {runningLow && !exhausted && morePlan && (
              <>
                {" · "}
                <PlansLink
                  from="flow_ai_counter"
                  newTab
                  className="inline-flex items-center gap-0.5 text-primary hover:underline"
                >
                  {morePlan.feature_max_ai_prompts_per_month} with Kite{" "}
                  {morePlan.title}
                  <ArrowRightIcon className="size-3" />
                </PlansLink>
              </>
            )}
          </div>
        )}
      </div>
    </div>
  );
});

// Memoized, as the chat re-renders on every keystroke in the input.
const ChatBubble = memo(function ChatBubble({
  entry,
  canBuild,
  onBuild,
  onKeep,
  onUndo,
  onShowBlocks,
}: {
  entry: ChatEntry;
  canBuild: boolean;
  onBuild: (prompt: string, templateId?: string) => void;
  onKeep: () => void;
  onUndo: () => void;
  onShowBlocks: (ids: string[]) => void;
}) {
  if (entry.role === "user") {
    return (
      <div className="ml-8 rounded-lg bg-primary/15 px-3 py-2 whitespace-pre-wrap">
        {entry.content}
      </div>
    );
  }

  return (
    <div className={cn("mr-8 space-y-2", entry.failed && "text-destructive")}>
      {!!entry.links?.length && <LinkList links={entry.links} />}
      {entry.failed ? (
        <p className="whitespace-pre-wrap">{entry.content}</p>
      ) : (
        entry.content && <FlowAIMarkdown text={entry.content} />
      )}
      {entry.templateId && <TemplateSuggestion templateId={entry.templateId} />}
      {entry.buildPrompt && (
        <Button
          size="sm"
          variant="outline"
          className="gap-2"
          title={entry.buildPrompt}
          disabled={!canBuild}
          onClick={() => onBuild(entry.buildPrompt!, entry.templateId)}
        >
          <SparklesIcon className="size-4" />
          {entry.templateId ? "Build it here instead" : "Build this"}
        </Button>
      )}
      {entry.change && (
        <ChangeCard
          change={entry.change}
          onKeep={onKeep}
          onUndo={onUndo}
          onShowBlocks={onShowBlocks}
        />
      )}
      {entry.repaired && (
        <p className="text-xs text-muted-foreground">
          Fixed problems with its changes.
        </p>
      )}
      {!!entry.issues?.length && (
        <div className="text-xs text-muted-foreground">
          <p>Some problems are left:</p>
          <ul className="list-disc pl-4">
            {entry.issues.map((issue, i) => (
              <li key={i}>{issue}</li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
});

// The pages the AI read for a prompt, and why others couldn't be.
function LinkList({ links }: { links: FlowAILink[] }) {
  return (
    <div className="space-y-1 text-xs">
      {links.map((link) => (
        <div key={link.url} className="flex items-start gap-1.5">
          {link.error ? (
            <TriangleAlertIcon className="size-3.5 mt-px flex-none text-amber-600 dark:text-amber-500" />
          ) : (
            <GlobeIcon className="size-3.5 mt-px flex-none text-muted-foreground" />
          )}
          <div className="min-w-0">
            {/^https?:\/\//i.test(link.url) ? (
              <a
                href={link.url}
                target="_blank"
                rel="noreferrer noopener"
                className="block truncate text-muted-foreground hover:text-foreground hover:underline"
                title={link.url}
              >
                {link.title || link.url}
              </a>
            ) : (
              <span className="block truncate text-muted-foreground">
                {link.title || link.url}
              </span>
            )}
            {link.error && (
              <div className="text-muted-foreground">{link.error}</div>
            )}
          </div>
        </div>
      ))}
    </div>
  );
}

function isSameFlow(a: FlowSnapshot, b: FlowSnapshot) {
  return a.nodes === b.nodes && a.edges === b.edges;
}

const maxChangeRows = 8;

const changeKinds = {
  added: { Icon: PlusIcon, className: "text-green-600 dark:text-green-500" },
  changed: {
    Icon: PencilIcon,
    className: "text-amber-600 dark:text-amber-500",
  },
  removed: { Icon: MinusIcon, className: "text-destructive" },
};

function ChangeCard({
  change,
  onKeep,
  onUndo,
  onShowBlocks,
}: {
  change: AIChange;
  onKeep: () => void;
  onUndo: () => void;
  onShowBlocks: (ids: string[]) => void;
}) {
  const [expanded, setExpanded] = useState(false);

  // Added blocks are the easiest to spot in the flow, so they come last.
  const kinds = (["changed", "removed", "added"] as const).filter(
    (kind) => change[kind].length > 0
  );
  const rows = kinds.flatMap((kind) =>
    change[kind].map((node) => ({ node, kind }))
  );
  const shown = expanded ? rows : rows.slice(0, maxChangeRows);
  // Blocks of an undone change aren't in the flow anymore.
  const canShow = change.status !== "undone";

  return (
    <div className="rounded-lg border bg-background text-xs">
      {rows.length > 1 && (
        <div className="border-b px-3.5 py-2 font-medium">
          {kinds.map((kind) => `${change[kind].length} ${kind}`).join(" · ")}
        </div>
      )}
      <div className="p-2 space-y-0.5">
        {shown.map(({ node, kind }) => {
          const { Icon, className } = changeKinds[kind];
          return (
            <button
              key={node.id}
              type="button"
              className="flex w-full items-center gap-2 rounded px-1.5 py-1 text-left enabled:hover:bg-muted"
              title={kind === "removed" ? "Removed" : `Show ${kind} block`}
              disabled={kind === "removed" || !canShow}
              onClick={() => onShowBlocks([node.id])}
            >
              <Icon className={cn("size-3.5 flex-none", className)} />
              <span
                className={cn(
                  "truncate",
                  kind === "removed" && "line-through text-muted-foreground"
                )}
              >
                {getNodeTitle(node)}
              </span>
            </button>
          );
        })}
        {shown.length < rows.length && (
          <button
            type="button"
            className="w-full rounded px-1.5 py-1 text-left text-muted-foreground hover:bg-muted"
            onClick={() => setExpanded(true)}
          >
            Show {rows.length - shown.length} more
          </button>
        )}
        {rows.length === 0 && (
          <p className="px-1.5 py-1 text-muted-foreground">
            Changed how blocks are connected
          </p>
        )}
      </div>
      <div className="flex items-center gap-2 border-t px-2 py-1.5">
        {!change.status ? (
          <>
            <Button size="sm" className="h-7 gap-1.5" onClick={onKeep}>
              <CheckIcon className="size-3.5" />
              Keep
            </Button>
            <Button
              size="sm"
              variant="outline"
              className="h-7 gap-1.5"
              onClick={onUndo}
            >
              <Undo2Icon className="size-3.5" />
              Undo
            </Button>
          </>
        ) : (
          <span className="flex items-center gap-1.5 px-1.5 py-1 text-muted-foreground">
            {change.status === "kept" ? (
              <CheckIcon className="size-3.5" />
            ) : (
              <Undo2Icon className="size-3.5" />
            )}
            {change.status === "kept" ? "Kept" : "Undone"}
          </span>
        )}
      </div>
    </div>
  );
}

// Shown instead of the input when the month's prompts or answers are used up.
function LimitNotice({
  usage,
  morePlan,
}: {
  usage: FlowAIUsage;
  morePlan?: BillingPlan;
}) {
  useEffect(() => {
    track("flow_ai_limit_reached", { prompts_limit: usage.prompts_limit });
  }, [usage.prompts_limit]);

  const reset = formatMonthlyResetDate();

  return (
    <div className="rounded-lg border bg-background p-3 space-y-3 text-sm">
      <p>
        {usage.prompts_used >= usage.prompts_limit
          ? `You've used all ${usage.prompts_limit} AI prompts for this month.`
          : `You've used all ${usage.answers_limit} AI messages for this month, including ones that didn't change the flow.`}{" "}
        They reset on {reset}.
      </p>
      {morePlan && (
        <UpgradeButton plan={morePlan} from="flow_ai_limit" size="sm" newTab>
          <CrownIcon className="mr-2 size-4" />
          Get {morePlan.feature_max_ai_prompts_per_month} prompts with Kite{" "}
          {morePlan.title}
        </UpgradeButton>
      )}
    </div>
  );
}

// TemplateSuggestion is a template the AI suggests, which opens its page in a
// dialog to add it from there.
function TemplateSuggestion({ templateId }: { templateId: string }) {
  const template = useTemplate(templateId);
  const added = useBundleInstalls()?.some((i) => i?.bundle_id === templateId);
  const [open, setOpen] = useState(false);
  if (template === null) {
    return (
      <p className="text-xs text-muted-foreground">
        The template isn&apos;t available anymore.
      </p>
    );
  }
  if (!template) return null;

  return (
    <>
      <TemplateListEntry
        template={template}
        added={added}
        onClick={() => {
          setOpen(true);
          track("flow_ai_template_opened", { template: templateId });
        }}
      />
      <TemplateDialog
        template={template}
        from="flow_ai"
        open={open}
        onOpenChange={setOpen}
      />
    </>
  );
}
