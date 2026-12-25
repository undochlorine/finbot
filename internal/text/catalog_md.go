package text

var md = Catalog{
	OpenApp: "Дескиде апликация",

	Start: `👋 Бине аць венит ла Finbot. Ымпэрциць баний ын контурь ши цинець суб контрол финанцеле.
Унеле бэнчь сынт луате ын калкул ла тоталул тэу; алтеле ну.

Апасэ «Дескиде апликация» ка сэ ций евиденца ын Telegram. Комензиле дин чат мерг ын континуаре.

Тримитець команда /help пентру а ведеа тоате комензиле
(нумеле пот концине пробелурь), де екземплу /newbank Ваканцэ, /rename Ваканцэ, сау /transfer Ваканцэ Кадоурь 50.`,

	Help: `Finbot комензиле:

Дескиде апликация - евиденца де зи ку зи ын Telegram

/start - ынчепе диалогул
/help - листа аста
/language - скимбэ лимба
/newbank - креа о банкэ
/add - адэуга бань ла конт
/spend - ретраӂе бань де ла банкэ
/set - стабили солдул уней бэнчь
/delete - штерӂе о банкэ
/bank - аратэ ун банк
/toggle - инклуда сау ексклуда о банкэ дин тотал
/rename - скимба денумерий уней бэнчь
/transfer - трансфера бань ынтре бэнчь
/banks - аратэ тоате бэнчиле
/total - сума бэнчилор инклусе ын тотал
/all - енумерэ бэнчиле ши сума тоталэ
/newautomation - креа о аутоматизаре
/resetautomation - ынлокуи операцииле уней аутоматизэрь
/deleteautomation - штерӂе о аутоматизаре
/automations - аратэ аутоматизэриле
/cancel - анулязэ пасул актив
/feedback - тримитець фидбэк админулуй

Поць сэри песте соличитэриле де конфирмаре ынтрокынд деталииле имедиат дупэ о командэ.
Нумеле бэнчилор пот концине пробелурь.
Екземплу: /newbank Фонд де ваканцэ
Дупэ че нумеле е акчептат, ботул те ынтреабэ дакэ банкэ респективэ ый инклусэ ын тоталул тэу.
Шорткатурь пентру бань: /add Ваканцэ 100, /spend Кадоурь 12.50, /set Вьяцэ 0.
Команда де штерӂере ыць чере тотушь конфирмаре: /delete Ваканцэ.
Аратэ о сунгурэ банкэ: /bank Ваканцэ.
Активязэ/дезактивязэ ынклудереа уней бэнчь ын тотал: /toggle Ваканцэ.
Реденумеште о банкэ: /rename Ваканцэ, сау /rename Ваканцэ Кэлэторииле.
Трансфер ынтре бэнчь: /transfer Ваканцэ Кадоурь 50.`,

	NewBankAskName:      "Кум ар требуи сэ се нумеаскэ ачастэ банкэ?",
	NewBankAskInclude:   "Сэ инклуд ачастэ банкэ ын тотал?",
	Yes:                 "Да",
	No:                  "Ну",
	InvalidBankName:     "нумеле бэнчий ну поате фи лэсат некомплетат. Тримите /newbank пентру а ынчерка дин ноу.",
	SomethingWentWrong:  "А апэрут о ероаре. Ынчеркаць дин ноу.",
	NoBanks:             "Ынкэ н-ай ничь-о банкэ. Крееазэ уна ку команда /newbank.",
	AskBank:             "Каре банкэ?",
	InvalidAmount:       "Сума аша ну-й валидэ. Ынтроду о чифрэ, кум ар фи 100 сау 12.50.",
	DeleteCancelled:     "Гине, н-ам штерс никэ",
	Canceled:            "Анулат.",
	NothingToCancel:     "Ну-й нимик де анулат.",
	FlowExpired:         "Етапэ аста а експират. Ынчепець дин ноу ку о командэ.",
	FeedbackAsk:         "Скрие фидбэкул тэу.",
	FeedbackThanks:      "🙏 Мулцумеск, ам тримис аста админулуй.",
	FeedbackUnavailable: "Ын ачест момент ну сынт диспонибиле речензий.",
	NeedTwoBanks:        "Ай невойе де сел пуцин 2 бэнчь пентру а фа трансферул. Крееазэ унэ ку команда /newbank.",
	AskTransferFrom:     "Де ла че банкэ се фаче трансферул?",
	SameBank:            "Алеӂець о алтэ банкэ кэтре каре сэ фачець трансферул.",
	AskCurrency: `Алеӂе о валютэ.
Пентру алта, тримите кодул ей, де екземплу UAH.`,
	InvalidCurrency: "Ачаста ну есте о валютэ пе каре о пот фолоси. Алеӂе о бутон " +
		"сау тримите ун код ISO дин 3 литере, де екземплу UAH. USDT есте де асеменя пермис.",

	BankCreatedIncluded:        `✅ С-а креат банка "%s" ын %s. Ачеаста се й-а ын калкул ла тоталул тэу.`,
	BankCreatedExcluded:        `✅ С-а креат банка "%s" ын %s. Ачеаста ну-й ынклусэ ын тоталул тэу.`,
	BankNameTakenFmt:           `Ай даму о банкэ нумитэ "%s". Алеӂе ун алт нуме.`,
	UnknownBankFmt:             `Ну куноск ничь-о банкэ ку нумеле "%s". Тримите команда /banks пентру а ведеа листа та.`,
	AskAddCurrencyFmt:          "Че валютэ сэ адауг ла \"%s\"?\nПентру алта, тримите кодул, де екземплу UAH.",
	AskSpendCurrencyFmt:        `Че валютэ сэ келтуеск дин "%s"?`,
	AskFillCurrencyFmt:         "Ын че валютэ есте лимита пентру \"%s\"?\nПентру алта, тримите кодул, де екземплу UAH.",
	AskSetCurrencyFmt:          "Че валютэ сэ сетэз ын \"%s\"?\nПентру алта, тримите кодул, де екземплу UAH.",
	AskTransferCurrencyFmt:     `Че валютэ сэ трансфер дин "%s"?`,
	CurrencyNotInBankFmt:       `"%s" ну аре %s.`,
	AskAddAmountFmt:            `Кыт ар требуи сэ адэуг ла "%s" (%s)?`,
	AskSpendAmountFmt:          `Кыт ар требуи сэ келтуеск дин "%s" (%s)?`,
	AskFillAmountFmt:           `Пынэ ла че сумэ сэ комплектез "%s" (%s)?`,
	AskSetAmountFmt:            `Ла че валоаре ар требуи сетат "%s" (%s)?`,
	AddedFmt:                   `💸 С-а адэугат %s ла "%s". Солдул есте %s.`,
	SpentFmt:                   `💸 С-ау келтуит %s дин "%s". Солдул есте де %s.`,
	SetToFmt:                   `✅ А сетат "%s" ла %s.`,
	AskDeleteConfirmFmt:        `Сэ штерг "%s"? Акциуне аша ну поате фи анулатэ.`,
	BankDeletedFmt:             `🗑️ Ам штерс банкэ "%s".`,
	BankHeaderIncludedFmt:      `%s (ын тотал):`,
	BankHeaderExcludedFmt:      `%s (ну-й ын тотал):`,
	TotalFmt:                   `Тотал:`,
	ToggledIncludedFmt:         `✅ "%s" амуш се адэугэ ла тоталул тэу. Солдул есте %s.`,
	ToggledExcludedFmt:         `✅ "%s" амуш ну се адэугэ ла тоталул тэу. Солдул есте %s.`,
	AskRenameNameFmt:           `Кум ар требуи сэ се нумеаскэ "%s"?`,
	BankRenamedFmt:             `✏️ Ам реденумит "%s" ын "%s".`,
	AskTransferToFmt:           `Трансферул де ла "%s" кынтре че банкэ?`,
	AskTransferAmountFmt:       `Кыт ар требуи сэ трансфер дин "%s" ла "%s" (%s)?`,
	TransferredFmt:             "💸 Ам трансферат %s дин \"%s\" ын \"%s\".\n%s: %s.\n%s: %s.",
	NeedCurrencyOrBank:         `Адаугэ о валютэ ку /add сау креязэ о банкэ ку /newbank.`,
	ChooseDifferentCurrency:    `Алеӂе о алтэ валютэ.`,
	AskTransferDestCurrencyFmt: `Че валютэ требуе сэ примеаскэ "%s"?`,
	ConfirmTransferFmt:         `Ун трансфер де %s дин "%s" ын "%s" ва фи %s, ла курсул 1:%s. Конфирмь?`,
	ConfirmConvertFmt:          `Скимбаря а %s ын "%s" ва адауга %s, ла курсул 1:%s. Конфирмь?`,
	TransferFXNotDone:          `Бинэ, н-ам трансферат нимик.`,
	RateUnavailable:            `Н-ам путут обцине курсул. Нимик н-а фост трансферат.`,
	AmountTooSmall:             `Сума есте пря микэ пентру скимб. Тримите о сумэ май маре.`,
	BanksChanged:               `Бэнчиле с-ау скимбат. Нимик н-а фост трансферат. Ынчепе дин ноу ку /transfer.`,
	TransferredFXFmt:           "💸 Ам трансферат %s дин \"%s\" ын \"%s\" ка %s.\n%s: %s.\n%s: %s.",
	ConvertedFmt:               "💸 Ам конвертит %s ын %s ын \"%s\".\n%s: %s.\n%s: %s.",
	LanguageSetFmt:             "Лимба сетатэ ла %s.",
	LanguageNameEN:             "English",
	LanguageNameRU:             "Russian",
	LanguageNameUK:             "Ukrainian",
	LanguageNameMD:             "Молдовеняскэ",

	NewAutomationAskName: "Кум ар требуи сэ се нумеаскэ ачастэ аутоматизаре?",
	InvalidAutomationName: "Нумеле аутоматизэрий ну поате фи лэсат некомплетат. " +
		"Тримите /newautomation пентру а ынчерка дин ноу.",
	NoAutomations:             "Ынкэ н-ай ничь-о аутоматизаре. Крееазэ уна ку команда /newautomation.",
	AskAutomation:             "Каре аутоматизаре?",
	AutomationNotApplied:      "Операцииле пе каре ле вей индика май департе ынкэ ну се апликэ ла бэнчь.",
	NeedAutomationStep:        "Адаугэ чел пуцин о операцие, апой апэсаць Гата.",
	AutomationAdd:             "Адаугэ",
	AutomationSpend:           "Келтуе",
	AutomationFill:            "Комплектязэ пынэ ла",
	AutomationFinish:          "Гата",
	AutomationDeleteCancelled: "Гине, н-ам штерс никэ",
	AutomationMissingBank:     "банка липсеште",
	AutomationNameTakenFmt:    `Ай дежа о аутоматизаре нумитэ "%s". Алеӂе ун алт нуме.`,
	UnknownAutomationFmt: `Ну куноск ничь-о аутоматизаре ку нумеле "%s". ` +
		`Тримите команда /automations пентру а ведеа листа та.`,
	AskDeleteAutomationConfirmFmt: `Сэ штерг аутоматизаря "%s"? Бэнчиле рэмын.`,
	AutomationDeletedFmt:          `🗑️ Ам штерс аутоматизаря "%s".`,
	AutomationCreatedFmt:          `✅ Ам салват аутоматизаря "%s". Бэнчиле ну с-ау скимбат.`,
	AutomationResetFmt:            `✅ Ам ынлокуит операцииле пентру "%s". Бэнчиле ну с-ау скимбат.`,
	AutomationAddLineFmt:          `%s += %s`,
	AutomationSpendLineFmt:        `%s -= %s`,
	AutomationFillLineFmt:         `%s комплектаря пынэ ла %s`,
	AutomationConfirmAddLineFmt:   `%s (%s) += %s`,
	AutomationConfirmSpendLineFmt: `%s (%s) -= %s`,
	AutomationConfirmFillLineFmt:  `%s (%s) комплектаря пынэ ла %s (+= %s)`,
	AutomationResultLineFmt:       `%s %s -> %s`,
	AutomationSee:                 "Везь операцииле",
	AutomationRun:                 "Порнеште",
	AskRunAutomationConfirmFmt:    `Сэ порнеск "%s"?`,
	AutomationRanFmt:              `💸 Ам екзекутат аутоматизаря "%s".`,
	AutomationRunCancelled:        "Гине, н-ам порнит нимик.",
	AutomationOutOfDate:           "Ачастэ аутоматизаре ну май есте актуалэ. Ресетяз-о сау штерӂе-о.",
	InactivityWarning: "Ну аць май фолосит Finbot де мулт тимп. Дакэ ну ва фи активитате, " +
		"дателе воастре вор фи штерсе. Тримитець орьче командэ ка сэ ле пэстраць.",
}
