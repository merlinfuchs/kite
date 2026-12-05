import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  useAppCollaboratorDeleteMutation,
  useAppCollaboratorInviteDeleteMutation,
  useAppCollaboratorUpdateMutation,
} from "@/lib/api/mutations";
import {
  useAppCollaboratorInvites,
  useAppCollaborators,
  useAppFeature,
  useAppRole,
  useUser,
} from "@/lib/hooks/api";
import { useAppId } from "@/lib/hooks/params";
import { MinusIcon } from "lucide-react";
import ConfirmDialog from "../common/ConfirmDialog";
import { Button } from "../ui/button";
import AppCollaboratorAddDialog from "./AppCollaboratorAddDialog";
import { toast } from "sonner";
import { APIResponse } from "@/lib/api/response";
import {
  canRemoveRole,
  collaboratorRoleLabel,
  collaboratorRoles,
  invitableRoles,
} from "@/lib/collaborators";

export default function AppSettingsCollaborators() {
  const appId = useAppId();
  const user = useUser();
  const role = useAppRole();
  const collaborators = useAppCollaborators();
  const invites = useAppCollaboratorInvites();

  const maxCollaborators = useAppFeature((f) => f.max_collaborators) || 0;
  const currentCollaborators =
    (collaborators?.length || 0) + (invites?.length || 0);

  const deleteMutation = useAppCollaboratorDeleteMutation(appId);
  const updateMutation = useAppCollaboratorUpdateMutation(appId);
  const inviteDeleteMutation = useAppCollaboratorInviteDeleteMutation(appId);

  const canAdd = invitableRoles(role).length > 0;

  function onRemoved(res: APIResponse<unknown>) {
    if (!res.success) {
      toast.error(
        `Failed to remove collaborator: ${res.error.message} (${res.error.code})`
      );
    }
  }

  function changeRole(userId: string, newRole: string) {
    updateMutation.mutate(
      { userId, req: { role: newRole } },
      {
        onSuccess(res) {
          if (res.success) {
            toast.success("Role changed.");
          } else {
            toast.error(
              `Failed to change role: ${res.error.message} (${res.error.code})`
            );
          }
        },
      }
    );
  }

  return (
    <Card>
      <CardHeader>
        <div className="flex gap-3">
          <CardTitle>Collaborators</CardTitle>
          <div className="text-muted-foreground">
            {currentCollaborators} / {maxCollaborators}
          </div>
        </div>
        <CardDescription>
          Add others to help build this app. Admins can change everything.
          Developers can change everything except the app&apos;s settings.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <Table className="mb-5">
          <TableHeader>
            <TableRow>
              <TableHead>Name</TableHead>
              <TableHead>Discord ID</TableHead>
              <TableHead>Role</TableHead>
              <TableHead className="text-right">Action</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {collaborators?.map((collaborator) => {
              if (!collaborator) return null;
              const isSelf = collaborator.user.id === user?.id;
              const canChangeRole =
                role === "owner" && collaborator.role !== "owner";

              return (
                <TableRow key={collaborator.user.id}>
                  <TableCell className="font-medium">
                    {collaborator.user.display_name}
                    {isSelf && (
                      <span className="text-muted-foreground font-normal">
                        {" "}
                        (you)
                      </span>
                    )}
                  </TableCell>
                  <TableCell>{collaborator.user.discord_id}</TableCell>
                  <TableCell>
                    {canChangeRole ? (
                      <Select
                        value={collaborator.role}
                        onValueChange={(v) =>
                          changeRole(collaborator.user.id, v)
                        }
                        disabled={updateMutation.isPending}
                      >
                        <SelectTrigger className="h-8 w-32">
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          {invitableRoles("owner").map((r) => (
                            <SelectItem key={r} value={r}>
                              {collaboratorRoles[r].label}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                    ) : (
                      collaboratorRoleLabel(collaborator.role)
                    )}
                  </TableCell>
                  <TableCell className="text-right">
                    {!isSelf && canRemoveRole(role, collaborator.role) && (
                      <RemoveCollaboratorButton
                        onConfirm={() =>
                          deleteMutation.mutate(collaborator.user.id, {
                            onSuccess: onRemoved,
                          })
                        }
                      />
                    )}
                  </TableCell>
                </TableRow>
              );
            })}
            {invites?.map((invite) => {
              if (!invite) return null;
              return (
                <TableRow key={invite.discord_username}>
                  <TableCell className="font-medium">
                    @{invite.discord_username}
                  </TableCell>
                  <TableCell className="text-muted-foreground">
                    Hasn&apos;t logged in yet
                  </TableCell>
                  <TableCell>{collaboratorRoleLabel(invite.role)}</TableCell>
                  <TableCell className="text-right">
                    {canRemoveRole(role, invite.role) && (
                      <RemoveCollaboratorButton
                        onConfirm={() =>
                          inviteDeleteMutation.mutate(invite.discord_username, {
                            onSuccess: onRemoved,
                          })
                        }
                      />
                    )}
                  </TableCell>
                </TableRow>
              );
            })}
          </TableBody>
        </Table>

        {canAdd && (
          <AppCollaboratorAddDialog>
            <Button
              variant="outline"
              disabled={currentCollaborators >= maxCollaborators}
            >
              Add collaborator
            </Button>
          </AppCollaboratorAddDialog>
        )}
      </CardContent>
    </Card>
  );
}

function RemoveCollaboratorButton({ onConfirm }: { onConfirm: () => void }) {
  return (
    <ConfirmDialog
      title="Remove collaborator"
      description="Are you sure you want to remove this collaborator?"
      onConfirm={onConfirm}
    >
      <Button variant="ghost" size="icon">
        <MinusIcon className="h-5 w-5" />
      </Button>
    </ConfirmDialog>
  );
}
