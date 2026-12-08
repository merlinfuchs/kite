---
sidebar_position: 37.051
---

import EmbedFlowNode from "../../../../src/components/EmbedFlowNode";
import NodeInfoExplorer from "../../../../src/components/NodeInfoExplorer";

# Get Bloxlink members

<EmbedFlowNode type="action_bloxlink_member_list" />

The `Get Bloxlink members` block does the opposite of [Get Bloxlink user](./action_bloxlink_user_get.md). It takes a Roblox user and finds the members of your server who verified as them with the [Bloxlink](https://blox.link) bot.

Set the Roblox user by ID or username, or use the result of [Get Roblox user](./action_roblox_user_get.md). The result has `user_id`, the Discord ID of the first member who verified as the user, and `user_ids` with all of them, since more than one Discord account can verify as the same Roblox account. Use `user_id` in blocks that take a user, like [Add role to member](./action_member_role_add.md).

If no member of the server verified as the user, or no Roblox user has the username, the result is empty. Check it with a [Comparison Condition](../controls/control_condition_compare.md) block.

It needs the [Bloxlink integration](../../integrations.md), enabled with your server's API key from the Bloxlink dashboard. Bloxlink's server keys only work for their own server, so the block looks in the server the flow runs in, unless you set another server ID.

<NodeInfoExplorer type="action_bloxlink_member_list" />
