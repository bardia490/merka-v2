package database

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type menuItem struct {
	ID      string
	label   string
	execute func()
}

type menu []menuItem

func addMenu(page_name string, itemList menu, title string) {
	// Header banner
	header := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter).
		SetText("\n[#cba6f7::b]Navigation Dashboard[-:-:-]\n[#6c7086]Click an item or use Arrow keys + Enter[-]")
	header.SetBackgroundColor(colCardBg)

	// Interactive List (Mouse Clickable & Keyboard Accessible)
	menuList := tview.NewList().
		ShowSecondaryText(false).
		SetHighlightFullLine(true).
		SetMainTextColor(colText).
		SetSelectedTextColor(colAccent).
		SetSelectedBackgroundColor(colSelected)

	menuList.SetBackgroundColor(colCardBg)

	// Target pages to switch to
	for _, p := range itemList {
		targetID := p.ID
		menuList.AddItem(fmt.Sprintf("  ❯ %s", p.label), "", 0, func() {
			switch targetID {
			case p.ID:
				p.execute()
			default:
				App.pages.SwitchToPage(targetID)
			}
		})
	}

	// Global key overrides inside the card
	menuList.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyCtrlC {
			App.app.Stop()
			return nil
		}
		return event
	})
	// add our own mouse capture
	menuList.SetMouseCapture(func(action tview.MouseAction, event *tcell.EventMouse) (tview.MouseAction, *tcell.EventMouse) {
		switch action {
		case tview.MouseScrollUp:
			cur := menuList.GetCurrentItem()
			if cur > 0 {
				menuList.SetCurrentItem(cur - 1)
			}
			return tview.MouseConsumed, nil

		case tview.MouseScrollDown:
			cur := menuList.GetCurrentItem()
			if cur < menuList.GetItemCount()-1 {
				menuList.SetCurrentItem(cur + 1)
			}
			return tview.MouseConsumed, nil
		}
		return action, event
	})
	// Inner Card containing header + interactive items
	cardContent := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 4, 1, false).
		AddItem(menuList, len(itemList)+1, 1, true)
	cardContent.SetBackgroundColor(colCardBg)

	cardContent.SetBorder(true).
		SetBorderColor(colSubtext).
		SetTitle("[#89dceb::b] " + title + " [-:-:-]").
		SetTitleAlign(tview.AlignCenter)

	// Centered Layout (Rows + Columns Flex)
	layout := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false). // Top spacer
		AddItem(tview.NewFlex().
			SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).         // Left spacer
			AddItem(cardContent, 46, 1, true). // Centered Card (width 46)
			AddItem(nil, 0, 1, false),         // Right spacer
			len(itemList)+7, 1, true, // Height dynamically scaled to items
		).
		AddItem(nil, 0, 1, false) // Bottom spacer

	layout.SetBackgroundColor(colBg)

	App.pages.AddPage(page_name, layout, true, false)
}
