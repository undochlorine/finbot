package text

// Command menu descriptions stay English. Telegram setMyCommands is a single bot-wide list.
const (
	CmdDescStart            = "welcome"
	CmdDescHelp             = "this list"
	CmdDescLanguage         = "change language"
	CmdDescNewBank          = "create a bank"
	CmdDescAdd              = "add money to a bank"
	CmdDescSpend            = "subtract money from a bank"
	CmdDescSet              = "set a bank's balance"
	CmdDescDelete           = "delete a bank"
	CmdDescBank             = "show one bank"
	CmdDescToggle           = "include or exclude a bank from the total"
	CmdDescRename           = "rename a bank"
	CmdDescTransfer         = "move money between banks"
	CmdDescBanks            = "list all banks"
	CmdDescTotal            = "sum of banks included in the total"
	CmdDescAll              = "list banks and the total"
	CmdDescNewAutomation    = "create an automation"
	CmdDescResetAutomation  = "replace an automation's operations"
	CmdDescDeleteAutomation = "delete an automation"
	CmdDescAutomations      = "list automations"
	CmdDescCancel           = "cancel the current step"
	CmdDescFeedback         = "send feedback to the admin"
)

var en = Catalog{
	OpenApp: "Open app",

	Start: `👋 Welcome to Finbot. Split money into named banks and track balances.
Some banks count toward your total; some do not.

Tap Open app to use the ledger in Telegram. Chat commands still work.

Send /help to see all commands. You can type a bank name after a command
(names may contain spaces), for example /newbank Holiday, /rename Holiday, or /transfer Holiday Gifts 50.`,

	Help: `Finbot commands:

Open app - daily ledger in Telegram

/start - welcome
/help - this list
/language - change language
/newbank - create a bank
/add - add money to a bank
/spend - subtract money from a bank
/set - set a bank's balance
/delete - delete a bank
/bank - show one bank
/toggle - include or exclude a bank from the total
/rename - rename a bank
/transfer - move money between banks
/banks - list all banks
/total - sum of banks included in the total
/all - list banks and the total
/newautomation - create an automation
/resetautomation - replace an automation's operations
/deleteautomation - delete an automation
/automations - list automations
/cancel - cancel the current step
/feedback - send feedback to the admin

You can skip prompts by typing details after a command. Bank names may contain spaces.
Example: /newbank Holiday fund
After the name is accepted, the bot asks whether the bank counts in your total.
Money shortcuts: /add Holiday 100, /spend Gifts 12.50, /set Live 0.
Delete still asks you to confirm: /delete Holiday.
Show one bank: /bank Holiday.
Toggle whether a bank counts in the total: /toggle Holiday.
Rename a bank: /rename Holiday, or /rename Holiday Trips.
Transfer between banks: /transfer Holiday Gifts 50.`,

	NewBankAskName:      "What should this bank be called?",
	NewBankAskInclude:   "Count this bank in your total?",
	Yes:                 "Yes",
	No:                  "No",
	InvalidBankName:     "Bank name can't be empty. Send /newbank to try again.",
	SomethingWentWrong:  "Something went wrong. Try again.",
	NoBanks:             "You have no banks yet. Create one with /newbank.",
	AskBank:             "Which bank?",
	InvalidAmount:       "That amount isn't valid. Send a number like 100 or 12.50.",
	DeleteCancelled:     "Okay, I didn't delete anything.",
	Canceled:            "Canceled.",
	NothingToCancel:     "Nothing to cancel.",
	FlowExpired:         "This step expired. Start over with a command.",
	FeedbackAsk:         "What's your feedback? Send it as a message.",
	FeedbackThanks:      "🙏 Thanks, I sent that to the admin.",
	FeedbackUnavailable: "Feedback is not available right now.",
	NeedTwoBanks:        "You need at least two banks to transfer. Create another with /newbank.",
	AskTransferFrom:     "Transfer from which bank?",
	SameBank:            "Choose a different bank to transfer to.",
	AskCurrency: `Choose a currency.
For a different one, send its code, for example UAH.`,
	InvalidCurrency: "That is not a currency I can use. Choose a button, " +
		"or send a 3-letter ISO code such as UAH. USDT is also allowed.",

	BankCreatedIncluded: `✅ Created bank "%s" in %s. It counts toward your total.`,
	BankCreatedExcluded: `✅ Created bank "%s" in %s. It does not count toward your total.`,
	BankNameTakenFmt:    `You already have a bank named "%s". Choose a different name.`,
	UnknownBankFmt:      `I don't know a bank named "%s". Send /banks to see your list.`,
	AskAddCurrencyFmt: "Which currency should I add to \"%s\"?\n" +
		"For a different one, send its code, for example UAH.",
	AskSpendCurrencyFmt: `Which currency should I spend from "%s"?`,
	AskFillCurrencyFmt: "Which currency is the cap for \"%s\"?\n" +
		"For a different one, send its code, for example UAH.",
	AskSetCurrencyFmt: "Which currency should I set in \"%s\"?\n" +
		"For a different one, send its code, for example UAH.",
	AskTransferCurrencyFmt:     `Which currency should I transfer from "%s"?`,
	CurrencyNotInBankFmt:       `"%s" has no %s.`,
	AskAddAmountFmt:            `How much should I add to "%s" (%s)?`,
	AskSpendAmountFmt:          `How much should I spend from "%s" (%s)?`,
	AskFillAmountFmt:           `What cap should I fill "%s" to (%s)?`,
	AskSetAmountFmt:            `What should "%s" be set to (%s)?`,
	AddedFmt:                   `💸 Added %s to "%s". Balance is %s.`,
	SpentFmt:                   `💸 Spent %s from "%s". Balance is %s.`,
	SetToFmt:                   `✅ Set "%s" to %s.`,
	AskDeleteConfirmFmt:        `Delete "%s"? This cannot be undone.`,
	BankDeletedFmt:             `🗑️ Deleted bank "%s".`,
	BankHeaderIncludedFmt:      `%s (in total):`,
	BankHeaderExcludedFmt:      `%s (not in total):`,
	TotalFmt:                   `Total:`,
	ToggledIncludedFmt:         `✅ "%s" now counts toward your total. Balance is %s.`,
	ToggledExcludedFmt:         `✅ "%s" now does not count toward your total. Balance is %s.`,
	AskRenameNameFmt:           `What should "%s" be called?`,
	BankRenamedFmt:             `✏️ Renamed "%s" to "%s".`,
	AskTransferToFmt:           `Transfer from "%s" to which bank?`,
	AskTransferAmountFmt:       `How much should I transfer from "%s" to "%s" (%s)?`,
	TransferredFmt:             "💸 Transferred %s from \"%s\" to \"%s\".\n%s: %s.\n%s: %s.",
	NeedCurrencyOrBank:         `Add a currency with /add, or create a bank with /newbank.`,
	ChooseDifferentCurrency:    `Choose a different currency.`,
	AskTransferDestCurrencyFmt: `Which currency should "%s" receive?`,
	ConfirmTransferFmt: "A transfer of %s from \"%s\" to \"%s\" will be %s, " +
		"based on an exchange rate of 1:%s. Confirm?",
	ConfirmConvertFmt: `Converting %s in "%s" will add %s, based on an exchange rate of 1:%s. Confirm?`,
	TransferFXNotDone: `Okay, I didn't transfer anything.`,
	RateUnavailable:   `I could not get an exchange rate. Nothing was moved.`,
	AmountTooSmall:    `That amount is too small to convert. Send a larger amount.`,
	BanksChanged:      `Those banks changed. Nothing was moved. Start /transfer again.`,
	TransferredFXFmt:  "💸 Transferred %s from \"%s\" to \"%s\" as %s.\n%s: %s.\n%s: %s.",
	ConvertedFmt:      "💸 Converted %s to %s in \"%s\".\n%s: %s.\n%s: %s.",
	LanguageSetFmt:    "Language set to %s.",
	LanguageNameEN:    "English",
	LanguageNameRU:    "Russian",
	LanguageNameUK:    "Ukrainian",
	LanguageNameMD:    "Moldavian",

	NewAutomationAskName:          "What should this automation be called?",
	InvalidAutomationName:         "Automation name can't be empty. Send /newautomation to try again.",
	NoAutomations:                 "You have no automations yet. Create one with /newautomation.",
	AskAutomation:                 "Which automation?",
	AutomationNotApplied:          "The operations you list next are not applied to banks yet.",
	NeedAutomationStep:            "Add at least one operation, then tap Finish.",
	AutomationAdd:                 "Add",
	AutomationSpend:               "Spend",
	AutomationFill:                "Fill to cap",
	AutomationFinish:              "Finish",
	AutomationDeleteCancelled:     "Okay, I didn't delete anything.",
	AutomationMissingBank:         "missing bank",
	AutomationNameTakenFmt:        `You already have an automation named "%s". Choose a different name.`,
	UnknownAutomationFmt:          `I don't know an automation named "%s". Send /automations to see your list.`,
	AskDeleteAutomationConfirmFmt: `Delete automation "%s"? Banks will stay.`,
	AutomationDeletedFmt:          `🗑️ Deleted automation "%s".`,
	AutomationCreatedFmt:          `✅ Saved automation "%s". Banks were not changed.`,
	AutomationResetFmt:            `✅ Replaced the operations for "%s". Banks were not changed.`,
	AutomationAddLineFmt:          `%s += %s`,
	AutomationSpendLineFmt:        `%s -= %s`,
	AutomationFillLineFmt:         `%s fill to %s`,
	AutomationConfirmAddLineFmt:   `%s (%s) += %s`,
	AutomationConfirmSpendLineFmt: `%s (%s) -= %s`,
	AutomationConfirmFillLineFmt:  `%s (%s) fill to %s (+= %s)`,
	AutomationResultLineFmt:       `%s %s -> %s`,
	AutomationSee:                 "See operations",
	AutomationRun:                 "Run",
	AskRunAutomationConfirmFmt:    `Run "%s"?`,
	AutomationRanFmt:              `💸 Ran "%s".`,
	AutomationRunCancelled:        "Okay, I didn't run anything.",
	AutomationOutOfDate:           "This automation is out of date. Reset it or delete it.",
	InactivityWarning: "You have been inactive. If you do not use Finbot, " +
		"your data will be deleted. Send any command to keep it.",
}
