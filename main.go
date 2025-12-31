package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func main() {
	myApp := app.NewWithID("com.arsen.rknsimulator") // Уникальный ID для RuStore
	myApp.Settings().SetTheme(theme.DarkTheme())
	window := myApp.NewWindow("RKN SIMULATOR")
	window.Resize(fyne.NewSize(850, 1000))

	// --- СОСТОЯНИЕ ---
	budget, anger, exp, level := 100000, 0.0, 0, 1
	currentVisualAnger, days := 0.0, 1
	isGameOver, isRKN, vpnActive, isHackingActive := false, true, false, false
	
	apps := []string{"Telegram", "YouTube", "Discord", "Steam", "Minecraft", "TikTok", "Roblox", "Instagram", "Facebook", "Twitter", "GitHub", "Epic Games", "RuStore", "Rutube", "Wikipedia", "VPN Proxy"}
	ranks := []string{"", "Стажер", "Мл. Инспектор", "Специалист", "Мастер Блокировок", "Лорд Цензуры", "Министр Интернета"}
	banned := make(map[string]bool)

	// --- UI ---
	roleLabel := widget.NewLabelWithStyle("РОЛЬ: РОСКОМНАДЗОР", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	header := widget.NewLabel("")
	budgetLabel := widget.NewLabel("")
	levelLabel := widget.NewLabel("")
	angerBar := widget.NewProgressBar()
	orderLabel := widget.NewLabel("ОЖИДАНИЕ ПРИКАЗОВ...")
	newsLabel := widget.NewLabelWithStyle("В СЕТИ ВСЁ СПОКОЙНО", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	
	log := widget.NewMultiLineEntry()
	log.Disable()

	iconDisp := container.NewCenter()
	progress := widget.NewProgressBar()
	shakeContainer := container.NewVBox()

	var target, currentOrder, currentAction string
	var timeLeft int

	btnAccept := widget.NewButtonWithIcon("ПРИНЯТЬ", theme.ConfirmIcon(), nil)
	btnBribe := widget.NewButtonWithIcon("ВЗЯТКА", theme.ContentAddIcon(), nil)
	btnAccept.Hide()
	btnBribe.Hide()

	// --- МИНИ-ИГРЫ ---
	hackGameBtn := widget.NewButtonWithIcon("УЯЗВИМОСТЬ", theme.SettingsIcon(), nil)
	hackGameBtn.Hide()
	hackCount := 0
	
	hackGameBtn.OnTapped = func() {
		hackCount++
		if hackCount >= 3 {
			isHackingActive, vpnActive = false, true
			hackGameBtn.Hide()
			newsLabel.SetText("ВЗЛОМ УДАЛСЯ")
			time.AfterFunc(30*time.Second, func() { vpnActive = false })
		} else {
			hackGameBtn.Move(fyne.NewPos(float32(rand.Intn(300)), float32(rand.Intn(300))))
		}
	}

	btnSecurityGuard := widget.NewButtonWithIcon("ПРЕСЕЧЬ ВЗЛОМ!", theme.WarningIcon(), func() {
		if isHackingActive {
			isHackingActive = false
			hackGameBtn.Hide()
			budget += 50000
			newsLabel.SetText("ВЗЛОМ ПРЕСЕЧЕН")
		}
	})
	btnSecurityGuard.Hide()

	// --- ЛОГИКА ОБНОВЛЕНИЯ ---
	updateUI := func() {
		header.SetText(fmt.Sprintf("ДЕНЬ %d | ОПЫТ: %d/100", days, exp))
		budgetLabel.SetText(fmt.Sprintf("БЮДЖЕТ: %d ₽", budget))
		levelLabel.SetText(fmt.Sprintf("%s (%d LVL)", ranks[level], level))
		if isRKN { roleLabel.SetText("РОЛЬ: РОСКОМНАДЗОР") } else { roleLabel.SetText("РОЛЬ: ПОЛЬЗОВАТЕЛЬ") }
	}

	checkStatus := func() {
		if isGameOver { return }
		updateUI()
		if exp >= 100 && level < len(ranks)-1 { level++; exp = 0 }
		if budget < -200000 || anger >= 1.0 { 
			isGameOver = true
			window.SetContent(container.NewCenter(widget.NewLabel("ИГРА ОКОНЧЕНА"))) 
		}
	}

	// Горутины
	go func() {
		for !isGameOver {
			diff := anger - currentVisualAnger
			if diff > 0.005 { currentVisualAnger += 0.005 } else if diff < -0.005 { currentVisualAnger -= 0.005 }
			angerBar.SetValue(currentVisualAnger)
			time.Sleep(20 * time.Millisecond)
		}
	}()

	go func() {
		for !isGameOver {
			time.Sleep(20 * time.Second)
			days++; budget -= (10000 + (level * 2000))
			checkStatus()
		}
	}()

	// --- КНОПКИ ---
	btnBlock := widget.NewButton("БАН", func() {
		if target == "" || isGameOver { return }
		go func() {
			for i := 0.0; i <= 1.0; i += 0.05 { progress.SetValue(i); time.Sleep(30 * time.Millisecond) }
			banned[target] = true
			if target == currentOrder && currentAction == "БАН" { budget += 100000; exp += 40; currentOrder = "" }
			anger += 0.12; checkStatus()
		}()
	})

	btnAccept.OnTapped = func() {
		if currentOrder != "" { return }
		currentOrder = apps[rand.Intn(len(apps))]
		currentAction = []string{"БАН", "ЗАМЕДЛЕНИЕ"}[rand.Intn(2)]
		timeLeft = 30
		btnAccept.Hide(); btnBribe.Hide()
		go func() {
			for timeLeft > 0 && currentOrder != "" {
				orderLabel.SetText(fmt.Sprintf("ПРИКАЗ: %s %s (%dс)", currentAction, currentOrder, timeLeft))
				time.Sleep(time.Second); timeLeft--
			}
			currentOrder = ""
		}()
	}

	combo := widget.NewSelect(apps, func(s string) {
		target = s
		iconDisp.Objects = nil
		path := fmt.Sprintf("assets/%s.png", strings.ToLower(s))
		// ПРОВЕРКА ФАЙЛА (Для защиты от дебаг-ошибок)
		if _, err := os.Stat(path); err == nil {
			img := canvas.NewImageFromFile(path)
			img.FillMode = canvas.ImageFillContain
			img.SetMinSize(fyne.NewSize(120, 120))
			iconDisp.Add(img)
		} else {
			iconDisp.Add(widget.NewLabel("[Нет иконки]"))
		}
		iconDisp.Refresh()
	})

	rknControls := container.NewVBox(
		container.NewGridWithColumns(2, btnBlock, widget.NewButton("МЕДЛЕННО", func() {
			if target == currentOrder && currentAction == "ЗАМЕДЛЕНИЕ" { budget += 50000; exp += 20; currentOrder = "" }
			anger += 0.05; checkStatus()
		})),
		btnSecurityGuard,
	)
	
	userControls := container.NewVBox(
		widget.NewButton("ЗАПУСТИТЬ", func() {
			res := "[OK]"; if banned[target] && !vpnActive { res = "[X]" }
			log.SetText(log.Text + res + ": " + target + "\n")
		}),
		widget.NewButton("ПОПЫТКА ВЗЛОМА", func() {
			isHackingActive, hackCount = true, 0
			hackGameBtn.Show()
			hackGameBtn.Move(fyne.NewPos(100, 100))
		}),
	)

	controlsContainer := container.NewStack(rknControls)
	go func() {
		for !isGameOver {
			if isRKN { controlsContainer.Objects = []fyne.CanvasObject{rknControls} } else { controlsContainer.Objects = []fyne.CanvasObject{userControls} }
			if isHackingActive && isRKN { btnSecurityGuard.Show() } else { btnSecurityGuard.Hide() }
			controlsContainer.Refresh(); time.Sleep(250 * time.Millisecond)
		}
	}()

	updateUI()
	shakeContainer.Add(container.NewVBox(
		roleLabel,
		widget.NewCard("СТАТУС", "", container.NewVBox(container.NewHBox(header, layout.NewSpacer(), levelLabel), budgetLabel, angerBar, newsLabel)),
		widget.NewCard("ЗАДАНИЯ", "", container.NewVBox(orderLabel, container.NewHBox(btnAccept, btnBribe.OnTapped(func() { budget += 150000; anger += 0.2; checkStatus() })))),
		widget.NewCard("ОБЪЕКТ", "", container.NewVBox(combo, iconDisp, progress, controlsContainer, widget.NewButton("СМЕНИТЬ РОЛЬ", func() { isRKN = !isRKN }))),
		hackGameBtn, log,
	))

	window.SetContent(container.NewPadded(container.NewVScroll(shakeContainer)))
	window.ShowAndRun()
}