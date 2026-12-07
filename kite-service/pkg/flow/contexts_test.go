package flow

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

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
