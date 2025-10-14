package ui

import (
	"PokerApp/internal/storage"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

const Version = "0.0.1"

func RunApp() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Poker Club")

	db, err := storage.NewDatabase()
	if err != nil {
		panic(err)
	}
	defer db.Close()

	myWindow.Resize(fyne.NewSize(1600, 700))

	mainMenu := fyne.NewMainMenu(
		fyne.NewMenu("Fichier",
			fyne.NewMenuItem("Quitter", func() {
				myApp.Quit()
			}),
		),
		fyne.NewMenu("Paramètres",
			fyne.NewMenuItem("Préférences", func() {
				ShowSettingsWindow(myWindow, db)
			}),
		),
		fyne.NewMenu("Aide",
			fyne.NewMenuItem("À propos", func() {
				w := fyne.CurrentApp().NewWindow("À propos")
				w.SetContent(widget.NewLabel("PokerApp v" + Version))
				w.Resize(fyne.NewSize(250, 100))
				w.Show()
			}),
		),
	)
	myWindow.SetMainMenu(mainMenu)

	startSessionButton := widget.NewButton("Démarrer une session", func() {
		w := fyne.CurrentApp().NewWindow("Sélection des joueurs")
		w.SetContent(widget.NewLabel("Pas encore implémenté"))
		w.Resize(fyne.NewSize(400, 300))
		w.Show()
	})
	timerView := NewTimerView()

	content := container.NewVBox(
		layout.NewSpacer(),
		container.NewCenter(startSessionButton),
		layout.NewSpacer(),
		timerView,
	)

	myWindow.SetContent(content)
	myWindow.ShowAndRun()
}
