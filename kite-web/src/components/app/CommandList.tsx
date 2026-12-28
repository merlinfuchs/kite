import { Button } from "../ui/button";
import CommandListEntry from "./CommandListEntry";
import AppEmptyPlaceholder, {
  AppEmptyTemplatesLink,
} from "./AppEmptyPlaceholder";
import { Skeleton } from "../ui/skeleton";
import AutoAnimate from "../common/AutoAnimate";
import CommandCreateDialog from "./CommandCreateDialog";
import FlowImportDialog from "./FlowImportDialog";
import { useCommands } from "@/lib/hooks/api";
import CommandDeployStatus from "./CommandDeployStatus";
import { SquareSlashIcon } from "lucide-react";
import SearchableList, { ListActions } from "./SearchableList";
import {
  FolderActions,
  FolderItemsProvider,
  useItemGroupOf,
} from "./ItemFolders";
import { useAppId } from "@/lib/hooks/params";
import { PlanLimitCount, PlanLimitGate, usePlanLimit } from "./PlanLimit";
import { commandTypeOf } from "@/lib/flow/commandTypes";
import { useState } from "react";
import {
  useCommandsBulkDeleteMutation,
  useCommandsBulkUpdateEnabledMutation,
} from "@/lib/api/mutations";
import { Checkbox } from "../ui/checkbox";
import ConfirmDialog from "../common/ConfirmDialog";
import { toast } from "sonner";
import { BulkFolderActions } from "./ItemFolders";
import Portal from "../common/Portal";

export default function CommandList() {
  const commands = useCommands();
  const availableCommands =
    commands?.filter(
      (command): command is NonNullable<typeof command> => !!command
    ) ?? [];
  const appId = useAppId();
  const groupOf = useItemGroupOf();
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const bulkDelete = useCommandsBulkDeleteMutation(appId);
  const bulkEnabled = useCommandsBulkUpdateEnabledMutation(appId);
  const limit = usePlanLimit(
    "max_commands",
    commands?.filter((c) => c?.enabled).length
  );

  const commandActions = (
    <PlanLimitGate limit={limit} noun="commands" from="commands">
      <CommandCreateDialog>
        <Button>Create command</Button>
      </CommandCreateDialog>
      <FlowImportDialog kind="command">
        <Button variant="outline">Import command</Button>
      </FlowImportDialog>
    </PlanLimitGate>
  );

  return (
    <AutoAnimate className="flex flex-col md:flex-1 space-y-5">
      {!commands ? (
        <>
          <Skeleton className="h-28" />
          <Skeleton className="h-28" />
          <Skeleton className="h-28" />
        </>
      ) : (
        <>
          {commands.length === 0 && <CommandDeployStatus />}
          {commands.length === 0 ? (
            <AppEmptyPlaceholder
              icon={SquareSlashIcon}
              title="No commands yet"
              description="Commands are what your users type in Discord, like /ban or /help. Create one and build what it does in the flow editor."
              action={<ListActions>{commandActions}</ListActions>}
              footer={<AppEmptyTemplatesLink />}
            />
          ) : (
            <FolderItemsProvider
              kind="commands"
              items={commands}
              selectedIds={selectedIds}
              setSelectedIds={setSelectedIds}
            >
              {(() => {
                const selected = availableCommands.filter((command) =>
                  selectedIds.includes(command.id)
                );
                const hasSelection = selected.length > 0;
                const busy = bulkDelete.isPending || bulkEnabled.isPending;

                function finishBulkAction(
                  results: {
                    success: boolean;
                    error?: { message: string; code: string };
                  }[],
                  verb: string
                ) {
                  const failed = results.filter((result) => !result.success);
                  if (failed.length) {
                    toast.error(
                      `${failed.length} command${
                        failed.length === 1 ? "" : "s"
                      } failed to ${verb}: ${
                        failed[0].error?.message ?? "Unknown error"
                      }`
                    );
                  } else {
                    toast.success(
                      `${results.length} command${
                        results.length === 1 ? "" : "s"
                      } ${verb}.`
                    );
                    setSelectedIds([]);
                  }
                }

                return selected.length > 0 ? (
                  <Portal>
                    <div className="bulk-action-bar fixed bottom-[calc(5rem+env(safe-area-inset-bottom))] z-50 flex flex-col gap-3 rounded-md border bg-background/95 p-3 shadow-xl backdrop-blur md:bottom-4 md:flex-row md:items-center">
                      <div className="flex items-center gap-2 md:mr-auto">
                        <Checkbox
                          checked={hasSelection}
                          className="rounded-[35%]"
                          onCheckedChange={(checked) =>
                            setSelectedIds(
                              checked === true
                                ? availableCommands.map((command) => command.id)
                                : []
                            )
                          }
                          aria-label={
                            hasSelection
                              ? "Deselect all commands"
                              : "Select all commands"
                          }
                        />
                        <span className="text-sm text-muted-foreground">
                          {selected.length} selected
                        </span>
                      </div>
                      <div className="grid grid-cols-2 gap-2 md:flex md:items-center">
                        <BulkFolderActions
                          ids={selected.map((command) => command.id)}
                          className="w-full md:w-auto"
                        />
                        <Button
                          variant="outline"
                          className="w-full md:w-auto"
                          disabled={!selected.length || busy}
                          onClick={() =>
                            bulkEnabled.mutate(
                              {
                                ids: selected.map((command) => command.id),
                                enabled: false,
                              },
                              {
                                onSuccess: (results) =>
                                  finishBulkAction(results, "disabled"),
                                onError: (error) =>
                                  toast.error(
                                    `Failed to disable commands: ${error.message}`
                                  ),
                              }
                            )
                          }
                        >
                          Disable
                        </Button>
                        <PlanLimitGate
                          limit={limit}
                          noun="commands"
                          from="commands"
                        >
                          <Button
                            variant="outline"
                            className="w-full md:w-auto"
                            disabled={!selected.length || busy}
                            onClick={() =>
                              bulkEnabled.mutate(
                                {
                                  ids: selected.map((command) => command.id),
                                  enabled: true,
                                },
                                {
                                  onSuccess: (results) =>
                                    finishBulkAction(results, "enabled"),
                                  onError: (error) =>
                                    toast.error(
                                      `Failed to enable commands: ${error.message}`
                                    ),
                                }
                              )
                            }
                          >
                            Enable
                          </Button>
                        </PlanLimitGate>
                        <ConfirmDialog
                          title={`Delete ${selected.length} selected command${
                            selected.length === 1 ? "" : "s"
                          }?`}
                          description="This removes the selected commands from your app and cannot be undone."
                          onConfirm={() =>
                            bulkDelete.mutate(
                              selected.map((command) => command.id),
                              {
                                onSuccess: (results) =>
                                  finishBulkAction(results, "deleted"),
                                onError: (error) =>
                                  toast.error(
                                    `Failed to delete commands: ${error.message}`
                                  ),
                              }
                            )
                          }
                        >
                          <Button
                            variant="destructive"
                            disabled={!selected.length || busy}
                            className="w-full md:w-auto"
                          >
                            Delete
                          </Button>
                        </ConfirmDialog>
                      </div>
                    </div>
                  </Portal>
                ) : null;
              })()}
              <SearchableList
                items={commands}
                // "mod ban" becomes "/mod /ban", so "/ban" finds the subcommand.
                // User and Message commands are found by their name.
                fields={(command) => [
                  commandTypeOf(command.flow_source) === "chat_input"
                    ? "/" + command.name.split(" ").join(" /")
                    : command.name,
                  command.description,
                ]}
                renderItem={(command) => (
                  <CommandListEntry
                    command={command}
                    limit={limit}
                    selected={selectedIds.includes(command.id)}
                    onSelectedChange={(checked) =>
                      setSelectedIds((ids) =>
                        checked
                          ? [...new Set([...ids, command.id])]
                          : ids.filter((id) => id !== command.id)
                      )
                    }
                    key={command.id}
                  />
                )}
                placeholder="Search commands"
                actions={commandActions}
                // The deploy status and the limit read as one group.
                status={
                  <div className="space-y-2">
                    <CommandDeployStatus />
                    <PlanLimitCount
                      limit={limit}
                      noun="commands"
                      from="commands"
                    />
                  </div>
                }
                groups={{
                  list: `${appId}:commands`,
                  of: groupOf,
                  actions: (group) => <FolderActions group={group} />,
                }}
              />
            </FolderItemsProvider>
          )}
        </>
      )}
    </AutoAnimate>
  );
}
