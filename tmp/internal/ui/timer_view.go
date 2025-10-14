package ui

import (
	"PokerApp/internal/logic"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func NewTimerView() fyne.CanvasObject {
	// === Crée le timer logique (ex: 5 minutes) ===
	timer := logic.NewCountdownTimer(5 * time.Minute)

	timeLabel := widget.NewLabelWithStyle(
		formatDuration(timer.Remaining()),
		fyne.TextAlignCenter,
		fyne.TextStyle{Monospace: true, Bold: true},
	)

	var startButton *widget.Button // déclaration avant

	startButton = widget.NewButton("▶ Start", func() {
		if !timer.IsRunning() {
			timer.Start(func(t time.Duration) {
				timeLabel.SetText(formatDuration(t))
			})
			startButton.SetText("⏸ Pause")
		} else {
			timer.Pause()
			startButton.SetText("▶ Start")
		}
	})

	resetButton := widget.NewButton("🔁 Reset", func() {
		timer.Reset()
		timeLabel.SetText(formatDuration(timer.Remaining()))
		startButton.SetText("▶ Start")
	})

	return container.NewVBox(
		timeLabel,
		container.NewGridWithColumns(2, startButton, resetButton),
	)
}

func formatDuration(d time.Duration) string {
	min := int(d.Minutes())
	sec := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d", min, sec)
}
