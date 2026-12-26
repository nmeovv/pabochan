package view

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

type langKey struct{}

// WithLang attaches the visitor language ("ru" or "en") to ctx.
func WithLang(ctx context.Context, lang string) context.Context {
	if lang != "en" {
		lang = "ru"
	}
	return context.WithValue(ctx, langKey{}, lang)
}

// LangOf returns "en" or "ru" (default).
func LangOf(ctx context.Context) string {
	if lang, ok := ctx.Value(langKey{}).(string); ok && lang == "en" {
		return "en"
	}
	return "ru"
}

// tr returns the English translation when ctx language is "en", otherwise ru.
func tr(ctx context.Context, ru string) string {
	if LangOf(ctx) != "en" {
		return ru
	}
	if en, ok := enStrings[ru]; ok {
		return en
	}
	return ru
}

// TranslateError maps known Russian board.Invalid messages to English when lang is "en".
func TranslateError(lang, msg string) string {
	if lang != "en" {
		return msg
	}
	if en, ok := enStrings[msg]; ok {
		return en
	}
	return msg
}

func plural(ctx context.Context, n int, one, few, many string) string {
	if LangOf(ctx) == "en" {
		enOne, enMany := enPlurals[one][0], enPlurals[one][1]
		if n == 1 {
			return strconv.Itoa(n) + " " + enOne
		}
		return strconv.Itoa(n) + " " + enMany
	}
	form := many
	switch {
	case n%100 >= 11 && n%100 <= 14:
	case n%10 == 1:
		form = one
	case n%10 >= 2 && n%10 <= 4:
		form = few
	}
	return strconv.Itoa(n) + " " + form
}

func fileSizeLang(ctx context.Context, n int64) string {
	if LangOf(ctx) == "en" {
		if n >= 1<<20 {
			return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
		}
		return fmt.Sprintf("%d KB", max(1, n>>10))
	}
	if n >= 1<<20 {
		return strings.Replace(fmt.Sprintf("%.1f МБ", float64(n)/(1<<20)), ".", ",", 1)
	}
	return fmt.Sprintf("%d КБ", max(1, n>>10))
}

var enPlurals = map[string][2]string{
	"минута": {"minute", "minutes"},
	"час":    {"hour", "hours"},
	"ответ":  {"reply", "replies"},
	"жалоба": {"report", "reports"},
	"голос":  {"vote", "votes"},
}

var enStrings = map[string]string{
	"YouTube сейчас не отвечает. Попробуйте позже.":             "YouTube is not responding. Try again later.",
	"Автор запретил показ этого видео на других сайтах.":        "The author does not allow this video on other sites.",
	"Видео не найдено или закрыто автором.":                     "This video was not found or is private.",
	"Видео с ограничением по возрасту не открывается в плеере.": "Age-restricted videos do not open in the player.",
	"Прямые эфиры и премьеры пока не поддерживаются.":           "Live streams and premieres are not supported yet.",
	"Плейлист не найден или закрыт автором.":                    "Playlist was not found or is private.",
	"В плейлисте нет видео, которые можно показать в плеере.":   "No videos in this playlist can be played in the player.",
	"Загружать плейлисты может только ведущий комнаты.":         "Only the room host can load playlists.",
	"Загрузка плейлистов выключена.":                            "Playlist import is disabled.",
	"В очереди уже максимум видео из плейлиста.":                "The queue already has the maximum number of playlist videos.",
	"Ни одно видео из плейлиста не подошло для очереди.":        "No videos from the playlist could be added to the queue.",
	"Нужна ссылка на плейлист YouTube.":                         "A link to a YouTube playlist is needed.",
	"Загрузить весь плейлист YouTube":                           "Load entire YouTube playlist",
	"Дальше":       "Up next",
	"Очистить мои": "Clear mine",
	"Очистить мои видео из очереди":         "Clear my queued videos",
	"Ещё в очереди:":                        "More in queue:",
	"Загрузить":                             "Load",
	"Введите хотя бы 2 символа для поиска.": "Enter at least 2 characters to search.",
	"В очереди уже три ваших видео. Дождитесь, пока одно сыграет.":                              "You already have three videos in the queue. Wait until one of them plays.",
	"В этой комнате видео ставит только ведущий.":                                               "Only the host adds videos in this room.",
	"Видео длиннее, чем разрешено в этой комнате.":                                              "This video is longer than the room allows.",
	"Голосовать могут только те, у кого открыта комната.":                                       "Only people who have the room open can vote.",
	"За своё видео голосовать нельзя.":                                                          "You cannot vote for your own video.",
	"У вас уже есть комната. Новую можно открыть, когда старая закроется.":                      "You already have a room. You can open a new one when the old one closes.",
	"Это видео уже в очереди или играло меньше часа назад.":                                     "This video is already in the queue or played less than an hour ago.",
	"Это видео уже не играет.":                                                                  "This video is no longer playing.",
	"Не удалось отправить пост.":                                                                "Could not send the post.",
	"Выберите длину видео из списка.":                                                           "Pick a video length from the list.",
	"Нужна ссылка на видео YouTube.":                                                            "A link to a YouTube video is needed.",
	"Комнатам нужен ключ YouTube Data API. Укажите его в YOUTUBE_API_KEY и перезапустите сайт.": "Rooms need a YouTube Data API key. Set YOUTUBE_API_KEY and restart the site.",
	"Смотрим и слушаем YouTube вместе, без регистрации":                                         "Watch and listen to YouTube together, no sign-up",
	"Общая комната: видео добавляют все по очереди, каждое до 15 минут.":                        "Shared room: everybody adds videos in turn, up to 15 minutes each.",
	"Все комнаты":                 "All rooms",
	"Сейчас нигде не идёт видео.": "No room is playing a video now.",
	"Общая":                   "Shared room",
	"Сообщение":               "Message",
	"Имя, оформление":         "Name, formatting",
	"Комнаты":                 "Rooms",
	"Комнаты, сейчас смотрят": "Rooms, people are watching now",
	"Сейчас смотрят":          "Watching now",
	"Вернуться в комнату":     "Back to the room",
	"Видео здесь ставит только ведущий.":      "Only the host adds videos here.",
	"Видео не добавлено":                      "Video not added",
	"Вперёд на 15 секунд":                     "Forward 15 seconds",
	"Назад на 15 секунд":                      "Back 15 seconds",
	"Все по очереди":                          "Everybody in turn",
	"Закрыть":                                 "Close",
	"Переместить выше":                        "Move up",
	"Переместить ниже":                        "Move down",
	"Видео нельзя переместить в эту сторону.": "The video cannot move in that direction.",
	"Вся": "All",
	"Моя": "Mine",
	"В очереди нет ваших видео.": "You have no videos in the queue.",
	"Очередь":                "Queue",
	"В очереди пока пусто.":  "The queue is empty.",
	"Длина видео, не больше": "Longest video",
	"Для всех":               "For everyone",
	"Добавить":               "Add",
	"Вы":                     "You",
	"Зрителей":               "Viewers",
	"Комнат пока нет.":       "No rooms yet.",
	"Комната не создана":     "Room not created",
	"Кто ставит видео":       "Who adds videos",
	"Название":               "Name of the room",
	"Найти комнату":          "Find a room",
	"Найти комнату…":         "Find a room…",
	"Нравится":               "Like",
	"Ничего не играет":       "Nothing is playing",
	"Очередь пуста. Добавьте видео, и оно сразу заиграет.": "The queue is empty. Add a video and it starts right away.",
	"Пауза":        "Pause",
	"пауза":        "paused",
	"Первое видео": "First video",
	"Писать в эту комнату нельзя.": "You cannot write in this room.",
	"Плеер":             "Player",
	"Указать имя":       "Add a name",
	"поставил":          "added by",
	"Продолжить":        "Resume",
	"Пропустить":        "Skip",
	"Смотреть вместе":   "Watch together",
	"Создать комнату":   "Create a room",
	"Ссылка на YouTube": "YouTube link",
	"Тихие комнаты":     "Quiet rooms",
	"Только ведущий":    "Only the host",
	"Убрать из очереди": "Remove from the queue",
	"Ширина чата":       "Chat width",
	"Перетащите для изменения ширины чата. Двойной щелчок сбрасывает ширину.": "Drag to resize chat. Double-click to reset.",
	"Чат комнаты": "Room chat",

	// Navigation & layout
	"К содержанию":  "Skip to content",
	"Доски":         "Boards",
	"Все доски":     "All boards",
	"Поиск":         "Search",
	"Язык":          "Language",
	"Рабочий режим": "Work mode",
	"Галерея":       "Gallery",
	"Сменить тему":  "Toggle theme",
	"Анонимная имиджборда про кейпоп и всё остальное": "Anonymous imageboard about K-pop and everything else",
	"Досок пока нет. Админ создаёт их в ":             "No boards yet. An admin creates them in the ",
	"панели":           "panel",
	"Сейчас пишут":     "Active threads",
	"Лента всех досок": "All boards feed",
	"Общий каталог":    "Global catalog",
	"На главную":       "Home",

	// Board & catalog
	"Создать тред":     "New thread",
	"Вид доски":        "Board view",
	"Каталог":          "Catalog",
	"Вниз":             "Bottom",
	"Вверх":            "Top",
	"Страницы":         "Pages",
	"Тредов пока нет.": "No threads yet.",
	"чат в Telegram":   "Telegram chat",
	"закреп":           "sticky",
	"архив":            "archived",
	"закрыт":           "locked",
	"Открыть тред":     "Open thread",
	"Пропущено":        "Omitted",
	"Назад к ленте":    "Back to board",
	"Фильтр тредов…":   "Filter threads…",
	"Фильтр тредов":    "Filter threads",
	"Ответов":          "Replies",
	"Файлов":           "Files",
	"О":                "R",
	"Ф":                "F",
	"Назад":            "Back",
	"Навигация":        "Navigation",
	"Страницы треда":   "Thread pages",
	"Последние":        "Latest",
	"По треду":         "Thread controls",
	"Ответить":         "Reply",
	"Тред в архиве. Он удалится через неделю после закрытия.": "Thread is archived and will be removed a week after closing.",
	"Ответить в этот тред нельзя.":                            "Replies are closed in this thread.",

	// Post & form
	"Аноним":          "Anonymous",
	"выпало":          "hit",
	"мимо":            "miss",
	"ОП":              "OP",
	"Сайт":            "Web",
	"Реакции":         "Reactions",
	"Выбрать реакцию": "Add reaction",
	"Повторный выбор снимает реакцию":     "Click again to remove",
	"Нажми ещё раз, чтобы снять реакцию.": "Click again to remove.",
	"Аудио":                "Audio",
	"Спойлер":              "Spoiler",
	"Архив":                "Archive",
	"Сохранить":            "Save",
	"Настройки":            "Settings",
	"Комнат:":              "Rooms:",
	"Настройки комнаты":    "Room settings",
	"Архивировать комнату": "Archive room",
	"В архив":              "Archive",
	"Комната останется в списке, и её можно будет читать. Писать и добавлять видео будет нельзя, вернуть её из архива тоже.": "The room stays in the list and can be read. Nobody can write or add videos, and it cannot be reopened.",
	"Комната в архиве. Её можно читать, но нельзя писать и добавлять видео.":                                                 "This room is archived. You can read it, but not write or add videos.",
	"Видео комнаты":                  "Room videos",
	"Напишите название комнаты.":     "Enter a room name.",
	"Название длиннее 100 символов.": "The name is longer than 100 characters.",
	"Видео":             "Video",
	"Есть звук":         "Has sound",
	"Формат":            "Format",
	"Открыть":           "Open",
	"Действия с постом": "Post actions",
	"Имя, с трипкодом: имя#пароль": "Name, with tripcode: name#password",
	"Иконка":                   "Icon",
	"Без иконки":               "No icon",
	"Тема":                     "Subject",
	"Текст":                    "Comment",
	"Разметка":                 "Markup",
	">цитата":                  ">quote",
	"**жирный**":               "**bold**",
	"*курсив*":                 "*italic*",
	"~~зачёркнутый~~":          "~~strike~~",
	"||спойлер||":              "||spoiler||",
	"`код`":                    "`code`",
	"Скрыть под спойлер":       "Hide under spoiler",
	"Не поднимать тред (sage)": "Don't bump thread (sage)",
	"Показать должность":       "Show capcode",
	"Капча":                    "Captcha",
	"Цифры с картинки":         "Digits from image",
	"Прослушать":               "Listen",
	"Другая картинка":          "New picture",
	"Цифры":                    "Digits",
	"Пост не отправлен":        "Post not sent",
	"Файлы нужно выбрать заново.": "Please choose your files again.",
	"Вернуться в тред":            "Back to thread",
	"Пожаловаться":                "Report",
	"Причина":                     "Reason",
	"Отправить жалобу":            "Send report",
	"Удалить свой пост":           "Delete own post",
	"Работает в течение часа, из того же браузера.": "Works for 1 hour from the same browser.",
	"Удалить": "Delete",

	// Search
	"Текст или тема":             "Text or subject",
	"Текст поста или тема треда": "Post text or thread subject",
	"Где искать":                 "Scope",
	"В этом треде":               "In this thread",
	"Все публичные доски":        "All public boards",
	"Найти":                      "Search",
	"Ничего не найдено.":         "Nothing found.",
	"Более ранние результаты ↓":  "Older results ↓",

	"Релизы":                  "Releases",
	"Ближайшие релизы":        "Upcoming releases",
	"Все релизы":              "All releases",
	"Артист":                  "Artist",
	"Артист, альбом или трек": "Artist, album or track",
	"Месяц":                   "Month",
	"Год":                     "Year",
	"Все артисты":             "All artists",
	"Все месяцы":              "All months",
	"Все годы":                "All years",
	"Показать":                "Show",
	"Текущий месяц":           "Current month",
	"Фильтр":                  "Filter",
	"Ранее в этом месяце":     "Earlier this month",
	"по Корее":                "KST",
	"сегодня":                 "today",
	"время не объявлено":      "time not announced",
	"Трек:":                   "Track:",
	"Источник":                "Source",
	"Релизов не нашлось.":     "No releases found.",
	"Релизы ещё загружаются.": "Releases are still loading.",
	"За всё время":            "All time",
	"Показаны не все: уточните фильтр.": "The list is cut short. Narrow the filter.",
	"Данные и обложки:":                 "Data and covers:",
	"обновлено":                         "updated",
	"Релизы k-pop по датам: альбомы, синглы и пре-релизы.": "K-pop releases by date: albums, singles and pre-releases.",

	// Errors
	"Капча введена неверно.":                      "Incorrect captcha.",
	"Напишите тему треда.":                        "Please enter a subject.",
	"Тема длиннее 100 символов.":                  "Subject is longer than 100 characters.",
	"Напишите текст или приложите файл.":          "Write a comment or attach a file.",
	"Текст длиннее 5000 символов.":                "Comment is longer than 5000 characters.",
	"В тексте больше 300 строк.":                  "Comment has more than 300 lines.",
	"Нет такой иконки.":                           "Unknown icon.",
	"Постинг временно закрыт.":                    "Posting is temporarily closed.",
	"Загрузка файлов выключена.":                  "File uploads are disabled.",
	"Слишком много файлов.":                       "Too many files.",
	"Тред в архиве, ответить нельзя.":             "Thread is archived.",
	"Тред закрыт.":                                "Thread is locked.",
	"Слишком много запросов. Подождите минуту.":   "Too many requests. Please wait a minute.",
	"Форма не читается. Обновите страницу.":       "Could not read form. Reload the page.",
	"На этой доске пишут только модераторы.":      "Only moderators can post on this board.",
	"Сервер перегружен. Попробуйте через минуту.": "The server is busy. Try again in a minute.",
	"Обработка файлов занята. Попробуйте позже.":  "File processing is busy. Try again later.",
	"Жалоба отправлена":                           "Report sent",
	"Жалобы отклонены":                            "Reports dismissed",
	"Модераторы её посмотрят.":                    "Moderators will review it.",

	// Polls & URL video uploads
	"Опрос": "Poll",
	"#poll Вопрос | Вариант 1 | Вариант 2": "#poll Question | Option 1 | Option 2",
	"Видео по ссылке (TikTok, Shorts, X)":  "Video from URL (TikTok, Shorts, X)",
	"Поворот": "Rotation",
	"В посте может быть только один опрос.":                       "A post can have only one poll.",
	"Укажите вопрос опроса.":                                      "Enter a poll question.",
	"Вопрос опроса длиннее 200 символов.":                         "Poll question is longer than 200 characters.",
	"В опросе должно быть от 2 до 10 вариантов.":                  "A poll must have between 2 and 10 options.",
	"Вариант опроса не может быть пустым.":                        "Poll option cannot be empty.",
	"Вариант опроса длиннее 100 символов.":                        "Poll option is longer than 100 characters.",
	"Выберите вариант ответа.":                                    "Choose a poll option.",
	"Вариант опроса не найден.":                                   "Poll option not found.",
	"Загрузка видео по ссылке выключена.":                         "Video URL uploads are disabled.",
	"Поддерживаются только ссылки на TikTok, YouTube Shorts и X.": "Only TikTok, YouTube Shorts and X links are supported.",
	"Недопустимый адрес ссылки.":                                  "Link address is not allowed.",
	"Загрузка по ссылке недоступна на сервере.":                   "URL downloads are unavailable on the server.",
	"Не удалось скачать видео по ссылке.":                         "Could not download video from the link.",
	"Превышено время загрузки видео по ссылке.":                   "Video download timed out.",
	"Поворот видео: 0, 90, 180 или 270 градусов.":                 "Video rotation must be 0, 90, 180 or 270 degrees.",
}
