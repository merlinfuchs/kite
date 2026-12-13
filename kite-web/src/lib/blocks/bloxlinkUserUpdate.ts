import { guildTargetSetting, userTargetSetting } from "./fields";
import { BlockDefinition } from "./types";

// Bloxlink applies the changes after it answers and doesn't say what changed,
// so the block has no result.
export const bloxlinkUserUpdate: BlockDefinition = {
  type: "action_bloxlink_user_update",
  id_prefix: "bloxlink",
  title: "Update Bloxlink user",
  description:
    "Update a member's roles and nickname with Bloxlink, like they ran /verify",
  icon: "refresh-cw",
  category: "Roblox",
  requires: ["bloxlink"],
  credits: 1,
  strict_settings: true,
  fields: [userTargetSetting, guildTargetSetting],
  run: { kind: "custom" },
};
