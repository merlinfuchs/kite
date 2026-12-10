package flow

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCheckComponentBlocks(t *testing.T) {
	data := FlowData{
		Nodes: []FlowNode{
			{ID: "0", Type: FlowNodeTypeEntryComponentButton},
			{ID: "1", Type: FlowNodeTypeActionResponseCreate},
		},
		Edges: []FlowEdge{{Source: "0", Target: "1"}},
	}
	assert.NoError(t, CheckComponentBlocks(data), "buttons have an interaction to respond to")

	data.Nodes = append(data.Nodes, FlowNode{ID: "2", Type: FlowNodeTypeOptionEventFilter})
	assert.EqualError(t, CheckComponentBlocks(data), "'Event Filter' can't be used in buttons and select menus")
}

// FlowContext can't tell flows of buttons and select menus apart.
func TestBlockContextsSameForButtonsAndSelectMenus(t *testing.T) {
	for nodeType := range blockDefinitions {
		assert.Equalf(t,
			blockAllowedIn(nodeType, FlowContextComponentButton),
			blockAllowedIn(nodeType, FlowContextComponentSelectMenu),
			"%s", nodeType,
		)
	}
}
