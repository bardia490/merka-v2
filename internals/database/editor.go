package database

import (
	"strconv"
)

func addEditorsPage(page_name string) {
	// Target pages to switch to
	item_list := menu{
		{
			ID:    "Works",
			label: "Update Monjog/Material/Time in a work",
			execute: func() {
				// TODO: clean the following expressions
				// i wrote this things as a means of proving
				// my point but it really needs to be cleaned up (Does it?)
				worknames := make([]string, len(db.Works))
				i := 0
				for workname := range db.Works {
					worknames[i] = workname
					i += 1
				}
				workPromptPage.Chan <- worknames
				SetValidateBasedOnOptions(worknames)
				App.pages.SwitchToPage("Select") // select a work
			},
		},
		{
			ID:    "Monjogs",
			label: "Update Monjog Prices",
			execute: func() {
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
			},
		},
		{
			ID:    "Materials",
			label: "Update Materials Prices",
			execute: func() {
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
			},
		},
		{
			ID:    "AdditionalCosts",
			label: "Update Additional Costs Prices",
			execute: func() {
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
			},
		},
		{
			ID:    "PriceTags",
			label: "Update Price Tags Prices",
			execute: func() {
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
			},
		},
		{
			ID:    "TimePrice",
			label: "Update Time Price/min",
			execute: func() {
				price_tags := make([]string, len(db.PriceTags)) // [][]string
				i := 0
				for tag_name := range db.PriceTags {
					price_tags[i] = tag_name
					i += 1
				}
				addTimePricePromptPage.Chan <- price_tags
				SetValidationBasedOnUserFunc(validatePrice, "Time Price has to be a number or a price Tag")
				App.pages.SwitchToPage("SetTimePrice")
			},
		},
		{
			ID:    "Start",
			label: "Back",
			execute: func() {
				App.pages.SwitchToPage("Start")
			},
		},
	}
	addMenu(page_name, item_list, "Editor")
}
