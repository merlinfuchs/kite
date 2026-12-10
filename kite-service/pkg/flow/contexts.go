package flow

import (
	"fmt"
	"slices"
)

// FlowContextType is the kind of flow a block is in. They're the same as
// flowContextTypes in kite-web/src/lib/flow/context.tsx.
type FlowContextType string

const (
	FlowContextCommand             FlowContextType = "command"
	FlowContextComponentButton     FlowContextType = "component_button"
	FlowContextComponentSelectMenu FlowContextType = "component_select_menu"
	FlowContextEventDiscord        FlowContextType = "event_discord"
	FlowContextEventSchedule       FlowContextType = "event_schedule"
	FlowContextEventWebhook        FlowContextType = "event_webhook"
)

// blockAllowedIn reports whether blocks of type t can be used in flows of the
// given kind. The block definitions say where, the same as the editor offers
// them.
func blockAllowedIn(t FlowNodeType, context FlowContextType) bool {
	contexts := blockDefinitions[t].Contexts
	return contexts == nil || slices.Contains(contexts, context)
}

// blockNeedsInteraction reports whether blocks of type t respond to an
// interaction. Event listeners have none until a button or select menu on a
// message they sent is used, so they can only use them in component branches.
func blockNeedsInteraction(t FlowNodeType) bool {
	return blockDefinitions[t].NeedsInteraction
}

// FlowContext returns the kind of flow n is the entry of. Flows of buttons and
// select menus can use the same blocks, so they are both component_button.
func (n *CompiledFlowNode) FlowContext() FlowContextType {
	switch {
	case n.IsCommandEntry():
		return FlowContextCommand
	case n.IsScheduleEntry():
		return FlowContextEventSchedule
	case n.IsWebhookEntry():
		return FlowContextEventWebhook
	case n.IsEventListenerEntry():
		return FlowContextEventDiscord
	default:
		return FlowContextComponentButton
	}
}

// flowContextName is what the dashboard calls flows of the kind.
func flowContextName(context FlowContextType) string {
	switch context {
	case FlowContextCommand:
		return "commands"
	case FlowContextComponentButton, FlowContextComponentSelectMenu:
		return "buttons and select menus"
	case FlowContextEventDiscord:
		return "event listeners"
	case FlowContextEventSchedule:
		return "scheduled tasks"
	case FlowContextEventWebhook:
		return "webhooks"
	}
	return string(context) + " flows"
}

// CheckBlocks reports blocks of data that can't be used in the flow entry was
// compiled from: blocks that are for other kinds of flows, like event filters
// in commands, and blocks that respond to an interaction before a button sent
// by an event listener is used.
//
// Saving checks it, not compiling, so flows saved before keep running.
func CheckBlocks(data FlowData, entry *CompiledFlowNode) error {
	context := entry.FlowContext()
	if err := checkBlockContexts(data, context); err != nil {
		return err
	}

	if entry.IsEventListenerEntry() {
		if node := firstWithoutInteraction(entry, blockNeedsInteraction); node != nil {
			return fmt.Errorf("'%s' can only be used after a button or select menu in %s", blockTitle(node.Type), flowContextName(context))
		}
	}
	return nil
}

// CheckComponentBlocks is CheckBlocks for the flows of the buttons and select
// menus of a message template. They always have an interaction to respond to.
func CheckComponentBlocks(data FlowData) error {
	return checkBlockContexts(data, FlowContextComponentButton)
}

func checkBlockContexts(data FlowData, context FlowContextType) error {
	for _, node := range data.Nodes {
		if !blockAllowedIn(node.Type, context) {
			return fmt.Errorf("'%s' can't be used in %s", blockTitle(node.Type), flowContextName(context))
		}
	}
	return nil
}
