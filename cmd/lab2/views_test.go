package main

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/xuri/excelize/v2"

	"github.com/yr3kdvdv/exam-ticket-generator-go/internal/lab2"
)

func TestViewsRender(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(&graphiteTheme{})
	group := widget.NewSelect([]string{"TI-221", "TI-222"}, nil)
	group.PlaceHolder = "Выберите группу"
	group.SetSelected("TI-221")
	student := widget.NewSelect([]string{"Popescu Ana"}, nil)
	student.PlaceHolder = "Выберите студента"
	student.SetSelected("Popescu Ana")
	generate := widget.NewButtonWithIcon("Сгенерировать билет", theme.NavigateNextIcon(), nil)
	generate.Importance = widget.HighImportance
	generate.IconPlacement = widget.ButtonIconTrailingText
	status := widget.NewLabel("Загружено билетов: 20")
	status.Wrapping = fyne.TextWrapWord

	views := []struct {
		name string
		size fyne.Size
		view fyne.CanvasObject
	}{
		{
			name: "selection",
			size: fyne.NewSize(1100, 640),
			view: selectionView(
				group,
				student,
				generate,
				status,
			),
		},
		{
			name: "result",
			size: fyne.NewSize(1100, 640),
			view: resultView(
				lab2.Result{Group: "TI-221", Student: lab2.Student{LastName: "Popescu", FirstName: "Ana"}, TicketNumber: 7},
				lab2.Ticket{Questions: [3]string{
					"Explicați etapele analizei cerințelor pentru un sistem informațional.",
					"Descrieți rolul diagramelor UML în proiectarea sistemului.",
					"Cum se verifică integritatea datelor în baza de date proiectată?",
				}},
				func() {},
			),
		},
	}

	for _, tc := range views {
		t.Run(tc.name, func(t *testing.T) {
			window := test.NewWindow(tc.view)
			defer window.Close()
			window.Resize(tc.size)
			window.Show()
			captured := window.Canvas().Capture()
			if captured == nil || captured.Bounds().Dx() < int(tc.size.Width) || captured.Bounds().Dy() < int(tc.size.Height) {
				t.Fatalf("incomplete view capture: %v", captured)
			}
			if dir := os.Getenv("LAB2_PREVIEW_DIR"); dir != "" {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				file, err := os.Create(filepath.Join(dir, tc.name+".png"))
				if err != nil {
					t.Fatal(err)
				}
				if err := png.Encode(file, captured); err != nil {
					file.Close()
					t.Fatal(err)
				}
				if err := file.Close(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestIssueTicketAndReturn(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	dir := t.TempDir()
	for _, name := range []string{"students.xlsx", "tickets.docx"} {
		data, err := os.ReadFile(filepath.Join("..", "..", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	window, group, student, generate := buildSelectionWindow(a, dir)
	defer window.Close()
	window.Show()
	if !student.Disabled() || !generate.Disabled() {
		t.Fatal("student and issue controls must start disabled")
	}
	group.SetSelected(group.Options[0])
	student.SetSelected(student.Options[0])
	group.SetSelected(group.Options[1])
	if student.Selected != "" || !generate.Disabled() {
		t.Fatal("changing the group must clear the student and disable issuance")
	}
	student.SetSelected(student.Options[0])
	if generate.Disabled() {
		t.Fatal("valid selection did not enable issuance")
	}

	group.SetSelected("EMPTY")
	if len(student.Options) != 0 || !student.Disabled() || !generate.Disabled() {
		t.Fatal("an empty group must clear and disable the student and issue controls")
	}
	group.SetSelected("TI-221")
	selected := student.Options[0]
	student.SetSelected(selected)
	path := filepath.Join(dir, "results.xlsx")

	readRows := func() [][]string {
		t.Helper()
		file, err := excelize.OpenFile(path)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		rows, err := file.GetRows(lab2.ResultsSheet)
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	closeTicket := func(number string) {
		t.Helper()
		wantTitle := "Ваш билет № " + number
		for _, ticket := range a.Driver().AllWindows() {
			if ticket.Title() != wantTitle {
				continue
			}
			ticket.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyEscape})
			if open := a.Driver().AllWindows(); slices.Contains(open, ticket) || !slices.Contains(open, window) {
				t.Fatal("Escape must close only the ticket window")
			}
			return
		}
		t.Fatalf("issuing a ticket did not open %q", wantTitle)
	}

	test.Tap(generate)
	first := readRows()
	if len(first) != 2 {
		t.Fatalf("first issuance did not save one row immediately: %v", first)
	}
	issued := first[1]
	if len(issued) != 6 || issued[0] != "TI-221" || strings.Join(issued[1:3], " ") != selected || issued[5] != "нет" {
		t.Fatalf("unexpected first result: %v", issued)
	}
	closeTicket(issued[3])

	// Seed an inconsistent later result so the test distinguishes the first
	// assignment from the most recent entry.
	different := 1
	if issued[3] == "1" {
		different = 2
	}
	if err := lab2.SaveResult(path, lab2.Result{
		Group:        issued[0],
		Student:      lab2.Student{LastName: issued[1], FirstName: issued[2]},
		TicketNumber: different,
		Repeated:     true,
		At:           time.Now().Add(time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	beforeRepeat := readRows()

	test.Tap(generate)
	rows := readRows()
	if len(rows) != 4 || !slices.EqualFunc(rows[:3], beforeRepeat, slices.Equal[[]string]) {
		t.Fatalf("repeat did not preserve previous results: %v", rows)
	}
	repeated := rows[3]
	if len(repeated) != 6 || !slices.Equal(repeated[:4], issued[:4]) || repeated[5] != "да" {
		t.Fatalf("repeat did not save the first ticket number: %v", repeated)
	}
	closeTicket(issued[3])
}

func TestMissingInputsDisableIssuance(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	window, group, student, generate := buildSelectionWindow(a, t.TempDir())
	defer window.Close()

	if len(group.Options) != 0 || !student.Disabled() || !generate.Disabled() {
		t.Fatal("invalid input files must leave issuance disabled")
	}
}
