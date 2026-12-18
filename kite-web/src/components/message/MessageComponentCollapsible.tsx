import { CollapsibleItemNode, NodeId, slotLimit } from "@/lib/message/document";
import {
  useChildIds,
  useDocumentStoreApi,
  useNode,
  useNodeActions,
} from "@/lib/message/state";
import { nodeField, nodeScope, slotScope } from "@/lib/message/validationStore";
import { Button } from "../ui/button";
import { Card } from "../ui/card";
import MessageCollapsibleSection from "./MessageCollapsibleSection";
import MessageComponentAddDropdown from "./MessageComponentAddDropdown";
import MessageComponentEntry from "./MessageComponentEntry";
import MessageInput from "./MessageInput";
import MessageNodeActions from "./MessageNodeActions";

export default function MessageComponentCollapsible({
  id,
  disableFlowEditor,
}: {
  id: NodeId;
  disableFlowEditor?: boolean;
}) {
  const itemIds = useChildIds(id, "items");
  const actions = useNodeActions(id);
  const { index } = actions;
  const { insert } = useDocumentStoreApi().getState();

  return (
    <Card className="px-4 py-3">
      <MessageCollapsibleSection
        title={`Collapsible ${index + 1}`}
        size="lg"
        validation={nodeScope(id)}
        className="space-y-3"
        actions={<MessageNodeActions actions={actions} size="lg" />}
      >
        {itemIds.map((itemId) => (
          <MessageComponentCollapsibleItem
            key={itemId}
            id={itemId}
            disableFlowEditor={disableFlowEditor}
          />
        ))}
        <Button
          size="sm"
          onClick={() =>
            insert(id, "items", "end", { type: "collapsibleItem", label: "" })
          }
          disabled={itemIds.length >= slotLimit("collapsible", "items")}
        >
          Add item
        </Button>
      </MessageCollapsibleSection>
    </Card>
  );
}

function MessageComponentCollapsibleItem({
  id,
  disableFlowEditor,
}: {
  id: NodeId;
  disableFlowEditor?: boolean;
}) {
  const data = useNode<CollapsibleItemNode>(id);
  const childIds = useChildIds(id, "components");
  const actions = useNodeActions(id);
  const { update } = useDocumentStoreApi().getState();

  if (!data) return null;

  return (
    <Card className="p-3">
      <MessageCollapsibleSection
        title={`Item ${actions.index + 1}`}
        size="md"
        validation={nodeScope(id)}
        className="space-y-3"
        actions={<MessageNodeActions actions={actions} />}
      >
        <div className="flex space-x-3">
          <MessageInput
            type="text"
            label="Label"
            maxLength={100}
            value={data.label}
            onChange={(label) => update<CollapsibleItemNode>(id, { label })}
            validation={nodeField<CollapsibleItemNode>(id, "label")}
            placeholders
            emojis="native"
          />
          <div className="flex-none">
            <MessageInput
              type="toggle"
              label="Expanded"
              value={data.expanded ?? false}
              onChange={(v) =>
                update<CollapsibleItemNode>(id, { expanded: v || undefined })
              }
              validation={nodeField<CollapsibleItemNode>(id, "expanded")}
            />
          </div>
        </div>
        <MessageInput
          type="text"
          label="Description"
          maxLength={100}
          value={data.description ?? ""}
          onChange={(v) =>
            update<CollapsibleItemNode>(id, { description: v || undefined })
          }
          validation={nodeField<CollapsibleItemNode>(id, "description")}
          placeholders
          emojis="native"
        />
        <MessageCollapsibleSection
          title="Components"
          size="md"
          validation={slotScope(id, "components")}
          className="space-y-3"
        >
          {childIds.map((childId) => (
            <MessageComponentEntry
              key={childId}
              id={childId}
              disableFlowEditor={disableFlowEditor}
            />
          ))}
          <MessageComponentAddDropdown
            parentId={id}
            context="collapsible"
            size="sm"
            disabled={
              childIds.length >= slotLimit("collapsibleItem", "components")
            }
          />
        </MessageCollapsibleSection>
      </MessageCollapsibleSection>
    </Card>
  );
}
