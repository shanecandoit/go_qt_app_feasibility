package main

import (
	"os"
	"strconv"

	"github.com/therecipe/qt/core"
	"github.com/therecipe/qt/widgets"
)

func main() {
	app := widgets.NewQApplication(len(os.Args), os.Args)

	window := widgets.NewQMainWindow(nil, 0)
	window.SetWindowTitle("Go Qt MDI Spreadsheet")

	mdiArea := widgets.NewQMdiArea(nil)
	window.SetCentralWidget(mdiArea)

	// Left pane for recent sheets
	dockWidget := widgets.NewQDockWidget("Recent Sheets", window, 0)
	window.AddDockWidget(core.Qt__LeftDockWidgetArea, dockWidget)

	listWidget := widgets.NewQListWidget(dockWidget)
	dockWidget.SetWidget(listWidget)
	for i := 1; i <= 5; i++ {
		listWidget.AddItem("Sheet " + strconv.Itoa(i))
	}

	// Menu bar
	menuBar := window.MenuBar()
	fileMenu := menuBar.AddMenu2("&File")

	newAction := fileMenu.AddAction("&New")
	newAction.ConnectTriggered(func(checked bool) {
		subWindow := widgets.NewQMdiSubWindow(nil, 0)
		subWindow.SetWidget(widgets.NewQTextEdit(nil))
		subWindow.SetAttribute(core.Qt__WA_DeleteOnClose, true)
		mdiArea.AddSubWindow(subWindow, 0)
		subWindow.Show()
	})

	fileMenu.AddSeparator()

	exitAction := fileMenu.AddAction("E&xit")
	exitAction.ConnectTriggered(func(checked bool) {
		app.Quit()
	})

	windowMenu := menuBar.AddMenu2("&Window")
	cascadeAction := windowMenu.AddAction("&Cascade")
	cascadeAction.ConnectTriggered(func(checked bool) {
		mdiArea.CascadeSubWindows()
	})

	tileAction := windowMenu.AddAction("&Tile")
	tileAction.ConnectTriggered(func(checked bool) {
		mdiArea.TileSubWindows()
	})

	window.SetGeometry2(100, 100, 800, 600)
	window.Show()

	app.Exec()
}
