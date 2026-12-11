package database

// the page in this file is used to recieve or modify items like
// monjogs with name, prices and count

import (
	"errors"
	"fmt"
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
	settings   itemsSettings
}

type itemsSettings struct {
	itemInformation    string
	itemNames          string
	setAutomaticPrices bool                     // if set to true, it will check for prices based on the name of the item
	getAutomaticPrice  func(name string) string // returns the price based on the name
	priceFieldIndex    int                      // used if the setAutomaticPrices is set to true
}

func newItemPage(specs ...fieldSpec) *itemPage {
	return &itemPage{specs: specs, Chan: make(chan []Item)}
}

// the two pages
var (
	getMonjogsPage         = newItemPage(nameField, countField, priceField)
	getMaterialsPage       = newItemPage(nameField, countField, priceField)
	setMonjogsPage         = newItemPage(nameField, priceField)
	setMonjogsWorkPage     = newItemPage(nameField, countField, priceField)
	setMaterialsPage       = newItemPage(nameField, priceField)
	setMaterialsWorkPage   = newItemPage(nameField, countField, priceField)
	setAdditionalCostsPage = newItemPage(nameField, priceField)
	setPriceTagsPage       = newItemPage(nameField, priceField)

	GetMonjogsChan         = getMonjogsPage.Chan
	GetMaterialsChan       = getMaterialsPage.Chan
	SetMonjogsChan         = setMonjogsPage.Chan
	SetMonjogsWorkChan     = setMonjogsWorkPage.Chan
	SetMaterialsChan       = setMaterialsPage.Chan
	SetMaterialsWorkChan   = setMaterialsWorkPage.Chan
	SetAdditionalCostsChan = setAdditionalCostsPage.Chan
	SetPriceTagsChan       = setPriceTagsPage.Chan
)

func addGetMonjogsPage(name string, onSave func([]Item)) {
	getPrice := func(name string) string { return db.Codes[name].String() }
	settings := itemsSettings{
		itemInformation:    "Monjog Information",
		itemNames:          "Monjogs",
		setAutomaticPrices: true,
		getAutomaticPrice:  getPrice,
		priceFieldIndex:    2,
	}
	getMonjogsPage.build(name, onSave, settings)
}
func addGetMaterialsPage(name string, onSave func([]Item)) {
	getPrice := func(name string) string { return db.OtherMaterials[name].String() }
	settings := itemsSettings{
		itemInformation:    "Material Information",
		itemNames:          "Materials",
		setAutomaticPrices: true,
		getAutomaticPrice:  getPrice,
		priceFieldIndex:    2,
	}
	getMaterialsPage.build(name, onSave, settings)
}

func addSetMonjogsPage(name string, onSave func([]Item)) {
	settings := itemsSettings{
		itemInformation: "Monjog Information",
		itemNames:       "Monjogs",
	}
	setMonjogsPage.build(name, onSave, settings)
}

func addSetMonjogsWorkPage(name string, onSave func([]Item)) {
	getPrice := func(name string) string { return db.Codes[name].String() }
	settings := itemsSettings{
		itemInformation:    "Monjog Information",
		itemNames:          "Monjogs",
		setAutomaticPrices: true,
		getAutomaticPrice:  getPrice,
		priceFieldIndex:    2,
	}
	setMonjogsWorkPage.build(name, onSave, settings)
}

func addSetMaterialsPage(name string, onSave func([]Item)) {
	settings := itemsSettings{
		itemInformation: "Material Information",
		itemNames:       "Materials",
	}
	setMaterialsPage.build(name, onSave, settings)
}

func addSetMaterialsWorkPage(name string, onSave func([]Item)) {
	getPrice := func(name string) string { return db.OtherMaterials[name].String() }
	settings := itemsSettings{
		itemInformation:    "Material Information",
		itemNames:          "Materials",
		setAutomaticPrices: true,
		getAutomaticPrice:  getPrice,
		priceFieldIndex:    2,
	}
	setMaterialsWorkPage.build(name, onSave, settings)
}

func addSetAdditionalCostsPage(name string, onSave func([]Item)) {
	settings := itemsSettings{
		itemInformation: "Information",
		itemNames:       "Additional Costs",
	}
	setAdditionalCostsPage.build(name, onSave, settings)
}

func addSetPriceTagsPage(name string, onSave func([]Item)) {
	settings := itemsSettings{
		itemInformation: "Price Tag Information",
		itemNames:       "Price Tags",
	}
	setPriceTagsPage.build(name, onSave, settings)
}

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
		if f == 0 && p.settings.setAutomaticPrices { // when name gets updated
			price := p.settings.getAutomaticPrice(text)
			p.inputs[p.settings.priceFieldIndex].SetText(price)
		}
	}
}

// TODO: add a build settings especially for the price input field
func (p *itemPage) build(pageName string, onSave func([]Item), settings itemsSettings) {
	p.list = tview.NewList()
	p.form = tview.NewForm()
	p.status = tview.NewTextView()
	p.onSave = onSave
	p.settings = settings

	p.list.SetBackgroundColor(colCardBg)
	p.form.SetBackgroundColor(colCardBg)

	p.list.SetBorder(true).
		SetBorderColor(colBorderMuted).
		SetTitle(settings.itemNames).
		SetTitleColor(colAccent).
		SetBorderPadding(0, 0, 1, 1)
	p.list.ShowSecondaryText(false).
		SetSelectedTextColor(colAccent).
		SetSelectedBackgroundColor(colSelected).
		SetMainTextColor(colText)
	p.list.SetSelectedFocusOnly(false) // keep the highlight visible while editing

	// form fields come straight from the specs
	for f, s := range p.specs {
		p.form.AddInputField(s.Label, "", 40, s.Accept, p.edited(f))
	}
	p.form.AddButton("Save", p.save).
		AddButton("Clear", p.clear).
		AddButton("Add Item", p.add)

	p.form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		_, currentIndex := p.form.GetFocusedItemIndex()
		if currentIndex == -1 { // buttons don't have focus
			return event
		}
		if event.Key() == tcell.KeyLeft || event.Key() == tcell.KeyRight {
			numInputs := len(p.specs) // Number of input fields
			numButtons := 3           // Number of buttons

			if event.Key() == tcell.KeyLeft {
				nextIndex := currentIndex - 1
				if nextIndex < 0 {
					nextIndex = numButtons - 1 // Wrap to last button
				}
				p.form.SetFocus(numInputs + nextIndex) // non buttons + nextIndex
			} else {
				nextIndex := currentIndex + 1
				if nextIndex >= numButtons {
					nextIndex = 0 // Wrap to first button
				}
				p.form.SetFocus(numInputs + nextIndex)
			}
			return nil // Event consumed
		}
		return event
	})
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
		SetTitle(settings.itemInformation).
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
			AddItem(p.form, 2*boxW+20, 0, true).
			AddItem(p.status, boxW+15, 0, true).
			AddItem(nil, 0, 1, false),
			boxH, 1, true).
		AddItem(nil, 0, 1, false)
	layout.SetBackgroundColor(colBg)
	App.pages.AddPage(pageName, layout, true, false)
	go p.run()
}
