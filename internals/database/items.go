package database

// the page in this file is used to recieve or modify items like
// monjogs with name, prices and count

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var (
	ErrNameEmpty  = errors.New("✗ Name cannot be empty")
	ErrCountEmpty = errors.New("✗ Count cannot be empty")
	ErrCountValue = errors.New("✗ Count has to be bigger than zero")
	ErrPriceEmpty = errors.New("✗ Price cannot be empty")
	ErrPriceValue = errors.New("✗ Could not convert value to either PriceTag or number")
)

// Errors are derived from the text, never stored, so they can't go stale.
// Consumers of the data call ParseCount / ParsePrice to get typed values.

func validateName(s string) error {
	if s == "" {
		return ErrNameEmpty
	}
	return nil
}

func ParseCount(s string) (int, error) {
	if s == "" {
		return 0, ErrCountEmpty
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0, ErrCountValue
	}
	return n, nil
}

func ParsePrice(s string) (Price, error) {
	var p Price
	if s == "" {
		return p, ErrPriceEmpty
	}
	if v, err := strconv.ParseFloat(s, 64); err == nil {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return p, ErrPriceValue
		}
		p.Kind, p.Value = PriceValue, v
		return p, nil
	}
	if _, ok := db.PriceTags[s]; !ok {
		return p, ErrPriceValue
	}
	p.Kind, p.Tag = PriceTag, s
	return p, nil
}

type fieldSpec struct {
	Label    string
	Accept   func(text string, last rune) bool // nil = accept anything
	Validate func(string) error
}

var (
	nameField  = fieldSpec{"Name", nil, validateName}
	countField = fieldSpec{"Count", tview.InputFieldInteger, func(s string) error { _, err := ParseCount(s); return err }}
	priceField = fieldSpec{"Price", nil, func(s string) error { _, err := ParsePrice(s); return err }}
)

// Item holds one raw string per field, in the order of the page's specs.
// Field 0 is always the one shown in the list.
type Item []string

type itemPage struct {
	specs      []fieldSpec
	Chan       chan []Item // send existing items (or an empty slice) here
	items      []Item
	list       *tview.List
	form       *tview.Form
	status     *tview.TextView
	inputs     []*tview.InputField
	populating bool // while true, input callbacks are ignored
	onSave     func([]Item)
}

func newItemPage(specs ...fieldSpec) *itemPage {
	return &itemPage{specs: specs, Chan: make(chan []Item)}
}

// the two pages
var (
	itemsPage        = newItemPage(nameField, countField, priceField)
	items2Page       = newItemPage(nameField, priceField)
	items3Page       = newItemPage(nameField, countField)
	getMonjogsPage   = newItemPage(nameField, countField)
	getMaterialsPage = newItemPage(nameField, countField)

	ItemsChan        = itemsPage.Chan
	ItemsChan2       = items2Page.Chan
	ItemsChan3       = items3Page.Chan
	GetMonjogsChan   = getMonjogsPage.Chan
	GetMaterialsChan = getMaterialsPage.Chan
)

func addItemsPage(name string, onSave func([]Item))        { itemsPage.build(name, onSave) }
func addItemsPage2(name string, onSave func([]Item))       { items2Page.build(name, onSave) }
func addItemsPage3(name string, onSave func([]Item))       { items3Page.build(name, onSave) }
func addGetMonjogsPage(name string, onSave func([]Item))   { getMonjogsPage.build(name, onSave) }
func addGetMaterialsPage(name string, onSave func([]Item)) { getMaterialsPage.build(name, onSave) }

func (p *itemPage) newItem() Item { return make(Item, len(p.specs)) }

func (p *itemPage) label(it Item) string {
	if it[0] == "" {
		return "  • New Item"
	}
	return "  • " + tview.Escape(it[0])
}

// selected index or -1
func (p *itemPage) current() int {
	i := p.list.GetCurrentItem()
	if i < 0 || i >= len(p.items) {
		return -1
	}
	return i
}

func (p *itemPage) addRow(label string) {
	p.list.AddItem(label, "", 0, func() { App.app.SetFocus(p.form) })
}

func (p *itemPage) run() {
	for {
		received := <-p.Chan
		App.app.QueueUpdateDraw(func() {
			// copy so UI edits don't mutate the sender's data
			p.items = make([]Item, len(received), max(len(received), 10))
			for i, it := range received {
				c := p.newItem()
				copy(c, it)
				p.items[i] = c
			}
			prev := p.populating
			p.populating = true
			p.list.Clear()
			for _, it := range p.items {
				p.addRow(p.label(it))
			}
			p.populating = prev

			if len(p.items) == 0 {
				p.add()
			}
			p.list.SetCurrentItem(0)
			p.draw(0)
		})
	}
}

// shows item `index` in the form and status box
func (p *itemPage) draw(index int) {
	if index < 0 || index >= len(p.items) {
		return
	}
	prev := p.populating
	p.populating = true
	defer func() { p.populating = prev }()

	it := p.items[index]
	p.list.SetItemText(index, p.label(it), "")
	for f, in := range p.inputs {
		in.SetText(it[f])
	}
	p.renderStatus(index)
}

// builds the whole status text from the item's current values
func (p *itemPage) renderStatus(index int) {
	var b strings.Builder
	for f, s := range p.specs {
		msg, col := Valid, colSuccess
		if err := s.Validate(p.items[index][f]); err != nil {
			msg, col = err.Error(), colError
		}
		if f > 0 {
			b.WriteString("\n\n")
		}
		fmt.Fprintf(&b, "[#%06x]%s[-]\n[#%06x]%s[-]",
			colCyan.Hex(), s.Label, col.Hex(), tview.Escape(msg))
	}
	p.status.SetText(b.String())
}

func (p *itemPage) add() {
	p.items = append(p.items, p.newItem())
	idx := len(p.items) - 1
	p.addRow(p.label(p.items[idx]))
	p.list.SetCurrentItem(idx)
	p.draw(idx) // harmless if the changed func already did it
}

func (p *itemPage) clear() {
	if i := p.current(); i >= 0 {
		p.items[i] = p.newItem()
		p.draw(i)
	}
}

// only items without errors will be saved
func (p *itemPage) save() {
	snapshot := make([]Item, 0, len(p.items))
	for _, item := range p.items {
		correct := true
		for idx, it := range item {
			if err := p.specs[idx].Validate(it); err != nil {
				correct = false
				break
			}
		}
		if correct {
			//snapshot[index] = make(Item, len(item))
			//copy(snapshot[index], item)
			snapshot = append(snapshot, item)
		}
	}
	p.onSave(snapshot)
}

// returns the changed-callback for field f
func (p *itemPage) edited(f int) func(string) {
	return func(text string) {
		if p.populating {
			return
		}
		i := p.current()
		if i < 0 {
			return
		}
		p.items[i][f] = text
		if f == 0 {
			p.list.SetItemText(i, p.label(p.items[i]), "")
		}
		p.renderStatus(i)
	}
}

func (p *itemPage) build(pageName string, onSave func([]Item)) {
	p.list = tview.NewList()
	p.form = tview.NewForm()
	p.status = tview.NewTextView()
	p.onSave = onSave

	p.list.SetBackgroundColor(colCardBg)
	p.form.SetBackgroundColor(colCardBg)

	p.list.SetBorder(true).
		SetBorderColor(colBorderMuted).
		SetTitle(" Items ").
		SetTitleColor(colAccent).
		SetBorderPadding(0, 0, 1, 1)
	p.list.ShowSecondaryText(false).
		SetSelectedTextColor(colAccent).
		SetSelectedBackgroundColor(colSelected).
		SetMainTextColor(colText)
	p.list.SetSelectedFocusOnly(false) // keep the highlight visible while editing

	// form fields come straight from the specs
	for f, s := range p.specs {
		p.form.AddInputField(s.Label, "", 20, s.Accept, p.edited(f))
	}
	p.form.AddButton("Save", p.save). // TODO: needs an output channel
						AddButton("Clear", p.clear).
						AddButton("Add Item", p.add)
	p.form.SetButtonsAlign(tview.AlignCenter)

	p.form.SetLabelColor(colCyan).
		SetFieldBackgroundColor(colBg).
		SetFieldTextColor(colText).
		SetButtonBackgroundColor(colSelected).
		SetButtonTextColor(colText).
		SetButtonActivatedStyle(tcell.StyleDefault.Background(colAccent).Foreground(colBg).Bold(true)).
		SetButtonStyle(tcell.StyleDefault.Background(colSelected).Foreground(colText))
	p.form.SetBorder(true).
		SetBorderColor(colBorderMuted).
		SetTitle(" Information ").
		SetTitleColor(colAccent).
		SetBorderPadding(1, 0, 1, 1)

	p.inputs = make([]*tview.InputField, len(p.specs))
	for f := range p.specs {
		p.inputs[f], _ = p.form.GetFormItem(f).(*tview.InputField)
	}

	p.status.SetDynamicColors(true).
		SetWrap(true).
		SetWordWrap(true).
		SetTextColor(colText).
		SetBackgroundColor(colCardBg)
	p.status.SetBorder(true).
		SetBorderColor(colBorderMuted).
		SetTitle(" Status ").
		SetTitleColor(colAccent).
		SetBorderPadding(1, 0, 1, 1)

	p.list.SetChangedFunc(func(index int, _, _ string, _ rune) { p.draw(index) })

	const boxW, boxH = 15, 20
	layout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(p.list, boxW+5, 0, true).
			AddItem(p.form, 2*boxW+2, 0, true).
			AddItem(p.status, boxW+15, 0, true).
			AddItem(nil, 0, 1, false),
			boxH, 1, true).
		AddItem(nil, 0, 1, false)
	layout.SetBackgroundColor(colBg)
	App.pages.AddPage(pageName, layout, true, false)
	go p.run()
}

// TODO: the following comments are from a failed attemp to rewrite the widget in a more
// flexible way. do it whenever you had time in the future
//var ItemsNamesChan = make(chan []string)    // a channel used for recieving and sending the names needed for the widget labels
//var ItemsValuesChan = make(chan [][]string) // a channel used for recieving and sending the Values needed for the widget labels
//
//type itemPage struct {
//	// this only the label names used for rendering the names
//	labelNames []string
//	// this is the actuall values. every slice will contain
//	// values for that specific value. e.g LabelValues[i][j] means
//	// for current value for field i and item j
//	// labelNames => [Name, Count, Price] => labelValues[ []Name, []Count, []Price]
//	labelValues [][]string
//	// this will contain the errors for each item in each category
//	//e.g LabelValueErrors[i][j] means the error
//	// for field i and item j
//	// labelNames => [Name, Count, Price] => labelValueErrors[ []NameErrors, []CountErrors, []PriceErrors]
//	labelValueErrors [][]error
//	// a list showing each items name or number (if name hasn't been set yet)
//	itemList *tview.List
//	// a form showing each items appropiate information
//	itemForm *tview.Form
//	// changed from *tview.List so the status text can wrap
//	itemStatus *tview.TextView
//	// flag used to check if were filling in some field
//	populating bool
//	// used for rendering the values of the itemStatus page
//	statuLines []string
//}
//
//// global variable containing the important fields of the widget
//var itemPageConfig itemPage
//
//// IMPORTANT NOTE: this function must run on a seperate goroutine before the app starts
//// if the user has some data items ready they should use ItemsNamesChan and ItemsValuesChan
//// to send those data to the widget so the widget can render them. if no value is present
//// the user can send empty slices to the ItemsValuesChan but the ItemsValuesChan cannot be empty.
//func UpdateItems() {
//	// runs forever so we can call this function multiple times during the apps use time
//	for {
//		names := <-ItemsNamesChan
//		values := <-ItemsValuesChan
//		// all widget access (including addTempItem) now happens inside
//		// QueueUpdateDraw. tview widgets are not thread-safe, so touching
//		// them from this goroutine was a race.
//		App.app.QueueUpdateDraw(func() {
//			itemPageConfig.labelNames = make([]string, len(names))
//			copy(itemPageConfig.labelNames, names)
//			itemPageConfig.labelValues = make([][]string, len(values))
//			for index, value := range values {
//				if len(value) == 0 {
//					itemPageConfig.labelValues[index] = make([]string, 10)
//				} else {
//					itemPageConfig.labelValues[index] = make([]string, len(value))
//					copy(itemPageConfig.labelValues[index], value)
//				}
//			}
//			itemPageConfig.populating = true // don't let rebuilding the list trigger callbacks
//
//			// rebuild the list from the received items. Before, loaded
//			// items were never added to the list, so SetItemText did nothing.
//			itemPageConfig.itemList.Clear()
//			// we will use the first Label Value (a.k.a the first field values)
//			// as the item labels.
//			for _, it := range itemPageConfig.labelValues[0] {
//				addListRow(itemLabel(it))
//			}
//			itemPageConfig.populating = false
//
//			if len(itemPageConfig.labelValues) == 0 {
//				addTempItem()
//			}
//			itemPageConfig.itemList.SetCurrentItem(0)
//			updateDraw(0)
//		})
//	}
//}
//
//// helper that returns the label shown in the list for an item
//func itemLabel(name string) (label string) {
//	if name == "" {
//		return "  • New Item"
//	}
//	return "  • " + name
//}
//
//// one place to add a row to the list. The selected handler now only
//// moves focus to the form. Before, it called updateItemName("") etc.,
//// which wiped the item's saved data every time you pressed Enter on it.
//func addListRow(label string) {
//	itemPageConfig.itemList.AddItem(label, "", 0, func() {
//		App.app.SetFocus(itemPageConfig.itemForm)
//	})
//}
//
//func addTempItem() {
//	itemPageConfig.labelNames = append(itemPageConfig.labelNames, "")
//	// need to add errors and values as well
//	idx := len(items) - 1
//	addListRow("  • New Item")
//	// select the new item. This fires the list's changed func, which
//	// calls updateDraw(idx) and clearItemss the form. Before, the form kept the
//	// previous item's text and the next keystroke edited the wrong data.
//	item_list.SetCurrentItem(idx)
//}
