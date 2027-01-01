import {
  QueryClient,
  useMutation,
  useQueryClient,
} from "@tanstack/react-query";
import {
  AppCollaboratorCreateRequest,
  AppCollaboratorCreateResponse,
  AppCollaboratorDeleteResponse,
  AppCollaboratorInviteDeleteResponse,
  AppCreateRequest,
  AppCreateResponse,
  AppSwitchToCustomRequest,
  AppSwitchToCustomResponse,
  AppDeleteResponse,
  AppCreditNoticesUpdateRequest,
  AppCreditNoticesUpdateResponse,
  AppStatusUpdateRequest,
  AppStatusUpdateResponse,
  AppTokenUpdateRequest,
  AppTokenUpdateResponse,
  AppUpdateRequest,
  AppUpdateResponse,
  AssetCreateResponse,
  AuthLogoutResponse,
  BillingCheckoutRequest,
  BillingCheckoutResponse,
  CommandCreateRequest,
  CommandCreateResponse,
  CommandDeleteResponse,
  CommandsDeployResponse,
  CommandsImportRequest,
  CommandsImportResponse,
  CommandUpdateEnabledRequest,
  CommandUpdateEnabledResponse,
  CommandUpdateRequest,
  CommandUpdateResponse,
  EventListenerCreateRequest,
  EventListenerCreateResponse,
  EventListenerDeleteResponse,
  EventListenersImportRequest,
  EventListenersImportResponse,
  EventListenerUpdateEnabledRequest,
  EventListenerUpdateEnabledResponse,
  EventListenerUpdateRequest,
  EventListenerUpdateResponse,
  EventListenerWebhookSecretRegenerateResponse,
  FlowAIChatRequest,
  FlowAIChatResponse,
  FlowTestRequest,
  FlowTestResponse,
  HTTPRequestTestRequest,
  HTTPRequestTestResponse,
  MessageCreateRequest,
  MessageCreateResponse,
  MessageDeleteResponse,
  MessageInstanceCreateRequest,
  MessageInstanceCreateResponse,
  MessageInstanceDeleteResponse,
  MessageInstanceUpdateRequest,
  MessageInstanceUpdateResponse,
  MessagesImportRequest,
  MessagesImportResponse,
  MessageUpdateRequest,
  MessageUpdateResponse,
  MessageDataUpdateRequest,
  MessageDataUpdateResponse,
  PluginInstanceCreateRequest,
  PluginInstanceCreateResponse,
  PluginInstanceUpdateRequest,
  PluginInstanceUpdateResponse,
  ShareCodeCreateRequest,
  ShareCodeCreateResponse,
  ShareCodeGetResponse,
  StateGuildLeaveResponse,
  StateGuildProfileUpdateRequest,
  StateGuildProfileUpdateResponse,
  StateUserUpdateRequest,
  StateUserUpdateResponse,
  SubscriptionManageResponse,
  SubscriptionPlanUpdateRequest,
  SubscriptionPlanUpdateResponse,
  SubscriptionCreditAddonUpdateRequest,
  SubscriptionCreditAddonUpdateResponse,
  SubscriptionCreditAddonPreviewRequest,
  SubscriptionCreditAddonPreviewResponse,
  SubscriptionMoveLinkRequest,
  SubscriptionMoveResponse,
  SubscriptionResumeResponse,
  AppIntegrationConnectRequest,
  AppIntegrationConnectResponse,
  AppIntegrationRemoveResponse,
  AppIntegrationUpdateRequest,
  AppIntegrationUpdateResponse,
  AppSecretCreateRequest,
  AppSecretCreateResponse,
  AppSecretDeleteResponse,
  AppSecretUpdateRequest,
  AppSecretUpdateResponse,
  VariableCreateRequest,
  VariableCreateResponse,
  VariableDeleteResponse,
  VariablesImportRequest,
  VariablesImportResponse,
  VariableUpdateRequest,
  VariableUpdateResponse,
  VariableValueDeleteResponse,
  VariableValueSetRequest,
  VariableValueSetResponse,
  BundleInstallCreateRequest,
  BundleExportRequest,
  BundleCreateRequest,
  BundleCreateResponse,
  BundleVersionCreateRequest,
  BundleVersionCreateResponse,
  BundleRestoreRequest,
  BundleRestoreResponse,
  BundleDeleteResponse,
  BundleUpdateRequest,
  BundleUpdateResponse,
  BundleListingDeleteResponse,
  BundleReviewPrescreenRunResponse,
  BundleReviewReopenResponse,
  BundleListingSubmitRequest,
  BundleListingSubmitResponse,
  BundleRemoveRequest,
  BundleRemoveResponse,
  BundleStaffPickDeleteResponse,
  BundleStaffPickResponse,
  BundleReportCreateRequest,
  BundleReportCreateResponse,
  BundleReportDismissResponse,
  BundleGetResponse,
  BundleListResponse,
  BundleStarResponse,
  StarredBundleListResponse,
  BundleReviewDecideRequest,
  BundleReviewDecideResponse,
  BundleExportResponse,
  BundleImportRequest,
  BundleImportResponse,
  BundleInstallCreateResponse,
  BundleInstallDeleteResponse,
  BundleInstallParametersUpdateRequest,
  BundleInstallParametersUpdateResponse,
  BundleInstallUpdateRequest,
  BundleInstallUpdateResponse,
  APITokenCreateRequest,
  OAuthAuthorizeRequest,
  OAuthAuthorizeResponse,
  APITokenCreateResponse,
  APITokenDeleteResponse,
  UserBadgeGrantCreateRequest,
  UserBadgeGrantCreateResponse,
  UserBadgeGrantDeleteResponse,
  UserBanCreateRequest,
  UserBanCreateResponse,
  UserBanDeleteResponse,
  FolderUpdateRequest,
  CommandsUpdateFolderResponse,
  EventListenersUpdateFolderResponse,
  MessagesUpdateFolderResponse,
} from "../types/wire.gen";
import client, { apiRequest } from "./client";
import { APIResponse } from "./response";
import { flowAIUsageQueryKey } from "./queries";

export function useAuthLogoutMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: () =>
      apiRequest<AuthLogoutResponse>(`/v1/auth/logout`, {
        method: "POST",
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: [],
      });
    },
  });
}

export function useAppCreateMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: AppCreateRequest) =>
      apiRequest<AppCreateResponse>(`/v1/apps`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps"],
      });
    },
  });
}

// useAppSwitchToCustomMutation moves an app on the Kite bot to the user's own
// bot.
export function useAppSwitchToCustomMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: AppSwitchToCustomRequest) =>
      apiRequest<AppSwitchToCustomResponse>(
        `/v1/apps/${appId}/switch-to-custom`,
        {
          method: "POST",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps"],
      });
    },
  });
}

export function useAppUpdateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: AppUpdateRequest) =>
      apiRequest<AppUpdateResponse>(`/v1/apps/${appId}`, {
        method: "PUT",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps"],
      });
    },
  });
}

export function useAppStatusUpdateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: AppStatusUpdateRequest) =>
      apiRequest<AppStatusUpdateResponse>(`/v1/apps/${appId}/status`, {
        method: "PUT",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId],
      });
    },
  });
}

export function useAppCreditNoticesUpdateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: AppCreditNoticesUpdateRequest) =>
      apiRequest<AppCreditNoticesUpdateResponse>(
        `/v1/apps/${appId}/credit-notices`,
        {
          method: "PUT",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId],
      });
    },
  });
}

export function useAppTokenUpdateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: AppTokenUpdateRequest) =>
      apiRequest<AppTokenUpdateResponse>(`/v1/apps/${appId}/token`, {
        method: "PUT",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps"],
      });
    },
  });
}

export function useAppDeleteMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: () =>
      apiRequest<AppDeleteResponse>(`/v1/apps/${appId}`, {
        method: "DELETE",
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps"],
      });
    },
  });
}

export function useCommandCreateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: CommandCreateRequest) =>
      apiRequest<CommandCreateResponse>(`/v1/apps/${appId}/commands`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "commands"],
      });
      // The app has the status of deploying the commands to Discord.
      client.invalidateQueries({ queryKey: ["apps", appId], exact: true });
    },
  });
}

export function useCommandsImportMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: CommandsImportRequest) =>
      apiRequest<CommandsImportResponse>(`/v1/apps/${appId}/commands/import`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "commands"],
      });
      client.invalidateQueries({ queryKey: ["apps", appId], exact: true });
    },
  });
}

export function useCommandUpdateMutation(appId: string, cmdId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: CommandUpdateRequest) =>
      apiRequest<CommandUpdateResponse>(`/v1/apps/${appId}/commands/${cmdId}`, {
        method: "PATCH",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "commands"],
      });
      client.invalidateQueries({ queryKey: ["apps", appId], exact: true });
    },
  });
}

export function useCommandUpdateEnabledMutation(appId: string, cmdId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: CommandUpdateEnabledRequest) =>
      apiRequest<CommandUpdateEnabledResponse>(
        `/v1/apps/${appId}/commands/${cmdId}/enabled`,
        {
          method: "PUT",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "commands"],
      });
      // The dashboard counts the enabled ones.
      client.invalidateQueries({
        queryKey: ["apps", appId, "entities"],
      });
    },
  });
}

export type FolderItemKind = "commands" | "event-listeners" | "messages";

// useFolderUpdateMutation moves items into a folder, or out of any with a null
// folder. Renaming a folder moves all of its items.
export function useFolderUpdateMutation(appId: string, kind: FolderItemKind) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: FolderUpdateRequest) =>
      apiRequest<
        | CommandsUpdateFolderResponse
        | EventListenersUpdateFolderResponse
        | MessagesUpdateFolderResponse
      >(`/v1/apps/${appId}/${kind}/folder`, {
        method: "PUT",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, kind],
      });
    },
  });
}

export function useCommandDeleteMutation(appId: string, cmdId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: () =>
      apiRequest<CommandDeleteResponse>(`/v1/apps/${appId}/commands/${cmdId}`, {
        method: "DELETE",
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "commands"],
      });
      // Deleting the last item of a template's install deletes the install.
      client.invalidateQueries({
        queryKey: ["apps", appId, "bundle-installs"],
      });
      client.invalidateQueries({ queryKey: ["apps", appId], exact: true });
    },
  });
}

export function useCommandsBulkUpdateEnabledMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: async ({ ids, enabled }: { ids: string[]; enabled: boolean }) =>
      Promise.all(
        ids.map((id) =>
          apiRequest<CommandUpdateEnabledResponse>(
            `/v1/apps/${appId}/commands/${id}/enabled`,
            {
              method: "PUT",
              body: JSON.stringify({ enabled }),
              headers: { "Content-Type": "application/json" },
            }
          )
        )
      ),
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["apps", appId, "commands"] });
      client.invalidateQueries({ queryKey: ["apps", appId, "entities"] });
    },
  });
}

export function useCommandsBulkDeleteMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: async (ids: string[]) =>
      Promise.all(
        ids.map((id) =>
          apiRequest<CommandDeleteResponse>(
            `/v1/apps/${appId}/commands/${id}`,
            { method: "DELETE" }
          )
        )
      ),
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["apps", appId, "commands"] });
      client.invalidateQueries({
        queryKey: ["apps", appId, "bundle-installs"],
      });
      client.invalidateQueries({ queryKey: ["apps", appId], exact: true });
    },
  });
}

export function useEventListenersBulkUpdateEnabledMutation(appId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async ({ ids, enabled }: { ids: string[]; enabled: boolean }) =>
      Promise.all(
        ids.map((id) =>
          apiRequest<EventListenerUpdateEnabledResponse>(
            `/v1/apps/${appId}/event-listeners/${id}/enabled`,
            {
              method: "PUT",
              body: JSON.stringify({ enabled }),
              headers: { "Content-Type": "application/json" },
            }
          )
        )
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "event-listeners"],
      });
      client.invalidateQueries({ queryKey: ["apps", appId, "entities"] });
    },
  });
}

export function useEventListenersBulkDeleteMutation(appId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (ids: string[]) =>
      Promise.all(
        ids.map((id) =>
          apiRequest<EventListenerDeleteResponse>(
            `/v1/apps/${appId}/event-listeners/${id}`,
            { method: "DELETE" }
          )
        )
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "event-listeners"],
      });
      client.invalidateQueries({
        queryKey: ["apps", appId, "bundle-installs"],
      });
      client.invalidateQueries({ queryKey: ["apps", appId], exact: true });
    },
  });
}

export function useMessagesBulkDeleteMutation(appId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (ids: string[]) =>
      Promise.all(
        ids.map((id) =>
          apiRequest<MessageDeleteResponse>(
            `/v1/apps/${appId}/messages/${id}`,
            { method: "DELETE" }
          )
        )
      ),
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["apps", appId, "messages"] });
      client.invalidateQueries({
        queryKey: ["apps", appId, "bundle-installs"],
      });
      client.invalidateQueries({ queryKey: ["apps", appId], exact: true });
    },
  });
}

export function useEventListenerCreateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: EventListenerCreateRequest) =>
      apiRequest<EventListenerCreateResponse>(
        `/v1/apps/${appId}/event-listeners`,
        {
          method: "POST",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "event-listeners"],
      });
    },
  });
}

export function useBundleInstallCreateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: BundleInstallCreateRequest) =>
      apiRequest<BundleInstallCreateResponse>(
        `/v1/apps/${appId}/bundle-installs`,
        {
          method: "POST",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => invalidateBundleInstalls(client, appId),
  });
}

export function useBundleInstallUpdateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: ({
      installId,
      ...req
    }: BundleInstallUpdateRequest & { installId: string }) =>
      apiRequest<BundleInstallUpdateResponse>(
        `/v1/apps/${appId}/bundle-installs/${installId}/update`,
        {
          method: "POST",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => invalidateBundleInstalls(client, appId),
  });
}

export function useBundleInstallParametersMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: ({
      installId,
      ...req
    }: BundleInstallParametersUpdateRequest & { installId: string }) =>
      apiRequest<BundleInstallParametersUpdateResponse>(
        `/v1/apps/${appId}/bundle-installs/${installId}/parameters`,
        {
          method: "PATCH",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => invalidateBundleInstalls(client, appId),
  });
}

export function useBundleInstallDeleteMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (installId: string) =>
      apiRequest<BundleInstallDeleteResponse>(
        `/v1/apps/${appId}/bundle-installs/${installId}`,
        { method: "DELETE" }
      ),
    onSuccess: () => invalidateBundleInstalls(client, appId),
  });
}

export function useBundleExportMutation(appId: string) {
  return useMutation({
    mutationFn: (req: BundleExportRequest) =>
      apiRequest<BundleExportResponse>(`/v1/apps/${appId}/bundle-exports`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
  });
}

export function useBundleCreateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: BundleCreateRequest) =>
      apiRequest<BundleCreateResponse>(`/v1/apps/${appId}/bundles`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["users", "@me", "bundles"] });
    },
  });
}

export function useBundleVersionCreateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: ({
      bundleId,
      ...req
    }: BundleVersionCreateRequest & { bundleId: string }) =>
      apiRequest<BundleVersionCreateResponse>(
        `/v1/apps/${appId}/bundles/${bundleId}/versions`,
        {
          method: "POST",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["users", "@me", "bundles"] });
      // Apps that installed it are offered the new version.
      client.invalidateQueries({ queryKey: ["bundles"] });
    },
  });
}

export function useBundleDeleteMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (bundleId: string) =>
      apiRequest<BundleDeleteResponse>(`/v1/bundles/${bundleId}`, {
        method: "DELETE",
      }),
    onSuccess: (_, bundleId) => {
      client.invalidateQueries({ queryKey: ["users", "@me", "bundles"] });
      client.invalidateQueries({ queryKey: ["bundles", bundleId] });
    },
  });
}

export function useBundleUpdateMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: ({
      bundleId,
      page,
    }: {
      bundleId: string;
      page: BundleUpdateRequest;
    }) =>
      apiRequest<BundleUpdateResponse>(`/v1/bundles/${bundleId}`, {
        method: "PATCH",
        body: JSON.stringify(page),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: (_, { bundleId }) => {
      client.invalidateQueries({ queryKey: ["users", "@me", "bundles"] });
      // Its link shows the page right away.
      client.invalidateQueries({ queryKey: ["bundles", bundleId] });
    },
  });
}

export function useBundleListingSubmitMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: ({
      bundleId,
      listing,
    }: {
      bundleId: string;
      listing: BundleListingSubmitRequest;
    }) =>
      apiRequest<BundleListingSubmitResponse>(
        `/v1/bundles/${bundleId}/listing`,
        {
          method: "POST",
          body: JSON.stringify(listing),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: (_, { bundleId }) => {
      client.invalidateQueries({ queryKey: ["users", "@me", "bundles"] });
      // The listing becomes its page, which its link shows until it's listed.
      client.invalidateQueries({ queryKey: ["bundles", bundleId] });
    },
  });
}

export function useBundleReviewDecideMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: ({
      reviewId,
      req,
    }: {
      reviewId: string;
      req: BundleReviewDecideRequest;
    }) =>
      apiRequest<BundleReviewDecideResponse>(
        `/v1/admin/bundle-reviews/${reviewId}/decision`,
        {
          method: "POST",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    // Only the list, which drops the decided review and closes it, or has
    // its new ID if it changed since it was loaded.
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["admin", "bundle-reviews"],
        exact: true,
      });
    },
  });
}

// useBundleReviewPrescreenRunMutation has the AI pre-screen screen a pending
// review again.
export function useBundleReviewPrescreenRunMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (reviewId: string) =>
      apiRequest<BundleReviewPrescreenRunResponse>(
        `/v1/admin/bundle-reviews/${reviewId}/prescreen`,
        { method: "POST" }
      ),
    // It may reject it, which moves it to the auto-rejected ones.
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["admin", "bundle-reviews"] });
      client.invalidateQueries({
        queryKey: ["admin", "bundle-reviews-auto-rejected"],
      });
    },
  });
}

// useBundleReviewReopenMutation puts a review the AI pre-screen rejected
// back in the queue.
export function useBundleReviewReopenMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (reviewId: string) =>
      apiRequest<BundleReviewReopenResponse>(
        `/v1/admin/bundle-reviews/${reviewId}/reopen`,
        { method: "POST" }
      ),
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["admin", "bundle-reviews"] });
      client.invalidateQueries({
        queryKey: ["admin", "bundle-reviews-auto-rejected"],
      });
    },
  });
}

export function useBundleReportCreateMutation() {
  return useMutation({
    mutationFn: ({
      bundleId,
      req,
    }: {
      bundleId: string;
      req: BundleReportCreateRequest;
    }) =>
      apiRequest<BundleReportCreateResponse>(
        `/v1/bundles/${bundleId}/reports`,
        {
          method: "POST",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
  });
}

export function useBundleStarMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: ({
      bundleId,
      starred,
    }: {
      bundleId: string;
      starred: boolean;
    }) =>
      apiRequest<BundleStarResponse>(`/v1/bundles/${bundleId}/star`, {
        method: starred ? "PUT" : "DELETE",
      }),
    // The response has the new count, so the cached bundles are updated
    // instead of loading the whole marketplace again.
    onSuccess: (res, { bundleId, starred }) => {
      if (!res.success) return;
      const count = res.data.star_count;
      client.setQueryData<APIResponse<StarredBundleListResponse>>(
        ["users", "@me", "starred-bundles"],
        (old) =>
          old?.success
            ? {
                success: true,
                data: starred
                  ? [bundleId, ...old.data.filter((id) => id !== bundleId)]
                  : old.data.filter((id) => id !== bundleId),
              }
            : old
      );
      client.setQueryData<APIResponse<BundleListResponse>>(["bundles"], (old) =>
        old?.success
          ? {
              success: true,
              data: old.data.map((b) =>
                b?.id === bundleId ? { ...b, star_count: count } : b
              ),
            }
          : old
      );
      client.setQueryData<APIResponse<BundleGetResponse>>(
        ["bundles", bundleId],
        (old) =>
          old?.success
            ? { success: true, data: { ...old.data, star_count: count } }
            : old
      );
    },
  });
}

export function useBundleReportDismissMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (reportId: string) =>
      apiRequest<BundleReportDismissResponse>(
        `/v1/admin/bundle-reports/${reportId}/dismissal`,
        { method: "POST" }
      ),
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["admin", "bundle-reports"] });
    },
  });
}

export function useBundleRemoveMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: ({
      bundleId,
      req,
    }: {
      bundleId: string;
      req: BundleRemoveRequest;
    }) =>
      apiRequest<BundleRemoveResponse>(
        `/v1/admin/bundles/${bundleId}/removal`,
        {
          method: "POST",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["admin"] });
    },
  });
}

// useBundleStaffPickMutation picks a template of a user, or unpicks it.
export function useBundleStaffPickMutation() {
  return useMutation({
    mutationFn: ({ bundleId, picked }: { bundleId: string; picked: boolean }) =>
      apiRequest<BundleStaffPickResponse | BundleStaffPickDeleteResponse>(
        `/v1/admin/bundles/${bundleId}/staff-pick`,
        { method: picked ? "POST" : "DELETE" }
      ),
  });
}

// useUserBadgeGrantCreateMutation gives a user a badge by hand.
export function useUserBadgeGrantCreateMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: UserBadgeGrantCreateRequest) =>
      apiRequest<UserBadgeGrantCreateResponse>(`/v1/admin/user-badges`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["admin", "user-badges"] });
    },
  });
}

export function useUserBadgeGrantDeleteMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: ({ userId, kind }: { userId: string; kind: string }) =>
      apiRequest<UserBadgeGrantDeleteResponse>(
        `/v1/admin/user-badges/${userId}/${kind}`,
        { method: "DELETE" }
      ),
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["admin", "user-badges"] });
    },
  });
}

// useUserBanCreateMutation bans a user from a feature. A ban from the
// marketplace or Kite rejects what they have in review, and one from Kite
// stops their apps.
export function useUserBanCreateMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: UserBanCreateRequest) =>
      apiRequest<UserBanCreateResponse>(`/v1/admin/user-bans`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      // Like deciding, the rejected reviews leave the list without their
      // pages loading again.
      client.invalidateQueries({
        queryKey: ["admin", "bundle-reviews"],
        exact: true,
      });
      client.invalidateQueries({ queryKey: ["admin", "user-bans"] });
    },
  });
}

export function useUserBanDeleteMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: ({ userId, feature }: { userId: string; feature: string }) =>
      apiRequest<UserBanDeleteResponse>(
        `/v1/admin/user-bans/${userId}/${feature}`,
        { method: "DELETE" }
      ),
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["admin", "user-bans"] });
    },
  });
}

export function useBundleListingDeleteMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (bundleId: string) =>
      apiRequest<BundleListingDeleteResponse>(
        `/v1/bundles/${bundleId}/listing`,
        { method: "DELETE" }
      ),
    onSuccess: (_, bundleId) => {
      client.invalidateQueries({ queryKey: ["users", "@me", "bundles"] });
      // Its link shows its page instead of the listing.
      client.invalidateQueries({ queryKey: ["bundles", bundleId] });
    },
  });
}

export function useBundleImportMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: BundleImportRequest) =>
      apiRequest<BundleImportResponse>(`/v1/apps/${appId}/bundle-imports`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => invalidateBundleInstalls(client, appId),
  });
}

// useBundleRestoreMutation adds items of the user's bundle back to the app
// it's made from, after the app deleted them.
export function useBundleRestoreMutation(appId: string, bundleId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: BundleRestoreRequest) =>
      apiRequest<BundleRestoreResponse>(
        `/v1/apps/${appId}/bundles/${bundleId}/restore`,
        {
          method: "POST",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => invalidateBundleInstalls(client, appId),
  });
}

// Installs, imports and restores change the commands, event listeners, messages and
// variables of the app.
function invalidateBundleInstalls(client: QueryClient, appId: string) {
  client.invalidateQueries({
    queryKey: ["apps", appId, "bundle-installs"],
  });
  client.invalidateQueries({ queryKey: ["apps", appId, "commands"] });
  client.invalidateQueries({
    queryKey: ["apps", appId, "event-listeners"],
  });
  client.invalidateQueries({ queryKey: ["apps", appId, "messages"] });
  client.invalidateQueries({ queryKey: ["apps", appId, "variables"] });
  client.invalidateQueries({ queryKey: ["apps", appId], exact: true });
}

export function useEventListenersImportMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: EventListenersImportRequest) =>
      apiRequest<EventListenersImportResponse>(
        `/v1/apps/${appId}/event-listeners/import`,
        {
          method: "POST",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "event-listeners"],
      });
    },
  });
}

export function useEventListenerUpdateMutation(appId: string, eventId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: EventListenerUpdateRequest) =>
      apiRequest<EventListenerUpdateResponse>(
        `/v1/apps/${appId}/event-listeners/${eventId}`,
        {
          method: "PATCH",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "event-listeners"],
      });
    },
  });
}

export function useEventListenerUpdateEnabledMutation(
  appId: string,
  eventId: string
) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: EventListenerUpdateEnabledRequest) =>
      apiRequest<EventListenerUpdateEnabledResponse>(
        `/v1/apps/${appId}/event-listeners/${eventId}/enabled`,
        {
          method: "PUT",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "event-listeners"],
      });
      // The dashboard counts the enabled ones.
      client.invalidateQueries({
        queryKey: ["apps", appId, "entities"],
      });
    },
  });
}

export function useEventListenerWebhookSecretRegenerateMutation(
  appId: string,
  eventId: string
) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: () =>
      apiRequest<EventListenerWebhookSecretRegenerateResponse>(
        `/v1/apps/${appId}/event-listeners/${eventId}/webhook-secret`,
        {
          method: "POST",
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "event-listeners"],
      });
    },
  });
}

export function useEventListenerDeleteMutation(appId: string, eventId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: () =>
      apiRequest<EventListenerDeleteResponse>(
        `/v1/apps/${appId}/event-listeners/${eventId}`,
        {
          method: "DELETE",
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "event-listeners"],
      });
      // Deleting the last item of a template's install deletes the install.
      client.invalidateQueries({
        queryKey: ["apps", appId, "bundle-installs"],
      });
    },
  });
}

export function useAppIntegrationConnectMutation(
  appId: string,
  integrationId: string
) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: AppIntegrationConnectRequest) =>
      apiRequest<AppIntegrationConnectResponse>(
        `/v1/apps/${appId}/integrations/${integrationId}`,
        {
          method: "PUT",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "integrations"],
      });
    },
  });
}

export function useAppIntegrationUpdateMutation(
  appId: string,
  integrationId: string
) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: AppIntegrationUpdateRequest) =>
      apiRequest<AppIntegrationUpdateResponse>(
        `/v1/apps/${appId}/integrations/${integrationId}`,
        {
          method: "PATCH",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "integrations"],
      });
    },
  });
}

export function useAppIntegrationRemoveMutation(
  appId: string,
  integrationId: string
) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: () =>
      apiRequest<AppIntegrationRemoveResponse>(
        `/v1/apps/${appId}/integrations/${integrationId}`,
        {
          method: "DELETE",
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "integrations"],
      });
    },
  });
}

export function useAppSecretCreateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: AppSecretCreateRequest) =>
      apiRequest<AppSecretCreateResponse>(`/v1/apps/${appId}/secrets`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "secrets"],
      });
    },
  });
}

export function useAppSecretUpdateMutation(appId: string, secretId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: AppSecretUpdateRequest) =>
      apiRequest<AppSecretUpdateResponse>(
        `/v1/apps/${appId}/secrets/${secretId}`,
        {
          method: "PATCH",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "secrets"],
      });
    },
  });
}

export function useAppSecretDeleteMutation(appId: string, secretId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: () =>
      apiRequest<AppSecretDeleteResponse>(
        `/v1/apps/${appId}/secrets/${secretId}`,
        {
          method: "DELETE",
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "secrets"],
      });
    },
  });
}

export function useVariableCreateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: VariableCreateRequest) =>
      apiRequest<VariableCreateResponse>(`/v1/apps/${appId}/variables`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "variables"],
      });
    },
  });
}

export function useVariablesImportMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: VariablesImportRequest) =>
      apiRequest<VariablesImportResponse>(
        `/v1/apps/${appId}/variables/import`,
        {
          method: "POST",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "variables"],
      });
    },
  });
}

export function useVariableUpdateMutation(appId: string, variableId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: VariableUpdateRequest) =>
      apiRequest<VariableUpdateResponse>(
        `/v1/apps/${appId}/variables/${variableId}`,
        {
          method: "PATCH",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "variables"],
      });
    },
  });
}

export function useVariableDeleteMutation(appId: string, variableId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: () =>
      apiRequest<VariableDeleteResponse>(
        `/v1/apps/${appId}/variables/${variableId}`,
        {
          method: "DELETE",
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "variables"],
      });
      // Deleting the last item of a template's install deletes the install.
      client.invalidateQueries({
        queryKey: ["apps", appId, "bundle-installs"],
      });
    },
  });
}

export function useVariableValueSetMutation(appId: string, variableId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: VariableValueSetRequest) =>
      apiRequest<VariableValueSetResponse>(
        `/v1/apps/${appId}/variables/${variableId}/values`,
        {
          method: "PUT",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "variables"],
      });
    },
  });
}

export function useVariableValueDeleteMutation(
  appId: string,
  variableId: string
) {
  const client = useQueryClient();

  return useMutation({
    // A null scope is the value of an unscoped variable.
    mutationFn: (scope: string | null) =>
      apiRequest<VariableValueDeleteResponse>(
        `/v1/apps/${appId}/variables/${variableId}/values?${new URLSearchParams(
          { scope: scope ?? "" }
        )}`,
        {
          method: "DELETE",
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "variables"],
      });
    },
  });
}

export function useMessageCreateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: MessageCreateRequest) =>
      apiRequest<MessageCreateResponse>(`/v1/apps/${appId}/messages`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "messages"],
      });
    },
  });
}

export function useMessagesImportMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: MessagesImportRequest) =>
      apiRequest<MessagesImportResponse>(`/v1/apps/${appId}/messages/import`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "messages"],
      });
    },
  });
}

export function useMessageUpdateMutation(appId: string, messageId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: MessageUpdateRequest) =>
      apiRequest<MessageUpdateResponse>(
        `/v1/apps/${appId}/messages/${messageId}`,
        {
          method: "PATCH",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "messages"],
      });
    },
  });
}

// useMessageDataUpdateMutation changes only what a message says, for apps on
// the Kite bot.
export function useMessageDataUpdateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: ({
      messageId,
      ...req
    }: MessageDataUpdateRequest & { messageId: string }) =>
      apiRequest<MessageDataUpdateResponse>(
        `/v1/apps/${appId}/messages/${messageId}/data`,
        {
          method: "PUT",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "messages"],
      });
    },
  });
}

export function useMessageDeleteMutation(appId: string, messageId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: () =>
      apiRequest<MessageDeleteResponse>(
        `/v1/apps/${appId}/messages/${messageId}`,
        {
          method: "DELETE",
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "messages"],
      });
      // Deleting the last item of a template's install deletes the install.
      client.invalidateQueries({
        queryKey: ["apps", appId, "bundle-installs"],
      });
    },
  });
}

// useMessageInstanceCreateMutation sends message templates, which one is part
// of the request.
export function useMessageInstanceCreateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: ({
      messageId,
      ...req
    }: MessageInstanceCreateRequest & { messageId: string }) =>
      apiRequest<MessageInstanceCreateResponse>(
        `/v1/apps/${appId}/messages/${messageId}/instances`,
        {
          method: "POST",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: (_, { messageId }) => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "messages", messageId, "instances"],
      });
    },
  });
}

export function useMessageInstanceUpdateMutation(
  appId: string,
  messageId: string,
  instanceId: number
) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: MessageInstanceUpdateRequest) =>
      apiRequest<MessageInstanceUpdateResponse>(
        `/v1/apps/${appId}/messages/${messageId}/instances/${instanceId}`,
        {
          method: "PUT",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "messages", messageId, "instances"],
      });
    },
  });
}

export function useMessageInstanceDeleteMutation(
  appId: string,
  messageId: string,
  instanceId: number
) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: () =>
      apiRequest<MessageInstanceDeleteResponse>(
        `/v1/apps/${appId}/messages/${messageId}/instances/${instanceId}`,
        {
          method: "DELETE",
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "messages", messageId, "instances"],
      });
    },
  });
}

export function useAppStateGuildLeaveMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (guildId: string) =>
      apiRequest<StateGuildLeaveResponse>(
        `/v1/apps/${appId}/state/guilds/${guildId}`,
        {
          method: "DELETE",
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "state", "guilds"],
      });
    },
  });
}

export function useAppStateGuildProfileUpdateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: ({
      guildId,
      ...req
    }: StateGuildProfileUpdateRequest & { guildId: string }) =>
      apiRequest<StateGuildProfileUpdateResponse>(
        `/v1/apps/${appId}/state/guilds/${guildId}/profile`,
        {
          method: "PATCH",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: (_, { guildId }) => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "state", "guilds", guildId, "profile"],
      });
    },
  });
}

export function useAppStateUserUpdateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: StateUserUpdateRequest) =>
      apiRequest<StateUserUpdateResponse>(`/v1/apps/${appId}/state/user`, {
        method: "PATCH",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: (res, req) => {
      if (res.success) {
        client.setQueryData(["apps", appId, "state", "user"], res);
        // The app has the avatar the service stored.
        if (req.avatar !== undefined) {
          client.invalidateQueries({ queryKey: ["apps", appId], exact: true });
          client.invalidateQueries({ queryKey: ["apps"], exact: true });
        }
      }
    },
  });
}

/** Uploads a file as an asset. "sounds" converts an audio file to a sound for Play audio. */
export function useAssetCreateMutation(appId: string, kind?: "sounds") {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (file: File) => {
      const body = new FormData();
      body.append("file", file);

      const path = kind ? `/assets/${kind}` : "/assets";
      return apiRequest<AssetCreateResponse>(`/v1/apps/${appId}${path}`, {
        method: "POST",
        body,
      });
    },
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "assets"],
      });
    },
  });
}

export function useAppCollaboratorCreateMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: AppCollaboratorCreateRequest) =>
      apiRequest<AppCollaboratorCreateResponse>(
        `/v1/apps/${appId}/collaborators`,
        {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
          },
          body: JSON.stringify(req),
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "collaborators"],
      });
    },
  });
}

export function useAppCollaboratorDeleteMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (collaboratorId: string) =>
      apiRequest<AppCollaboratorDeleteResponse>(
        `/v1/apps/${appId}/collaborators/${collaboratorId}`,
        {
          method: "DELETE",
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "collaborators"],
        exact: true,
      });
      // The user might have left the app
      client.invalidateQueries({
        queryKey: ["apps"],
        exact: true,
      });
    },
  });
}

export function useAppCollaboratorInviteDeleteMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (discordUsername: string) =>
      apiRequest<AppCollaboratorInviteDeleteResponse>(
        `/v1/apps/${appId}/collaborators/invites/${encodeURIComponent(
          discordUsername
        )}`,
        {
          method: "DELETE",
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "collaborators", "invites"],
      });
    },
  });
}

export function useCheckoutCreateMutation(appId: string) {
  return useMutation({
    mutationFn: (req: BillingCheckoutRequest) => {
      return apiRequest<BillingCheckoutResponse>(
        `/v1/apps/${appId}/billing/checkout`,
        {
          method: "POST",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      );
    },
  });
}

export function useAppSubscriptionPlanUpdateMutation(
  appId: string,
  subscriptionId: string
) {
  return useMutation({
    mutationFn: (req: SubscriptionPlanUpdateRequest) =>
      apiRequest<SubscriptionPlanUpdateResponse>(
        `/v1/apps/${appId}/billing/subscriptions/${subscriptionId}/plan`,
        {
          method: "PUT",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "subscriptions"],
      });
      client.invalidateQueries({
        queryKey: ["apps", appId, "billing", "features"],
      });
    },
  });
}

export function useAppSubscriptionCreditAddonUpdateMutation(
  appId: string,
  subscriptionId: string
) {
  return useMutation({
    mutationFn: (req: SubscriptionCreditAddonUpdateRequest) =>
      apiRequest<SubscriptionCreditAddonUpdateResponse>(
        `/v1/apps/${appId}/billing/subscriptions/${subscriptionId}/credit-addon`,
        {
          method: "PUT",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "subscriptions"],
      });
      client.invalidateQueries({
        queryKey: ["apps", appId, "billing", "features"],
      });
    },
  });
}

export function useAppSubscriptionCreditAddonPreviewMutation(
  appId: string,
  subscriptionId: string
) {
  return useMutation({
    mutationFn: (req: SubscriptionCreditAddonPreviewRequest) =>
      apiRequest<SubscriptionCreditAddonPreviewResponse>(
        `/v1/apps/${appId}/billing/subscriptions/${subscriptionId}/credit-addon/preview`,
        {
          method: "POST",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
  });
}

export function useAppSubscriptionMoveMutation(
  appId: string,
  subscriptionId: string
) {
  return useMutation({
    mutationFn: () =>
      apiRequest<SubscriptionMoveResponse>(
        `/v1/apps/${appId}/billing/subscriptions/${subscriptionId}/move`,
        {
          method: "POST",
        }
      ),
  });
}

export function useAppSubscriptionResumeMutation(
  appId: string,
  subscriptionId: string
) {
  return useMutation({
    mutationFn: () =>
      apiRequest<SubscriptionResumeResponse>(
        `/v1/apps/${appId}/billing/subscriptions/${subscriptionId}/resume`,
        {
          method: "POST",
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "subscriptions"],
      });
      client.invalidateQueries({
        queryKey: ["apps", appId, "billing", "features"],
      });
    },
  });
}

// useSubscriptionMoveLinkMutation opens the move checkout from a link sent to
// the owner, without logging in.
export function useSubscriptionMoveLinkMutation() {
  return useMutation({
    mutationFn: (req: SubscriptionMoveLinkRequest) =>
      apiRequest<SubscriptionMoveResponse>(`/v1/billing/move-link`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
  });
}

export function useAppSubscriptionManageMutation(subscriptionId: string) {
  return useMutation({
    mutationFn: () =>
      apiRequest<SubscriptionManageResponse>(
        `/v1/billing/subscriptions/${subscriptionId}/manage`,
        {
          method: "POST",
        }
      ),
  });
}

export function usePluginInstanceCreateMutation(appId: string) {
  return useMutation({
    mutationFn: (req: PluginInstanceCreateRequest) =>
      apiRequest<PluginInstanceCreateResponse>(`/v1/apps/${appId}/plugins`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "plugins"],
      });
      client.invalidateQueries({ queryKey: ["apps", appId], exact: true });
    },
  });
}

export function usePluginInstanceUpdateMutation(
  appId: string,
  pluginId: string
) {
  return useMutation({
    mutationFn: (req: PluginInstanceUpdateRequest) =>
      apiRequest<PluginInstanceUpdateResponse>(
        `/v1/apps/${appId}/plugins/${pluginId}`,
        {
          method: "PATCH",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
    onSuccess: () => {
      client.invalidateQueries({
        queryKey: ["apps", appId, "plugins"],
      });
      client.invalidateQueries({ queryKey: ["apps", appId], exact: true });
    },
  });
}

export function useCommandsDeployMutation(appId: string) {
  return useMutation({
    mutationFn: () =>
      apiRequest<CommandsDeployResponse>(`/v1/apps/${appId}/commands/deploy`, {
        method: "POST",
      }),
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["apps", appId], exact: true });
    },
  });
}

export function useShareCodeCreateMutation(appId: string) {
  return useMutation({
    mutationFn: (req: ShareCodeCreateRequest) =>
      apiRequest<ShareCodeCreateResponse>(`/v1/apps/${appId}/share-codes`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
  });
}

// A mutation rather than a query because it's only run on submit.
export function useShareCodeResolveMutation() {
  return useMutation({
    mutationFn: (code: string) =>
      apiRequest<ShareCodeGetResponse>(
        `/v1/share-codes/${encodeURIComponent(code)}`
      ),
  });
}

export function useHTTPRequestTestMutation(appId: string) {
  return useMutation({
    mutationFn: (req: HTTPRequestTestRequest) =>
      apiRequest<HTTPRequestTestResponse>(
        `/v1/apps/${appId}/test-http-request`,
        {
          method: "POST",
          body: JSON.stringify(req),
          headers: {
            "Content-Type": "application/json",
          },
        }
      ),
  });
}

// The path of what a test runs, like "commands/<id>".
export function useFlowTestMutation(appId: string) {
  return useMutation({
    mutationFn: ({ path, req }: { path: string; req: FlowTestRequest }) =>
      apiRequest<FlowTestResponse>(`/v1/apps/${appId}/${path}/test`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
  });
}

export function useFlowAIChatMutation(appId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: ({
      req,
      signal,
    }: {
      req: FlowAIChatRequest;
      signal?: AbortSignal;
    }) =>
      apiRequest<FlowAIChatResponse>(`/v1/apps/${appId}/flow-ai/chat`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
        signal,
      }),
    onSuccess: (res) => {
      if (res.success) {
        client.setQueryData(flowAIUsageQueryKey(appId), {
          success: true,
          data: res.data.usage,
        });
      } else {
        // Answers that couldn't be used count too.
        client.invalidateQueries({ queryKey: flowAIUsageQueryKey(appId) });
      }
    },
  });
}

export function useAPITokenCreateMutation() {
  const client = useQueryClient();

  return useMutation({
    mutationFn: (req: APITokenCreateRequest) =>
      apiRequest<APITokenCreateResponse>(`/v1/users/@me/api-tokens`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["users", "@me", "api-tokens"] });
    },
  });
}

export function useAPITokenDeleteMutation(tokenId: string) {
  const client = useQueryClient();

  return useMutation({
    mutationFn: () =>
      apiRequest<APITokenDeleteResponse>(
        `/v1/users/@me/api-tokens/${tokenId}`,
        { method: "DELETE" }
      ),
    onSuccess: () => {
      client.invalidateQueries({ queryKey: ["users", "@me", "api-tokens"] });
    },
  });
}

// useOAuthAuthorizeMutation approves or denies an OAuth client, with its
// authorization request as the query string, and returns where to send the
// user back to it. The client's token is only made when it gets it with the
// code.
export function useOAuthAuthorizeMutation(query: string) {
  return useMutation({
    mutationFn: (req: OAuthAuthorizeRequest) =>
      apiRequest<OAuthAuthorizeResponse>(`/v1/oauth/authorize?${query}`, {
        method: "POST",
        body: JSON.stringify(req),
        headers: {
          "Content-Type": "application/json",
        },
      }),
  });
}
