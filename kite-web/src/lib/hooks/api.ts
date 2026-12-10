import { useRouter } from "next/router";
import { useEffect } from "react";
import {
  useAppCollaboratorInvitesQuery,
  useAppCollaboratorsQuery,
  useAppEmojisQuery,
  useAppEntitiesQuery,
  useAppQuery,
  useAppsQuery,
  useAppStateGuildChannelsQuery,
  useAppStateGuildRolesQuery,
  useAppStateEmojisQuery,
  useAppStateGuildsQuery,
  useAppSubscriptionsQuery,
  useBillingPlansQuery,
  useBillingSaleQuery,
  useBillingCreditAddonQuery,
  useCommandQuery,
  useCommandsQuery,
  useEventListenerQuery,
  useEventListenersQuery,
  useBundleInstallsQuery,
  useOpenBundleReportsQuery,
  useUserBadgeGrantsQuery,
  useUserBansQuery,
  usePendingBundleReviewsQuery,
  useAutoRejectedBundleReviewsQuery,
  useUserBundlesQuery,
  useAppFeaturesQuery,
  useFlowAIUsageQuery,
  useLogEntriesQuery,
  useLogSummaryQuery,
  useMessageInstancesQuery,
  useMessageQuery,
  useMessagesQuery,
  useUsageCreditsByDayQuery,
  useUsageCreditsByTypeQuery,
  useUsageCreditsQuery,
  useUserQuery,
  useVariableQuery,
  useVariablesQuery,
  useAppSecretsQuery,
  useAppIntegrationsQuery,
  usePluginsQuery,
  usePluginInstanceQuery,
  usePluginInstancesQuery,
  useStorageOverviewQuery,
} from "../api/queries";
import { APIResponse } from "../api/response";
import {
  AppCollaboratorInviteListResponse,
  AppCollaboratorListResponse,
  AppEmojiListResponse,
  AppEntityListResponse,
  AppGetResponse,
  AppListResponse,
  BillingPlan,
  BillingPlanListResponse,
  CommandGetResponse,
  CommandListResponse,
  EventListenerGetResponse,
  EventListenerListResponse,
  BundleInstallListResponse,
  UserBundleListResponse,
  FeaturesGetResponse,
  FlowAIUsageGetResponse,
  LogSummaryGetResponse,
  MessageGetResponse,
  MessageInstanceListResponse,
  MessageListResponse,
  PluginInstanceGetResponse,
  PluginInstanceListResponse,
  PluginListResponse,
  StateGuildChannelListResponse,
  StateGuildRoleListResponse,
  StateEmojiListResponse,
  StateGuildListResponse,
  StorageOverviewGetResponse,
  SubscriptionListResponse,
  UsageByDayListResponse,
  UsageByTypeListResponse,
  UsageCreditsGetResponse,
  UserGetResponse,
  VariableGetResponse,
  VariableListResponse,
  AppSecretListResponse,
  AppIntegrationListResponse,
} from "../types/wire.gen";
import { useAppId, usePluginId } from "./params";

export function useResponseData<T>(
  {
    data,
  }: {
    data?: APIResponse<T>;
  },
  callback?: (res: APIResponse<T>) => void
): T | undefined {
  useEffect(() => {
    if (data !== undefined && callback) {
      callback(data);
    }
  }, [data, callback]);

  return data?.success ? data.data : undefined;
}

export function useUser(
  callback?: (res: APIResponse<UserGetResponse>) => void
) {
  const query = useUserQuery();
  return useResponseData(query, callback);
}

export function useApps(
  callback?: (res: APIResponse<AppListResponse>) => void
) {
  const query = useAppsQuery();
  return useResponseData(query, callback);
}

export function useApp(callback?: (res: APIResponse<AppGetResponse>) => void) {
  const router = useRouter();

  const query = useAppQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

// useSharedBot is whether the app runs on the Kite bot, which only runs the
// official templates it adds, instead of a custom bot.
export function useSharedBot() {
  return useApp()?.bot_type === "shared";
}

export function useAppEntities(
  callback?: (res: APIResponse<AppEntityListResponse>) => void
) {
  const router = useRouter();

  const query = useAppEntitiesQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useAppEmojis(
  callback?: (res: APIResponse<AppEmojiListResponse>) => void
) {
  const router = useRouter();

  const query = useAppEmojisQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useCommands(
  callback?: (res: APIResponse<CommandListResponse>) => void
) {
  const router = useRouter();

  const query = useCommandsQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useCommand(
  callback?: (res: APIResponse<CommandGetResponse>) => void
) {
  const router = useRouter();

  const query = useCommandQuery(
    router.query.appId as string,
    router.query.cmdId as string
  );
  return useResponseData(query, callback);
}

export function usePendingBundleReviews() {
  return useResponseData(usePendingBundleReviewsQuery());
}

export function useAutoRejectedBundleReviews() {
  return useResponseData(useAutoRejectedBundleReviewsQuery());
}

export function useOpenBundleReports() {
  return useResponseData(useOpenBundleReportsQuery());
}

export function useUserBans() {
  return useResponseData(useUserBansQuery());
}

export function useUserBadgeGrants() {
  return useResponseData(useUserBadgeGrantsQuery());
}

export function useUserBundles(
  callback?: (res: APIResponse<UserBundleListResponse>) => void
) {
  const query = useUserBundlesQuery();
  return useResponseData(query, callback);
}

export function useBundleInstalls(
  callback?: (res: APIResponse<BundleInstallListResponse>) => void
) {
  const router = useRouter();

  const query = useBundleInstallsQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useEventListeners(
  callback?: (res: APIResponse<EventListenerListResponse>) => void
) {
  const router = useRouter();

  const query = useEventListenersQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useEventListener(
  callback?: (res: APIResponse<EventListenerGetResponse>) => void
) {
  const router = useRouter();

  const query = useEventListenerQuery(
    router.query.appId as string,
    router.query.eventId as string
  );
  return useResponseData(query, callback);
}

export function useVariables(
  callback?: (res: APIResponse<VariableListResponse>) => void
) {
  const router = useRouter();

  const query = useVariablesQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useAppIntegrations(
  callback?: (res: APIResponse<AppIntegrationListResponse>) => void
) {
  const router = useRouter();

  const query = useAppIntegrationsQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useAppSecrets(
  callback?: (res: APIResponse<AppSecretListResponse>) => void
) {
  const router = useRouter();

  const query = useAppSecretsQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useVariable(
  callback?: (res: APIResponse<VariableGetResponse>) => void
) {
  const router = useRouter();

  const query = useVariableQuery(
    router.query.appId as string,
    router.query.variableId as string
  );
  return useResponseData(query, callback);
}

export function useMessages(
  callback?: (res: APIResponse<MessageListResponse>) => void
) {
  const router = useRouter();

  const query = useMessagesQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useMessage(
  callback?: (res: APIResponse<MessageGetResponse>) => void
) {
  const router = useRouter();

  const query = useMessageQuery(
    router.query.appId as string,
    router.query.messageId as string
  );
  return useResponseData(query, callback);
}

export function useMessageInstances(
  { sentBy, enabled }: { sentBy?: "flow"; enabled?: boolean } = {},
  callback?: (res: APIResponse<MessageInstanceListResponse>) => void
) {
  const router = useRouter();

  const query = useMessageInstancesQuery(
    router.query.appId as string,
    router.query.messageId as string,
    sentBy,
    enabled
  );
  return useResponseData(query, callback);
}

export function useLogSummary(
  callback?: (res: APIResponse<LogSummaryGetResponse>) => void
) {
  const router = useRouter();

  const query = useLogSummaryQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useUsageCredits(
  callback?: (res: APIResponse<UsageCreditsGetResponse>) => void
) {
  const router = useRouter();

  const query = useUsageCreditsQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useUsageCreditsByDay(
  callback?: (res: APIResponse<UsageByDayListResponse>) => void
) {
  const router = useRouter();

  const query = useUsageCreditsByDayQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useUsageCreditsByType(
  callback?: (res: APIResponse<UsageByTypeListResponse>) => void
) {
  const router = useRouter();

  const query = useUsageCreditsByTypeQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useAppStateGuilds(
  callback?: (res: APIResponse<StateGuildListResponse>) => void
) {
  const router = useRouter();

  const query = useAppStateGuildsQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useAppStateGuild(guildId: string | null) {
  const router = useRouter();

  const query = useAppStateGuildsQuery(router.query.appId as string);
  const data = useResponseData(query);

  return data?.find((g) => g!.id === guildId);
}

export function useAppStateEmojis(
  callback?: (res: APIResponse<StateEmojiListResponse>) => void
) {
  const router = useRouter();
  const query = useAppStateEmojisQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useAppStateGuildRoles(
  guildId: string | null,
  callback?: (res: APIResponse<StateGuildRoleListResponse>) => void
) {
  const router = useRouter();

  const query = useAppStateGuildRolesQuery(
    router.query.appId as string,
    guildId
  );
  return useResponseData(query, callback);
}

export function useAppStateGuildChannels(
  guildId: string | null,
  callback?: (res: APIResponse<StateGuildChannelListResponse>) => void
) {
  const router = useRouter();

  const query = useAppStateGuildChannelsQuery(
    router.query.appId as string,
    guildId
  );
  return useResponseData(query, callback);
}

export function useAppStateGuildChannel(
  guildId: string | null,
  channelId: string | null
) {
  const router = useRouter();

  const query = useAppStateGuildChannelsQuery(
    router.query.appId as string,
    guildId
  );
  const data = useResponseData(query);

  return data?.find((c) => c!.id === channelId);
}

export function useAppCollaborators(
  callback?: (res: APIResponse<AppCollaboratorListResponse>) => void
) {
  const router = useRouter();

  const query = useAppCollaboratorsQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useAppCollaboratorInvites(
  callback?: (res: APIResponse<AppCollaboratorInviteListResponse>) => void
) {
  const router = useRouter();

  const query = useAppCollaboratorInvitesQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useAppSubscriptions(
  callback?: (res: APIResponse<SubscriptionListResponse>) => void
) {
  const router = useRouter();

  const query = useAppSubscriptionsQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

export function useBillingPlans(
  callback?: (res: APIResponse<BillingPlanListResponse>) => void
) {
  const query = useBillingPlansQuery();
  return useResponseData(query, callback);
}

// useBillingSale is the sale that runs now, if there is one.
export function useBillingSale() {
  return useResponseData(useBillingSaleQuery())?.sale ?? undefined;
}

// useBillingCreditAddon is the extra credits sold on top of plans.
export function useBillingCreditAddon() {
  return useResponseData(useBillingCreditAddonQuery());
}

export function useFlowAIUsage(
  callback?: (res: APIResponse<FlowAIUsageGetResponse>) => void
) {
  const query = useFlowAIUsageQuery(useAppId());
  return useResponseData(query, callback);
}

export function useAppFeatures(
  callback?: (res: APIResponse<FeaturesGetResponse>) => void
) {
  const router = useRouter();

  const query = useAppFeaturesQuery(router.query.appId as string);
  return useResponseData(query, callback);
}

// useAppPlan returns the plan of the app's active subscription, falling back
// to the default plan when there is none.
export function useAppPlan() {
  const subscriptions = useAppSubscriptions();
  const plans = useBillingPlans();
  if (!subscriptions || !plans) return undefined;

  const activePlanIds = subscriptions
    .filter((s) => s!.active)
    .map((s) => s!.plan_id);

  return (
    plans.find((p) => activePlanIds.includes(p!.id)) ??
    plans.find((p) => p!.default)
  );
}

// useFeaturePlan returns the cheapest plan that includes a feature, to name it
// where the feature is locked.
export function useFeaturePlan(feature: keyof FeaturesGetResponse | undefined) {
  const plans = useBillingPlans();
  if (!feature) return undefined;
  const key = `feature_${feature}` as keyof BillingPlan;

  return plans
    ?.filter((p): p is BillingPlan => !!p && !p.hidden && !!p[key])
    .sort((a, b) => a.price - b.price)[0];
}

// useMoreCreditsPlan returns the cheapest plan with more credits than the
// app's, to name it where credits run low.
export function useMoreCreditsPlan() {
  const plans = useBillingPlans();
  const credits = useAppFeature((f) => f.usage_credits_per_month);
  if (credits === undefined) return undefined;

  return plans
    ?.filter(
      (p): p is BillingPlan =>
        !!p && !p.hidden && p.feature_usage_credits_per_month > credits
    )
    .sort((a, b) => a.price - b.price)[0];
}

export function useAppFeature<T>(
  accessor: (features: FeaturesGetResponse) => T
): T | undefined {
  const features = useAppFeatures();
  return features ? accessor(features) : undefined;
}

export function usePlugins(
  callback?: (res: APIResponse<PluginListResponse>) => void
) {
  const query = usePluginsQuery();
  return useResponseData(query, callback);
}

export function usePlugin(
  callback?: (res: APIResponse<PluginListResponse>) => void
) {
  const plugins = usePlugins(callback);
  const pluginId = usePluginId();
  return plugins?.find((p) => p!.id === pluginId);
}

export function usePluginInstances(
  callback?: (res: APIResponse<PluginInstanceListResponse>) => void
) {
  const query = usePluginInstancesQuery(useAppId());
  return useResponseData(query, callback);
}

export function usePluginInstance(
  callback?: (res: APIResponse<PluginInstanceGetResponse>) => void
) {
  const query = usePluginInstanceQuery(useAppId(), usePluginId());
  return useResponseData(query, callback);
}

export interface FlowLogEntriesFilter {
  commandId?: string;
  eventId?: string;
  messageId?: string;
}

// The latest runs of a flow, shown in the flow editor.
export function useFlowLogEntries(filter: FlowLogEntriesFilter) {
  const query = useLogEntriesQuery(useAppId(), {
    ...filter,
    limit: 10,
    refetchInterval: 10000,
    // Without a filter these would be the logs of the whole app.
    enabled: !!(filter.commandId || filter.eventId || filter.messageId),
  });
  return useResponseData(query);
}

export function useStorageOverview(
  callback?: (res: APIResponse<StorageOverviewGetResponse>) => void
) {
  const query = useStorageOverviewQuery(useAppId());
  return useResponseData(query, callback);
}
