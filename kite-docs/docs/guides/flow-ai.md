---
sidebar_position: 4
---

# Building flows with Kite's Flow AI

Flow AI is the AI assistant in the flow editor. It builds and changes flows for you. Describe what the flow should do, and it adds the blocks and connects them. You can also ask it how something works.

Open a command or event listener and click on `Ask AI` at the top right of the editor. For the flow of a button or select menu, the button is at the top left.

![The Flow AI chat next to a flow it just added a block to](./img/flow-ai.webp)

## Asking for changes

Write what you want, like "Ban the user from the argument and log why" or "Add a cooldown of 10 seconds". The AI changes the flow right away and highlights the blocks it changed.

- **Nothing is saved yet.** Look at the changes, then click on `Save changes`.
- **Keep** or **Undo** the changes of each message. Undo reverts everything the AI changed for that message. Editing the flow yourself keeps them too.
- **Select blocks** before asking to ask about them, like "Why does this block fail?" or "Make this message red".
- When the AI needs something only you know, like a channel or role, it shows fields to fill in instead of guessing. Click on `Send` when you're done.
- When the AI suggests a change without making it, click on `Build this` to put the request into the chat, then send it.

![Flow AI asking for the channel to log suggestions to](./img/flow-ai-fields.webp)

Kite checks the flow after every change. If the AI's changes cause problems, like a missing setting, it tries to fix them itself.

## Reading links

Paste links in the chat and ask the AI to build from them, like "Make a /cat command with the API at https://..." or "Send a FAQ from https://...". The AI reads the pages and builds from what they say, like the URL, headers and response of an API for an HTTP Request block, or the questions and answers of your docs for a message. It doesn't make up endpoints or answers that aren't on the pages.

- It reads up to 3 pages per message, and only pages you linked in the chat. Links you want in the flow, like the URL of a button, aren't read.
- The chat shows which pages were read, and why a page couldn't be.
- Sites that build their pages with scripts work too. Pages that need you to log in can't be read. When a page couldn't be read, paste its text instead.
- Reading pages doesn't use another prompt or any credits.

## What it can't do

The AI only changes the flow you have open. It can't create other commands, event listeners, message templates or stored variables. When your request needs them, it tells you what to create, and you can then open each one and ask it to build that part.

The chat isn't saved. It's gone when you leave or reload the page, or click on `New chat`. Start a new chat when you ask for something unrelated.

## Prompts

Every message that changes the flow uses one prompt. When the AI only answers without changing the flow, like when it asks you a question back, your message doesn't use a prompt. The AI fixing its own changes doesn't use one either. You can send at most three times as many messages as you have prompts, including the ones that change the flow. On the free plan that's 6 messages a month. The AI doesn't use any [credits](../reference/credit-system.md).

The free plan includes 2 prompts per app and month, and [paid plans](../reference/premium.md) include more. You can see how many are left below the chat, along with your messages once 3 or fewer are left. They reset on the first day of each month.
