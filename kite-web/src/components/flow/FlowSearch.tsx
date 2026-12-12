import { Node, Panel, useNodes, useReactFlow } from "@xyflow/react";
import {
  ChevronDownIcon,
  ChevronUpIcon,
  SearchIcon,
  XIcon,
} from "lucide-react";
import { KeyboardEvent, useEffect, useMemo, useRef, useState } from "react";
import { NodeData } from "@/lib/flow/dataSchema";
import { primaryColor } from "@/lib/flow/nodes";
import { findNodes } from "@/lib/flow/search";

interface Props {
  // Changes each time the search is opened, e.g. with Ctrl+F while it's
  // already open, which focuses the input again.
  focusKey: number;
  onClose: () => void;
}

// FlowSearch finds blocks by their title or the text of their settings, and
// zooms to each match. It's rendered inside of the flow while it's open.
export default function FlowSearch({ focusKey, onClose }: Props) {
  const nodes = useNodes<Node<NodeData>>();
  const { fitView } = useReactFlow();

  const [query, setQuery] = useState("");
  const [index, setIndex] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);

  const matches = useMemo(() => findNodes(nodes, query), [nodes, query]);
  // Matches change while blocks are edited or moved, the index stays in range.
  const current = matches.length > 0 ? index % matches.length : -1;
  const currentId = current >= 0 ? matches[current] : undefined;

  useEffect(() => {
    inputRef.current?.focus();
    inputRef.current?.select();
  }, [focusKey]);

  useEffect(() => setIndex(0), [query]);

  // Only when the match changes, not every time a block moves.
  useEffect(() => {
    if (!currentId) return;
    fitView({ nodes: [{ id: currentId }], duration: 300, maxZoom: 1 });
  }, [currentId, fitView]);

  const step = (delta: number) => {
    if (matches.length === 0) return;
    setIndex((current + delta + matches.length) % matches.length);
  };

  const onKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter") {
      e.preventDefault();
      step(e.shiftKey ? -1 : 1);
    } else if (e.key === "Escape") {
      e.preventDefault();
      // Escape would otherwise also clear the selection of the flow.
      e.stopPropagation();
      onClose();
    }
  };

  return (
    <Panel position="top-right" className="!m-3">
      <style>{highlightStyles(matches, currentId)}</style>
      <div className="flex items-center gap-1 rounded-lg border bg-background/95 backdrop-blur shadow-md pl-2.5 pr-1 py-1">
        <SearchIcon className="size-4 text-muted-foreground flex-none" />
        <input
          ref={inputRef}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          onKeyDown={onKeyDown}
          placeholder="Find blocks"
          aria-label="Find blocks"
          className="w-48 bg-transparent text-sm outline-none px-1.5 h-7 placeholder:text-muted-foreground"
        />
        <div
          className="text-xs text-muted-foreground tabular-nums w-14 text-right flex-none"
          aria-live="polite"
        >
          {query.trim()
            ? matches.length > 0
              ? `${current + 1} of ${matches.length}`
              : "No blocks"
            : ""}
        </div>
        <SearchButton
          label="Previous block (Shift+Enter)"
          onClick={() => step(-1)}
          disabled={matches.length === 0}
        >
          <ChevronUpIcon className="size-4" />
        </SearchButton>
        <SearchButton
          label="Next block (Enter)"
          onClick={() => step(1)}
          disabled={matches.length === 0}
        >
          <ChevronDownIcon className="size-4" />
        </SearchButton>
        <SearchButton label="Close (Esc)" onClick={onClose}>
          <XIcon className="size-4" />
        </SearchButton>
      </div>
    </Panel>
  );
}

function SearchButton({
  label,
  onClick,
  disabled,
  children,
}: {
  label: string;
  onClick: () => void;
  disabled?: boolean;
  children: React.ReactNode;
}) {
  return (
    <button
      type="button"
      title={label}
      aria-label={label}
      onClick={onClick}
      disabled={disabled}
      className="size-7 flex items-center justify-center rounded-md text-muted-foreground hover:text-foreground hover:bg-muted disabled:opacity-40 disabled:pointer-events-none"
    >
      {children}
    </button>
  );
}

// Matches are outlined, the current one more strongly. Styles instead of
// changing the blocks, so finding them isn't an edit of the flow.
function highlightStyles(matches: string[], currentId?: string) {
  const selector = (id: string) =>
    `.react-flow__node[data-id="${CSS.escape(id)}"] > *`;
  return matches
    .map((id) =>
      id === currentId
        ? `${selector(
            id
          )} { outline: 3px solid ${primaryColor}; outline-offset: 4px; }`
        : `${selector(
            id
          )} { outline: 2px dashed ${primaryColor}99; outline-offset: 4px; }`
    )
    .join("\n");
}
