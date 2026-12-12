package database

import "strconv"

func addAllPages() {
	addEditorsPage("editor")
	addSelectWorkPrompt("Select", func(name string) { // for now this is only going to be used for editor
		App.Results.ValString = name
		App.Results.IsValueSet = true
		App.pages.SwitchToPage("WorkEditor")
	})
	addTablePage("Table")
	addTodoPage("TODO")
	addOperationStatusPage("OperationStatus")
	addMultiplierPage("WorksToTable", func(answer float64) {
		// set up the table and draw it
		fillWorkTable(answer)
		App.pages.SwitchToPage("Table")
	})
	addMultiplierPage("WorksToFile", func(answer float64) {
		// set up the table and draw it
		WriteWorksToFile(answer)
		OperationNameChan <- "Writing work prices to file"
		OperationErrorChan <- nil
		App.pages.SwitchToPage("OperationStatus")
	})
	addAddWorkPrompt("AddWork", func(answer string) {
		GetMonjogsChan <- []Item{}
		App.Results.ValString = answer
		App.Results.IsValueSet = true
		App.pages.SwitchToPage("getMonjogs")
	})
	addGetMonjogsPage("getMonjogs", func(items []Item) {
		// items returned here have the form []{name, count, price}
		work_name := App.Results.ValString
		// add the work to the database
		db.Works[work_name] = Work{
			Monjogs:   make(map[string]float64, len(items)),
			Materials: make(map[string]float64),
		}
		for _, item := range items {
			val, _ := strconv.ParseFloat(item[1], 64)
			price, _ := ParsePrice(item[2])
			db.Works[work_name].Monjogs[item[0]] = val
			db.Codes[item[0]] = price
		}
		GetMaterialsChan <- []Item{}
		App.pages.SwitchToPage("getMaterials")
	})
	addGetMaterialsPage("getMaterials", func(items []Item) {
		// items returned here have the form []{name, count, price}
		work_name := App.Results.ValString
		for _, item := range items {
			val, _ := strconv.ParseFloat(item[1], 64)
			price, _ := ParsePrice(item[2])
			db.Works[work_name].Materials[item[0]] = val
			db.OtherMaterials[item[0]] = price
		}
		addTimePromptPage.Chan <- []string{}
		SetValidationBasedOnUserFunc(ValidateTime, "time format is not correct")
		App.pages.SwitchToPage("GetTimeForWork")
	})
	addTimePrompt("GetTimeForWork", func(in string) {
		work_name := App.Results.ValString
		minutes, _ := ExtractTime(in)
		work := db.Works[work_name]
		work.Time = minutes
		db.Works[work_name] = work
		App.pages.SwitchToPage("Start")
	})
	addTimePricePrompt("SetTimePrice", func(in string) {
		p, _ := ParsePrice(in)
		db.Time["price"] = p
		App.pages.SwitchToPage("Start")
	})
	addSetMonjogsPage("setMonjogs", func(items []Item) {
		// items returned here have the form []{name, price}
		for _, item := range items {
			price, _ := ParsePrice(item[1]) // they have already been verified
			db.Codes[item[0]] = price
		}
		App.pages.SwitchToPage("editor")
	})
	addSetMonjogsWorkPage("setMonjogsCount", func(items []Item) {
		// items returned here have the form []{name, count}
		work_name := App.Results.ValString
		for _, item := range items {
			count, _ := ParseCount(item[1]) // they have already been verified
			db.Works[work_name].Monjogs[item[0]] = float64(count)
		}
		App.pages.SwitchToPage("WorkEditor")
	})
	addSetMaterialsPage("setMaterials", func(items []Item) {
		// items returned here have the form []{name, price}
		for _, item := range items {
			price, err := ParsePrice(item[1])
			if err == nil {
				db.OtherMaterials[item[0]] = price
			}
		}
		App.pages.SwitchToPage("editor")
	})
	addSetMaterialsWorkPage("setMaterialsCount", func(items []Item) {
		// items returned here have the form []{name, count}
		work_name := App.Results.ValString
		for _, item := range items {
			count, _ := ParseCount(item[1]) // they have already been verified
			db.Works[work_name].Materials[item[0]] = float64(count)
		}
		App.pages.SwitchToPage("WorkEditor")
	})
	addSetAdditionalCostsPage("setAdditionalCosts", func(items []Item) {
		// items returned here have the form []{name, price}
		for _, item := range items {
			price, err := ParsePrice(item[1])
			if err == nil {
				db.AdditionalCosts[item[0]] = price
			}
		}
		App.pages.SwitchToPage("editor")
	})
	addSetPriceTagsPage("setPriceTags", func(items []Item) {
		// items returned here have the form []{name, float64}
		for _, item := range items {
			price, err := strconv.ParseFloat(item[1], 64)
			if err == nil {
				db.PriceTags[item[0]] = price
			}
		}
		App.pages.SwitchToPage("editor")
	})
	edit_work_list := menu{
		{
			ID:    "Monjogs",
			label: "update Monjogs name and count for work",
			execute: func() {
				work_name := App.Results.ValString
				// monjogs: map[string]float64
				monjogs := make([]Item, len(db.Works[work_name].Monjogs)) // [][]string
				i := 0
				for codename, count := range db.Works[work_name].Monjogs {
					monjogs[i] = make([]string, 3)
					monjogs[i][0] = codename
					float_count := strconv.FormatFloat(count, 'f', 2, 64)
					monjogs[i][1] = float_count[:len(float_count)-3]
					monjogs[i][2] = db.Codes[codename].String()
					i += 1
				}
				SetMonjogsWorkChan <- monjogs
				App.pages.SwitchToPage("setMonjogsCount")
			},
		},
		{
			ID:    "Materials",
			label: "update Materials name and count for work",
			execute: func() {
				work_name := App.Results.ValString
				// monjogs: map[string]float64
				materials := make([]Item, len(db.Works[work_name].Materials)) // [][]string
				i := 0
				for material_name, count := range db.Works[work_name].Materials {
					materials[i] = make([]string, 2)
					materials[i][0] = material_name
					float_count := strconv.FormatFloat(count, 'f', 2, 64)
					materials[i][1] = float_count[:len(float_count)-3]
					materials[i][2] = db.OtherMaterials[material_name].String()
					i += 1
				}
				SetMaterialsWorkChan <- materials
				App.pages.SwitchToPage("setMaterialsCount")
			},
		},
		{
			ID:    "Time",
			label: "update time for work",
			execute: func() {
				addTimePromptPage.Chan <- []string{}
				SetValidationBasedOnUserFunc(ValidateTime, "time format is not correct")
				App.pages.SwitchToPage("GetTimeForWork")
			},
		},
		{
			ID:    "Start",
			label: "Back",
			execute: func() {
				App.pages.SwitchToPage("editor")
			},
		},
	}
	addMenu("WorkEditor", edit_work_list, "Work Editor")
}

func addStartingPage(page_name string) {
	item_list := menu{
		{
			ID:    "DisplayWorkPrices",
			label: "Calculate Work Prices",
			execute: func() {
				App.pages.SwitchToPage("WorksToTable")
			},
		},
		{
			ID:    "WriteWorksToFile",
			label: "Write Work Prices to File",
			execute: func() {
				App.pages.SwitchToPage("WorksToFile")
			},
		},
		{
			ID:    "Select",
			label: "Select Work Name",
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
				App.pages.SwitchToPage("Select")
			},
		},
		{
			ID:    "AddWork",
			label: "Add Work",
			execute: func() {
				// TODO: clean the following expressions
				// i wrote this things as a means of proving
				// my point but it really needs to be cleaned up
				worknames := make([]string, len(db.Works))
				i := 0
				for workname := range db.Works {
					worknames[i] = workname
					i += 1
				}
				addWorkPromptPage.Chan <- worknames
				SetValidateBasedOnNotInOptions(worknames)
				App.pages.SwitchToPage("AddWork")
			},
		},
		{
			ID:    "editor",
			label: "Editors Page",
			execute: func() {
				App.pages.SwitchToPage("editor")
			},
		},
		{
			ID:    "Exit",
			label: "Exit the App",
			execute: func() {
				App.app.Stop() // TODO: add a clean up function for saving and stuff if needed
			},
		},
	}
	addMenu(page_name, item_list, "Home")
	addAllPages()
	App.pages.SwitchToPage("Start")
}
