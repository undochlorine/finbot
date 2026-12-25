package text

import (
	"fmt"
	"strings"

	"finbot/internal/domain"
)

type Catalog struct {
	Start               string
	Help                string
	OpenApp             string
	NewBankAskName      string
	NewBankAskInclude   string
	Yes                 string
	No                  string
	InvalidBankName     string
	SomethingWentWrong  string
	NoBanks             string
	AskBank             string
	InvalidAmount       string
	DeleteCancelled     string
	Canceled            string
	NothingToCancel     string
	FlowExpired         string
	FeedbackAsk         string
	FeedbackThanks      string
	FeedbackUnavailable string
	NeedTwoBanks        string
	AskTransferFrom     string
	SameBank            string
	AskCurrency         string
	InvalidCurrency     string

	BankCreatedIncluded        string
	BankCreatedExcluded        string
	BankNameTakenFmt           string
	UnknownBankFmt             string
	AskAddCurrencyFmt          string
	AskSpendCurrencyFmt        string
	AskFillCurrencyFmt         string
	AskSetCurrencyFmt          string
	AskTransferCurrencyFmt     string
	CurrencyNotInBankFmt       string
	AskAddAmountFmt            string
	AskSpendAmountFmt          string
	AskFillAmountFmt           string
	AskSetAmountFmt            string
	AddedFmt                   string
	SpentFmt                   string
	SetToFmt                   string
	AskDeleteConfirmFmt        string
	BankDeletedFmt             string
	BankHeaderIncludedFmt      string
	BankHeaderExcludedFmt      string
	TotalFmt                   string
	ToggledIncludedFmt         string
	ToggledExcludedFmt         string
	AskRenameNameFmt           string
	BankRenamedFmt             string
	AskTransferToFmt           string
	AskTransferAmountFmt       string
	TransferredFmt             string
	NeedCurrencyOrBank         string
	ChooseDifferentCurrency    string
	AskTransferDestCurrencyFmt string
	ConfirmTransferFmt         string
	ConfirmConvertFmt          string
	TransferFXNotDone          string
	RateUnavailable            string
	AmountTooSmall             string
	BanksChanged               string
	TransferredFXFmt           string
	ConvertedFmt               string
	LanguageSetFmt             string
	LanguageNameEN             string
	LanguageNameRU             string
	LanguageNameUK             string
	LanguageNameMD             string

	NewAutomationAskName          string
	InvalidAutomationName         string
	NoAutomations                 string
	AskAutomation                 string
	AutomationNotApplied          string
	NeedAutomationStep            string
	AutomationAdd                 string
	AutomationSpend               string
	AutomationFill                string
	AutomationFinish              string
	AutomationDeleteCancelled     string
	AutomationMissingBank         string
	AutomationNameTakenFmt        string
	UnknownAutomationFmt          string
	AskDeleteAutomationConfirmFmt string
	AutomationDeletedFmt          string
	AutomationCreatedFmt          string
	AutomationResetFmt            string
	AutomationAddLineFmt          string
	AutomationSpendLineFmt        string
	AutomationFillLineFmt         string
	AutomationConfirmAddLineFmt   string
	AutomationConfirmSpendLineFmt string
	AutomationConfirmFillLineFmt  string
	AutomationResultLineFmt       string
	AutomationSee                 string
	AutomationRun                 string
	AskRunAutomationConfirmFmt    string
	AutomationRanFmt              string
	AutomationRunCancelled        string
	AutomationOutOfDate           string
	InactivityWarning             string
}

type LanguageOption struct {
	Code  string
	Label string
}

// AskLanguage is shown before a locale is known, so it is not catalog-keyed.
const AskLanguage = `Choose your language
Выберите язык
Оберіть мову
Алеӂець лимба`

func LanguageOptions() []LanguageOption {
	return []LanguageOption{
		{Code: domain.LocaleEN, Label: "English"},
		{Code: domain.LocaleRU, Label: "Русский"},
		{Code: domain.LocaleUK, Label: "Українська"},
		{Code: domain.LocaleMD, Label: "Moldovenească"},
	}
}

func (c Catalog) BankCreated(name, unit string, included bool) string {
	if included {
		return fmt.Sprintf(c.BankCreatedIncluded, name, unit)
	}
	return fmt.Sprintf(c.BankCreatedExcluded, name, unit)
}

func (c Catalog) BankNameTaken(name string) string {
	return fmt.Sprintf(c.BankNameTakenFmt, name)
}

func (c Catalog) UnknownBank(name string) string {
	return fmt.Sprintf(c.UnknownBankFmt, name)
}

func (c Catalog) AskAddCurrency(name string) string {
	return fmt.Sprintf(c.AskAddCurrencyFmt, name)
}

func (c Catalog) AskSpendCurrency(name string) string {
	return fmt.Sprintf(c.AskSpendCurrencyFmt, name)
}

func (c Catalog) AskFillCurrency(name string) string {
	return fmt.Sprintf(c.AskFillCurrencyFmt, name)
}

func (c Catalog) AskSetCurrency(name string) string {
	return fmt.Sprintf(c.AskSetCurrencyFmt, name)
}

func (c Catalog) AskTransferCurrency(name string) string {
	return fmt.Sprintf(c.AskTransferCurrencyFmt, name)
}

func (c Catalog) CurrencyNotInBank(name, code string) string {
	return fmt.Sprintf(c.CurrencyNotInBankFmt, name, code)
}

func (c Catalog) AskAddAmount(name, unit string) string {
	return fmt.Sprintf(c.AskAddAmountFmt, name, unit)
}

func (c Catalog) AskSpendAmount(name, unit string) string {
	return fmt.Sprintf(c.AskSpendAmountFmt, name, unit)
}

func (c Catalog) AskFillAmount(name, unit string) string {
	return fmt.Sprintf(c.AskFillAmountFmt, name, unit)
}

func (c Catalog) AskSetAmount(name, unit string) string {
	return fmt.Sprintf(c.AskSetAmountFmt, name, unit)
}

func (c Catalog) Added(name, amount, balance string) string {
	return fmt.Sprintf(c.AddedFmt, amount, name, balance)
}

func (c Catalog) Spent(name, amount, balance string) string {
	return fmt.Sprintf(c.SpentFmt, amount, name, balance)
}

func (c Catalog) SetTo(name, balance string) string {
	return fmt.Sprintf(c.SetToFmt, name, balance)
}

func (c Catalog) AskDeleteConfirm(name string) string {
	return fmt.Sprintf(c.AskDeleteConfirmFmt, name)
}

func (c Catalog) BankDeleted(name string) string {
	return fmt.Sprintf(c.BankDeletedFmt, name)
}

func (c Catalog) FeedbackForward(userID int64, username, body string) string {
	if username == "" {
		return fmt.Sprintf("Feedback from %d:\n\n%s", userID, body)
	}
	return fmt.Sprintf("Feedback from %d (@%s):\n\n%s", userID, username, body)
}

func (c Catalog) BankHeader(name string, included bool) string {
	if included {
		return fmt.Sprintf(c.BankHeaderIncludedFmt, name)
	}
	return fmt.Sprintf(c.BankHeaderExcludedFmt, name)
}

func (c Catalog) Total(lines []string) string {
	return c.TotalFmt + "\n" + strings.Join(lines, "\n")
}

func (c Catalog) All(banks, total string) string {
	return banks + "\n\n" + total
}

func (c Catalog) Toggled(name, balance string, included bool) string {
	if included {
		return fmt.Sprintf(c.ToggledIncludedFmt, name, balance)
	}
	return fmt.Sprintf(c.ToggledExcludedFmt, name, balance)
}

func (c Catalog) AskRenameName(name string) string {
	return fmt.Sprintf(c.AskRenameNameFmt, name)
}

func (c Catalog) BankRenamed(oldName, newName string) string {
	return fmt.Sprintf(c.BankRenamedFmt, oldName, newName)
}

func (c Catalog) AskTransferTo(fromName string) string {
	return fmt.Sprintf(c.AskTransferToFmt, fromName)
}

func (c Catalog) AskTransferAmount(fromName, toName, unit string) string {
	return fmt.Sprintf(c.AskTransferAmountFmt, fromName, toName, unit)
}

func (c Catalog) Transferred(fromName, toName, amount, fromBalance, toBalance string) string {
	return fmt.Sprintf(c.TransferredFmt, amount, fromName, toName, fromName, fromBalance, toName, toBalance)
}

func (c Catalog) AskTransferDestCurrency(name string) string {
	return fmt.Sprintf(c.AskTransferDestCurrencyFmt, name)
}

func (c Catalog) ConfirmTransfer(sourceAmount, fromName, toName, destAmount, rate string) string {
	return fmt.Sprintf(c.ConfirmTransferFmt, sourceAmount, fromName, toName, destAmount, rate)
}

func (c Catalog) ConfirmConvert(sourceAmount, bankName, destAmount, rate string) string {
	return fmt.Sprintf(c.ConfirmConvertFmt, sourceAmount, bankName, destAmount, rate)
}

func (c Catalog) TransferredFX(fromName, toName, sourceAmount, destAmount, fromBalance, toBalance string) string {
	return fmt.Sprintf(
		c.TransferredFXFmt,
		sourceAmount, fromName, toName, destAmount, fromName, fromBalance, toName, toBalance,
	)
}

func (c Catalog) Converted(bankName, sourceAmount, destAmount, sourceBalance, destBalance string) string {
	return fmt.Sprintf(
		c.ConvertedFmt,
		sourceAmount, destAmount, bankName, bankName, sourceBalance, bankName, destBalance,
	)
}

func (c Catalog) LanguageSetTo(locale string) string {
	return fmt.Sprintf(c.LanguageSetFmt, c.languageName(locale))
}

func (c Catalog) AutomationNameTaken(name string) string {
	return fmt.Sprintf(c.AutomationNameTakenFmt, name)
}

func (c Catalog) UnknownAutomation(name string) string {
	return fmt.Sprintf(c.UnknownAutomationFmt, name)
}

func (c Catalog) AskDeleteAutomationConfirm(name string) string {
	return fmt.Sprintf(c.AskDeleteAutomationConfirmFmt, name)
}

func (c Catalog) AutomationDeleted(name string) string {
	return fmt.Sprintf(c.AutomationDeletedFmt, name)
}

func (c Catalog) AutomationCreated(name string) string {
	return fmt.Sprintf(c.AutomationCreatedFmt, name)
}

func (c Catalog) AutomationReset(name string) string {
	return fmt.Sprintf(c.AutomationResetFmt, name)
}

func (c Catalog) AutomationAddLine(bank, amount string) string {
	return fmt.Sprintf(c.AutomationAddLineFmt, bank, amount)
}

func (c Catalog) AutomationSpendLine(bank, amount string) string {
	return fmt.Sprintf(c.AutomationSpendLineFmt, bank, amount)
}

func (c Catalog) AutomationFillLine(bank, amount string) string {
	return fmt.Sprintf(c.AutomationFillLineFmt, bank, amount)
}

func (c Catalog) AutomationConfirmAddLine(bank, balance, amount string) string {
	return fmt.Sprintf(c.AutomationConfirmAddLineFmt, bank, balance, amount)
}

func (c Catalog) AutomationConfirmSpendLine(bank, balance, amount string) string {
	return fmt.Sprintf(c.AutomationConfirmSpendLineFmt, bank, balance, amount)
}

func (c Catalog) AutomationConfirmFillLine(bank, balance, cap, added string) string {
	return fmt.Sprintf(c.AutomationConfirmFillLineFmt, bank, balance, cap, added)
}

func (c Catalog) AutomationResultLine(bank, before, after string) string {
	return fmt.Sprintf(c.AutomationResultLineFmt, bank, before, after)
}

func (c Catalog) AskRunAutomationConfirm(name string) string {
	return fmt.Sprintf(c.AskRunAutomationConfirmFmt, name)
}

func (c Catalog) AutomationRan(name string) string {
	return fmt.Sprintf(c.AutomationRanFmt, name)
}

func (c Catalog) languageName(locale string) string {
	switch locale {
	case domain.LocaleRU:
		return c.LanguageNameRU
	case domain.LocaleUK:
		return c.LanguageNameUK
	case domain.LocaleMD:
		return c.LanguageNameMD
	default:
		return c.LanguageNameEN
	}
}

var catalogs = map[string]Catalog{
	domain.LocaleEN: en,
	domain.LocaleRU: ru,
	domain.LocaleUK: uk,
	domain.LocaleMD: md,
}

func For(locale string) Catalog {
	if c, ok := catalogs[locale]; ok {
		return c
	}
	return en
}

// English catalog aliases. Handlers use For(locale); tests keep these names.
var (
	Start                     = en.Start
	Help                      = en.Help
	OpenApp                   = en.OpenApp
	NewBankAskName            = en.NewBankAskName
	NewBankAskInclude         = en.NewBankAskInclude
	Yes                       = en.Yes
	No                        = en.No
	InvalidBankName           = en.InvalidBankName
	SomethingWentWrong        = en.SomethingWentWrong
	NoBanks                   = en.NoBanks
	AskBank                   = en.AskBank
	InvalidAmount             = en.InvalidAmount
	DeleteCancelled           = en.DeleteCancelled
	Canceled                  = en.Canceled
	NothingToCancel           = en.NothingToCancel
	FlowExpired               = en.FlowExpired
	FeedbackAsk               = en.FeedbackAsk
	FeedbackThanks            = en.FeedbackThanks
	FeedbackUnavailable       = en.FeedbackUnavailable
	NeedTwoBanks              = en.NeedTwoBanks
	AskTransferFrom           = en.AskTransferFrom
	SameBank                  = en.SameBank
	NeedCurrencyOrBank        = en.NeedCurrencyOrBank
	ChooseDifferentCurrency   = en.ChooseDifferentCurrency
	TransferFXNotDone         = en.TransferFXNotDone
	RateUnavailable           = en.RateUnavailable
	AmountTooSmall            = en.AmountTooSmall
	BanksChanged              = en.BanksChanged
	AskCurrency               = en.AskCurrency
	InvalidCurrency           = en.InvalidCurrency
	NewAutomationAskName      = en.NewAutomationAskName
	InvalidAutomationName     = en.InvalidAutomationName
	NoAutomations             = en.NoAutomations
	AskAutomation             = en.AskAutomation
	AutomationNotApplied      = en.AutomationNotApplied
	NeedAutomationStep        = en.NeedAutomationStep
	AutomationAdd             = en.AutomationAdd
	AutomationSpend           = en.AutomationSpend
	AutomationFill            = en.AutomationFill
	AutomationFinish          = en.AutomationFinish
	AutomationDeleteCancelled = en.AutomationDeleteCancelled
	AutomationMissingBank     = en.AutomationMissingBank
	AutomationSee             = en.AutomationSee
	AutomationRun             = en.AutomationRun
	AutomationRunCancelled    = en.AutomationRunCancelled
	AutomationOutOfDate       = en.AutomationOutOfDate
)

func BankCreated(name, unit string, included bool) string {
	return en.BankCreated(name, unit, included)
}

func BankNameTaken(name string) string {
	return en.BankNameTaken(name)
}

func UnknownBank(name string) string {
	return en.UnknownBank(name)
}

func AskAddAmount(name, unit string) string {
	return en.AskAddAmount(name, unit)
}

func AskSpendAmount(name, unit string) string {
	return en.AskSpendAmount(name, unit)
}

func AskSetAmount(name, unit string) string {
	return en.AskSetAmount(name, unit)
}

func Added(name, amount, balance string) string {
	return en.Added(name, amount, balance)
}

func Spent(name, amount, balance string) string {
	return en.Spent(name, amount, balance)
}

func SetTo(name, balance string) string {
	return en.SetTo(name, balance)
}

func AskDeleteConfirm(name string) string {
	return en.AskDeleteConfirm(name)
}

func BankDeleted(name string) string {
	return en.BankDeleted(name)
}

func FeedbackForward(userID int64, username, body string) string {
	return en.FeedbackForward(userID, username, body)
}

func BankHeader(name string, included bool) string {
	return en.BankHeader(name, included)
}

func AskAddCurrency(name string) string {
	return en.AskAddCurrency(name)
}

func AskSpendCurrency(name string) string {
	return en.AskSpendCurrency(name)
}

func AskSetCurrency(name string) string {
	return en.AskSetCurrency(name)
}

func AskTransferCurrency(name string) string {
	return en.AskTransferCurrency(name)
}

func CurrencyNotInBank(name, code string) string {
	return en.CurrencyNotInBank(name, code)
}

func Total(lines []string) string {
	return en.Total(lines)
}

func All(banks, total string) string {
	return en.All(banks, total)
}

func Toggled(name, balance string, included bool) string {
	return en.Toggled(name, balance, included)
}

func AskRenameName(name string) string {
	return en.AskRenameName(name)
}

func BankRenamed(oldName, newName string) string {
	return en.BankRenamed(oldName, newName)
}

func AskTransferTo(fromName string) string {
	return en.AskTransferTo(fromName)
}

func AskTransferAmount(fromName, toName, unit string) string {
	return en.AskTransferAmount(fromName, toName, unit)
}

func Transferred(fromName, toName, amount, fromBalance, toBalance string) string {
	return en.Transferred(fromName, toName, amount, fromBalance, toBalance)
}

func AskTransferDestCurrency(name string) string {
	return en.AskTransferDestCurrency(name)
}

func ConfirmTransfer(sourceAmount, fromName, toName, destAmount, rate string) string {
	return en.ConfirmTransfer(sourceAmount, fromName, toName, destAmount, rate)
}

func ConfirmConvert(sourceAmount, bankName, destAmount, rate string) string {
	return en.ConfirmConvert(sourceAmount, bankName, destAmount, rate)
}

func TransferredFX(fromName, toName, sourceAmount, destAmount, fromBalance, toBalance string) string {
	return en.TransferredFX(fromName, toName, sourceAmount, destAmount, fromBalance, toBalance)
}

func Converted(bankName, sourceAmount, destAmount, sourceBalance, destBalance string) string {
	return en.Converted(bankName, sourceAmount, destAmount, sourceBalance, destBalance)
}

func LanguageSetTo(locale string) string {
	return en.LanguageSetTo(locale)
}

func AutomationNameTaken(name string) string {
	return en.AutomationNameTaken(name)
}

func UnknownAutomation(name string) string {
	return en.UnknownAutomation(name)
}

func AskDeleteAutomationConfirm(name string) string {
	return en.AskDeleteAutomationConfirm(name)
}

func AutomationDeleted(name string) string {
	return en.AutomationDeleted(name)
}

func AutomationCreated(name string) string {
	return en.AutomationCreated(name)
}

func AutomationReset(name string) string {
	return en.AutomationReset(name)
}

func AutomationAddLine(bank, amount string) string {
	return en.AutomationAddLine(bank, amount)
}

func AutomationSpendLine(bank, amount string) string {
	return en.AutomationSpendLine(bank, amount)
}

func AutomationFillLine(bank, amount string) string {
	return en.AutomationFillLine(bank, amount)
}

func AutomationConfirmAddLine(bank, balance, amount string) string {
	return en.AutomationConfirmAddLine(bank, balance, amount)
}

func AutomationConfirmSpendLine(bank, balance, amount string) string {
	return en.AutomationConfirmSpendLine(bank, balance, amount)
}

func AutomationConfirmFillLine(bank, balance, cap, added string) string {
	return en.AutomationConfirmFillLine(bank, balance, cap, added)
}

func AutomationResultLine(bank, before, after string) string {
	return en.AutomationResultLine(bank, before, after)
}

func AskRunAutomationConfirm(name string) string {
	return en.AskRunAutomationConfirm(name)
}

func AutomationRan(name string) string {
	return en.AutomationRan(name)
}
