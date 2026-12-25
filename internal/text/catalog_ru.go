package text

var ru = Catalog{
	OpenApp: "Открыть приложение",

	Start: `👋 Добро пожаловать в Finbot. Распределяйте деньги по банкам с названиями и следите за балансами.
Некоторые банки входят в общий итог, некоторые — нет.

Нажмите «Открыть приложение», чтобы вести учёт в Telegram. Команды чата по-прежнему работают.

Отправьте /help, чтобы увидеть все команды. Название банка можно указать сразу после команды
(в названии могут быть пробелы), например /newbank Holiday, /rename Holiday или /transfer Holiday Gifts 50.`,

	Help: `Команды Finbot:

Открыть приложение - ежедневный учёт в Telegram

/start - приветствие
/help - этот список
/language - сменить язык
/newbank - создать банк
/add - добавить деньги в банк
/spend - списать деньги из банка
/set - задать баланс банка
/delete - удалить банк
/bank - показать один банк
/toggle - включить или исключить банк из итога
/rename - переименовать банк
/transfer - перевести деньги между банками
/banks - список всех банков
/total - сумма банков, входящих в итог
/all - список банков и итог
/newautomation - создать автоматизацию
/resetautomation - заменить операции автоматизации
/deleteautomation - удалить автоматизацию
/automations - список автоматизаций
/cancel - отменить текущий шаг
/feedback - отправить отзыв администратору

Подсказки можно пропускать, указывая детали сразу после команды. В названиях банков могут быть пробелы.
Пример: /newbank Holiday fund
После того как имя принято, бот спросит, учитывать ли банк в итоге.
Команды с суммой: /add Holiday 100, /spend Gifts 12.50, /set Live 0.
Удаление всё равно требует подтверждения: /delete Holiday.
Показать один банк: /bank Holiday.
Включить или исключить банк из итога: /toggle Holiday.
Переименовать банк: /rename Holiday или /rename Holiday Trips.
Перевести между банками: /transfer Holiday Gifts 50.`,

	NewBankAskName:      "Как назвать этот банк?",
	NewBankAskInclude:   "Учитывать этот банк в итоге?",
	Yes:                 "Да",
	No:                  "Нет",
	InvalidBankName:     "Название банка не может быть пустым. Отправьте /newbank, чтобы попробовать снова.",
	SomethingWentWrong:  "Что-то пошло не так. Попробуйте ещё раз.",
	NoBanks:             "У вас пока нет банков. Создайте банк командой /newbank.",
	AskBank:             "Какой банк?",
	InvalidAmount:       "Эта сумма не подходит. Отправьте число, например 100 или 12.50.",
	DeleteCancelled:     "Хорошо, ничего не удалено.",
	Canceled:            "Отменено.",
	NothingToCancel:     "Нечего отменять.",
	FlowExpired:         "Этот шаг истёк. Начните заново с команды.",
	FeedbackAsk:         "Какой у вас отзыв? Отправьте его сообщением.",
	FeedbackThanks:      "🙏 Спасибо, отзыв отправлен администратору.",
	FeedbackUnavailable: "Сейчас отзывы недоступны.",
	NeedTwoBanks:        "Для перевода нужно как минимум два банка. Создайте ещё один командой /newbank.",
	AskTransferFrom:     "С какого банка перевести?",
	SameBank:            "Выберите другой банк для перевода.",
	AskCurrency: `Выберите валюту.
Для другой отправьте её код, например UAH.`,
	InvalidCurrency: "Это не валюта, которую я могу использовать. Выберите кнопку " +
		"или отправьте трёхбуквенный код ISO, например UAH. USDT тоже подходит.",

	BankCreatedIncluded:        `✅ Создан банк «%s» в %s. Он учитывается в итоге.`,
	BankCreatedExcluded:        `✅ Создан банк «%s» в %s. Он не учитывается в итоге.`,
	BankNameTakenFmt:           `У вас уже есть банк с названием «%s». Выберите другое имя.`,
	UnknownBankFmt:             `Я не знаю банк с названием «%s». Отправьте /banks, чтобы увидеть список.`,
	AskAddCurrencyFmt:          "Какую валюту добавить в «%s»?\nДля другой отправьте её код, например UAH.",
	AskSpendCurrencyFmt:        `Какую валюту списать из «%s»?`,
	AskFillCurrencyFmt:         "В какой валюте лимит для «%s»?\nДля другой отправьте её код, например UAH.",
	AskSetCurrencyFmt:          "Какую валюту установить в «%s»?\nДля другой отправьте её код, например UAH.",
	AskTransferCurrencyFmt:     `Какую валюту перевести из «%s»?`,
	CurrencyNotInBankFmt:       `В «%s» нет %s.`,
	AskAddAmountFmt:            `Сколько добавить в «%s» (%s)?`,
	AskSpendAmountFmt:          `Сколько списать из «%s» (%s)?`,
	AskFillAmountFmt:           `До какой суммы пополнить «%s» (%s)?`,
	AskSetAmountFmt:            `Какой баланс установить для «%s» (%s)?`,
	AddedFmt:                   `💸 Добавлено %s в «%s». Баланс: %s.`,
	SpentFmt:                   `💸 Списано %s из «%s». Баланс: %s.`,
	SetToFmt:                   `✅ Банк «%s» установлен на %s.`,
	AskDeleteConfirmFmt:        `Удалить «%s»? Это нельзя отменить.`,
	BankDeletedFmt:             `🗑️ Банк «%s» удалён.`,
	BankHeaderIncludedFmt:      `%s (в итоге):`,
	BankHeaderExcludedFmt:      `%s (не в итоге):`,
	TotalFmt:                   `Итог:`,
	ToggledIncludedFmt:         `✅ «%s» теперь учитывается в итоге. Баланс: %s.`,
	ToggledExcludedFmt:         `✅ «%s» теперь не учитывается в итоге. Баланс: %s.`,
	AskRenameNameFmt:           `Как назвать «%s»?`,
	BankRenamedFmt:             `✏️ Банк «%s» переименован в «%s».`,
	AskTransferToFmt:           `Перевести из «%s» в какой банк?`,
	AskTransferAmountFmt:       `Сколько перевести из «%s» в «%s» (%s)?`,
	TransferredFmt:             "💸 Переведено %s из «%s» в «%s».\n%s: %s.\n%s: %s.",
	NeedCurrencyOrBank:         `Добавьте валюту командой /add или создайте банк командой /newbank.`,
	ChooseDifferentCurrency:    `Выберите другую валюту.`,
	AskTransferDestCurrencyFmt: `Какую валюту должен получить «%s»?`,
	ConfirmTransferFmt:         `Перевод %s из «%s» в «%s» составит %s по курсу 1:%s. Подтвердить?`,
	ConfirmConvertFmt:          `Обмен %s в «%s» добавит %s по курсу 1:%s. Подтвердить?`,
	TransferFXNotDone:          `Хорошо, я ничего не перевёл.`,
	RateUnavailable:            `Не удалось получить курс. Ничего не переведено.`,
	AmountTooSmall:             `Сумма слишком мала для обмена. Отправьте большую сумму.`,
	BanksChanged:               `Эти банки изменились. Ничего не переведено. Начните снова с /transfer.`,
	TransferredFXFmt:           "💸 Переведено %s из «%s» в «%s» как %s.\n%s: %s.\n%s: %s.",
	ConvertedFmt:               "💸 Обменено %s на %s в «%s».\n%s: %s.\n%s: %s.",
	LanguageSetFmt:             "Язык изменён на %s.",
	LanguageNameEN:             "английский",
	LanguageNameRU:             "русский",
	LanguageNameUK:             "украинский",
	LanguageNameMD:             "молдавский",

	NewAutomationAskName: "Как назвать эту автоматизацию?",
	InvalidAutomationName: "Название автоматизации не может быть пустым. " +
		"Отправьте /newautomation, чтобы попробовать снова.",
	NoAutomations:             "У вас пока нет автоматизаций. Создайте одну командой /newautomation.",
	AskAutomation:             "Какая автоматизация?",
	AutomationNotApplied:      "Операции, которые вы укажете дальше, пока не применяются к банкам.",
	NeedAutomationStep:        "Добавьте хотя бы одну операцию, затем нажмите Готово.",
	AutomationAdd:             "Добавить",
	AutomationSpend:           "Списать",
	AutomationFill:            "Пополнить до",
	AutomationFinish:          "Готово",
	AutomationDeleteCancelled: "Хорошо, ничего не удалено.",
	AutomationMissingBank:     "банк отсутствует",
	AutomationNameTakenFmt:    `У вас уже есть автоматизация с названием «%s». Выберите другое имя.`,
	UnknownAutomationFmt: "Я не знаю автоматизацию с названием «%s». " +
		"Отправьте /automations, чтобы увидеть список.",
	AskDeleteAutomationConfirmFmt: `Удалить автоматизацию «%s»? Банки останутся.`,
	AutomationDeletedFmt:          `🗑️ Автоматизация «%s» удалена.`,
	AutomationCreatedFmt:          `✅ Автоматизация «%s» сохранена. Банки не изменились.`,
	AutomationResetFmt:            `✅ Операции автоматизации «%s» заменены. Банки не изменились.`,
	AutomationAddLineFmt:          `%s += %s`,
	AutomationSpendLineFmt:        `%s -= %s`,
	AutomationFillLineFmt:         `%s пополнить до %s`,
	AutomationConfirmAddLineFmt:   `%s (%s) += %s`,
	AutomationConfirmSpendLineFmt: `%s (%s) -= %s`,
	AutomationConfirmFillLineFmt:  `%s (%s) пополнить до %s (+= %s)`,
	AutomationResultLineFmt:       `%s %s -> %s`,
	AutomationSee:                 "Показать операции",
	AutomationRun:                 "Запустить",
	AskRunAutomationConfirmFmt:    `Запустить «%s»?`,
	AutomationRanFmt:              `💸 Автоматизация «%s» выполнена.`,
	AutomationRunCancelled:        "Хорошо, я ничего не запускал.",
	AutomationOutOfDate:           "Эта автоматизация устарела. Сбросьте её или удалите.",
	InactivityWarning: "Вы давно не пользовались Finbot. Если активности не будет, " +
		"ваши данные будут удалены. Отправьте любую команду, чтобы сохранить их.",
}
