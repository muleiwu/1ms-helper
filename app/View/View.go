package View

import "github.com/rivo/tview"

type View interface {
	Get(app *tview.Application, pages *tview.Pages) tview.Primitive
}
