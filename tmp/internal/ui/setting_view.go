package ui

import (
	"PokerApp/internal/logic"
	"PokerApp/internal/storage"
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func ShowSettingsWindow(parent fyne.Window, db *storage.Database) {
	settings, _ := logic.LoadSettings(db)

	entryBlind := widget.NewEntry()
	entryBlind.SetText(strconv.Itoa(settings.BlindDuration / 60)) // conversion en minutes

	win := fyne.CurrentApp().NewWindow("Préférences")

	saveButton := widget.NewButton("Enregistrer", func() {
		val, err := strconv.Atoi(entryBlind.Text)
		if err != nil || val <= 0 {
			dialog := widget.NewLabel("Valeur invalide")
			errWin := fyne.CurrentApp().NewWindow("Erreur")
			errWin.SetContent(dialog)
			errWin.Resize(fyne.NewSize(200, 100))
			errWin.Show()
			return
		}

		settings.BlindDuration = val * 60 // minutes → secondes

		if err := logic.SaveSettings(db, settings); err != nil {
			fmt.Println("Erreur :", err)
			dialog := widget.NewLabel("Erreur lors de l’enregistrement : " + err.Error())
			errWin := fyne.CurrentApp().NewWindow("Erreur")
			errWin.SetContent(dialog)
			errWin.Resize(fyne.NewSize(300, 100))
			errWin.Show()
			return
		}

		win.Close() // ✅ ferme la fenêtre des préférences uniquement
	})

	form := container.NewVBox(
		widget.NewLabel("Durée entre deux blindes (minutes) :"),
		entryBlind,
		layout.NewSpacer(),
		saveButton,
	)

	win.SetContent(container.NewPadded(form))
	win.Resize(fyne.NewSize(300, 200))
	win.Show()
}
