import { Edge } from "@xyflow/react";
import {
  ButtonStyleLink,
  ComponentData,
  ComponentTypeActionRow,
  ComponentTypeButton,
  ComponentTypeChannelSelect,
  ComponentTypeMentionableSelect,
  ComponentTypeMenuItem,
  ComponentTypeOverflowMenu,
  ComponentTypeRoleSelect,
  ComponentTypeStringSelect,
  ComponentTypeUserSelect,
  MenuItemStyleLink,
} from "../types/message.gen";

// The format has to match the backend for the resume point to work.
const componentHandlePrefix = "component_";

export function componentHandleId(componentId: number | undefined) {
  return `${componentHandlePrefix}${componentId}`;
}

const selectMenuComponentTypes = [
  ComponentTypeStringSelect,
  ComponentTypeUserSelect,
  ComponentTypeRoleSelect,
  ComponentTypeMentionableSelect,
  ComponentTypeChannelSelect,
];

export function isSelectMenu(c: ComponentData) {
  return selectMenuComponentTypes.includes(c.type ?? 0);
}

// isResumeEdge reports whether the flow suspends between the edge's source and
// target, until a component is used or a modal is submitted.
export function isResumeEdge(edge: Edge, sourceType: string | undefined) {
  return (
    edge.sourceHandle?.startsWith(componentHandlePrefix) ||
    sourceType === "suspend_response_modal"
  );
}

// Groups interactive components the way Discord lays them out: one group per
// action row and one per section accessory. The items of an overflow menu are
// in the group of the menu.
export function collectComponentGroups(
  components: ComponentData[]
): ComponentData[][] {
  const groups: ComponentData[][] = [];

  const interactive = (c: ComponentData): ComponentData[] => {
    if (c.type === ComponentTypeOverflowMenu) {
      return (c.groups || []).flatMap((g) =>
        (g.components || []).filter(
          (item) =>
            item.type === ComponentTypeMenuItem &&
            item.style !== MenuItemStyleLink
        )
      );
    }
    const usable =
      isSelectMenu(c) ||
      (c.type === ComponentTypeButton && c.style !== ButtonStyleLink);
    return usable ? [c] : [];
  };

  const walk = (c: ComponentData) => {
    if (c.type === ComponentTypeActionRow) {
      const group = (c.components || []).flatMap(interactive);
      if (group.length > 0) groups.push(group);
      return;
    }

    c.components?.forEach(walk);
    const accessory = c.accessory ? interactive(c.accessory) : [];
    if (accessory.length > 0) groups.push(accessory);
    c.items?.forEach((item) => item.components?.forEach(walk));
  };

  components.forEach(walk);
  return groups;
}

// The IDs of the outputs a message block has, one per button or select menu.
export function getComponentHandleIds(components: ComponentData[]) {
  return collectComponentGroups(components)
    .flat()
    .map((c) => componentHandleId(c.id));
}
