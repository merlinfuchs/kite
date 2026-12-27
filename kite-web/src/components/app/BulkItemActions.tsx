import { Checkbox } from "../ui/checkbox";
import { Button } from "../ui/button";
import ConfirmDialog from "../common/ConfirmDialog";
import Portal from "../common/Portal";
import { BulkFolderActions } from "./ItemFolders";

export default function BulkItemActions({
  allIds,
  selectedIds,
  setSelectedIds,
  noun,
  folderKind,
  onEnable,
  onDisable,
  onDelete,
  busy = false,
}: {
  allIds: string[];
  selectedIds: string[];
  setSelectedIds: (ids: string[]) => void;
  noun: string;
  folderKind?: "commands" | "event-listeners" | "messages";
  onEnable?: () => void;
  onDisable?: () => void;
  onDelete: () => void;
  busy?: boolean;
}) {
  if (!selectedIds.length) return null;

  const hasSelection = selectedIds.length > 0;

  return (
    <Portal>
      <div className="bulk-action-bar fixed bottom-[calc(5rem+env(safe-area-inset-bottom))] z-50 flex flex-col gap-3 rounded-md border bg-background/95 p-3 shadow-xl backdrop-blur md:bottom-4 md:flex-row md:items-center">
        <div className="flex items-center gap-2 md:mr-auto">
          <Checkbox
            checked={hasSelection}
            className="rounded-[35%]"
            onCheckedChange={(checked) =>
              setSelectedIds(checked === true ? allIds : [])
            }
            aria-label={
              hasSelection ? `Deselect all ${noun}s` : `Select all ${noun}s`
            }
          />
          <span className="text-sm text-muted-foreground">
            {selectedIds.length} selected
          </span>
        </div>
        <div className="grid grid-cols-2 gap-2 md:flex md:items-center">
          {folderKind && <BulkFolderActions ids={selectedIds} />}
          {onDisable && (
            <Button
              variant="outline"
              className="w-full md:w-auto"
              disabled={busy}
              onClick={onDisable}
            >
              Disable
            </Button>
          )}
          {onEnable && (
            <Button
              variant="outline"
              className="w-full md:w-auto"
              disabled={busy}
              onClick={onEnable}
            >
              Enable
            </Button>
          )}
          <ConfirmDialog
            title={`Delete ${selectedIds.length} selected ${noun}${
              selectedIds.length === 1 ? "" : "s"
            }?`}
            description="This removes the selected items from your app and cannot be undone."
            onConfirm={() => {
              onDelete();
            }}
          >
            <Button
              variant="destructive"
              className="w-full md:w-auto"
              disabled={busy}
            >
              Delete
            </Button>
          </ConfirmDialog>
        </div>
      </div>
    </Portal>
  );
}
