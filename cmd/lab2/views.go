package main

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/yr3kdvdv/exam-ticket-generator-go/internal/lab2"
)

func gap(w, h float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

func inset(child fyne.CanvasObject, top, bottom, left, right float32) fyne.CanvasObject {
	return container.NewBorder(gap(0, top), gap(0, bottom), gap(left, 0), gap(right, 0), child)
}

func rounded(fill color.Color, radius float32) *canvas.Rectangle {
	r := canvas.NewRectangle(fill)
	r.CornerRadius = radius
	return r
}

func headline(value string, size float32, fill color.Color, bold bool) *canvas.Text {
	t := canvas.NewText(value, fill)
	t.TextSize = size
	t.TextStyle.Bold = bold
	return t
}

func ticketMark() fyne.CanvasObject {
	base := rounded(palette.accentSurface, 13)
	outline := rounded(color.Transparent, 5)
	outline.StrokeColor = palette.accent
	outline.StrokeWidth = 2
	outline.Resize(fyne.NewSize(36, 24))
	outline.Move(fyne.NewPos(10, 14))

	leftNotch := canvas.NewCircle(palette.accentSurface)
	leftNotch.Resize(fyne.NewSize(9, 9))
	leftNotch.Move(fyne.NewPos(5, 21.5))
	rightNotch := canvas.NewCircle(palette.accentSurface)
	rightNotch.Resize(fyne.NewSize(9, 9))
	rightNotch.Move(fyne.NewPos(41, 21.5))

	line := rounded(palette.accent, 1)
	line.Resize(fyne.NewSize(17, 2))
	line.Move(fyne.NewPos(20, 22))
	shortLine := rounded(palette.accent, 1)
	shortLine.Resize(fyne.NewSize(11, 2))
	shortLine.Move(fyne.NewPos(20, 28))

	symbol := container.NewWithoutLayout(outline, leftNotch, rightNotch, line, shortLine)
	return container.NewGridWrap(fyne.NewSize(56, 52), container.NewStack(base, symbol))
}

func appHeader() fyne.CanvasObject {
	titles := container.NewVBox(
		headline("Экзаменационные билеты", 38, palette.ink, true),
		headline("Proiectarea Sistemelor Informaționale", 14, palette.muted, false),
	)
	return container.NewHBox(ticketMark(), gap(12, 0), titles)
}

func workspaceView(form, panel fyne.CanvasObject) fyne.CanvasObject {
	glow := canvas.NewRadialGradient(palette.glow, palette.background)
	glow.CenterOffsetX = 0.88
	glow.CenterOffsetY = -0.90
	sidebar := container.NewStack(gap(255, 0), form)
	body := container.NewBorder(nil, nil, inset(sidebar, 0, 0, 0, 20), nil, panel)
	content := container.NewBorder(inset(appHeader(), 0, 17, 0, 0), nil, nil, nil, body)
	return container.NewStack(glow, inset(content, 20, 20, 24, 24))
}

func field(label string, value fyne.CanvasObject) fyne.CanvasObject {
	return container.NewVBox(
		headline(label, 16, palette.ink, true),
		container.NewStack(gap(0, 48), value),
	)
}

func formView(group, student, generate, status fyne.CanvasObject) fyne.CanvasObject {
	return container.NewVBox(
		gap(0, 14),
		field("Группа", group),
		gap(0, 12),
		field("Студент", student),
		gap(0, 18),
		widget.NewSeparator(),
		gap(0, 12),
		container.NewStack(gap(0, 52), generate),
		status,
	)
}

func ticketPanel(content fyne.CanvasObject) fyne.CanvasObject {
	base := rounded(palette.panel, 15)
	base.StrokeColor = palette.border
	base.StrokeWidth = 1
	base.Shadow = canvas.Shadow{
		Color:      color.NRGBA{A: 95},
		BlurRadius: 16,
		Offset:     fyne.NewPos(0, 8),
		Variant:    canvas.DropShadow,
	}
	return container.NewStack(base, inset(content, 16, 16, 20, 20))
}

func selectionView(group, student *widget.Select, generate *widget.Button, status *widget.Label) fyne.CanvasObject {
	emptyState := container.NewVBox(
		container.NewCenter(ticketMark()),
		gap(0, 8),
		container.NewCenter(headline("Билет появится здесь", 24, palette.ink, true)),
	)
	panel := ticketPanel(container.NewCenter(emptyState))
	return workspaceView(formView(group, student, generate, status), panel)
}

func selectedValue(text string) fyne.CanvasObject {
	value := widget.NewLabel(text)
	value.Truncation = fyne.TextTruncateEllipsis
	background := rounded(palette.field, 8)
	background.StrokeWidth = 1
	background.StrokeColor = palette.border
	return container.NewStack(background, inset(value, 0, 0, 5, 5))
}

func questionCard(number int, question string) fyne.CanvasObject {
	background := rounded(palette.question, 10)
	background.SetMinSize(fyne.NewSize(0, 72))

	numberText := headline(fmt.Sprintf("%d.", number), 21, palette.accent, true)
	index := container.NewGridWrap(fyne.NewSize(39, 30), container.NewCenter(numberText))
	divider := rounded(palette.accent, 1)
	divider.SetMinSize(fyne.NewSize(2, 20))
	marker := container.NewCenter(container.NewHBox(index, container.NewCenter(divider)))

	text := widget.NewLabel(question)
	text.Wrapping = fyne.TextWrapWord
	content := container.NewBorder(nil, nil, marker, nil, inset(text, 0, 0, 8, 0))
	return container.NewStack(background, inset(content, 4, 4, 5, 8))
}

func resultView(result lab2.Result, ticket lab2.Ticket, back func()) fyne.CanvasObject {
	generate := widget.NewButton("Сгенерировать билет", nil)
	generate.Disable()
	form := formView(selectedValue(result.Group), selectedValue(result.Student.Label()), generate, gap(0, 0))

	title := container.NewHBox(
		headline("Ваш билет №", 37, palette.ink, true),
		gap(6, 0),
		headline(fmt.Sprintf("%02d", result.TicketNumber), 46, palette.accent, true),
	)
	heading := container.NewVBox(title, gap(0, 9), widget.NewSeparator(), gap(0, 10))
	questions := container.NewVBox(
		questionCard(1, ticket.Questions[0]),
		gap(0, 4),
		questionCard(2, ticket.Questions[1]),
		gap(0, 4),
		questionCard(3, ticket.Questions[2]),
	)
	scroll := container.NewVScroll(questions)
	scroll.SetMinSize(fyne.NewSize(0, 170))

	statusText := "Сохранено в results.xlsx"
	if result.Repeated {
		statusText = "Повтор сохранён в results.xlsx"
	}
	checkIcon := widget.NewIcon(theme.NewColoredResource(theme.ConfirmIcon(), theme.ColorNameForegroundOnPrimary))
	check := container.NewGridWrap(fyne.NewSize(20, 20), container.NewStack(
		canvas.NewCircle(palette.success),
		container.NewCenter(container.NewGridWrap(fyne.NewSize(14, 14), checkIcon)),
	))
	status := container.NewHBox(check, gap(4, 0), headline(statusText, 14, palette.success, true))
	backButton := widget.NewButton("Закрыть (Esc)", back)
	backButton.Importance = widget.LowImportance
	buttonOutline := rounded(color.Transparent, 8)
	buttonOutline.StrokeColor = palette.accent
	buttonOutline.StrokeWidth = 1
	closeControl := container.NewStack(buttonOutline, backButton)
	footer := container.NewVBox(
		gap(0, 11),
		widget.NewSeparator(),
		gap(0, 9),
		container.NewBorder(nil, nil, container.NewCenter(status), closeControl),
	)
	panel := ticketPanel(container.NewBorder(heading, footer, nil, nil, scroll))
	return workspaceView(form, panel)
}
