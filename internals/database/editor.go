package database

import (
	"fmt"
	"strconv"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func addEditorsPage(page_name string) {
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
	pagesList := []struct {
		ID    string
		Label string
	}{
		{ID: "Monjogs", Label: "Update Monjog Prices"},
		{ID: "Materials", Label: "Update Materials Prices"},
		{ID: "AdditionalCosts", Label: "Update Additional Costs Prices"},
		{ID: "PriceTags", Label: "Update Price Tags Prices"},
		{ID: "Start", Label: "Back"},
	}

	for _, p := range pagesList {
		targetID := p.ID
		menuList.AddItem(fmt.Sprintf("  ❯ %s", p.Label), "", 0, func() {
			switch targetID {
			case "Monjogs":
				// Codes map[string]Price
				codes := make([]Item, len(db.Codes)) // [][]string
				i := 0
				for codename, price := range db.Codes {
					codes[i] = make([]string, 2)
					codes[i][0] = codename
					codes[i][1] = price.String()
					i += 1
				}
				SetMonjogsChan <- codes
				App.pages.SwitchToPage("setMonjogs")
			case "Materials":
				// Materials map[string]Price
				materials := make([]Item, len(db.OtherMaterials)) // [][]string
				i := 0
				for material_name, price := range db.OtherMaterials {
					materials[i] = make([]string, 2)
					materials[i][0] = material_name
					materials[i][1] = price.String()
					i += 1
				}
				SetMaterialsChan <- materials
				App.pages.SwitchToPage("setMaterials")
			case "AdditionalCosts":
				//AdditionalCosts map[string]Price
				additional_costs := make([]Item, len(db.AdditionalCosts)) // [][]string
				i := 0
				for cost_name, price := range db.AdditionalCosts {
					additional_costs[i] = make([]string, 2)
					additional_costs[i][0] = cost_name
					additional_costs[i][1] = price.String()
					i += 1
				}
				SetAdditionalCostsChan <- additional_costs
				App.pages.SwitchToPage("setAdditionalCosts")
			case "PriceTags":
				price_tags := make([]Item, len(db.PriceTags)) // [][]string
				i := 0
				for tag_name, price := range db.PriceTags {
					price_tags[i] = make([]string, 2)
					price_tags[i][0] = tag_name
					price_tags[i][1] = strconv.FormatFloat(price, 'f', 2, 64)
					i += 1
				}
				SetPriceTagsChan <- price_tags
				App.pages.SwitchToPage("setPriceTags")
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
		AddItem(menuList, len(pagesList)+1, 1, true)
	cardContent.SetBackgroundColor(colCardBg)

	cardContent.SetBorder(true).
		SetBorderColor(colSubtext).
		SetTitle("[#89dceb::b] Home [-:-:-]").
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
			len(pagesList)+7, 1, true, // Height dynamically scaled to items
		).
		AddItem(nil, 0, 1, false) // Bottom spacer

	layout.SetBackgroundColor(colBg)

	App.pages.AddPage(page_name, layout, true, false)
}
