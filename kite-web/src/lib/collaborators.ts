// Roles of collaborators of an app, see AppCollaboratorRole in the service.
export type CollaboratorRole = "owner" | "admin" | "developer";

export const collaboratorRoles: Record<
  CollaboratorRole,
  { label: string; description: string }
> = {
  owner: {
    label: "Owner",
    description: "Can do everything, including deleting the app.",
  },
  admin: {
    label: "Admin",
    description:
      "Can edit everything, change the app's settings, and add developers.",
  },
  developer: {
    label: "Developer",
    description:
      "Can edit commands, event listeners, message templates, and everything else, but not the app's settings.",
  },
};

export function collaboratorRoleLabel(role: string | undefined) {
  return collaboratorRoles[role as CollaboratorRole]?.label ?? role ?? "";
}

// The roles a collaborator with the role can add. Only the owner picks
// admins.
export function invitableRoles(role: string | undefined): CollaboratorRole[] {
  if (role === "owner") return ["admin", "developer"];
  if (role === "admin") return ["developer"];
  return [];
}

// Whether a collaborator with the role can remove one with the other role.
// Admins can't remove other admins or themselves, they leave the app instead.
export function canRemoveRole(role: string | undefined, other: string) {
  return invitableRoles(role).includes(other as CollaboratorRole);
}

export function canManageSettings(role: string | undefined) {
  return role === "owner" || role === "admin";
}
