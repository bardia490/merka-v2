package database

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// TODO: at this point the prompting functions below are only used for
// getting user input based on some suggestions so it might be better to
// rename them to PromptOption or something

// promptPage holds the state for a single prompting page instance
type promptPage struct {
	Chan            chan []string
	validInputs     []string
	suggestionsPane *tview.List
	input           *tview.InputField
	statusView      *tview.TextView
	card            *tview.Flex
	validator       func(string) (bool, string)
	onAccept        func(string)
	settings        promptSettings
}

// settings used for altering the look of the different aspects of the
// prompt pages.
// NOTE: if both Suggestions and Hints are set to true the Suggestions
// will be displayed.
type promptSettings struct {
	statusViewLabel      string // label for updating the validation
	showSuggestionsPane  bool   // wether to show suggestions or not
	suggestionsPaneLabel string // label for the autocomplete suggestions
	showHintsPane        bool   // wether to show Hints or not
	HintsPaneLabel       string // label for the autocomplete Hints
}

// Package-level instances for different prompt pages
var workPromptPage = &promptPage{Chan: make(chan []string)}
var addWorkPromptPage = &promptPage{Chan: make(chan []string)}
var addTimePromptPage = &promptPage{Chan: make(chan []string)}
var addTimePricePromptPage = &promptPage{Chan: make(chan []string)}

// updates what the user sees on the suggestions (right) pane
func (p *promptPage) updateSuggestions(currentText string) {
	trimmed := strings.TrimSpace(currentText)
	p.suggestionsPane.Clear()

	count := 0
	for _, option := range p.validInputs {
		if trimmed == "" || strings.HasPrefix(strings.ToLower(option), strings.ToLower(trimmed)) {
			selectedOption := option
			// AddItem sets the text and a callback fired on Click or Enter
			p.suggestionsPane.AddItem("  • "+selectedOption, "", 0, func() {
				p.input.SetText(selectedOption) // Fill input with chosen option
				App.app.SetFocus(p.input)       // Return focus to input
			})
			count++
		}
	}

	if count == 0 {
		p.suggestionsPane.AddItem("  [#f38ba8]No matching Items[-]", "", 0, nil)
	}
}

// run listens for new options on the channel and updates the UI
func (p *promptPage) run() {
	for {
		p.validInputs = <-p.Chan
		App.app.QueueUpdateDraw(func() {
			// in the beginning the input field is empty
			// so we don't suggest anything
			if p.settings.showSuggestionsPane {
				p.updateSuggestions("")
			}
			p.input.SetText("")
		})
	}
}

// build creates the UI for the prompting page
func (p *promptPage) build(pageName string, label string, onAccept func(string), settings promptSettings) {
	p.onAccept = onAccept
	p.settings = settings

	// Feedback / Status Label
	p.statusView = tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter)
	p.statusView.SetBackgroundColor(colCardBg)
	p.statusView.SetText("[#6c7086]" + settings.statusViewLabel + ".[-]")

	// Input Field
	p.input = tview.NewInputField().
		SetLabel("  " + label + ": ").
		SetFieldWidth(28).
		SetPlaceholder("").
		SetPlaceholderTextColor(colSubtext)

	// Styling the input field
	p.input.SetLabelColor(colCyan)
	p.input.SetFieldTextColor(colText)
	p.input.SetFieldBackgroundColor(tcell.NewHexColor(0x313244))
	p.input.SetBackgroundColor(colCardBg)

	//mainStyle := tcell.StyleDefault.Foreground(colText).Background(colCardBg)
	//selectedStyle := tcell.StyleDefault.Foreground(colAccent).Background(tcell.NewHexColor(0x313244))

	// p.input.SetAutocompleteStyles(colCardBg, mainStyle, selectedStyle)

	p.suggestionsPane = nil
	if p.settings.showSuggestionsPane {
		p.suggestionsPane = tview.NewList().
			ShowSecondaryText(false).
			SetSelectedTextColor(colAccent).
			SetSelectedBackgroundColor(tcell.NewHexColor(0x313244)).
			SetMainTextColor(colText)

		p.suggestionsPane.SetBorder(true).
			SetTitle(p.settings.suggestionsPaneLabel).
			SetTitleAlign(tview.AlignCenter).
			SetTitleColor(colAccent).
			SetBorderColor(colAccent).
			SetBackgroundColor(colCardBg)
		p.suggestionsPane.SetMouseCapture(func(action tview.MouseAction, event *tcell.EventMouse) (tview.MouseAction, *tcell.EventMouse) {
			switch action {
			case tview.MouseScrollUp:
				cur := p.suggestionsPane.GetCurrentItem()
				if cur > 0 {
					p.suggestionsPane.SetCurrentItem(cur - 1)
				}
				return action, nil // Event consumed
			case tview.MouseScrollDown:
				cur := p.suggestionsPane.GetCurrentItem()
				if cur < p.suggestionsPane.GetItemCount()-1 {
					p.suggestionsPane.SetCurrentItem(cur + 1)
				}
				return action, nil // Event consumed
			}
			return action, event
		})

		p.suggestionsPane.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			if event.Key() == tcell.KeyEscape {
				App.app.SetFocus(p.input)
				return nil
			}
			if event.Key() == tcell.KeyUp && p.suggestionsPane.GetCurrentItem() == 0 {
				App.app.SetFocus(p.input)
				return nil
			}
			return event
		})
	} else if p.settings.showHintsPane {
		p.suggestionsPane = tview.NewList().
			ShowSecondaryText(false).
			SetSelectedTextColor(colText).
			SetSelectedBackgroundColor(colCardBg).
			SetMainTextColor(colText)

		p.suggestionsPane.SetBorder(true).
			SetTitle(p.settings.HintsPaneLabel).
			SetTitleAlign(tview.AlignCenter).
			SetTitleColor(colAccent).
			SetBorderColor(colAccent).
			SetBackgroundColor(colCardBg)

		// Add format examples
		p.suggestionsPane.AddItem("  [#89b4fa]number[#6c7086] h:[-]      [#a6e3a1]2.5h, 3 h, 0.5H[-]", "", 0, nil)
		p.suggestionsPane.AddItem("  [#89b4fa]number[#6c7086] m:[-]      [#a6e3a1]45m, 30.5 m, 10M[-]", "", 0, nil)
		p.suggestionsPane.AddItem("  [#89b4fa]number1[#6c7086] : [#89b4fa]number2[-]  [#a6e3a1]1:30, 2.5:15, 01 : 45.5[-]", "", 0, nil)

		// Optional: disable keyboard navigation
		p.suggestionsPane.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			return event // Don't consume any keys
		})
	}

	if p.settings.showSuggestionsPane {
		p.updateSuggestions("")
	}

	// Autocomplete suggestion generator
	//p.input.SetAutocompleteFunc(func(currentText string) (entries []string) {
	//	currentText = strings.TrimSpace(currentText)
	//	if currentText == "" {
	//		return nil
	//	}
	//	for _, option := range p.validInputs {
	//		if strings.HasPrefix(strings.ToLower(option), strings.ToLower(currentText)) {
	//			entries = append(entries, option)
	//		}
	//	}
	//	return entries
	//})

	// Outer card container to handle the dynamic border color
	p.card = tview.NewFlex().
		SetDirection(tview.FlexRow)

	p.card.SetBorder(true).
		//SetTitle(" 🚀 SELECT AN OPTION ").
		SetTitleColor(colAccent).
		SetBorderColor(colAccent).
		SetBackgroundColor(colCardBg).
		SetBorderPadding(1, 1, 2, 2)

	//  Real-Time Validator (Fires on every keystroke)
	p.input.SetChangedFunc(func(text string) {
		if p.settings.showSuggestionsPane {
			p.updateSuggestions(text)
		}
		if strings.TrimSpace(text) == "" {
			p.card.SetBorderColor(colAccent)
			p.statusView.SetText("[#6c7086]" + p.settings.statusViewLabel + ".[-]")
			return
		}

		isValid, msg := currentStringValidator(text)
		if isValid {
			p.card.SetBorderColor(colSuccess)
			p.statusView.SetText(fmt.Sprintf("[%s]%s[-]", colSuccess.TrueColor().String(), msg))
		} else {
			p.card.SetBorderColor(colError)
			p.statusView.SetText(fmt.Sprintf("[%s]%s[-]", colError.TrueColor().String(), msg))
		}
	})

	// Submit Validation (Fires on Enter)
	p.input.SetDoneFunc(func(key tcell.Key) {
		switch key {
		case tcell.KeyEnter:
			text := p.input.GetText()
			isValid, msg := currentStringValidator(text)

			if !isValid {
				p.card.SetBorderColor(colError)
				p.statusView.SetText(fmt.Sprintf("[%s]Cannot submit! %s[-]", colError.TrueColor().String(), msg))
				return
			}

			p.onAccept(text)
		}
		p.input.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			if event.Key() == tcell.KeyDown || event.Key() == tcell.KeyTab {
				if p.suggestionsPane.GetItemCount() > 0 {
					App.app.SetFocus(p.suggestionsPane)
					return nil
				}
			}
			return event
		})
	})

	// Keyboard hint banner
	hints := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter)
	hints.SetBackgroundColor(colCardBg)
	hints.SetText("[#6c7086][Tab/↓] Autocomplete   [Enter] Submit   [Esc] Quit[-]")

	// Assemble card elements
	p.card.
		AddItem(p.input, 1, 0, true).
		AddItem(tview.NewBox().SetBackgroundColor(colCardBg), 1, 0, false).
		AddItem(p.statusView, 1, 0, false).
		AddItem(tview.NewBox().SetBackgroundColor(colCardBg), 1, 0, false).
		AddItem(hints, 1, 0, false)

	// Center the card in the terminal using Flex columns & rows
	layout := tview.NewFlex().
		SetDirection(tview.FlexRowCSS).
		AddItem(nil, 0, 1, false). // blank
		AddItem(tview.NewFlex().
			SetDirection(tview.FlexColumnCSS). // set the main axis to columns
			AddItem(nil, 0, 1, false).
			AddItem(p.card, 9, 0, true).
			AddItem(nil, 0, 1, false),
			0, 1, true,
		)
	if (p.settings.showSuggestionsPane || p.settings.showHintsPane) && p.suggestionsPane != nil {
		layout.AddItem(p.suggestionsPane, 0, 1, false) // suggestionsPane or hints page
	} else {
		layout.AddItem(nil, 0, 1, false) // blank
	}

	layout.SetBackgroundColor(colBg)

	App.pages.AddPage(pageName, layout, true, false)

	// Start the channel listener goroutine AFTER widgets are initialized
	go p.run()
}

// Convenience functions for creating specific prompt pages
// NOTE: before calling this function the user must use either of the
// Validate* functions in validators.go or define and set their own validator
// BEFORE using this function since these function will accept and verify input based
// on that and if the validator is not set any input is accepted
// In order to define your'e own validator read the [validateStringInput] type signature
// from validators.go
func addSelectWorkPrompt(pageName string, onAccept func(string)) {
	settings := promptSettings{
		statusViewLabel:      "Please choose an option",
		showSuggestionsPane:  true,
		suggestionsPaneLabel: "Work Names",
	}
	workPromptPage.build(pageName, "Work", onAccept, settings)
}

// NOTE: before calling this function the user must use either of the
// Validate* functions in validators.go or define and set their own validator
// BEFORE using this function since these function will accept and verify input based
// on that and if the validator is not set any input is accepted
// In order to define your'e own validator read the [validateStringInput] type signature
// from validators.go
func addAddWorkPrompt(pageName string, onAccept func(string)) {
	settings := promptSettings{
		statusViewLabel:      "Please choose a new name",
		showSuggestionsPane:  true,
		suggestionsPaneLabel: "Existing Work Names",
	}
	addWorkPromptPage.build(pageName, "Work", onAccept, settings)
}

// NOTE: before calling this function the user must use either of the
// Validate* functions in validators.go or define and set their own validator
// BEFORE using this function since these function will accept and verify input based
// on that and if the validator is not set any input is accepted
// In order to define your'e own validator read the [validateStringInput] type signature
// from validators.go
func addTimePrompt(pageName string, onAccept func(string)) {
	settings := promptSettings{
		statusViewLabel:     "Please Enter Time",
		showSuggestionsPane: false,
		showHintsPane:       true,
		HintsPaneLabel:      "Available Time Formats",
	}
	addTimePromptPage.build(pageName, "Time", onAccept, settings)
}

func addTimePricePrompt(pageName string, onAccept func(string)) {
	settings := promptSettings{
		statusViewLabel:     "Please Enter Time Price",
		showSuggestionsPane: true,
		showHintsPane:       false,
		HintsPaneLabel:      "",
	}
	addTimePricePromptPage.build(pageName, "Time Price", onAccept, settings)
}

//var addTimePromptPageTest = &promptPage{Chan: make(chan []string)}
//func addTimePromptTest(pageName string, onAccept func(string)) {
//	settings := promptSettings{
//		statusViewLabel:     " Please Enter Time",
//		showSuggestionsPane: false,
//	}
//	addTimePromptPageTest.build(pageName, "Time", onAccept, settings)
//}
