import { ChevronDownIcon } from "lucide-react";
import { MessageNode, NewNode, NodeId } from "@/lib/message/document";
import { selectMenuTypes } from "@/lib/message/selectMenu";
import {
  useDocument,
  useDocumentStoreApi,
  useNoInteractive,
} from "@/lib/message/state";
import { Button } from "../ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "../ui/dropdown-menu";

const componentTypes: {
  label: string;
  node: NewNode;
  /** Where it can be added, anywhere when not set. */
  contexts?: AddContext[];
  interactive?: boolean;
  needsAttachment?: boolean;
  /** A component to put inside the new one, like the select menu of its row. */
  child?: NewNode;
}[] = [
  { label: "Button row", node: { type: "actionRow" }, interactive: true },
  ...selectMenuTypes.map((t) => ({
    label: t.label,
    node: { type: "actionRow" } as NewNode,
    interactive: true,
    child: {
      type: "selectMenu",
      select_type: t.type === 3 ? undefined : t.type,
    } as NewNode,
  })),
  { label: "Section", node: { type: "section" } },
  { label: "Text display", node: { type: "textDisplay", content: "" } },
  { label: "Media gallery", node: { type: "mediaGallery" } },
  {
    label: "File",
    node: { type: "file", file: { url: "" } },
    needsAttachment: true,
  },
  {
    label: "Separator",
    node: { type: "separator", divider: true, spacing: 1 },
  },
  {
    label: "Collapsible",
    node: { type: "collapsible" },
    contexts: ["root", "container"],
  },
  { label: "Container", node: { type: "container" }, contexts: ["root"] },
];

type AddContext = "root" | "container" | "collapsible";

export default function MessageComponentAddDropdown({
  parentId,
  context,
  disabled,
  size,
}: {
  parentId: NodeId;
  context: AddContext;
  disabled?: boolean;
  size?: "sm";
}) {
  const { insert } = useDocumentStoreApi().getState();
  const noInteractive = useNoInteractive();
  // A file component can only show a file attached to the message.
  const hasAttachments = useDocument(
    (state) => (state.nodes[state.rootId] as MessageNode).attachments.length > 0
  );

  const add = (node: NewNode, child?: NewNode) => {
    const id = insert(parentId, "components", "end", node);
    if (child) insert(id, "components", "end", child);
  };

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild disabled={disabled}>
        <Button size={size} className="space-x-2">
          <div>Add component</div>
          <ChevronDownIcon className="h-4 w-4" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start">
        {componentTypes
          .filter(
            (c) =>
              (!c.contexts || c.contexts.includes(context)) &&
              (!c.interactive || !noInteractive) &&
              (!c.needsAttachment || hasAttachments)
          )
          .map((c) => (
            <DropdownMenuItem
              key={c.label}
              onClick={() => add(c.node, c.child)}
            >
              {c.label}
            </DropdownMenuItem>
          ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
