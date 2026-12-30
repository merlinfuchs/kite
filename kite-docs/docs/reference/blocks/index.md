---
sidebar_position: 1
---

# Blocks

Each flow in Kite consists of a number of blocks that are connected. The blocks are executed from top to bottom. When multiple blocks are connected to the same parent node the order of execution is not defined.

The output of previously executed blocks is available in all subsequent blocks and can be accessed using the `result(...)` variables. In case there is an error in a block the execution will stop and no further blocks will be executed.

## Entry blocks

- [Command](./entries/entry_command.md) - Entry point for slash commands
- [Listen for Event](./entries/entry_event.md) - Entry point for event-triggered flows
- [Button](./entries/entry_component_button.md) - Entry point for button component interactions

## Response blocks

- [Create response message](./actions/action_response_create.md) - Respond to commands or interactions
- [Edit response message](./actions/action_response_edit.md) - Edit previously created responses
- [Delete response message](./actions/action_response_delete.md) - Delete response messages
- [Show Modal](./actions/suspend_response_modal.md) - Show modal dialogs to users
- [Defer response](./actions/action_response_defer.md) - Defer response for longer processing
- [Respond to webhook](./actions/action_webhook_response_create.md) - Answer the request of a webhook event listener

## Message blocks

- [Create channel message](./actions/action_message_create.md) - Send messages to channels
- [Send message as](./actions/action_persona_message_create.md) - Send messages with another name and avatar
- [Edit channel message](./actions/action_message_edit.md) - Edit channel messages
- [Delete channel message](./actions/action_message_delete.md) - Delete channel messages
- [Get channel message](./actions/action_message_get.md) - Retrieve channel messages
- [Forward message](./actions/action_message_forward.md) - Forward messages to other channels
- [List channel messages](./actions/action_message_list.md) - Get the latest messages of a channel
- [Bulk delete messages](./actions/action_message_bulk_delete.md) - Delete up to 100 messages at once
- [Send direct message](./actions/action_private_message_create.md) - Send private messages
- [Edit direct message](./actions/action_private_message_edit.md) - Edit direct messages the app sent
- [Show typing](./actions/action_typing_trigger.md) - Show the app as typing in a channel
- [Create message reaction](./actions/action_message_reaction_create.md) - Add reactions to messages
- [Delete message reaction](./actions/action_message_reaction_delete.md) - Remove reactions from messages
- [Pin channel message](./actions/action_message_pin.md) - Pin messages in channels
- [Unpin channel message](./actions/action_message_unpin.md) - Unpin messages in channels
- [Publish message](./actions/action_message_publish.md) - Publish messages from announcement channels to following servers
- [Create poll](./actions/action_poll_create.md) - Send polls to channels
- [End poll](./actions/action_poll_end.md) - Immediately end polls

## User and member blocks

- [Get user](./actions/action_user_get.md) - Retrieve user information
- [Get member](./actions/action_member_get.md) - Get server member information
- [Ban member](./actions/action_member_ban.md) - Ban members from servers
- [Unban member](./actions/action_member_unban.md) - Unban members from servers
- [Kick member](./actions/action_member_kick.md) - Kick members from servers
- [Timeout member](./actions/action_member_timeout.md) - Timeout members
- [Edit member nickname](./actions/action_member_edit.md) - Edit member nicknames
- [Add member role](./actions/action_member_role_add.md) - Add roles to members
- [Remove member role](./actions/action_member_role_remove.md) - Remove roles from members

## Server and channel blocks

- [Get role](./actions/action_role_get.md) - Retrieve role information
- [Create role](./actions/action_role_create.md) - Create roles in servers
- [Edit role](./actions/action_role_edit.md) - Edit the settings of roles
- [Delete role](./actions/action_role_delete.md) - Delete roles from servers
- [Get server](./actions/action_guild_get.md) - Get server information
- [Edit server](./actions/action_guild_edit.md) - Edit the settings of servers
- [Get channel](./actions/action_channel_get.md) - Retrieve channel information
- [Create invite](./actions/action_invite_create.md) - Create invite links for channels
- [Delete invite](./actions/action_invite_delete.md) - Delete invite links
- [Create forum post](./actions/action_forum_post_create.md) - Create posts in forum and media channels

## Voice blocks

- [Join voice channel](./actions/action_voice_channel_join.md) - Make the app join a voice channel
- [Leave voice channel](./actions/action_voice_channel_leave.md) - Make the app leave its voice channel
- [Edit voice state](./actions/action_member_voice_edit.md) - Server-mute, deafen or move members in voice
- [Play audio](./actions/action_voice_audio_play.md) - Play an uploaded sound in a voice channel
- [Stop audio](./actions/action_voice_audio_stop.md) - Stop the audio the app plays
- [Play soundboard sound](./actions/action_soundboard_sound_play.md) - Play a soundboard sound in a voice channel

## Bot blocks

- [Set status](./actions/action_status_set.md) - Change the app's status and activity
- [Leave server](./actions/action_server_leave.md) - Make the app leave the server the flow runs in
- [Edit server profile](./actions/action_server_profile_edit.md) - Change the bot's nickname, avatar, banner, bio, or name style in a server

## Variable blocks

- [Set stored variable](./actions/action_variable_set.md) - Set persistent variables
- [Get stored variable](./actions/action_variable_get.md) - Retrieve stored variables
- [Delete stored variable](./actions/action_variable_delete.md) - Remove stored variables
- [List stored variable values](./actions/action_variable_list.md) - List the values of a variable in order, like a leaderboard

## AI blocks

- [Ask AI](./actions/action_ai_chat_completion.md) - Interact with AI models
- [Search the Web](./actions/action_ai_web_search.md) - Search the internet with AI
- [AI Choice](./controls/control_condition_ai_choice.md) - Let AI pick one of several options
- [AI Check](./controls/control_ai_check.md) - Let AI answer a yes or no question
- [AI Score](./actions/action_ai_score.md) - Let AI rate something on a scale
- [AI Translate](./actions/action_ai_translate.md) - Let AI translate text to another language

## Utility blocks

- [Calculate Value](./actions/action_expression_evaluate.md) - Evaluate expressions and calculations
- [Run JavaScript](./actions/action_javascript_run.md) - Run a short piece of JavaScript and use what it returns
- [Generate Random Value](./actions/action_random_generate.md) - Generate random numbers or pick random items from a list
- [Lookup Value](./actions/action_value_lookup.md) - Find the value for a key in a table
- [Log Message](./actions/action_log.md) - Log messages for debugging

## API request blocks

- [Send API Request](./actions/action_http_request.md) - Make HTTP requests
- [Discord API Request](./actions/action_discord_api_request.md) - Call any endpoint of the Discord API

## Integration blocks

Integration blocks use services outside of Discord. They have their own **Integrations** tab in the flow editor's sidebar, and most of them only work after the integration has been enabled on your app's [Integrations](../integrations.md) page.

### Roblox

- [Get Roblox User](./actions/action_roblox_user_get.md) - Retrieve Roblox user information
- [Get Bloxlink user](./actions/action_bloxlink_user_get.md) - Get the Roblox user a member verified as with Bloxlink
- [Get Bloxlink members](./actions/action_bloxlink_member_list.md) - Get the members who verified as a Roblox user with Bloxlink
- [Update Bloxlink user](./actions/action_bloxlink_user_update.md) - Update a member's roles and nickname with Bloxlink, like they ran /verify
- [Get Roblox group member](./actions/action_roblox_group_member_get.md) - Get the roles of a user in your Roblox group
- [Change Roblox group role](./actions/action_roblox_group_member_role_edit.md) - Rank a group member, or give or take a role
- [Answer Roblox join request](./actions/action_roblox_group_join_request_respond.md) - Accept or decline a request to join your Roblox group

### Cookie API

- [Create transcript](./actions/action_cookie_api_transcript_create.md) - Save the messages of a channel as a web page
- [Generate card](./actions/action_cookie_api_card_create.md) - Create an image like a welcome card
- [Generate QR code](./actions/action_cookie_api_qr_code_create.md) - Create an image of a QR code
- [Create captcha](./actions/action_cookie_api_captcha_create.md) - Create a captcha page for a user to solve
- [Check captcha](./actions/action_cookie_api_captcha_get.md) - Check if a captcha was solved
- [Verify Minecraft player](./actions/action_cookie_api_minecraft_user_get.md) - Get the Minecraft player of a verification code

### ER:LC

- [Get ER:LC server](./actions/action_erlc_server_get.md) - Get the status, players and logs of an ER:LC private server
- [Run ER:LC command](./actions/action_erlc_command_run.md) - Run a command in an ER:LC private server

## Control flow blocks

- [If](./controls/control_if.md) - Run actions if something is true
- [Comparison Condition](./controls/control_condition_compare.md) - Create conditional logic
- [User Condition](./controls/control_condition_user.md) - User-based conditions
- [Channel Condition](./controls/control_condition_channel.md) - Channel-based conditions
- [Role Condition](./controls/control_condition_role.md) - Role-based conditions
- [Verify webhook signature](./controls/control_webhook_verify.md) - Check that a webhook request comes from the service that signs it
- [Run a loop](./controls/control_loop.md) - Execute actions multiple times
- [Exit loop](./controls/control_loop_exit.md) - Exit loops early
- [End flow](./controls/control_flow_end.md) - Stop the flow early
- [Wait](./controls/control_sleep.md) - Pause flow execution
- [Wait for message](./controls/suspend_wait_message.md) - Pause the flow until a user sends a message
- [Wait for reaction](./controls/suspend_wait_reaction.md) - Pause the flow until a user reacts to a message

## Command options

- [Command Argument](./options/option_command_argument.md) - Define command arguments
- [Command Permissions](./options/option_command_permissions.md) - Set command permissions
- [Command Cooldown](./options/option_command_cooldown.md) - Limit how often a command can be used
- [Command Contexts](./options/option_command_contexts.md) - Define command availability

## Event options

- [Event Filter](./options/option_event_filter.md) - Filter events based on properties
