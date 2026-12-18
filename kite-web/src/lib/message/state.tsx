import { TemporalState } from "zundo";
import {
  createDocumentStore,
  DocumentData,
  DocumentStore,
  isComponentsV2,
  menuItemsLeft,
  Node,
  NodeId,
  slotLimit,
  slotOfChild,
} from "./document";
import { ChildSlot, childIds, toMessage } from "./documentConvert";
import { createContext, ReactNode, useContext, useMemo, useState } from "react";
import { useStore } from "zustand";
import { useShallow } from "zustand/react/shallow";
import {
  createValidationErrorStore,
  ValidationErrorStore,
} from "./validationStore";
import { createFlowStore, FlowStore } from "./flowStore";
import { Message } from "./schema";

type ContextValue = {
  documentStore: ReturnType<typeof createDocumentStore>;
  validationStore: ReturnType<typeof createValidationErrorStore>;
  flowStore: ReturnType<typeof createFlowStore>;
  noPlaceholders: boolean;
  noInteractive: boolean;
};

const CurrentMessageStoreContext = createContext<ContextValue | null>(null);

export function CurrentMessageStoreProvider({
  children,
  noPlaceholders = false,
  noInteractive = false,
}: {
  children: ReactNode;
  // Nothing fills in placeholders, like in the message creator, which sends
  // with a webhook from the browser.
  noPlaceholders?: boolean;
  // Buttons and select menus can't be added, for messages without flows to
  // run when they're used.
  noInteractive?: boolean;
}) {
  const [documentStore] = useState(() => createDocumentStore());
  const [validationStore] = useState(() => createValidationErrorStore());
  const [flowStore] = useState(() => createFlowStore());

  const value = useMemo(
    () => ({
      documentStore,
      validationStore,
      flowStore,
      noPlaceholders,
      noInteractive,
    }),
    [documentStore, validationStore, flowStore, noPlaceholders, noInteractive]
  );

  return (
    <CurrentMessageStoreContext.Provider value={value}>
      {children}
    </CurrentMessageStoreContext.Provider>
  );
}

function useStoreContext(hook: string) {
  const value = useContext(CurrentMessageStoreContext);
  if (!value) {
    throw new Error(
      `${hook} must be used within a CurrentMessageStoreProvider provider`
    );
  }
  return value;
}

export function useNoPlaceholders() {
  return useStoreContext("useNoPlaceholders").noPlaceholders;
}

export function useNoInteractive() {
  return useStoreContext("useNoInteractive").noInteractive;
}

export function useDocumentStoreApi() {
  return useStoreContext("useDocumentStoreApi").documentStore;
}

export function useDocument<T>(selector: (state: DocumentStore) => T): T {
  return useStore(useDocumentStoreApi(), selector);
}

/** The undo stack only tracks the document itself, not the store actions. */
export function useDocumentUndo<T>(
  selector: (state: TemporalState<DocumentData>) => T
) {
  return useStore(useDocumentStoreApi().temporal, selector);
}

/** The message payload the document currently describes. */
export function getMessage(store: { getState(): DocumentData }): Message {
  return toMessage(store.getState()).message;
}

export const useRootId = () => useDocument((state) => state.rootId);

export const useNode = <T extends Node>(id: NodeId) =>
  useDocument((state) => state.nodes[id] as T | undefined);

export const useChildIds = (id: NodeId, slot: ChildSlot) =>
  useDocument(useShallow((state) => childIds(state.nodes[id], slot)));

export const useComponentsV2Enabled = () => useDocument(isComponentsV2);

/**
 * Where a node sits among its siblings and its move, duplicate and remove
 * handlers, left undefined at the ends of its slot, once the slot is full and
 * for nodes their parent can't do without.
 */
export function useNodeActions(id: NodeId) {
  const { index, count, max, required } = useDocument(
    useShallow((state) => {
      const node = state.nodes[id];
      const parent = node?.parentId ? state.nodes[node.parentId] : undefined;
      const slot = parent && slotOfChild(parent, id);
      const ids = slot ? childIds(parent, slot) : [];

      return {
        index: ids.indexOf(id),
        count: ids.length,
        // A section always needs its accessory, and a select menu is what makes
        // its row a select row, so both can only be replaced, not removed.
        required:
          slot === "accessory" ||
          (parent?.type === "actionRow" && node.type === "selectMenu"),
        max: parent && slot ? maxSiblings(state, parent, slot, node) : 1,
      };
    })
  );
  const { move, duplicate, remove } = useDocumentStoreApi().getState();

  return {
    index,
    moveUp: index > 0 ? () => move(id, -1) : undefined,
    moveDown: index < count - 1 ? () => move(id, 1) : undefined,
    duplicate: count < max ? () => duplicate(id) : undefined,
    remove: required ? undefined : () => remove(id),
  };
}

/** How many nodes the slot can hold, counting a copy of `node` as the next one. */
function maxSiblings(
  state: DocumentData,
  parent: Node,
  slot: ChildSlot,
  node: Node
): number {
  // The limit on items is for the whole menu, so a copy only fits into what's
  // left of it.
  const menuId =
    parent.type === "overflowMenu"
      ? parent.id
      : parent.type === "menuGroup"
      ? parent.parentId
      : null;
  if (menuId) {
    const copied = node.type === "menuGroup" ? node.childIds.length : 1;
    const siblings = childIds(parent, slot).length;
    return menuItemsLeft(state, menuId) >= copied ? siblings + 1 : siblings;
  }
  return slotLimit(parent.type, slot, isComponentsV2(state), node.type);
}

/** How many more items fit into the overflow menu, for its add buttons. */
export const useMenuItemsLeft = (menuId: NodeId) =>
  useDocument((state) => menuItemsLeft(state, menuId));

export function useValidationErrorStore() {
  return useStoreContext("useValidationErrorStore").validationStore;
}

export function useValidationErrors<T>(
  selector: (store: ValidationErrorStore) => T
): T {
  return useStore(useValidationErrorStore(), selector);
}

export function useCurrentFlowStore() {
  return useStoreContext("useCurrentFlowStore").flowStore;
}

export function useCurrentFlow<T>(selector: (store: FlowStore) => T): T {
  return useStore(useCurrentFlowStore(), selector);
}
