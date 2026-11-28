package tui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/amiraminb/coinwarrior/internal/model"
	"github.com/amiraminb/coinwarrior/internal/money"
	"github.com/amiraminb/coinwarrior/internal/service"
	tea "github.com/charmbracelet/bubbletea"
)

type (
	accountAddStep    int
	accountUpdateStep int
	accountAction     string
)

const (
	accountActionAdd       accountAction = "add"
	accountActionUpdate    accountAction = "update"
	accountActionUpdateAll accountAction = "update-all"
	accountActionQuit      accountAction = "quit"
)

const (
	accountStepName accountAddStep = iota
	accountStepCurrency
	accountStepOpeningBalance
	accountStepDone
)

const (
	accountUpdateStepSelect accountUpdateStep = iota
	accountUpdateStepAmount
	accountUpdateStepConfirm
	accountUpdateStepDone
)

type accountAddModel struct {
	step accountAddStep

	nameInput           string
	currencyInput       string
	openingBalanceInput string
}

type accountUpdateModel struct {
	step accountUpdateStep

	accounts []model.Account
	cursor   int
	filter   menuFilter

	selectedAccount model.Account
	amountInput     string
	confirmCursor   int
	confirmed       bool
	errMessage      string
}

func newAccountAddModel() accountAddModel {
	return accountAddModel{
		step:                accountStepName,
		currencyInput:       "CAD",
		openingBalanceInput: "",
	}
}

func newAccountUpdateModel(accounts []model.Account) accountUpdateModel {
	return accountUpdateModel{
		step:     accountUpdateStepSelect,
		accounts: accounts,
	}
}

func (m accountAddModel) Init() tea.Cmd {
	return nil
}

func (m accountUpdateModel) Init() tea.Cmd {
	return nil
}

func (m accountAddModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Every accountAddModel step is free-text entry, so only ctrl+c quits;
		// "q" must be typeable into the name/currency fields.
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		switch m.step {
		case accountStepName:
			switch msg.String() {
			case "enter":
				if strings.TrimSpace(m.nameInput) != "" {
					m.step = accountStepCurrency
				}
			case "backspace":
				if len(m.nameInput) > 0 {
					m.nameInput = m.nameInput[:len(m.nameInput)-1]
				}
			default:
				if len(msg.String()) == 1 {
					m.nameInput += msg.String()
				}
			}
		case accountStepCurrency:
			switch msg.String() {
			case "enter":
				if strings.TrimSpace(m.currencyInput) != "" {
					m.step = accountStepOpeningBalance
				}
			case "esc":
				m.step = accountStepName
			case "backspace":
				if len(m.currencyInput) > 0 {
					m.currencyInput = m.currencyInput[:len(m.currencyInput)-1]
				}
			default:
				if len(msg.String()) == 1 {
					m.currencyInput += strings.ToUpper(msg.String())
				}
			}
		case accountStepOpeningBalance:
			switch msg.String() {
			case "enter":
				if strings.TrimSpace(m.openingBalanceInput) != "" {
					m.step = accountStepDone
					return m, tea.Quit
				}
			case "esc":
				m.step = accountStepCurrency
			case "backspace":
				if len(m.openingBalanceInput) > 0 {
					m.openingBalanceInput = m.openingBalanceInput[:len(m.openingBalanceInput)-1]
				}
			default:
				m.openingBalanceInput += balanceInputText(msg)
			}
		}
	}

	return m, nil
}

func (m accountUpdateModel) labels() []string {
	labels := make([]string, len(m.accounts))
	for i, account := range m.accounts {
		labels[i] = fmt.Sprintf("%s (%s %s)", account.Name, account.Currency, money.Format(account.BalanceMinor))
	}
	return labels
}

// Bubble Tea can deliver a typed or pasted amount as several runes in one key.
func balanceInputText(msg tea.KeyMsg) string {
	if msg.Type != tea.KeyRunes || msg.Alt {
		return ""
	}
	for _, r := range msg.Runes {
		if (r < '0' || r > '9') && r != '.' && r != '-' && r != ',' {
			return ""
		}
	}
	return string(msg.Runes)
}

func (m accountUpdateModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	previousStep := m.step
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			if m.step == accountUpdateStepConfirm {
				return m, tea.Quit
			}
		}

		switch m.step {
		case accountUpdateStepSelect:
			if m.filter.update(msg, m.labels(), &m.cursor) {
				return m, nil
			}
			switch msg.String() {
			case "enter":
				m.selectedAccount = m.accounts[m.cursor]
				m.amountInput = ""
				m.confirmCursor = 0
				m.errMessage = ""
				m.step = accountUpdateStepAmount
			case "esc":
				return m, tea.Quit
			}
		case accountUpdateStepAmount:
			switch msg.String() {
			case "enter":
				if _, err := money.Parse(m.amountInput); err != nil {
					m.errMessage = err.Error()
					break
				}
				m.errMessage = ""
				m.confirmCursor = 0
				m.step = accountUpdateStepConfirm
			case "esc":
				m.errMessage = ""
				m.step = accountUpdateStepSelect
			case "backspace":
				m.errMessage = ""
				if len(m.amountInput) > 0 {
					m.amountInput = m.amountInput[:len(m.amountInput)-1]
				}
			default:
				if text := balanceInputText(msg); text != "" {
					m.amountInput += text
					m.errMessage = ""
				}
			}
		case accountUpdateStepConfirm:
			switch msg.String() {
			case "left", "h", "up", "k":
				m.confirmCursor = 0
			case "right", "l", "down", "j":
				m.confirmCursor = 1
			case "enter":
				if m.confirmCursor == 0 {
					m.confirmed = true
					m.step = accountUpdateStepDone
					return m, tea.Quit
				}
				m.step = accountUpdateStepAmount
			case "esc":
				m.step = accountUpdateStepAmount
			}
		}
	}

	if m.step != previousStep {
		m.filter = menuFilter{}
	}
	return m, nil
}

func (m accountAddModel) View() string {
	s := ""

	s += "Add Account\n\n"

	if m.step == accountStepName {
		s += renderActiveField("Account name: ", m.nameInput) + "\n"
	} else {
		s += renderField("Account name: ", m.nameInput) + "\n"
	}

	if m.step == accountStepCurrency {
		s += renderActiveField("Currency: ", m.currencyInput) + "\n"
	} else {
		s += renderField("Currency: ", m.currencyInput) + "\n"
	}

	if m.step == accountStepOpeningBalance {
		s += renderActiveField("Opening balance: ", m.openingBalanceInput) + "\n\n"
	} else {
		s += renderField("Opening balance: ", m.openingBalanceInput) + "\n\n"
	}

	s += mutedStyle.Render("(enter to continue, esc to go back, ctrl+c to quit)") + "\n"

	return s
}

func (m accountUpdateModel) View() string {
	s := "Update Account Balance\n\n"

	switch m.step {
	case accountUpdateStepSelect:
		s += "Select account:\n\n"
		s += m.filter.view(m.labels(), m.cursor)
		s += menuHelp("cancel")
	case accountUpdateStepAmount:
		s += renderField("Account: ", m.selectedAccount.Name) + "\n"
		s += renderField("Currency: ", m.selectedAccount.Currency) + "\n"
		s += renderField("Current balance: ", money.Format(m.selectedAccount.BalanceMinor)) + "\n\n"
		s += renderActiveField("Enter new balance: ", m.amountInput) + "\n"
		if m.errMessage != "" {
			s += warnStyle.Render(m.errMessage) + "\n"
		}
		s += "\n" + mutedStyle.Render("(enter to continue, esc to go back, ctrl+c to quit)") + "\n"
	case accountUpdateStepConfirm:
		newBalanceMinor, _ := money.Parse(m.amountInput)
		s += renderField("Account: ", m.selectedAccount.Name) + "\n"
		s += renderField("Currency: ", m.selectedAccount.Currency) + "\n"
		s += renderField("Current balance: ", money.Format(m.selectedAccount.BalanceMinor)) + "\n"
		s += renderField("New balance: ", money.Format(newBalanceMinor)) + "\n\n"
		s += warnStyle.Render("Confirm account balance update?") + "\n\n"
		s += renderYesNo(m.confirmCursor == 0) + "\n"
		s += mutedStyle.Render("(use ←/→ or ↑/↓, enter to confirm, esc to go back, q to quit)") + "\n"
	case accountUpdateStepDone:
		s += mutedStyle.Render("Done") + "\n"
	}

	return s
}

func RunAccountAction() error {
	action, err := runAccountMenuInteractive()
	if err != nil {
		return err
	}

	switch action {
	case accountActionAdd:
		_, err := RunAccountAdd()
		return err
	case accountActionUpdate:
		_, err := RunAccountUpdate()
		return err
	case accountActionUpdateAll:
		return RunAccountUpdateAll()
	case accountActionQuit:
		return nil
	default:
		fmt.Println("account cancelled")
		return nil
	}
}

func runAccountMenuInteractive() (accountAction, error) {
	items := []selectionItem[accountAction]{
		{label: "Add account", value: accountActionAdd},
		{label: "Update account balance", value: accountActionUpdate},
		{label: "Update all account balances", value: accountActionUpdateAll},
		{label: "Quit", value: accountActionQuit},
	}
	action, _, err := runSelection("Account", "Choose an action:", items)
	if err != nil {
		return "", err
	}
	return action, nil
}

func RunAccountAdd(args ...string) (bool, error) {
	m := newAccountAddModel()
	if len(args) >= 1 {
		m.nameInput = strings.TrimSpace(args[0])
		if m.nameInput == "" {
			return false, fmt.Errorf("account name is required")
		}
		m.step = accountStepCurrency
	}
	if len(args) >= 2 {
		m.currencyInput = strings.TrimSpace(args[1])
		if m.currencyInput == "" {
			return false, fmt.Errorf("currency is required")
		}
		m.step = accountStepOpeningBalance
	}
	if len(args) == 3 {
		m.openingBalanceInput = args[2]
	} else {
		final, err := tea.NewProgram(m).Run()
		if err != nil {
			return false, err
		}
		m = final.(accountAddModel)
		if m.step != accountStepDone {
			fmt.Println("account add cancelled")
			return false, nil
		}
	}

	account, err := Svc.AddAccount(m.nameInput, m.currencyInput, m.openingBalanceInput)
	if err != nil {
		return false, err
	}

	fmt.Printf("account created: %s (%s %s)\n", account.Name, account.Currency, money.Format(account.BalanceMinor))
	return true, nil
}

func RunAccountUpdate(args ...string) (bool, error) {
	var name, amount string
	if len(args) == 2 {
		name, amount = args[0], args[1]
	} else {
		accounts, err := Svc.LoadAccounts()
		if err != nil {
			return false, err
		}
		if len(accounts) == 0 {
			return false, fmt.Errorf("no accounts available; create one with 'coinw account add'")
		}
		m := newAccountUpdateModel(accounts)
		if len(args) == 1 {
			i := slices.IndexFunc(accounts, func(a model.Account) bool { return strings.EqualFold(a.Name, strings.TrimSpace(args[0])) })
			if i < 0 {
				return false, fmt.Errorf("account '%s' not found", args[0])
			}
			m.cursor, m.selectedAccount, m.step = i, accounts[i], accountUpdateStepAmount
		}
		final, err := tea.NewProgram(m).Run()
		if err != nil {
			return false, err
		}
		result := final.(accountUpdateModel)
		if !result.confirmed {
			fmt.Println("account update cancelled")
			return false, nil
		}
		name, amount = result.selectedAccount.Name, result.amountInput
	}

	account, err := Svc.UpdateAccountBalance(name, amount)
	if err != nil {
		return false, err
	}

	fmt.Printf("account updated: %s (%s %s)\n", account.Name, account.Currency, money.Format(account.BalanceMinor))
	return true, nil
}

func RunAccountUpdateAll() error {
	accounts, err := Svc.LoadAccounts()
	if err != nil {
		return err
	}
	if len(accounts) == 0 {
		return fmt.Errorf("no accounts available; create one with 'coinw account'")
	}

	inputs := make([]service.AccountBalanceInput, 0, len(accounts))
	for i, account := range accounts {
		current := money.Format(account.BalanceMinor)
		title := fmt.Sprintf("Update all account balances (%d/%d)\nEnter accepts the displayed balance. All balances are saved after the last account.", i+1, len(accounts))
		prompt := fmt.Sprintf("%s (%s) — new balance [%s]: ", account.Name, account.Currency, current)
		amount, ok, err := runTextPrompt(title, prompt, "", func(s string) error {
			if s == "" {
				return nil
			}
			_, err := money.Parse(s)
			return err
		})
		if err != nil {
			return err
		}
		if !ok {
			fmt.Println("account update cancelled")
			return nil
		}
		if amount == "" {
			amount = current
		}
		inputs = append(inputs, service.AccountBalanceInput{Name: account.Name, Amount: amount})
	}

	if _, err := Svc.UpdateAccountBalances(inputs); err != nil {
		return err
	}
	fmt.Printf("Recorded balances for %d account(s). View them with 'coinw report account'.\n", len(inputs))
	return nil
}
