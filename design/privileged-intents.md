# Privileged intents for the Kite bot

Status: submitted 2026-12-07, waiting for Discord's answer. The answers and videos below are what was sent.

The Kite bot (application 844710218864656414) asks Discord for Server Members and Message Content, so the templates that need them can run on it. It doesn't ask for Presence. This follows Xenon's application, see `docs/privileged-intent-review.md` in the Xen repo, which has the form and what Discord's review guide asks for. Xenon Staging was approved with the same structure on 2026-11-29, 21 days after it applied.

## Why we have to apply

Since June 2026, apps that reach fewer than 10,000 unique users turn privileged intents on in the Developer Portal. Bigger apps apply, and approved apps reapply every year. The review form only offers intents the app already holds. On 2026-11-19 the Kite bot was in 116 servers with 117,930 members in total and had never held either intent. On 2026-11-20 it left 112 servers that had no app and hadn't joined in the last 7 days, to get under 10,000 and turn the toggles on. By 2026-12-07 it was over 10,000 again, which opened the review.

Discord's guide asks for three things. The use case has to need the access and be impossible with interactions. Stored data needs a reason, a retention and security. Screenshots or a video have to show the feature working. Unclear or incomplete answers are a reason to reject.

## What each intent is for

| Intent | Template | Why interactions can't do it | What is stored |
| --- | --- | --- | --- |
| Message Content | AI Automod | It checks messages other people write, as they're sent or edited | Nothing. Deleted messages are copied into the server's own log channel on Discord |
| Message Content | Starboard | It reposts the text of a message that got enough ⭐ reactions, and reading a message over REST returns no text without the intent | The ID of the starboard post for each starred message, until the template is removed |
| Message Content | Counting | Members type the next number as a normal message, which no interaction fires for | The current number and the ID of who counted last, per channel, until the template is removed |
| Server Members | Welcomer | It needs member join and leave events | Nothing |

AI Automod leads the Message Content answer and video. A counting bot's application for the intent was declined about a year ago as not convincing or unique enough, so Counting is named in the answer but doesn't lead it.

Other templates need no privileged intent. Leveling, Sticky Message, AFK and Honeypot use Guild Messages, which isn't privileged. Modmail reads DMs and Ask AI can be triggered by a mention, and Discord sends the text in both cases without the intent. Flag Translator is meant to become a message command. None of them are in the application.

## Safeguards and where each one lives

| Claim | Where it's enforced |
| --- | --- |
| Only AI Automod, Starboard and Counting read message text | `intents` on each template, which `TestBundleIntents` checks against its flows |
| Only Welcomer uses member events | The same test, for `guild_members` |
| Templates that need an intent can't be added before it's granted | `SyncOfficial` stores them without `shared_bot` until `shared_bot.intents` lists the intent |
| Message text isn't stored or logged | Flow logs are errors without block inputs (`model.LogEntry`, `flow.ErrorDetails`). The AI log line in `engine/providers.go` only has token counts |
| Removing a template deletes what it stored | `HandleBundleInstallDelete` deletes the install with its variables |
| Server admins delete everything by deleting the app | App settings, `HandleAppDelete` |
| Anyone can ask for deletion | contact@kite.onl, privacy policy section 7 and "Your rights" |
| Not used to train models, and not kept by the AI provider | Privacy policy section 8. AI Automod's checks go through OpenRouter's decisions API to `typesafe/jev-1.14`. OpenRouter's account has zero data retention on and every training toggle off, and TypeSafe's endpoint is on its zero data retention list |
| The AI provider is bound in writing, as section 12(a) of the Developer Terms asks | OpenRouter's terms (section 10.2) incorporate its data processing agreement, under which it processes only on our instructions (section 2.3). Its model providers are bound by their own no-retention, no-training policies, which OpenRouter checks for the list but doesn't guarantee |
| Encrypted at rest, in Germany | Encrypted disks at Hetzner and netcup, privacy policy section 4 |

## Gaps

**Message text reaches every app's flows.** Intents are global, so once Discord grants Message Content, every app on the Kite bot gets message events with their text, like any bot with the intent. Only the templates that declare it read the text, which the test checks. Filtering the text out for the other apps was built and dropped. Text stays in Discord and with people who can read it there, as the Kite bot has no HTTP blocks and stored variables stay in the server. So the answers say which templates read the text, not that it only reaches them.

**Users can't opt out of message reading.** The form asks, and opting out isn't a requirement. The answer is no, and the Message Content answer says why. AI Automod is moderation, and letting the people it moderates opt out would defeat it.

**Edited messages weren't checked on the Kite bot.** The answer says AI Automod checks edits. On the Kite bot, edits were dropped before reaching any flow, because `EventGuildID` had no case for the derived `guildevent.MessageEdit` (fixed in #1239). Custom bots weren't affected. The video leaves edits out. #1239 has to be deployed for the answer to be true.

**Counting stores message content past 30 days.** The current number is kept until the template is removed. It's the parsed number, not the message text, and could be called game state like XP. Privacy policy section 7 calls it stored message text though, so the answer to "30 days or less" is No, and the deletion answer explains it.

## Evidence

The videos were recorded on the Kite bot itself on 2026-12-07, after the toggles were turned on below 10,000 users. They use the server "merl0n's server OG", with the owner Merlin2 on the left and a second account, Merlin, on the right. Captions are in a bar above the recording, like Xenon's: one caption PNG per step, rendered from SVG with rsvg-convert and overlaid with ffmpeg's `enable='between(t,a,b)'`. The local ffmpeg has no drawtext. Nothing is cut, and the videos keep the full 2760 px width so reviewers can zoom.

| Intent | Video | Length |
| --- | --- | --- |
| Server Members | https://youtu.be/ckJE-oLl7NA | 0:35 |
| Message Content | https://youtu.be/kPqpZOOmARU | 1:18 |

Server Members:

1. 0:00 Welcomer on kite.onl, with its channel and the welcome and goodbye messages the admin writes.
2. 0:12 The second account joins with an invite.
3. 0:17 The welcome message in #general.
4. 0:28 The second account leaves.
5. 0:31 The goodbye message.

Message Content:

1. 0:00 The dashboard with Counting, Starboard, Welcomer and AI Automod turned on, and each template's settings.
2. 0:15 AI Automod leaves normal messages alone.
3. 0:25 A "free nitro" scam link is deleted.
4. 0:31 The log in #mod-logs, with the text and "98%".
5. 0:36 Counting reads each number, ignores other text, and starts over when someone counts twice in a row.
6. 0:56 Starboard. Two ⭐ reactions, and the message is reposted in #starboard with its text.

Leaving the second account's friends list visible for a few seconds in the Server Members video was accepted, since the videos are unlisted.

## The form as submitted

| Section | Field | Answer |
| --- | --- | --- |
| Application details | What does your application do? | The summary below |
| | Public privacy policy? | Yes |
| | Where is it available? | On the authorization screen when adding the bot, and in the footer of every page on kite.onl |
| | Privacy policy link | https://kite.onl/privacy |
| Intents | Which intents? | Server Members and Message Content. Not Presence. |
| Server Members | Why do you need it? | The Server Members answer |
| | Screenshots or videos | https://youtu.be/ckJE-oLl7NA |
| | Storing API data off-platform? | Yes |
| | Stored for 30 days or less? | No |
| | How users request deletion | The Server Members deletion text |
| | Encrypted at rest? | Yes |
| Message Content | Can users opt out? | No |
| | Storing it off-platform? | Yes |
| | Stored for 30 days or less? | No |
| | How users request deletion | The Message Content deletion text |
| | Encrypted at rest? | Yes |
| | Used to train ML or AI models? | No |
| | Why do you need it? | The Message Content answer |
| | Screenshots or videos | https://youtu.be/kPqpZOOmARU |
| Acknowledgement | Certify the answers | Checked last |

Server Members "storing off-platform" is Yes because the bot stores data about members, like XP in Leveling or giveaway entries, even though Welcomer itself stores nothing. The draft of 2026-11-19 said No.

### What does your application do?

> Kite (https://kite.onl) is a no-code Discord bot builder. People build their own bots in a visual editor, with commands, event listeners and messages. Those bots run on a bot account they create themselves in the Developer Portal. Each of those bots is a separate application with its own token, and it applies for its own intents.
>
> This application is the Kite bot. People also use it to log in to kite.onl. Server admins who don't want to create their own bot can add the Kite bot to their server instead. They then turn on ready-made features in that server, like Leveling, Verification, Giveaways, Suggestions, Welcomer and AI Automod. The same features are available to bots built with Kite. Server admins set up each feature the way they want, like writing their own welcome messages, picking channels, or adding their own moderation rules. A server's setup only runs in that server. When an admin wants a bot with its own name and their own commands, they can move their setup to a bot of their own.
>
> Server Members is used for Welcomer. Message Content is used for AI Automod, Counting and Starboard. Both are explained below, with videos:
> Server Members: https://youtu.be/ckJE-oLl7NA
> Message Content: https://youtu.be/kPqpZOOmARU

### Server Members

Why do you need it:

> The Welcomer feature posts a welcome message when a member joins a server and a goodbye message when they leave, in a channel the server's admins choose. Admins write these messages themselves, with text, embeds and the member's name. The feature needs the member join and leave events, which Discord only sends with this intent. The bot uses them for nothing else. It doesn't track or store member lists.
>
> Video: https://youtu.be/ckJE-oLl7NA
> 0:00 setup on kite.onl, 0:12 a member joins, 0:17 the welcome message, 0:28 the member leaves, 0:31 the goodbye message.

Deletion:

> Email contact@kite.onl and we delete what the Kite bot stores about you. Server admins can also delete everything the bot stores for their server at any time, by removing a feature or deleting their server's setup on kite.onl. Welcomer itself stores nothing about members. Other features keep only what they need, like XP in Leveling or entries in a giveaway. Logs are deleted after 30 days.

### Message Content

Why do you need it:

> Three features need the text of messages. They only read it in servers whose admins turned them on.
>
> AI Automod checks new messages and edits for spam, scams, unwanted ads and personal insults. It deletes the ones that break the rules and logs them for the server's moderators. It catches scams and ads written in ways Discord's keyword AutoMod can't match. Admins can add their own rules. It skips members who can manage messages. If the AI isn't sure, it doesn't delete the message and asks the moderators to review it instead. The text goes to an AI model through OpenRouter, which only uses providers that don't keep it or train on it.
>
> Counting runs a counting channel. It reads each message in that one channel to check that it's the next number, and starts over when someone gets it wrong. It stores the current number and who posted it.
>
> Starboard reposts messages that get enough star reactions to a channel the admins choose. To show the starred message there, it fetches the message, and without this intent the fetched message has no text. It only stores the ID of the starred message and of its repost.
>
> These features react to normal messages, so slash commands or mentions can't replace them. Everything else is processed in memory and not stored. Stored data is encrypted at rest in Germany. We don't request the Presence intent.
>
> Members can't opt out of AI Automod, since that would let spammers skip moderation. Server admins decide which features run in their server.
>
> Video: https://youtu.be/kPqpZOOmARU
> 0:00 setup on kite.onl, 0:15 AI Automod keeps normal messages and deletes a scam, 0:31 the log for moderators, 0:36 Counting, 0:56 Starboard.

Deletion:

> Email contact@kite.onl and we delete what the Kite bot stores about you. Server admins can delete everything the bot stores for their server at any time, by removing a feature or deleting their server's setup on kite.onl. The only message content stored is the current number of a counting game, which is kept until the server removes the feature.

## While the review runs

- Deploy #1239, so AI Automod checks edits on the Kite bot as the answer says. Restart `kite-shared` by hand after the service deploy.
- Keep the decision models on endpoints in OpenRouter's zero data retention list. Bumping `aiDecisionModel` or `screenModel` to a version that isn't on it makes OpenRouter reject the requests.
- Prompt logging stays off in the OpenRouter account. With it on, OpenRouter may use inputs for its own purposes (section 6.2 of its terms), which section 12(a) of Discord's Developer Terms rules out.
- Don't add templates to the Kite bot that read message text or member events without updating these answers. The form certifies they're complete.

## If it's declined

Discord's notice may name a reason and give time to resubmit. Likely weak points, in the order to look at them:

- Counting or Starboard as not convincing enough. Drop the one named and resubmit with AI Automod alone, which is the strongest case.
- "Stored for 30 days or less: No" drawing a closer look. The only reason for it is Counting's number.
- The video not showing enough. Re-record AI Automod with a borderline message going to review, a message breaking a rule the server added, and an edit once #1239 is live.
- Server Members with one use. A join roles template would add Discord's other named use for it.

Record the outcome here, with the date.

## Open questions

- Should a join roles template go in with Welcomer next year? Discord's guide names welcome messages as a valid use, and join roles would be a second one.
