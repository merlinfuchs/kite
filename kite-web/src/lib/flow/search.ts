import { matchesSearch } from "../search";
import { NodeData } from "./dataSchema";
import { getNodeTitle, getNodeValues } from "./nodes";
import { getNoteTitle, isNoteNode } from "./notes";

interface SearchableNode {
  id: string;
  type?: string;
  position: { x: number; y: number };
  data: NodeData;
}

// nodeSearchFields is what a block is found by: its title, the title of its
// type if it was renamed, and the text of its settings, like the content of a
// message or the text of a note.
export function nodeSearchFields(node: SearchableNode): string[] {
  // Notes aren't blocks, they have their own title.
  const fields = isNoteNode(node)
    ? [getNoteTitle(node.data)]
    : [getNodeTitle(node), getNodeValues(node.type!).defaultTitle];
  collectStrings(node.data, fields, 0);
  return fields;
}

// Settings are nested, like the embeds of a message. The depth limit keeps a
// malformed flow from recursing forever.
function collectStrings(value: unknown, out: string[], depth: number) {
  if (depth > 8 || value == null) return;
  if (typeof value === "string") {
    if (value) out.push(value);
  } else if (typeof value === "number") {
    out.push(String(value));
  } else if (Array.isArray(value)) {
    for (const item of value) collectStrings(item, out, depth + 1);
  } else if (typeof value === "object") {
    for (const item of Object.values(value)) {
      collectStrings(item, out, depth + 1);
    }
  }
}

// findNodes returns the IDs of the blocks that match the query, from top to
// bottom and left to right, the order they're stepped through in.
export function findNodes(nodes: SearchableNode[], query: string): string[] {
  if (!query.trim()) return [];
  return nodes
    .filter((n) => matchesSearch(query, nodeSearchFields(n)))
    .sort((a, b) => a.position.y - b.position.y || a.position.x - b.position.x)
    .map((n) => n.id);
}
