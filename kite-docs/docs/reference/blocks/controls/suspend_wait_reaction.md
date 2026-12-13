---
sidebar_position: 46
---

import EmbedFlowNode from "../../../../src/components/EmbedFlowNode";
import NodeInfoExplorer from "../../../../src/components/NodeInfoExplorer";

# Wait for reaction

<EmbedFlowNode type="suspend_wait_reaction" />

The `Wait for reaction` block pauses the flow until a user reacts to a message, then continues with the reaction. Use it to let users pick an answer with an emoji, like ✅ or ❌, or to confirm something.

The block has two outputs:

- **Reacted** runs with the reaction once it's added. Read the emoji with `{{result('reaction_abc').emoji}}`, using the ID of your block. It's the emoji the way Discord shows it, like ✅ or `<:name:id>`, so you can compare it in an `If` block or send it in a message.
- **Timed out** runs when nobody reacted in time.

The result also has `emoji_name`, `emoji_id` (empty for a unicode emoji), `user_id`, `channel_id`, and `message_id`.

## Settings

| Setting  | What it does                                                                                                                                 |
| -------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| Wait for | `The user` only accepts reactions of one user, by default the one the flow runs for. `Anyone` accepts the first reaction of anyone but bots. |
| User     | The user to wait for. Leave it empty for the user the flow runs for.                                                                         |
| Wait in  | `A channel`, by default the channel the flow runs in, or `The user's DMs` with the bot.                                                      |
| Channel  | The channel to wait in. Leave it empty for the channel the flow runs in.                                                                     |
| Message  | The message the reaction has to be on, like `{{result('message_abc').id}}`. Leave it empty for any message in the channel.                   |
| Timeout  | How many seconds to wait before **Timed out** runs, up to 7 days. Leave it empty for 5 minutes.                                              |

Reactions of the bot itself never count, so the bot can add the reactions to pick from with `Create message reaction` blocks before waiting.

## Good to know

- Waiting ends the current run and continues the flow when the reaction is added, so a flow can wait for longer than the usual 30 seconds and it survives restarts.
- Discord only accepts responses to a command or button for 15 minutes. If the user may take longer, use `Create channel message` instead of response blocks after the wait.
- The block can't be used inside a [loop](./control_loop.md), and a flow can wait for a message or reaction up to 25 times in one run.
- When a command or event listener waits more than once at the same time, a reaction continues only one of them, the one that's waited longest.
- Test runs can't wait, so they take **Timed out**. Mock the block with a reaction to test **Reacted**.

See [Wait for message](./suspend_wait_message.md) for more on how waiting works.

<NodeInfoExplorer type="suspend_wait_reaction" />
