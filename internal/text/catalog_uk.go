package text

var uk = Catalog{
	OpenApp: "Відкрити застосунок",

	Start: `👋 Вітаємо у Finbot. Розподіляйте гроші по банках із назвами та стежте за балансами.
Деякі банки входять до загального підсумку, деякі — ні.

Натисніть «Відкрити застосунок», щоб вести облік у Telegram. Команди чату й далі працюють.

Надішліть /help, щоб побачити всі команди. Назву банку можна вказати одразу після команди
(у назві можуть бути пробіли), наприклад /newbank Holiday, /rename Holiday або /transfer Holiday Gifts 50.`,

	Help: `Команди Finbot:

Відкрити застосунок - щоденний облік у Telegram

/start - вітання
/help - цей список
/language - змінити мову
/newbank - створити банк
/add - додати гроші до банку
/spend - списати гроші з банку
/set - задати баланс банку
/delete - видалити банк
/bank - показати один банк
/toggle - враховувати або не враховувати банк у підсумку
/rename - перейменувати банк
/transfer - переказати гроші між банками
/banks - список усіх банків
/total - сума банків, які входять до підсумку
/all - список банків і підсумок
/newautomation - створити автоматизацію
/resetautomation - замінити операції автоматизації
/deleteautomation - видалити автоматизацію
/automations - список автоматизацій
/cancel - скасувати поточний крок
/feedback - надіслати відгук адміністратору

Підказки можна пропускати, вказуючи деталі одразу після команди. У назвах банків можуть бути пробіли.
Приклад: /newbank Holiday fund
Після того як назву прийнято, бот запитає, чи враховувати банк у підсумку.
Команди із сумою: /add Holiday 100, /spend Gifts 12.50, /set Live 0.
Видалення все одно потребує підтвердження: /delete Holiday.
Показати один банк: /bank Holiday.
Враховувати або не враховувати банк у підсумку: /toggle Holiday.
Перейменувати банк: /rename Holiday або /rename Holiday Trips.
Переказати між банками: /transfer Holiday Gifts 50.`,

	NewBankAskName:      "Як назвати цей банк?",
	NewBankAskInclude:   "Враховувати цей банк у підсумку?",
	Yes:                 "Так",
	No:                  "Ні",
	InvalidBankName:     "Назва банку не може бути порожньою. Надішліть /newbank, щоб спробувати знову.",
	SomethingWentWrong:  "Щось пішло не так. Спробуйте ще раз.",
	NoBanks:             "У вас ще немає банків. Створіть банк командою /newbank.",
	AskBank:             "Який банк?",
	InvalidAmount:       "Ця сума не підходить. Надішліть число, наприклад 100 або 12.50.",
	DeleteCancelled:     "Гаразд, нічого не видалено.",
	Canceled:            "Скасовано.",
	NothingToCancel:     "Немає чого скасовувати.",
	FlowExpired:         "Цей крок минув. Почніть знову з команди.",
	FeedbackAsk:         "Який у вас відгук? Надішліть його повідомленням.",
	FeedbackThanks:      "🙏 Дякую, відгук надіслано адміністратору.",
	FeedbackUnavailable: "Зараз відгуки недоступні.",
	NeedTwoBanks:        "Для переказу потрібно щонайменше два банки. Створіть ще один командою /newbank.",
	AskTransferFrom:     "З якого банку переказати?",
	SameBank:            "Виберіть інший банк для переказу.",
	AskCurrency: `Оберіть валюту.
Для іншої надішліть її код, наприклад UAH.`,
	InvalidCurrency: "Це не валюта, яку я можу використати. Оберіть кнопку " +
		"або надішліть трилітерний код ISO, наприклад UAH. USDT теж підходить.",

	BankCreatedIncluded:        `✅ Створено банк «%s» у %s. Він враховується в підсумку.`,
	BankCreatedExcluded:        `✅ Створено банк «%s» у %s. Він не враховується в підсумку.`,
	BankNameTakenFmt:           `У вас уже є банк із назвою «%s». Виберіть іншу назву.`,
	UnknownBankFmt:             `Я не знаю банк із назвою «%s». Надішліть /banks, щоб побачити список.`,
	AskAddCurrencyFmt:          "Яку валюту додати до «%s»?\nДля іншої надішліть її код, наприклад UAH.",
	AskSpendCurrencyFmt:        `Яку валюту списати з «%s»?`,
	AskFillCurrencyFmt:         "У якій валюті ліміт для «%s»?\nДля іншої надішліть її код, наприклад UAH.",
	AskSetCurrencyFmt:          "Яку валюту встановити в «%s»?\nДля іншої надішліть її код, наприклад UAH.",
	AskTransferCurrencyFmt:     `Яку валюту переказати з «%s»?`,
	CurrencyNotInBankFmt:       `У «%s» немає %s.`,
	AskAddAmountFmt:            `Скільки додати до «%s» (%s)?`,
	AskSpendAmountFmt:          `Скільки списати з «%s» (%s)?`,
	AskFillAmountFmt:           `До якої суми поповнити «%s» (%s)?`,
	AskSetAmountFmt:            `Який баланс встановити для «%s» (%s)?`,
	AddedFmt:                   `💸 Додано %s до «%s». Баланс: %s.`,
	SpentFmt:                   `💸 Списано %s з «%s». Баланс: %s.`,
	SetToFmt:                   `✅ Банк «%s» встановлено на %s.`,
	AskDeleteConfirmFmt:        `Видалити «%s»? Це не можна скасувати.`,
	BankDeletedFmt:             `🗑️ Банк «%s» видалено.`,
	BankHeaderIncludedFmt:      `%s (у підсумку):`,
	BankHeaderExcludedFmt:      `%s (не в підсумку):`,
	TotalFmt:                   `Підсумок:`,
	ToggledIncludedFmt:         `✅ «%s» тепер враховується в підсумку. Баланс: %s.`,
	ToggledExcludedFmt:         `✅ «%s» тепер не враховується в підсумку. Баланс: %s.`,
	AskRenameNameFmt:           `Як назвати «%s»?`,
	BankRenamedFmt:             `✏️ Банк «%s» перейменовано на «%s».`,
	AskTransferToFmt:           `Переказати з «%s» до якого банку?`,
	AskTransferAmountFmt:       `Скільки переказати з «%s» до «%s» (%s)?`,
	TransferredFmt:             "💸 Переказано %s з «%s» до «%s».\n%s: %s.\n%s: %s.",
	NeedCurrencyOrBank:         `Додайте валюту командою /add або створіть банк командою /newbank.`,
	ChooseDifferentCurrency:    `Виберіть іншу валюту.`,
	AskTransferDestCurrencyFmt: `Яку валюту має отримати «%s»?`,
	ConfirmTransferFmt:         `Переказ %s з «%s» до «%s» становитиме %s за курсом 1:%s. Підтвердити?`,
	ConfirmConvertFmt:          `Обмін %s у «%s» додасть %s за курсом 1:%s. Підтвердити?`,
	TransferFXNotDone:          `Гаразд, я нічого не переказав.`,
	RateUnavailable:            `Не вдалося отримати курс. Нічого не переказано.`,
	AmountTooSmall:             `Сума замала для обміну. Надішліть більшу суму.`,
	BanksChanged:               `Ці банки змінилися. Нічого не переказано. Почніть знову з /transfer.`,
	TransferredFXFmt:           "💸 Переказано %s з «%s» до «%s» як %s.\n%s: %s.\n%s: %s.",
	ConvertedFmt:               "💸 Обміняно %s на %s у «%s».\n%s: %s.\n%s: %s.",
	LanguageSetFmt:             "Мову змінено на %s.",
	LanguageNameEN:             "англійську",
	LanguageNameRU:             "російську",
	LanguageNameUK:             "українську",
	LanguageNameMD:             "молдавську",

	NewAutomationAskName: "Як назвати цю автоматизацію?",
	InvalidAutomationName: "Назва автоматизації не може бути порожньою. " +
		"Надішліть /newautomation, щоб спробувати знову.",
	NoAutomations:                 "У вас ще немає автоматизацій. Створіть одну командою /newautomation.",
	AskAutomation:                 "Яка автоматизація?",
	AutomationNotApplied:          "Операції, які ви вкажете далі, поки не застосовуються до банків.",
	NeedAutomationStep:            "Додайте хоча б одну операцію, потім натисніть Готово.",
	AutomationAdd:                 "Додати",
	AutomationSpend:               "Списати",
	AutomationFill:                "Поповнити до",
	AutomationFinish:              "Готово",
	AutomationDeleteCancelled:     "Гаразд, нічого не видалено.",
	AutomationMissingBank:         "банк відсутній",
	AutomationNameTakenFmt:        `У вас уже є автоматизація з назвою «%s». Виберіть іншу назву.`,
	UnknownAutomationFmt:          `Я не знаю автоматизацію з назвою «%s». Надішліть /automations, щоб побачити список.`,
	AskDeleteAutomationConfirmFmt: `Видалити автоматизацію «%s»? Банки залишаться.`,
	AutomationDeletedFmt:          `🗑️ Автоматизацію «%s» видалено.`,
	AutomationCreatedFmt:          `✅ Автоматизацію «%s» збережено. Банки не змінилися.`,
	AutomationResetFmt:            `✅ Операції автоматизації «%s» замінено. Банки не змінилися.`,
	AutomationAddLineFmt:          `%s += %s`,
	AutomationSpendLineFmt:        `%s -= %s`,
	AutomationFillLineFmt:         `%s поповнити до %s`,
	AutomationConfirmAddLineFmt:   `%s (%s) += %s`,
	AutomationConfirmSpendLineFmt: `%s (%s) -= %s`,
	AutomationConfirmFillLineFmt:  `%s (%s) поповнити до %s (+= %s)`,
	AutomationResultLineFmt:       `%s %s -> %s`,
	AutomationSee:                 "Показати операції",
	AutomationRun:                 "Запустити",
	AskRunAutomationConfirmFmt:    `Запустити «%s»?`,
	AutomationRanFmt:              `💸 Автоматизацію «%s» виконано.`,
	AutomationRunCancelled:        "Гаразд, я нічого не запускав.",
	AutomationOutOfDate:           "Ця автоматизація застаріла. Скиньте її або видаліть.",
	InactivityWarning: "Ви давно не користувалися Finbot. Якщо активності не буде, " +
		"ваші дані буде видалено. Надішліть будь-яку команду, щоб зберегти їх.",
}
