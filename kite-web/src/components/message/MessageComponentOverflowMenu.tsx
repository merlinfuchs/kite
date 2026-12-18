import { MenuGroupNode, MenuItemNode, NodeId } from "@/lib/message/document";
import {
  useChildIds,
  useDocumentStoreApi,
  useMenuItemsLeft,
  useNode,
  useNodeActions,
} from "@/lib/message/state";
import { MenuItemStyle } from "@/lib/message/schema";
import { nodeField, nodeScope } from "@/lib/message/validationStore";
import { Button } from "../ui/button";
import { Card } from "../ui/card";
import MessageCollapsibleSection from "./MessageCollapsibleSection";
import { buttonColors } from "./MessageComponentButton";
import MessageComponentFlow from "./MessageComponentFlow";
import MessageEmojiPicker from "./MessageEmojiPicker";
import MessageInput from "./MessageInput";
import MessageNodeActions from "./MessageNodeActions";

const menuItemColors: Record<MenuItemStyle, string> = {
  1: buttonColors[2],
  2: buttonColors[4],
  3: buttonColors[5],
};

export default function MessageComponentOverflowMenu({
  id,
  title,
  disableFlowEditor,
}: {
  id: NodeId;
  title?: string;
  disableFlowEditor?: boolean;
}) {
  const groupIds = useChildIds(id, "groups");
  const actions = useNodeActions(id);
  const itemsLeft = useMenuItemsLeft(id);
  const { insert } = useDocumentStoreApi().getState();

  return (
    <Card className="p-3">
      <MessageCollapsibleSection
        title={title ?? `Overflow menu ${actions.index + 1}`}
        size="md"
        validation={nodeScope(id)}
        className="space-y-3"
        animate={false}
        defaultOpen={false}
        actions={<MessageNodeActions actions={actions} />}
      >
        {groupIds.map((groupId) => (
          <MessageComponentMenuGroup
            key={groupId}
            id={groupId}
            itemsLeft={itemsLeft}
            disableFlowEditor={disableFlowEditor}
          />
        ))}
        <Button
          size="sm"
          onClick={() => insert(id, "groups", "end", { type: "menuGroup" })}
          disabled={itemsLeft < 1}
        >
          Add group
        </Button>
      </MessageCollapsibleSection>
    </Card>
  );
}

function MessageComponentMenuGroup({
  id,
  itemsLeft,
  disableFlowEditor,
}: {
  id: NodeId;
  itemsLeft: number;
  disableFlowEditor?: boolean;
}) {
  const data = useNode<MenuGroupNode>(id);
  const childIds = useChildIds(id, "components");
  const actions = useNodeActions(id);
  const { insert, update } = useDocumentStoreApi().getState();

  if (!data) return null;

  return (
    <Card className="p-3">
      <MessageCollapsibleSection
        title={`Group ${actions.index + 1}`}
        size="md"
        validation={nodeScope(id)}
        className="space-y-3"
        actions={<MessageNodeActions actions={actions} />}
      >
        <MessageInput
          type="text"
          label="Label"
          description="Shown above the items of the group."
          maxLength={80}
          value={data.label ?? ""}
          onChange={(label) =>
            update<MenuGroupNode>(id, { label: label || undefined })
          }
          validation={nodeField<MenuGroupNode>(id, "label")}
          placeholders
        />
        {childIds.map((childId) => (
          <MessageComponentMenuItem
            key={childId}
            id={childId}
            disableFlowEditor={disableFlowEditor}
          />
        ))}
        <Button
          size="sm"
          onClick={() =>
            insert(id, "components", "end", {
              type: "menuItem",
              style: 1,
              label: "",
            })
          }
          disabled={itemsLeft < 1}
        >
          Add item
        </Button>
      </MessageCollapsibleSection>
    </Card>
  );
}

function MessageComponentMenuItem({
  id,
  disableFlowEditor,
}: {
  id: NodeId;
  disableFlowEditor?: boolean;
}) {
  const item = useNode<MenuItemNode>(id);
  const actions = useNodeActions(id);
  const { update } = useDocumentStoreApi().getState();

  if (!item) return null;

  return (
    <Card
      className="p-3 border-l-[3px] rounded-l-[5px]"
      style={{ borderLeftColor: menuItemColors[item.style] }}
    >
      <MessageCollapsibleSection
        title={`Item ${actions.index + 1}`}
        size="md"
        validation={nodeScope(id)}
        className="space-y-3"
        animate={false}
        defaultOpen={false}
        actions={<MessageNodeActions actions={actions} />}
      >
        <div className="flex space-x-3">
          <div className="w-full">
            <MessageInput
              type="select"
              label="Style"
              value={item.style.toString()}
              options={[
                { label: "Default", value: "1" },
                { label: "Danger", value: "2" },
                { label: "Direct link", value: "3" },
              ]}
              placeholder="Select a style"
              onChange={(v) =>
                update<MenuItemNode>(id, {
                  style: parseInt(v) as MenuItemStyle,
                })
              }
              validation={nodeField<MenuItemNode>(id, "style")}
            />
          </div>
          <div className="flex-none">
            <MessageInput
              type="toggle"
              label="Disabled"
              value={item.disabled || false}
              onChange={(v) =>
                update<MenuItemNode>(id, { disabled: v || undefined })
              }
              validation={nodeField<MenuItemNode>(id, "disabled")}
            />
          </div>
        </div>
        <div className="flex space-x-3">
          <MessageEmojiPicker
            emoji={item.emoji}
            onChange={(emoji) => update<MenuItemNode>(id, { emoji })}
          />
          <MessageInput
            type="text"
            label="Label"
            maxLength={80}
            value={item.label}
            onChange={(label) => update<MenuItemNode>(id, { label })}
            validation={nodeField<MenuItemNode>(id, "label")}
            placeholders
            emojis="native"
          />
        </div>
        <MessageInput
          type="text"
          label="Description"
          maxLength={100}
          value={item.description ?? ""}
          onChange={(description) =>
            update<MenuItemNode>(id, {
              description: description || undefined,
            })
          }
          validation={nodeField<MenuItemNode>(id, "description")}
          placeholders
        />
        {item.style === 3 ? (
          <MessageInput
            type="url"
            label="URL"
            value={item.url ?? ""}
            onChange={(url) => update<MenuItemNode>(id, { url })}
            validation={nodeField<MenuItemNode>(id, "url")}
            placeholders
          />
        ) : (
          !disableFlowEditor && (
            <MessageComponentFlow
              flowSourceId={item.flow_source_id}
              context="component_button"
            />
          )
        )}
      </MessageCollapsibleSection>
    </Card>
  );
}
