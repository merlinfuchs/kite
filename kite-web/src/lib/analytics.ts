import env from "@/lib/env/client";

// Page views are tracked on their own.
export type AnalyticsEvent =
  // The onboarding funnel, from signing up to the first command running in
  // Discord.
  | "sign_up"
  | "app_create_opened"
  // Which bot the app runs on, the Kite bot or a custom one.
  | "app_create_kind"
  // Back from Discord after adding the Kite bot with an install link.
  | "kite_bot_added"
  | "kite_bot_look_changed"
  | "app_switched_to_custom"
  | "app_create_step"
  | "app_create_failed"
  | "app_create_portal_opened"
  | "app_created"
  | "setup_step_done"
  | "setup_checklist_dismissed"
  | "command_created"
  | "token_updated"
  | "commands_synced"
  // The flow editor.
  | "block_added"
  | "blocks_pasted"
  | "note_added"
  | "flow_ai_opened"
  | "flow_ai_prompt_sent"
  | "flow_ai_prompt_answered"
  | "flow_ai_prompt_failed"
  | "flow_ai_build_clicked"
  | "flow_ai_template_suggested"
  | "flow_ai_template_opened"
  | "flow_ai_changes_kept"
  | "flow_ai_changes_undone"
  | "flow_ai_limit_reached"
  | "command_saved"
  | "event_listener_saved"
  | "flow_save_failed"
  // Everything else in an app.
  | "event_listener_created"
  | "message_created"
  | "message_saved"
  | "message_sent"
  | "template_added"
  | "template_updated"
  | "template_removed"
  | "variable_created"
  | "secret_created"
  | "api_token_created"
  | "plugin_enabled"
  | "integration_enabled"
  | "collaborator_added"
  | "flow_exported"
  | "bundle_imported"
  | "app_deleted"
  | "dashboard_install_clicked"
  // Premium.
  | "upsell_shown"
  | "upsell_clicked"
  | "checkout_started"
  | "checkout_completed"
  | "plan_switched"
  | "credit_addon_changed"
  // Moving a Lemon Squeezy subscription to Paddle.
  | "subscription_move_started"
  | "subscription_moved";

type Properties = Record<string, string | number | boolean>;

export const appPageParams: Record<string, string> = {
  bundles: "[bundleId]",
  commands: "[cmdId]",
  events: "[eventId]",
  marketplace: "[templateId]",
  messages: "[messageId]",
  schedules: "[eventId]",
  variables: "[variableId]",
  webhooks: "[eventId]",
};

// Pages whose query is a secret, like the token of a link to move a
// subscription, which works without logging in.
const secretQueryPages = ["/billing/move"];

// With IDs every app would have its own pages in OpenPanel. The app is in the
// groups of each event instead. Pages outside of apps, like templates, keep
// them.
export function withoutIds(url: string, origin: string) {
  if (url.startsWith(origin)) {
    const path = url.slice(origin.length).split(/[?#]/)[0];
    if (secretQueryPages.includes(path)) return origin + path;
  }
  if (!url.startsWith(`${origin}/apps/`)) return url;

  // Without the query and hash, which can have IDs too.
  const segments = url.slice(origin.length).split(/[?#]/)[0].split("/");
  if (!segments[2]) return url;

  segments[2] = "[appId]";
  if (Object.hasOwn(appPageParams, segments[3]) && segments[4]) {
    segments[4] = appPageParams[segments[3]];
  }

  return origin + segments.join("/");
}

async function createOpenPanel(clientId: string) {
  const { OpenPanel } = await import("@openpanel/web");
  const op = new OpenPanel({
    clientId,
    apiUrl: "/ops",
    trackScreenViews: true,
    trackOutgoingLinks: true,
    // Every event passes the filter before it's queued or sent, including the
    // SDK's own page views and link clicks. Identifying sends the referrer too.
    filter: (event) => {
      const properties =
        (event.type === "track" || event.type === "identify") &&
        event.payload.properties;
      if (properties) {
        for (const key of ["__path", "__referrer"]) {
          if (typeof properties[key] === "string") {
            properties[key] = withoutIds(properties[key], location.origin);
          }
        }
        // The ref of the current app isn't the user's, see setAppRef.
        if (event.type === "identify") delete properties.ref;
      }
      return true;
    },
  });

  // The SDK posts everything to apiUrl + "/track", which blockers match. Caddy
  // proxies /ops itself to OpenPanel's track endpoint.
  const fetch = op.api.fetch.bind(op.api);
  op.api.fetch = (path, data, options) =>
    fetch(path === "/track" ? "" : path, data, options);

  return op;
}

// Loaded after the page, since the SDK bundles rrweb for session replays.
export const openPanel =
  env.NEXT_PUBLIC_OPENPANEL_CLIENT_ID && typeof window !== "undefined"
    ? createOpenPanel(env.NEXT_PUBLIC_OPENPANEL_CLIENT_ID)
    : null;

export function track(event: AnalyticsEvent, properties?: Properties) {
  openPanel?.then((op) => op.track(event, properties));
}

// Events are grouped by the app they happen in, so features can be counted by
// apps and not only by users. The user is linked to the app once identified.
export function setAppGroup(appId: string | undefined, identified: boolean) {
  openPanel?.then((op) => {
    // setGroup adds to the groups of every following event, which must only
    // be the current app.
    op.groups = appId ? [appId] : [];
    if (appId && identified) op.setGroup(appId);
  });
}

// setAppRef adds where the current app came from, like "xenon", to every
// following event, so funnels can be split by it. Undefined removes it.
export function setAppRef(ref: string | undefined) {
  openPanel?.then((op) => op.setGlobalProperties({ ref }));
}

export function updateAppGroup(
  app: { id: string; name: string },
  properties: Properties
) {
  openPanel?.then((op) =>
    op.upsertGroup({ id: app.id, type: "app", name: app.name, properties })
  );
}
