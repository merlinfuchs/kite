---
sidebar_position: 45
---

import EmbedFlowNode from "../../../../src/components/EmbedFlowNode";
import NodeInfoExplorer from "../../../../src/components/NodeInfoExplorer";

# Wait for message

<EmbedFlowNode type="suspend_wait_message" />

The `Wait for message` block pauses the flow until a user sends a message, then continues with it. Use it for anything that asks a question and waits for the answer, like a quiz, a staff application in DMs, or a setup wizard.

The block has two outputs:

- **Replied** runs with the message once it's sent. Read it with `{{result('reply_abc')}}`, using the ID of your block, like `{{result('reply_abc').content}}` for its text or `{{result('reply_abc').author.mention}}` to mention who sent it.
- **Timed out** runs when nobody replied in time.

## Settings

| Setting  | What it does                                                                                                                                                                   |
| -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Wait for | `The user` only accepts messages of one user, by default the one the flow runs for, like the user who used the command. `Anyone` accepts the first message of anyone but bots. |
| User     | The user to wait for. Leave it empty for the user the flow runs for.                                                                                                           |
| Wait in  | `A channel`, by default the channel the flow runs in, or `The user's DMs` with the bot.                                                                                        |
| Channel  | The channel to wait in. Leave it empty for the channel the flow runs in.                                                                                                       |
| Timeout  | How many seconds to wait before **Timed out** runs, up to 7 days. Leave it empty for 5 minutes.                                                                                |

Messages of the bot itself and system messages, like a member joining, never count. Other bots and webhooks only count when you wait for their ID. To ask in DMs, send the question with a `Send direct message` block first and set **Wait in** to `The user's DMs`.

## Examples

A quiz command sends a question with `Create response message`, waits for the message of the user who used the command, and checks it with a `Comparison Condition` on `{{result('reply_abc').content}}` that ignores case. For a quiz with several questions, put the blocks of each question after the **Replied** output of the one before. A flow can wait for a message or reaction up to 25 times in one run.

To ask the whole channel, set **Wait for** to `Anyone`. The first message after the question continues the flow, and `{{result('reply_abc').author.mention}}` mentions who sent it.

## Good to know

- Waiting ends the current run and continues the flow when the message arrives, so a flow can wait for longer than the usual 30 seconds and it survives restarts.
- Discord only accepts responses to a command or button for 15 minutes. If the user may take longer, use `Create channel message` instead of response blocks after the wait. Kite acknowledges the interaction before waiting, so Discord doesn't show it as failed.
- Reading what a message says needs the Message Content Intent of your bot in servers. Without it, the text is empty unless the message mentions the bot. Messages in DMs always have their text.
- The block can't be used inside a [loop](./control_loop.md).
- When a command or event listener waits more than once at the same time, like when the same user uses a command twice, a message continues only one of them. The one that's waited longest goes first.
- An Error Handler around the block still catches errors of the blocks after it.
- If you delete the block while a flow is waiting in it, the flow won't continue. Flows that are waiting count towards the 1000 waiting flows an app can have, together with [Wait](./control_sleep.md) blocks.
- Test runs can't wait, so they take **Timed out**. Mock the block with a message to test **Replied**.

<NodeInfoExplorer type="suspend_wait_message" />
