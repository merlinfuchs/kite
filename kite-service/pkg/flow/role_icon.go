package flow

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// Discord's limit for role icons.
const maxRoleIconSize = 256 * 1024

// A custom emoji the way Discord shows it, like <:name:id>.
var customEmojiRe = regexp.MustCompile(`^<a?:\w+:([0-9]+)>$`)

// roleIcon turns a role_icon setting into the icon and unicode_emoji of a
// role, of which at most one is set. The setting is an image URL, a custom or
// standard emoji, or "none" for neither.
func (ctx *FlowContext) roleIcon(value string) (icon any, unicodeEmoji any, err error) {
	value = strings.TrimSpace(value)

	if value == "none" {
		return nil, nil, nil
	}

	// Discord only takes standard emojis as emojis, so the image of a custom
	// one becomes the icon.
	if m := customEmojiRe.FindStringSubmatch(value); m != nil {
		value = "https://cdn.discordapp.com/emojis/" + m[1] + ".png?size=64"
	}

	if isHTTPURL(value) {
		data, err := ctx.downloadImage(value, maxRoleIconSize, "256 KB")
		if err != nil {
			return nil, nil, err
		}
		return data, nil, nil
	}

	// Catches text and shortcodes like :fire:, Discord checks the rest.
	isASCII := !strings.ContainsFunc(value, func(r rune) bool { return r > unicode.MaxASCII })
	if isASCII || strings.ContainsFunc(value, unicode.IsSpace) {
		return nil, nil, fmt.Errorf("must be an image URL, an emoji or none")
	}
	return nil, value, nil
}
