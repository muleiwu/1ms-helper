package View

import (
	"code.rocketnine.space/tslocum/cview"
)

type View interface {
	Get(app *cview.Application, pages *cview.Panels) cview.Primitive
}
