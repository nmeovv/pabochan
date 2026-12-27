package view

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type langKey struct{}

// WithLang attaches the visitor language ("ru" or "en") to ctx.
func WithLang(ctx context.Context, lang string) context.Context {
	if lang != "ru" {
		lang = "en"
	}
	return context.WithValue(ctx, langKey{}, lang)
}

// LangOf returns "ru" or "en" (default).
func LangOf(ctx context.Context) string {
	if lang, ok := ctx.Value(langKey{}).(string); ok && lang == "ru" {
		return "ru"
	}
	return "en"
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

var digits = regexp.MustCompile(`\d+`)

// Translate turns a Russian text made in Go code into English when lang is "en".
func Translate(lang, msg string) string {
	if lang != "en" {
		return msg
	}
	if en, ok := enStrings[msg]; ok {
		return en
	}
	if until, reason, ok := strings.Cut(msg, " UTC. Причина: "); ok {
		return strings.Replace(until, "Вы забанены до ", "You are banned until ", 1) + " UTC. Reason: " + reason
	}
	if en, ok := enStrings[digits.ReplaceAllString(msg, "%d")]; ok {
		if numbers := digits.FindAllString(msg, -1); len(numbers) == 1 {
			return strings.Replace(en, "%d", numbers[0], 1)
		}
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
	"Повернуть": "Rotate",
	"YouTube сейчас не отвечает. Попробуйте позже.":             "YouTube is not responding. Try again later.",
	"Автор запретил показ этого видео на других сайтах.":        "The author does not allow this video on other sites.",
	"Видео не найдено или закрыто автором.":                     "This video was not found or is private.",
	"Видео с ограничением по возрасту не открывается в плеере.": "Age-restricted videos do not open in the player.",
	"Прямые эфиры и премьеры пока не поддерживаются.":           "Live streams and premieres are not supported yet.",
	"Плейлист не найден или закрыт автором.":                    "This playlist was not found or is private.",
	"В плейлисте нет видео, которые можно показать в плеере.":   "None of the videos in this playlist can play here.",
	"Загружать плейлисты может только ведущий комнаты.":         "Only the room host can load playlists.",
	"Загрузка плейлистов выключена.":                            "Playlist import is disabled.",
	"В очереди уже максимум видео из плейлиста.":                "The queue already has the maximum number of playlist videos.",
	"Ни одно видео из плейлиста не подошло для очереди.":        "No videos from the playlist could be added to the queue.",
	"Вставьте ссылку на плейлист YouTube.":                      "Paste a link to a YouTube playlist.",
	"Загрузить весь плейлист YouTube":                           "Load a whole YouTube playlist",
	"Дальше":         "Up next",
	"Очистить мои":   "Clear mine",
	"Перемешать мои": "Shuffle mine",
	"Перемешать мои видео в очереди":        "Shuffle my queued videos",
	"Зрителей сейчас":                       "Viewers now",
	"Очистить мои видео из очереди":         "Clear my queued videos",
	"Показать ещё":                          "Show more",
	"Загрузить":                             "Load",
	"Введите хотя бы 2 символа для поиска.": "Enter at least 2 characters to search.",
	"В очереди уже три ваших видео. Подождите, пока одно из них начнётся.":                      "You already have three videos in the queue. Wait until one of them starts.",
	"В этой комнате видео ставит только ведущий.":                                               "Only the host adds videos in this room.",
	"Видео длиннее, чем разрешено в этой комнате.":                                              "This video is longer than the room allows.",
	"Голосовать могут только те, у кого открыта комната.":                                       "Only people who have the room open can vote.",
	"За своё видео голосовать нельзя.":                                                          "You cannot vote for your own video.",
	"Это видео уже в очереди или недавно играло. Ведущий комнаты ограничил повторы.":            "This video is already in the queue or played recently. The host limits repeats in this room.",
	"Это видео уже не играет.":                                                                  "This video is no longer playing.",
	"Не удалось отправить пост.":                                                                "Could not send the post.",
	"Выберите длину видео из списка.":                                                           "Pick a video length from the list.",
	"Вставьте ссылку на видео YouTube.":                                                         "Paste a link to a YouTube video.",
	"Комнатам нужен ключ YouTube Data API. Укажите его в YOUTUBE_API_KEY и перезапустите сайт.": "Rooms need a YouTube Data API key. Set YOUTUBE_API_KEY and restart the site.",
	"Общий просмотр YouTube с чатом":                                                            "Watch YouTube together and chat",
	"Общая комната: видео добавляют все по очереди, каждое до 15 минут.":                        "In the shared room everyone takes turns adding videos, up to 15 minutes each.",
	"Все комнаты": "All rooms",
	"Сейчас ни в одной комнате не идёт видео.": "No room is playing a video now.",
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
	"Все по очереди":                          "Everyone takes turns",
	"Закрыть":                                 "Close",
	"Повтор видео":                            "Repeats",
	"Разрешён":                                "Allowed",
	"Не раньше чем через":                     "Only after",
	"Выберите повтор видео из списка.":        "Choose how often a video may repeat from the list.",
	"Поставить первым":                        "Move to the top",
	"Поставить последним":                     "Move to the bottom",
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
	"Название":               "Room name",
	"Найти комнату":          "Find a room",
	"Найти комнату…":         "Find a room…",
	"Нравится":               "Like",
	"Ничего не играет":       "Nothing is playing",
	"Очередь пуста. Добавьте видео, и оно сразу начнётся.": "The queue is empty. Add a video and it starts right away.",
	"Пауза":        "Pause",
	"пауза":        "paused",
	"Первое видео": "First video",
	"Первое видео или плейлист":    "First video or playlist",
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
	"Потяните, чтобы изменить ширину чата. Двойной щелчок вернёт обычную.": "Drag to resize the chat. Double-click to reset.",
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
	"Тред в архиве. Он удалится через неделю после закрытия.": "This thread is archived. It will be deleted a week after it was closed.",
	"Ответить в этот тред нельзя.":                            "You cannot reply in this thread.",

	// Post & form
	"Аноним":          "Anonymous",
	"выпало":          "hit",
	"мимо":            "miss",
	"ОП":              "OP",
	"Сайт":            "Web",
	"Реакции":         "Reactions",
	"Выбрать реакцию": "Add reaction",
	"Повторный выбор снимает реакцию":       "Click again to remove",
	"Нажмите ещё раз, чтобы снять реакцию.": "Click again to remove.",
	"Аудио":                "Audio",
	"Спойлер":              "Spoiler",
	"Архив":                "Archive",
	"Сохранить":            "Save",
	"Настройки":            "Settings",
	"Комнат:":              "Rooms:",
	"Настройки комнаты":    "Room settings",
	"Архивировать комнату": "Archive room",
	"В архив":              "Archive",
	"Комната останется в списке, и её можно будет читать. Писать и добавлять видео будет нельзя. Вернуть комнату из архива нельзя.": "The room stays in the list, and people can read it. Nobody can write or add videos. You cannot reopen it.",
	"Комната в архиве. Её можно читать, но нельзя писать и добавлять видео.":                                                        "This room is archived. You can read it, but not write or add videos.",
	"Видео комнаты":                  "Room videos",
	"Напишите название комнаты.":     "Enter a room name.",
	"Название длиннее 100 символов.": "The name is longer than 100 characters.",
	"Видео":             "Video",
	"Есть звук":         "Has sound",
	"Формат":            "Format",
	"Открыть":           "Open",
	"Действия с постом": "Post actions",
	"Имя, с трипкодом: имя#пароль": "Name, with tripcode: name#password",
	"генератор":             "generator",
	"Генератор трипкодов":   "Tripcode generator",
	"Классический трипкод ": "Classic tripcode ",
	" даёт ": " gives ",
	" (совместим с 4chan и 2ch, учитывает только первые 8 байт — для кириллицы это 4 буквы). Секьюрный ": " (compatible with 4chan and 2ch, uses only the first 8 bytes — 4 Cyrillic letters). Secure ",
	" (только на этом сайте, подходит для защиты от подбора).":                                           " (works only on this site, safe against offline cracking).",
	"Подбор трипкодов работает локально в браузере на вашем процессоре и требует JavaScript.":            "Tripcode search runs locally in your browser on your CPU and requires JavaScript.",
	"Комбинации (по одной на строку, латиница/цифры/./)":                                                 "Patterns (one per line, Latin letters, digits, . or /)",
	"Позиция":           "Position",
	"В начале":          "At the start",
	"В любом месте":     "Anywhere",
	"В конце":           "At the end",
	"Потоки":            "Threads",
	"Учитывать регистр": "Case sensitive",
	"Запустить":         "Start",
	"3–4 символа находятся за секунды, 5 — за минуты.": "3–4 characters take seconds, 5 take minutes.",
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
	"Не поднимать тред (sage)": "Don't bump the thread (sage)",
	"Показать должность":       "Show capcode",
	"Капча":                    "Captcha",
	"Цифры с картинки":         "Digits from image",
	"Прослушать":               "Listen",
	"Другая картинка":          "New picture",
	"Цифры":                    "Digits",
	"Пост не отправлен":        "Post not sent",
	"Файлы нужно выбрать заново.": "Choose your files again.",
	"Вернуться в тред":            "Back to thread",
	"Пожаловаться":                "Report",
	"Причина":                     "Reason",
	"Отправить жалобу":            "Send report",
	"Удалить свой пост":           "Delete my post",
	"Можно в течение часа из того же браузера.": "Works for 1 hour from the same browser.",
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
	"Показаны не все релизы. Уточните фильтр.":             "Not all releases are shown. Narrow the filter.",
	"Данные и обложки:":                                    "Data and covers:",
	"обновлено":                                            "updated",
	"Релизы k-pop по датам: альбомы, синглы и пре-релизы.": "K-pop releases by date: albums, singles and pre-releases.",

	// Errors
	"Капча введена неверно.":                      "Incorrect captcha.",
	"Напишите тему треда.":                        "Enter a subject.",
	"Тема длиннее 100 символов.":                  "Subject is longer than 100 characters.",
	"Напишите текст или приложите файл.":          "Write a comment or attach a file.",
	"Текст длиннее 5000 символов.":                "Comment is longer than 5000 characters.",
	"В тексте больше 300 строк.":                  "Comment has more than 300 lines.",
	"Нет такой иконки.":                           "Unknown icon.",
	"Постинг временно закрыт.":                    "Posting is temporarily closed.",
	"Загрузка файлов выключена.":                  "File uploads are disabled.",
	"Слишком много файлов.":                       "Too many files.",
	"Тред в архиве, ответить нельзя.":             "This thread is archived. You cannot reply.",
	"Тред закрыт.":                                "This thread is locked.",
	"Слишком много запросов. Подождите минуту.":   "Too many requests. Wait a minute.",
	"Форма не читается. Обновите страницу.":       "Could not read the form. Reload the page.",
	"На этой доске пишут только модераторы.":      "Only moderators can post on this board.",
	"Сервер перегружен. Попробуйте через минуту.": "The server is busy. Try again in a minute.",
	"Обработка файлов занята. Попробуйте позже.":  "File processing is busy. Try again later.",
	"Жалоба отправлена":                           "Report sent",
	"Жалобы отклонены":                            "Reports dismissed",
	"Модераторы её посмотрят.":                    "Moderators will review it.",

	"Имя длиннее %d символов.":                                                        "The name is longer than %d characters.",
	"Файл больше %d МБ.":                                                              "The file is larger than %d MB.",
	"Стикер больше 2 МБ.":                                                             "The sticker is larger than 2 MB.",
	"Файлов в посте может быть не больше %d.":                                         "You can attach up to %d files per post.",
	"Слишком часто. Подождите %d с.":                                                  "Too fast. Wait %d s.",
	"Анимированный WebP не поддерживается, загрузите GIF или WebM.":                   "Animated WebP is not supported. Upload a GIF or WebM.",
	"Файл повреждён или не читается.":                                                 "The file is damaged or cannot be read.",
	"Видео и аудио выключены, можно приложить только картинки.":                       "Video and audio are disabled. You can attach only pictures.",
	"Слишком большое разрешение.":                                                     "The resolution is too high.",
	"Можно приложить JPEG, PNG, GIF, WebP, MP4, WebM, MKV, AVI, WMV, FLV, MP3 и OGG.": "You can attach JPEG, PNG, GIF, WebP, MP4, WebM, MKV, AVI, WMV, FLV, MP3 and OGG.",
	"Стикеры выключены.":                                                              "Stickers are disabled.",
	"Такого стикера нет.":                                                             "This sticker does not exist.",
	"Этот файл запрещён.":                                                             "This file is banned.",
	"Удалить свой пост можно в течение часа.":                                         "You can delete your post only within an hour.",
	"Это не ваш пост или cookie уже другой.":                                          "This is not your post, or your cookie has changed.",
	"В треде уже есть ответы, удалить его может только модератор.":                    "The thread already has replies. Only a moderator can delete it.",
	"Слишком много жалоб. Попробуйте через час.":                                      "Too many reports. Try again in an hour.",
	"Причина: от 1 до 200 символов.":                                                  "The reason must have 1 to 200 characters.",
	"Нет такой реакции.":                                                              "This reaction does not exist.",
	"Запрос длиннее 120 символов.":                                                    "The search text is longer than 120 characters.",
	"Поиск занял слишком много времени. Уточните запрос.":                             "The search took too long. Use a more specific text.",
	"Файлы слишком большие.":                                                          "The files are too large.",
	"Такой страницы нет. Возможно, тред удалён.":                                      "This page does not exist. The thread may have been deleted.",
	"Недостаточно прав.":                                                              "You do not have access.",
	"Введите капчу.":                                                                  "Solve the captcha.",
	"Запрос прерван.":                                                                 "The request was cancelled.",
	"Ошибка сервера. Попробуйте ещё раз.":                                             "Server error. Try again.",
	"Не получилось":                                                                   "Something went wrong",
	"Не найдено":                                                                      "Not found",
	"Пост №%d":                                                                        "Post #%d",
	"Жалоба":                                                                          "Report",

	// Polls & URL video uploads
	"Опрос": "Poll",
	"#poll Вопрос | Вариант 1 | Вариант 2": "#poll Question | Option 1 | Option 2",
	"Видео по ссылке (TikTok, Shorts, X)":  "Video from a link (TikTok, Shorts, X)",
	"Поворот": "Rotation",
	"В посте может быть только один опрос.":                       "A post can have only one poll.",
	"Укажите вопрос опроса.":                                      "Enter a poll question.",
	"Вопрос опроса длиннее 200 символов.":                         "The poll question is longer than 200 characters.",
	"В опросе должно быть от 2 до 10 вариантов.":                  "A poll must have between 2 and 10 options.",
	"Вариант опроса не может быть пустым.":                        "A poll option cannot be empty.",
	"Вариант опроса длиннее 100 символов.":                        "A poll option is longer than 100 characters.",
	"Выберите вариант ответа.":                                    "Choose a poll option.",
	"Вариант опроса не найден.":                                   "This poll option does not exist.",
	"Загрузка видео по ссылке выключена.":                         "Video uploads by link are disabled.",
	"Поддерживаются только ссылки на TikTok, YouTube Shorts и X.": "Only TikTok, YouTube Shorts and X links are supported.",
	"Сервер не скачивает файлы с этого адреса.":                   "The server does not download files from this address.",
	"На сервере не настроено скачивание по ссылке.":               "The server is not set up to download from links.",
	"Не удалось скачать видео по ссылке.":                         "Could not download the video from the link.",
	"Видео по ссылке скачивалось слишком долго.":                  "The video took too long to download.",
	"Поворот видео: 0, 90, 180 или 270 градусов.":                 "Video rotation must be 0, 90, 180 or 270 degrees.",
}
