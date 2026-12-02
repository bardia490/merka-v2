package database

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// the page in this file is used to recieve or modify items like
// monjogs with name, prices and count

type Item struct {
	name        string
	name_err    error
	count       string
	count_value int
	count_err   error
	price       string
	price_val   Price
	price_err   error
}

var items []Item                        // global state for the items
var ItemsChan = make(chan []Item)       // a channel used for recieving and sending the information needed for this widget
var item_list *tview.List               // a list showing each items name or number (if name hasn't been set yet)
var item_form *tview.Form               // a form showing each items appropiate information
var item_status *tview.TextView         // changed from *tview.List so the status text can wrap
var name_input_field *tview.InputField  // the name input field
var count_input_field *tview.InputField // the count input field
var price_input_field *tview.InputField // the price input field

// while true, the input fields' "changed" callbacks are ignored.
// updateDraw calls SetText on the fields, which fires those callbacks,
// and they used to overwrite the stored item data.
var populating bool

// the three status rows (name, count, price) are stored here and
// rendered together into item_status, because a TextView has one text value.
var statusLines [3]string

// // usefull errors
var NAME_EMPTY_ERR error = errors.New("✗ Name cannot be empty")
var COUNT_EMPTY_ERR error = errors.New("✗ Count cannot be empty")
var COUNT_VALUE_ERR error = errors.New("✗ Count has to be bigger than zero")
var PRICE_EMPTY_ERR error = errors.New("✗ Price cannot be empty")
var PRICE_VALUE_ERR error = errors.New("✗ Could not convert value to either PriceTag or number")

func getErrText(err error) string {
	if err == nil {
		return Valid
	}
	return err.Error()
}

// helper that returns the label shown in the list for an item
func itemLabel(it Item) string {
	if it.name == "" {
		return "  • New Item"
	}
	return "  • " + it.name
}

// helper that returns the selected index, or -1 if it isn't usable.
// Prevents index-out-of-range panics in the callbacks.
func currentIndex() int {
	i := item_list.GetCurrentItem()
	if i < 0 || i >= len(items) {
		return -1
	}
	return i
}

// one place to add a row to the list. The selected handler now only
// moves focus to the form. Before, it called updateItemName("") etc.,
// which wiped the item's saved data every time you pressed Enter on it.
func addListRow(label string) {
	item_list.AddItem(label, "", 0, func() {
		App.app.SetFocus(item_form)
	})
}

// writes one status row (label + message) and redraws the status box.
// Valid messages are green, errors are red, and the label is cyan.
// The TextView wraps long messages to the box width.
func setStatus(row int, label, text string) {
	color := colError
	if text == Valid {
		color = colSuccess
	}
	statusLines[row] = fmt.Sprintf("[#%06x]%s[-]\n[#%06x]%s[-]",
		colCyan.Hex(), label, color.Hex(), text)
	item_status.SetText(strings.Join(statusLines[:], "\n\n"))
}

// if items already exist the user can use the ItemsChan to draw them on the screen
// if the items don't exist the user should send and empty slice and the function
// will handle the empty items
// the function is designed to run on a seperate goroutine before App.Run is called.
// IMPORTANT NOTE: the data must come from the ItemsChan channel
// if no data is recieved it will result in a hanging channel and a sleep goroutine
func UpdateItemsList() {
	// runs forever so we can call this function multiple times during the apps use time
	for {
		received := <-ItemsChan
		// all widget access (including addTempItem) now happens inside
		// QueueUpdateDraw. tview widgets are not thread-safe, so touching
		// them from this goroutine was a race.
		App.app.QueueUpdateDraw(func() {
			items = received
			populating = true // don't let rebuilding the list trigger callbacks

			// rebuild the list from the received items. Before, loaded
			// items were never added to the list, so SetItemText did nothing.
			item_list.Clear()
			for _, it := range items {
				addListRow(itemLabel(it))
			}
			populating = false

			if len(items) == 0 {
				items = make([]Item, 0, 10)
				addTempItem()
			}
			item_list.SetCurrentItem(0)
			updateDraw(0)
		})
	}
}

// updates the item_form based on the index of the item being displayed
func updateDraw(index int) {
	// bounds check
	if index < 0 || index >= len(items) {
		return
	}
	// block the field callbacks while we fill the fields, otherwise
	// SetText writes the values into whatever item is "current"
	prev := populating // TODO: test and make sure this doesn't cause a problem
	populating = true
	defer func() { populating = prev }()

	item_list.SetItemText(index, itemLabel(items[index]), "")
	// update the fields with appropiate item values
	name_input_field.SetText(items[index].name)
	count_input_field.SetText(items[index].count)
	price_input_field.SetText(items[index].price)
	// update the status list
	updateStatusListDraw(index)
}

// shows the "empty" error for fields that have no error stored yet
func updateStatusListDraw(index int) {
	it := items[index]

	// if no error is stored yet but the field is empty, show the "empty" error
	nameErr := it.name_err
	countErr := it.count_err
	priceErr := it.price_err

	setStatus(0, "Name", getErrText(nameErr))
	setStatus(1, "Count", getErrText(countErr))
	setStatus(2, "Price", getErrText(priceErr))
}

func clearItems() {
	index := item_list.GetCurrentItem()
	items[index] = Item{
		name_err:  NAME_EMPTY_ERR,
		count_err: COUNT_EMPTY_ERR,
		price_err: PRICE_EMPTY_ERR,
	}
	updateDraw(index)
}

func addTempItem() {
	items = append(items, Item{
		name_err:  NAME_EMPTY_ERR,
		count_err: COUNT_EMPTY_ERR,
		price_err: PRICE_EMPTY_ERR,
	})
	idx := len(items) - 1
	addListRow("  • New Item")
	// select the new item. This fires the list's changed func, which
	// calls updateDraw(idx) and clearItemss the form. Before, the form kept the
	// previous item's text and the next keystroke edited the wrong data.
	item_list.SetCurrentItem(idx)
}

func updateItemName(name string) {
	if populating { // ignore programmatic SetText calls
		return
	}
	i := currentIndex() // safe index
	if i < 0 {
		return
	}
	// always store the name, even when empty. Before, clearItemsing the
	// field left the old name in the struct.
	items[i].name = name
	// keep the list label in sync while typing
	item_list.SetItemText(i, itemLabel(items[i]), "")

	if len(name) == 0 {
		items[i].name_err = NAME_EMPTY_ERR
		setStatus(0, "Name", NAME_EMPTY_ERR.Error())
		return
	}
	items[i].name_err = nil
	setStatus(0, "Name", Valid)
}

func updateItemCount(count string) {
	if populating { // ignore programmatic SetText calls
		return
	}
	i := currentIndex() // safe index
	if i < 0 {
		return
	}
	// since tview.InputFieldInteger only accepts
	// integers the following line should be valid
	count_value, _ := strconv.Atoi(count)
	items[i].count = count
	items[i].count_value = count_value

	if len(count) == 0 {
		items[i].count_err = COUNT_EMPTY_ERR
		setStatus(1, "Count", COUNT_EMPTY_ERR.Error())
		return
	}
	if count_value <= 0 {
		items[i].count_err = COUNT_VALUE_ERR
		setStatus(1, "Count", COUNT_VALUE_ERR.Error())
		return
	}
	setStatus(1, "Count", Valid)
	items[i].count_err = nil
}

func updateItemPrice(price string) {
	if populating { // ignore programmatic SetText calls
		return
	}
	i := currentIndex() // safe index
	if i < 0 {
		return
	}
	items[i].price = price
	if len(price) == 0 {
		items[i].price_err = PRICE_EMPTY_ERR
		setStatus(2, "Price", PRICE_EMPTY_ERR.Error())
		return
	}
	var p Price
	// check to see if its a float64 (PriceValue) or not
	if val, err := strconv.ParseFloat(price, 64); err == nil {
		p.Kind = PriceValue
		p.Value = val
	} else {
		// if it wasn't float64 we will assume it was an price tag
		// check to make sure the tag exists
		if _, ok := db.PriceTags[price]; !ok {
			items[i].price_err = PRICE_VALUE_ERR
			setStatus(2, "Price", PRICE_VALUE_ERR.Error())
			return
		}
		p.Kind = PriceTag
		p.Tag = price
	}
	items[i].price_val = p
	items[i].price_err = nil
	setStatus(2, "Price", Valid)
}

func addItemsPage(pageName string) {
	item_list = tview.NewList()
	item_form = tview.NewForm()
	item_status = tview.NewTextView()

	// the whole page uses the dark background
	item_list.SetBackgroundColor(colCardBg)
	item_form.SetBackgroundColor(colCardBg)

	// list box. Rounded borders and accent title, matching the form.
	item_list.SetBorder(true).
		SetBorderColor(colBorderMuted).
		SetTitle(" Items ").
		SetTitleColor(colAccent).
		SetBorderPadding(0, 0, 1, 1)

	item_list.ShowSecondaryText(false).
		SetSelectedTextColor(colAccent).
		SetSelectedBackgroundColor(colSelected).
		SetMainTextColor(colText)
	item_list.SetSelectedFocusOnly(true)

	// form fields. Labels are cyan, typed text is the primary text
	// color, and the input background is the inner card color.
	item_form.AddInputField("Name", "", 20, nil, updateItemName).
		AddInputField("Count", "", 20, tview.InputFieldInteger, updateItemCount).
		AddInputField("Price", "", 20, nil, updateItemPrice).
		AddButton("Save", nil).
		AddButton("Clear", clearItems). // TODO: clearItems doesn't do anything right now
		AddButton("Add Item", addTempItem)
	item_form.SetButtonsAlign(tview.AlignCenter)

	// form colors (labels, text, buttons and their focus state)
	item_form.SetLabelColor(colCyan).
		SetFieldBackgroundColor(colBg).
		SetFieldTextColor(colText).
		SetButtonBackgroundColor(colSelected).
		SetButtonTextColor(colText).
		SetButtonActivatedStyle(tcell.StyleDefault.Background(colAccent).Foreground(colBg).Bold(true)).
		SetButtonStyle(tcell.StyleDefault.Background(colSelected).Foreground(colText))

	item_form.SetBorder(true).
		SetBorderColor(colBorderMuted).
		SetTitle(" Information ").
		SetTitleColor(colAccent).
		SetBorderPadding(1, 0, 1, 1) // inner padding so fields don't touch the border

	// get each of the important fields
	name_input_field, _ = item_form.GetFormItemByLabel("Name").(*tview.InputField)
	count_input_field, _ = item_form.GetFormItemByLabel("Count").(*tview.InputField)
	price_input_field, _ = item_form.GetFormItemByLabel("Price").(*tview.InputField)

	// status box. Dynamic colors enable the colored labels and
	// messages, and word wrap lets long error messages flow onto new lines.
	item_status.SetDynamicColors(true).
		SetWrap(true).
		SetWordWrap(true).
		SetTextColor(colText).
		SetBackgroundColor(colCardBg)
	item_status.SetBorder(true).
		SetBorderColor(colBorderMuted).
		SetTitle(" Status ").
		SetTitleColor(colAccent).
		SetBorderPadding(1, 0, 1, 1)

	// initial status rows before any item is selected
	setStatus(0, "Name", Valid)
	setStatus(1, "Count", Valid)
	setStatus(2, "Price", Valid)

	// when the highlighted item changes, show that item's data
	item_list.SetChangedFunc(func(index int, mainText, secondaryText string, shortcut rune) {
		updateDraw(index)
	})

	box_widths := 15
	box_heights := 20
	layout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, true).
			AddItem(item_list, box_widths+5, 0, true).
			AddItem(item_form, 2*box_widths+2, 0, true).
			AddItem(item_status, box_widths+15, 0, true).
			AddItem(nil, 0, 1, true),
			box_heights, 1, true,
		).
		AddItem(nil, 0, 1, false)
	layout.SetBackgroundColor(colBg) // page background
	App.pages.AddPage(pageName, layout, true, false)
}

// TODO: this next section is going to add an page for adding item values
// such as materials and their prices and other stuff like that. BUT this will
// (and should) not stay this way and will definitly chnage in the future. I
// will probably merge the implementations into one interface with different
// implementations

type Item2 struct {
	name      string
	name_err  error
	price     string
	price_val Price
	price_err error
}

var items2 []Item2                       // global state for the items
var ItemsChan2 = make(chan []Item2)      // a channel used for recieving and sending the information needed for this widget
var item_list2 *tview.List               // a list showing each items2 name or number (if name hasn't been set yet)
var item_form2 *tview.Form               // a form showing each items2 appropiate information
var item_status2 *tview.TextView         // changed from *tview.List so the status text can wrap
var name_input_field2 *tview.InputField  // the name input field
var price_input_field2 *tview.InputField // the price input field

// while true, the input fields' "changed" callbacks are ignored.
// updateDraw calls SetText on the fields, which fires those callbacks,
// and they used to overwrite the stored item data.
var populating2 bool

// the two status rows (name, price) are stored here and
// rendered together into item_status2, because a TextView has one text value.
var statusLines2 [2]string

// helper that returns the label shown in the list for an item
func itemLabel2(it Item2) string {
	if it.name == "" {
		return "  • New Item"
	}
	return "  • " + it.name
}

// helper that returns the selected index, or -1 if it isn't usable.
// Prevents index-out-of-range panics in the callbacks.
func currentIndex2() int {
	i := item_list2.GetCurrentItem()
	if i < 0 || i >= len(items2) {
		return -1
	}
	return i
}

// one place to add a row to the list. The selected handler now only
// moves focus to the form. Before, it called updateItemName("") etc.,
// which wiped the item's saved data every time you pressed Enter on it.
func addListRow2(label string) {
	item_list2.AddItem(label, "", 0, func() {
		App.app.SetFocus(item_form2)
	})
}

// writes one status row (label + message) and redraws the status box.
// Valid messages are green, errors are red, and the label is cyan.
// The TextView wraps long messages to the box width.
func setStatus2(row int, label, text string) {
	color := colError
	if text == Valid {
		color = colSuccess
	}
	statusLines2[row] = fmt.Sprintf("[#%06x]%s[-]\n[#%06x]%s[-]",
		colCyan.Hex(), label, color.Hex(), text)
	item_status2.SetText(strings.Join(statusLines2[:], "\n\n"))
}

// if items2 already exist the user can use the ItemsChan to draw them on the screen
// if the items2 don't exist the user should send and empty slice and the function
// will handle the empty items2
// the function is designed to run on a seperate goroutine before App.Run is called.
// IMPORTANT NOTE: the data must come from the ItemsChan channel
// if no data is recieved it will result in a hanging channel and a sleep goroutine
func UpdateItemsList2() {
	// runs forever so we can call this function multiple times during the apps use time
	for {
		received := <-ItemsChan2
		// all widget access (including addTempItem) now happens inside
		// QueueUpdateDraw. tview widgets are not thread-safe, so touching
		// them from this goroutine was a race.
		App.app.QueueUpdateDraw(func() {
			items2 = received
			populating2 = true // don't let rebuilding the list trigger callbacks

			// rebuild the list from the received items2. Before, loaded
			// items2 were never added to the list, so SetItemText did nothing.
			item_list2.Clear()
			for _, it := range items2 {
				addListRow2(itemLabel2(it))
			}
			populating2 = false

			if len(items2) == 0 {
				items2 = make([]Item2, 0, 10)
				addTempItem2()
			}
			item_list2.SetCurrentItem(0)
			updateDraw2(0)
		})
	}
}

// updates the item_form2 based on the index of the item being displayed
func updateDraw2(index int) {
	// bounds check
	if index < 0 || index >= len(items2) {
		return
	}
	// block the field callbacks while we fill the fields, otherwise
	// SetText writes the values into whatever item is "current"
	prev := populating2
	populating2 = true
	defer func() { populating2 = prev }()

	item_list2.SetItemText(index, itemLabel2(items2[index]), "")
	// update the fields with appropiate item values
	name_input_field2.SetText(items2[index].name)
	price_input_field2.SetText(items2[index].price)
	// update the status list
	updateStatusListDraw2(index)
}

// shows the "empty" error for fields that have no error stored yet
func updateStatusListDraw2(index int) {
	it := items2[index]

	nameErr := it.name_err
	priceErr := it.price_err

	setStatus2(0, "Name", getErrText(nameErr))
	setStatus2(1, "Price", getErrText(priceErr))
}

func clearItems2() {
	index := item_list2.GetCurrentItem()
	items2[index] = Item2{
		name_err:  NAME_EMPTY_ERR,
		price_err: PRICE_EMPTY_ERR,
	}
	updateDraw2(index)
}

func addTempItem2() {
	items2 = append(items2, Item2{
		name_err:  NAME_EMPTY_ERR,
		price_err: PRICE_EMPTY_ERR,
	})
	idx := len(items2) - 1
	addListRow2("  • New Item2")
	// select the new item. This fires the list's changed func, which
	// calls updateDraw(idx) and clearItemss the form. Before, the form kept the
	// previous item's text and the next keystroke edited the wrong data.
	item_list2.SetCurrentItem(idx)
}

func updateItemName2(name string) {
	if populating2 { // ignore programmatic SetText calls
		return
	}
	i := currentIndex2() // safe index
	if i < 0 {
		return
	}
	// always store the name, even when empty. Before, clearItemsing the
	// field left the old name in the struct.
	items2[i].name = name
	// keep the list label in sync while typing
	item_list2.SetItemText(i, itemLabel2(items2[i]), "")

	if len(name) == 0 {
		items2[i].name_err = NAME_EMPTY_ERR
		setStatus2(0, "Name", NAME_EMPTY_ERR.Error())
		return
	}
	items2[i].name_err = nil
	setStatus2(0, "Name", Valid)
}

func updateItemPrice2(price string) {
	if populating2 { // ignore programmatic SetText calls
		return
	}
	i := currentIndex2() // safe index
	if i < 0 {
		return
	}
	items2[i].price = price
	if len(price) == 0 {
		items2[i].price_err = PRICE_EMPTY_ERR
		setStatus2(1, "Price", PRICE_EMPTY_ERR.Error())
		return
	}
	var p Price
	// check to see if its a float64 (PriceValue) or not
	if val, err := strconv.ParseFloat(price, 64); err == nil {
		p.Kind = PriceValue
		p.Value = val
	} else {
		// if it wasn't float64 we will assume it was an price tag
		// check to make sure the tag exists
		if _, ok := db.PriceTags[price]; !ok {
			items2[i].price_err = PRICE_VALUE_ERR
			setStatus2(1, "Price", PRICE_VALUE_ERR.Error())
			return
		}
		p.Kind = PriceTag
		p.Tag = price
	}
	items2[i].price_val = p
	items2[i].price_err = nil
	setStatus2(1, "Price", Valid)
}

func addItemsPage2(pageName string) {
	item_list2 = tview.NewList()
	item_form2 = tview.NewForm()
	item_status2 = tview.NewTextView()

	// the whole page uses the dark background
	item_list2.SetBackgroundColor(colCardBg)
	item_form2.SetBackgroundColor(colCardBg)

	// list box. Rounded borders and accent title, matching the form.
	item_list2.SetBorder(true).
		SetBorderColor(colBorderMuted).
		SetTitle(" Items ").
		SetTitleColor(colAccent).
		SetBorderPadding(0, 0, 1, 1)

	item_list2.ShowSecondaryText(false).
		SetSelectedTextColor(colAccent).
		SetSelectedBackgroundColor(colSelected).
		SetMainTextColor(colText)
	item_list2.SetSelectedFocusOnly(true)

	// form fields. Labels are cyan, typed text is the primary text
	// color, and the input background is the inner card color.
	item_form2.AddInputField("Name", "", 20, nil, updateItemName2).
		AddInputField("Price", "", 20, nil, updateItemPrice2).
		AddButton("Save", nil).
		AddButton("Clear", clearItems2).
		AddButton("Add Item", addTempItem2)
	item_form2.SetButtonsAlign(tview.AlignCenter)

	// form colors (labels, text, buttons and their focus state)
	item_form2.SetLabelColor(colCyan).
		SetFieldBackgroundColor(colBg).
		SetFieldTextColor(colText).
		SetButtonBackgroundColor(colSelected).
		SetButtonTextColor(colText).
		SetButtonActivatedStyle(tcell.StyleDefault.Background(colAccent).Foreground(colBg).Bold(true)).
		SetButtonStyle(tcell.StyleDefault.Background(colSelected).Foreground(colText))

	item_form2.SetBorder(true).
		SetBorderColor(colBorderMuted).
		SetTitle(" Information ").
		SetTitleColor(colAccent).
		SetBorderPadding(1, 0, 1, 1) // inner padding so fields don't touch the border

	// get each of the important fields
	name_input_field2, _ = item_form2.GetFormItemByLabel("Name").(*tview.InputField)
	price_input_field2, _ = item_form2.GetFormItemByLabel("Price").(*tview.InputField)

	// status box. Dynamic colors enable the colored labels and
	// messages, and word wrap lets long error messages flow onto new lines.
	item_status2.SetDynamicColors(true).
		SetWrap(true).
		SetWordWrap(true).
		SetTextColor(colText).
		SetBackgroundColor(colCardBg)
	item_status2.SetBorder(true).
		SetBorderColor(colBorderMuted).
		SetTitle(" Status ").
		SetTitleColor(colAccent).
		SetBorderPadding(1, 0, 1, 1)

	// initial status rows before any item is selected
	setStatus2(0, "Name", Valid)
	setStatus2(1, "Price", Valid)

	// when the highlighted item changes, show that item's data
	item_list2.SetChangedFunc(func(index int, mainText, secondaryText string, shortcut rune) {
		updateDraw2(index)
	})

	box_widths := 15
	box_heights := 20
	layout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, true).
			AddItem(item_list2, box_widths+5, 0, true).
			AddItem(item_form2, 2*box_widths+2, 0, true).
			AddItem(item_status2, box_widths+15, 0, true).
			AddItem(nil, 0, 1, true),
			box_heights, 1, true,
		).
		AddItem(nil, 0, 1, false)
	layout.SetBackgroundColor(colBg) // page background
	App.pages.AddPage(pageName, layout, true, false)
}
