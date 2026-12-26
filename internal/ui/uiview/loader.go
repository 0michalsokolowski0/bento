package uiview

import (
	"gioui.org/unit"

	"github.com/ThreeDotsLabs/bento/internal/ui/kit"
	"github.com/ThreeDotsLabs/bento/internal/ui/theme"
)

var (
	LoaderSmall   = kit.LoaderSize{Box: 12, Text: theme.TextSizeSmall}
	LoaderRegular = kit.LoaderSize{Box: 14, Text: theme.TextSize}
)

const BusyButtonGap unit.Dp = 6

// BusyButtonExtra is what the spinner adds to a regular button's width.
var BusyButtonExtra = LoaderRegular.Box + BusyButtonGap - theme.PadSmall
