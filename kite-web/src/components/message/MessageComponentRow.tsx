import { useShallow } from "zustand/react/shallow";
import {
  useChildIds,
  useComponentsV2Enabled,
  useDocument,
  useDocumentStoreApi,
  useNoInteractive,
  useNodeActions,
} from "@/lib/message/state";
import { NodeId } from "@/lib/message/document";
import { nodeScope } from "@/lib/message/validationStore";
import { Card } from "../ui/card";
import MessageCollapsibleSection from "./MessageCollapsibleSection";
import { Button } from "../ui/button";
import MessageComponentButton from "./MessageComponentButton";
import MessageComponentOverflowMenu from "./MessageComponentOverflowMenu";
import MessageComponentSelectMenu from "./MessageComponentSelectMenu";
import MessageNodeActions from "./MessageNodeActions";

export default function MessageComponentRow({
  rowId,
  disableFlowEditor,
}: {
  rowId: NodeId;
  disableFlowEditor?: boolean;
}) {
  const childIds = useChildIds(rowId, "components");
  const isButtonRow = useDocument((state) =>
    childIds.every((id) => {
      const type = state.nodes[id]?.type;
      return type === "button" || type === "overflowMenu";
    })
  );
  const overflowMenuIds = useDocument(
    useShallow((state) =>
      childIds.filter((id) => state.nodes[id]?.type === "overflowMenu")
    )
  );
  const componentsV2 = useComponentsV2Enabled();
  const actions = useNodeActions(rowId);
  const { index } = actions;
  const { insert, removeChildren } = useDocumentStoreApi().getState();
  const noInteractive = useNoInteractive();

  return (
    <Card className="px-4 py-3">
      <MessageCollapsibleSection
        title={`Row ${index + 1}`}
        size="lg"
        validation={nodeScope(rowId)}
        actions={<MessageNodeActions actions={actions} size="lg" />}
        className="space-y-3"
      >
        {isButtonRow ? (
          <>
            {childIds.map((id) =>
              overflowMenuIds.includes(id) ? (
                <MessageComponentOverflowMenu
                  key={id}
                  id={id}
                  disableFlowEditor={disableFlowEditor}
                />
              ) : (
                <MessageComponentButton
                  key={id}
                  buttonId={id}
                  disableFlowEditor={disableFlowEditor}
                />
              )
            )}
            <div className="space-x-3">
              <Button
                onClick={() =>
                  insert(rowId, "components", "end", {
                    type: "button",
                    style: 2,
                    label: "",
                  })
                }
                size="sm"
                disabled={childIds.length >= 5 || noInteractive}
              >
                Add button
              </Button>
              {componentsV2 && (
                <Button
                  onClick={() =>
                    insert(rowId, "components", "end", {
                      type: "overflowMenu",
                    })
                  }
                  size="sm"
                  disabled={childIds.length >= 5 || noInteractive}
                >
                  Add overflow menu
                </Button>
              )}
              <Button
                onClick={() => removeChildren(rowId, "components")}
                variant="destructive"
                size="sm"
              >
                Clear buttons
              </Button>
            </div>
          </>
        ) : (
          // A row with a select menu holds nothing else.
          childIds.map((id) => (
            <MessageComponentSelectMenu
              key={id}
              id={id}
              disableFlowEditor={disableFlowEditor}
            />
          ))
        )}
      </MessageCollapsibleSection>
    </Card>
  );
}
