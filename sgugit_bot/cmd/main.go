// Sgugit bot
package main

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/kasariks/sgugit_bot/internal/db"
	"golang.org/x/net/html"
)

var lastFileModTimes = make(map[string]time.Time)

var minGradesMap = map[string]int{
	"Информатика":    45,
	"Математика":     40,
	"Русский язык":   40,
	"Физика":         40,
	"География":      40,
	"Обществознание": 45,
	"История":        38,
	"Химия":          39,
}

// UserState tracks the current state of each user
type UserState struct {
	WaitingForSubjects   bool
	WaitingForUniqueCode bool
	Subscribed           bool
}

// Table's row with enrollment's information for counting place in competition list
type CompetitionTableRow struct {
	UniqueIdTable           int
	UniqueCodeGis           int
	PriorityNumber          int
	ConsentToEnrollment     bool
	TheGreatestMainPriority bool
	TheGreatestPriority     bool
	TotalScoreAchievments   int
	TotalScore              int
	SpecialityAndRemark     string
	ExtraPoints             int
	Advantage               bool
	SourceFile              string // NEW — track from which file the row came
}

// Updated competition table with users having same UniqueCodeGis in different specialties
var competitionTable = []CompetitionTableRow{}

// Global map to track user states
var userStates = make(map[int64]UserState)

// Subject mapping
var subjectMap = map[rune]string{
	'1': "Информатика",
	'2': "Математика",
	'3': "Русский язык",
	'4': "Физика",
	'5': "География",
	'6': "Обществознание",
	'7': "История",
	'8': "Химия",
}

// Specialty mapping with multiple possible subject combinations
var specialtyMap = map[string][][]string{}

func main() {
	InitSpecialties()

	// Create new bot instance
	bot, err := tgbotapi.NewBotAPI("8430685652:AAGbjYYYEN4wnG0P2uoQXU_6uiiCrEMddZE")
	if err != nil {
		log.Fatal("Error with starting the bot: ", err)
	}

	bot.Debug = true
	log.Printf("Authorized on account %s", bot.Self.UserName)

	// Set up update configuration
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 15

	updates := bot.GetUpdatesChan(u)

	go func() {
		for {
			InitSpecialties()
			time.Sleep(time.Duration(u.Timeout) * time.Second)
		}
	}()

	go watchForChanges(bot)

	// Process incoming updates
	for update := range updates {
		if update.Message != nil {
			handleMessage(bot, update.Message)
		}
	}
}

func watchForChanges(bot *tgbotapi.BotAPI) {
	baseDir := "specialties_contests"

	for {
		filepath.Walk(baseDir, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return nil
			}

			if strings.HasSuffix(strings.ToLower(info.Name()), ".htm") {
				lastMod, exists := lastFileModTimes[path]

				if !exists {
					lastFileModTimes[path] = info.ModTime()
					return nil
				}

				if info.ModTime().After(lastMod) {
					log.Printf("Изменение файла: %s", path)
					lastFileModTimes[path] = info.ModTime()

					specialty := extractSpecialtyFromPath(path)
					notifySubscribers(bot, specialty)
				}
			}

			return nil
		})

		time.Sleep(10 * time.Second)
	}
}

func extractSpecialtyFromPath(path string) string {
	parts := strings.Split(path, string(os.PathSeparator))

	if len(parts) >= 2 {
		return parts[len(parts)-2]
	}

	return "Неизвестная специальность"
}

func notifySubscribers(bot *tgbotapi.BotAPI, specialty string) {
	for userID, state := range userStates {
		if !state.Subscribed {
			continue
		}

		msgText := fmt.Sprintf(
			"📢 Обновление конкурсного списка!\n\n"+
				"🎯 Специальность: %s\n"+
				"📚 Предметы ЕГЭ: Математика, Русский язык, Информатика\n"+
				"📊 Минимальные баллы: Математика — 40, Русский — 40, Информатика — 45\n"+
				"💰 Стоимость обучения: 120 000 руб/год\n\n"+
				"Проверьте своё положение в конкурсе!",
			specialty,
		)

		msg := tgbotapi.NewMessage(userID, msgText)
		_, err := bot.Send(msg)
		if err != nil {
			log.Printf("Ошибка отправки пользователю %d: %v", userID, err)
		}
	}
}

func InitSpecialties() {
	if err := db.Init(); err != nil {
		log.Fatal("Error with initing a database: ", err)
	}

	var err error
	specialtyMap, err = LoadSpecialtyMapFromDB()
	if err != nil {
		log.Fatal("Error loading specialties from DB: ", err)
	}

	CreateFolderStorage()
}

func normalizeSpecialtyMap(m map[string][][]string) map[string][][]string {
	cleaned := make(map[string][][]string)

	for key, combos := range m {
		newKey := clean(key)

		var newCombos [][]string
		for _, combo := range combos {
			var newCombo []string
			for _, subject := range combo {
				newCombo = append(newCombo, clean(subject))
			}
			newCombos = append(newCombos, newCombo)
		}

		cleaned[newKey] = newCombos
	}

	return cleaned
}

func clean(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "\u00A0")

	return s
}

// Expands subjects with slashes into all possible combinations
func ExpandSubjects(subjects []string) [][]string {
	// First: split by "/" for each element
	parts := [][]string{}
	for _, s := range subjects {
		split := strings.Split(s, "/")
		parts = append(parts, split)
	}

	// Now create the product
	var result [][]string
	var f func(idx int, current []string)

	f = func(idx int, current []string) {
		if idx == len(parts) {
			combo := make([]string, len(current))
			copy(combo, current)
			result = append(result, combo)
			return
		}
		for _, option := range parts[idx] {
			f(idx+1, append(current, option))
		}
	}

	f(0, []string{})
	return result
}

func LoadSpecialtyMapFromDB() (map[string][][]string, error) {
	specialtyMap := make(map[string][][]string)

	specialties, err := db.GetAllSpecialties(1, 9999)
	if err != nil {
		return nil, err
	}

	for _, sp := range specialties {
		expanded := ExpandSubjects(sp.Subjects.Subjects)
		specialtyMap[sp.Name] = expanded
	}
	specialtyMap = normalizeSpecialtyMap(specialtyMap)

	return specialtyMap, nil
}

func loadCompetitionData(baseDir string) []CompetitionTableRow {
	var table []CompetitionTableRow
	counter := 1

	filepath.WalkDir(baseDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			log.Printf("Error accessing %s: %v", path, err)
			return nil
		}

		if !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".htm") {
			log.Printf("Parsing file: %s", path)
			rows, err := parseCompetitionHTML(path)
			if err != nil {
				log.Printf("Failed to parse %s: %v", path, err)
				return nil
			}

			for i := range rows {
				rows[i].UniqueIdTable = counter
				counter++
			}

			table = append(table, rows...)
		}
		return nil
	})

	return table
}

func parseCompetitionHTML(filePath string) ([]CompetitionTableRow, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	doc, err := html.Parse(strings.NewReader(string(data)))
	if err != nil {
		return nil, err
	}

	var rows []CompetitionTableRow
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			for _, a := range n.Attr {
				if a.Key == "class" && strings.Contains(a.Val, "R7") {
					row := extractRowData(n, filePath)
					if row != nil {
						rows = append(rows, *row)
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(doc)

	return rows, nil
}

func extractRowData(tr *html.Node, filePath string) *CompetitionTableRow {
	var cols []string
	for td := tr.FirstChild; td != nil; td = td.NextSibling {
		if td.Type == html.ElementNode && td.Data == "td" {
			text := extractText(td)
			cols = append(cols, strings.TrimSpace(strings.ReplaceAll(text, "\u00a0", ""))) // remove &nbsp;
		}
	}

	// sanity check (need at least 10 columns)
	if len(cols) < 10 {
		return nil
	}

	uniqueCodeStr := strings.ReplaceAll(cols[2], " ", "")
	uniqueCode, _ := strconv.Atoi(uniqueCodeStr)

	priority, _ := strconv.Atoi(cols[3])
	consent := strings.Contains(strings.ToLower(cols[4]), "да")
	mainPriority := strings.Contains(strings.ToLower(cols[5]), "да")
	highPriority := strings.Contains(strings.ToLower(cols[6]), "да")

	totalAch, _ := strconv.Atoi(cols[7])
	total, _ := strconv.Atoi(cols[8])
	extra, _ := strconv.Atoi(cols[15])

	advantage := strings.Contains(strings.ToLower(cols[16]), "да")

	return &CompetitionTableRow{
		UniqueIdTable:           0,
		UniqueCodeGis:           uniqueCode,
		PriorityNumber:          priority,
		ConsentToEnrollment:     consent,
		TheGreatestMainPriority: mainPriority,
		TheGreatestPriority:     highPriority,
		TotalScoreAchievments:   totalAch,
		TotalScore:              total,
		SpecialityAndRemark:     cols[9],
		ExtraPoints:             extra,
		Advantage:               advantage,
		SourceFile:              filepath.Base(filePath),
	}
}

func extractText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var sb strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		sb.WriteString(extractText(c))
	}
	return sb.String()
}

func CreateFolderStorage() {
	baseFolder := "specialties_contests"

	// Create main directory if missing
	if _, err := os.Stat(baseFolder); os.IsNotExist(err) {
		if err := os.Mkdir(baseFolder, 0755); err != nil {
			log.Fatalf("Failed to create '%s' folder: %v", baseFolder, err)
		}
		log.Printf("Created base folder: %s", baseFolder)
	}

	// 1. Collect valid folder names from specialtyMap
	validFolders := make(map[string]bool)
	for specialty := range specialtyMap {
		folderName := specialty
		validFolders[folderName] = true
	}

	// 2. Remove old folders not in DB
	entries, err := os.ReadDir(baseFolder)
	if err != nil {
		log.Printf("Error reading %s: %v", baseFolder, err)
		return
	}

	for _, entry := range entries {
		if entry.IsDir() {
			name := entry.Name()

			if !validFolders[name] {
				// Delete entire directory
				full := filepath.Join(baseFolder, name)
				os.RemoveAll(full)
				log.Printf("❌ Removed outdated folder: %s", full)
			}
		}
	}

	// 3. Create missing folders
	for folderName := range validFolders {
		folderPath := filepath.Join(baseFolder, folderName)

		if _, err := os.Stat(folderPath); os.IsNotExist(err) {
			if err := os.Mkdir(folderPath, 0755); err != nil {
				log.Printf("Failed to create subfolder '%s': %v", folderPath, err)
				continue
			}
			log.Printf("Created subfolder: %s", folderPath)
		}
	}
}

func handleSubscribe(bot *tgbotapi.BotAPI, chatID int64) {
	state := userStates[chatID]
	state.Subscribed = true
	userStates[chatID] = state

	msg := tgbotapi.NewMessage(chatID, "✅ Вы подписались на обновления конкурсных списков.\nТеперь бот будет уведомлять вас об изменениях.")
	bot.Send(msg)
}

// handleMessage processes incoming text messages
func handleMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	userID := message.Chat.ID

	// Check if user is in subject selection state
	if state, exists := userStates[userID]; exists {
		if state.WaitingForSubjects {
			InitSpecialties()

			handleSubjectSelection(bot, message)
			return
		}
		if state.WaitingForUniqueCode {
			// Load competition data from all subfolders
			competitionTable = loadCompetitionData("specialties_contests")
			log.Printf("Loaded %d competition entries.\n", len(competitionTable))

			handleUniqueCodeInput(bot, message)
			return
		}
	}

	if message.IsCommand() {
		handleCommand(bot, message)
		return
	}

	// Handle regular text messages with the menu
	switch message.Text {
	case "Посмотреть специальности для поступления":
		sendOptionAResponse(bot, message.Chat.ID)
	case "Посмотреть место в рейтинге":
		sendOptionBResponse(bot, message.Chat.ID)
	case "Подписаться на изменения":
		handleSubscribe(bot, message.Chat.ID)
	case "Назад к меню":
		// Reset user state when going back to menu
		delete(userStates, userID)
		sendMainMenu(bot, message.Chat.ID, "Главное меню:")
	default:
		// Send menu for any other message
		sendMainMenu(bot, message.Chat.ID, "Здравствуйте, я бот университета СГУГиТ. Выберите опцию:")
	}
}

// handleCommand processes bot commands
func handleCommand(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	// Reset user state for commands
	delete(userStates, message.Chat.ID)

	switch message.Command() {
	case "start":
		sendMainMenu(bot, message.Chat.ID, "Здравствуйте, я бот университета СГУГиТ. Выберите опцию:")
	case "menu":
		sendMainMenu(bot, message.Chat.ID, "Главное меню:")
	default:
		sendMainMenu(bot, message.Chat.ID, "Неизвестная команда. Главное меню:")
	}
}

// sendMainMenu sends the main menu with two options using ReplyKeyboard
func sendMainMenu(bot *tgbotapi.BotAPI, chatID int64, text string) {
	// Create reply keyboard with two options
	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Посмотреть специальности для поступления"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Посмотреть место в рейтинге"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Подписаться на изменения"),
		),
	)

	// Configure keyboard properties
	keyboard.OneTimeKeyboard = false // Keyboard stays visible
	keyboard.ResizeKeyboard = true   // Keyboard resizes to fit screen

	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = keyboard

	if _, err := bot.Send(msg); err != nil {
		log.Printf("Error sending message: %v", err)
	}
}

// sendOptionAResponse sends response for Option A with subject list and waits for letter sequence
func sendOptionAResponse(bot *tgbotapi.BotAPI, chatID int64) {
	// Set user state to waiting for subjects
	userStates[chatID] = UserState{WaitingForSubjects: true}

	// Define the subject list
	subjectList := "Выберите предметы, по которым получены результаты ЕГЭ. Введите последовательность цифр(например, \"123\", \"567\"):\n\n"

	// Add subjects
	keys := make([]rune, 0, len(subjectMap))
	for k := range subjectMap {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	for _, k := range keys {
		subjectList += string(k) + ". " + subjectMap[k] + "\n"
	}

	subjectList += "\nВведите ваш выбор (только цифры, например, \"126\"):"

	// For now, just send the list with Back to Menu button
	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Назад к меню"),
		),
	)
	keyboard.ResizeKeyboard = true

	msg := tgbotapi.NewMessage(chatID, subjectList)
	msg.ReplyMarkup = keyboard

	if _, err := bot.Send(msg); err != nil {
		log.Printf("Error sending message: %v", err)
	}
}

// handleSubjectSelection processes user input for subject selection
func handleSubjectSelection(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	userID := message.Chat.ID
	input := strings.ToLower(strings.TrimSpace(message.Text))

	if input == "назад к меню" {
		delete(userStates, userID)
		sendMainMenu(bot, userID, "Главное меню:")
		return
	}

	if !isValidSubjectInput(input) {
		msg := tgbotapi.NewMessage(userID, "Неверный ввод! Используйте только цифры от 1 до 7 (например, '123', '456').\n\nВведите ваш выбор:")
		if _, err := bot.Send(msg); err != nil {
			log.Printf("Error sending message: %v", err)
		}
		return
	}

	// Process the selected subjects
	selectedSubjects := getSelectedSubjects(input)
	response := formatSelectedSubjects(selectedSubjects, input)

	// Find matching specialties
	matchingSpecialties := findMatchingSpecialties(selectedSubjects)
	response += formatMatchingSpecialties(matchingSpecialties, selectedSubjects)

	// Reset user state after selection
	delete(userStates, userID)

	// Send confirmation with selected subjects and specialties
	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Посмотреть специальности для поступления"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Посмотреть место в рейтинге"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Подписаться на изменения"), // NEW
		),
	)
	keyboard.ResizeKeyboard = true

	msg := tgbotapi.NewMessage(userID, response)
	if _, err := bot.Send(msg); err != nil {
		log.Printf("Error sending message: %v", err)
	}

	msg = tgbotapi.NewMessage(userID, "Выберите опцию:\n")
	msg.ReplyMarkup = keyboard
	if _, err := bot.Send(msg); err != nil {
		log.Printf("Error sending message: %v", err)
	}
}

// isValidSubjectInput checks if the input contains only valid letters (a-g)
func isValidSubjectInput(input string) bool {
	if len(input) == 0 {
		return false
	}

	for _, char := range input {
		if char < '1' || char > '8' {
			return false
		}
	}
	return true
}

// getSelectedSubjects returns the subject names based on the input letters
func getSelectedSubjects(input string) []string {
	var selected []string
	for _, char := range input {
		if subject, exists := subjectMap[char]; exists {
			selected = append(selected, subject)
		}
	}
	return selected
}

// findMatchingSpecialties returns specialties that match ANY of the subject combinations
func findMatchingSpecialties(selectedSubjects []string) []string {
	var matching []string

	// Convert selected subjects to set for easier comparison
	subjectSet := make(map[string]bool)
	for _, subject := range selectedSubjects {
		subjectSet[subject] = true
	}

	// Check each specialty
	for specialty, subjectCombinations := range specialtyMap {
		// Check if ANY of the subject combinations match
		for _, combination := range subjectCombinations {
			matchesAll := true

			// Check if all subjects in this combination are in the selected subjects
			for _, requiredSubject := range combination {
				if !subjectSet[requiredSubject] {
					matchesAll = false
					break
				}
			}

			if matchesAll {
				matching = append(matching, specialty)
				break // No need to check other combinations for this specialty
			}
		}
	}

	return matching
}

// formatSelectedSubjects creates a formatted response with the selected subjects
func formatSelectedSubjects(subjects []string, input string) string {
	if len(subjects) == 0 {
		return "Не выбрано ни одного предмета."
	}

	var response strings.Builder
	response.WriteString("✅ Вы выбрали следующие предметы:\n\n")

	for _, subject := range subjects {
		response.WriteString("• ")
		response.WriteString(subject)
		response.WriteString("\n")
	}

	response.WriteString("\n")
	response.WriteString("Ваш ввод был: \"")
	response.WriteString(input)
	response.WriteString("\"\n\n")

	return response.String()
}

// formatMatchingSpecialties creates a formatted response with matching specialties
func formatMatchingSpecialties(specialties, subjects []string) string {
	if len(specialties) == 0 {
		return "🎓 Нет специальностей соответствующих выбранным предметам.\n\nВыберите опцию:"
	}

	// Sort specialties by sets of subjects
	specialtiesBySubjectsSets := map[string][]string{}
	for _, specialty := range specialties {
		sets := specialtyMap[specialty]

	loop1:
		for _, set := range sets {

			// If user not selected subject
			for _, s := range set {
				if !slices.Contains(subjects, s) {
					break loop1
				}
			}

			specialtiesBySubjectsSets[strings.Join(set, ", ")] = append(specialtiesBySubjectsSets[strings.Join(set, ", ")], specialty)
		}
	}

	var response strings.Builder
	response.WriteString("🎓 Соответствующие специальности:\n\n")
	for subjectSet, specialties := range specialtiesBySubjectsSets {
		response.WriteString("• ")
		response.WriteString(subjectSet + ": \n")
		for _, specialty := range specialties {
			response.WriteString("   - " + specialty + "\n")
		}
		response.WriteString("\n")
	}

	// Additional information
	response.WriteString("\n Если хотите узнать больше о поступлении, переходите на https://education.sgugit.ru/abiturientam/postuplenie/bakalavriat-spetsialitet/\n")

	return response.String()
}

// sendOptionBResponse sends response for Option B and asks for unique code
func sendOptionBResponse(bot *tgbotapi.BotAPI, chatID int64) {
	// Set user state to waiting for unique code
	userStates[chatID] = UserState{WaitingForUniqueCode: true}

	// Create keyboard with back button
	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Назад к меню"),
		),
	)
	keyboard.ResizeKeyboard = true

	msg := tgbotapi.NewMessage(chatID, "Введите ваш уникальный код:")
	msg.ReplyMarkup = keyboard

	if _, err := bot.Send(msg); err != nil {
		log.Printf("Error sending message: %v", err)
	}
}

func getAdmissionProbability(place int) int {
	switch place {
	case 1:
		return 93
	case 2:
		return 86
	case 3:
		return 78
	case 4:
		return 78
	case 5:
		return 50
	default:
		if place <= 10 {
			return 35
		}
		if place <= 20 {
			return 20
		}
		return 5
	}
}

// handleUniqueCodeInput processes user input for unique code
func handleUniqueCodeInput(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	userID := message.Chat.ID
	input := strings.TrimSpace(message.Text)

	// If user wants to go back to menu
	if input == "Назад к меню" {
		delete(userStates, userID)
		sendMainMenu(bot, userID, "Главное меню:")
		return
	}

	// Parse unique code from input
	uniqueCode, err := parseUniqueCode(input)
	if err != nil {
		msg := tgbotapi.NewMessage(userID, "Неверный код! Введите правильное число.\n\nКакой ваш уникальный код?")
		if _, err := bot.Send(msg); err != nil {
			log.Printf("Error sending message: %v", err)
		}
		return
	}

	// Find all user's places in competition table across different specialties
	userPlaces := findUserPlacesInAllSpecialties(uniqueCode)

	// Reset user state after processing
	delete(userStates, userID)

	// Send response with user's places
	var response string
	if len(userPlaces) > 0 {
		response = formatMultiplePlacesResponse(userPlaces, uniqueCode)
	} else {
		response = fmt.Sprintf("❌ Пользователь с кодом %d не найден в конкурсных списках.", uniqueCode)
	}

	// Create keyboard with options
	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Посмотреть специальности для поступления"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Посмотреть место в рейтинге"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Подписаться на изменения"), // NEW
		),
	)
	keyboard.ResizeKeyboard = true

	msg := tgbotapi.NewMessage(userID, response)
	msg.ReplyMarkup = keyboard

	if _, err := bot.Send(msg); err != nil {
		log.Printf("Error sending message: %v", err)
	}
}

// parseUniqueCode converts string input to integer unique code
func parseUniqueCode(input string) (int, error) {
	return strconv.Atoi(input)
}

// findUserPlacesInAllSpecialties finds all positions for a user across different specialties
func findUserPlacesInAllSpecialties(uniqueCode int) []CompetitionTableRow {
	var userRows []CompetitionTableRow
	for _, row := range competitionTable {
		if row.UniqueCodeGis == uniqueCode {
			userRows = append(userRows, row)
		}
	}
	return userRows
}

// formatMultiplePlacesResponse creates a formatted response when user has multiple specialties
func formatMultiplePlacesResponse(userRows []CompetitionTableRow, uniqueCode int) string {
	var response strings.Builder

	if len(userRows) == 1 {
		// Single specialty case
		row := userRows[0]
		place := findPlaceInSpecialty(row.UniqueCodeGis, row.SpecialityAndRemark)

		response.WriteString("🏆 Ваше место в конкурсе:\n\n")
		response.WriteString(formatSinglePlace(place, row, uniqueCode))

		// if TotalScore is incorrect
		if row.TotalScore > 310 || row.TotalScore < 0 {
			response.WriteString("⚠️ Вашы балы егэ не корректны, позвоните в приёмную комиссию СГУГиТ для уточнения.\n")
		}

	} else {
		// Multiple specialties case
		response.WriteString(fmt.Sprintf("🔍 Найдено %d заявок для уникального кода %d:\n\n", len(userRows), uniqueCode))

		for i, row := range userRows {
			specialtyName := strings.Split(row.SpecialityAndRemark, "/")[0]
			place := findPlaceInSpecialty(row.UniqueCodeGis, row.SpecialityAndRemark)
			probability := getAdmissionProbability(place)

			response.WriteString(fmt.Sprintf("📊 Заявка %d:\n", i+1))
			response.WriteString(fmt.Sprintf("🎯 Специальность: %s\n", specialtyName))
			response.WriteString(fmt.Sprintf("🏅 Место в конкурсе: %d\n", place))
			response.WriteString(fmt.Sprintf("📊 Вероятность поступления: %d%%\n", probability))
			response.WriteString(fmt.Sprintf("📝 Приоритет: %d\n", row.PriorityNumber))

			if row.ConsentToEnrollment {
				response.WriteString("✅ Есть согласие для зачисления\n")
			} else {
				response.WriteString("❌ Нет согласия для зачисления\n")
			}

			if strings.Contains(row.SpecialityAndRemark, "Рекомендован к зачислению") {
				response.WriteString("🎯 Рекомендован к зачислению\n")
			} else if strings.Contains(row.SpecialityAndRemark, "Участвует в конкурсе") {
				response.WriteString("📊 Учавствует в конкурсе\n")
			} else {
				response.WriteString("⚠️ Не допущен к конкурсу, недостаточный проходной балл ")
			}

			response.WriteString(fmt.Sprintf("⭐ Общий балл: %d\n", row.TotalScore))

			if i < len(userRows)-1 {
				response.WriteString("\n")
			}

			// if TotalScore is incorrect
			if row.TotalScore > 310 || row.TotalScore < 0 {
				response.WriteString("⚠️ Вашы балы егэ не корректны, позвоните в приёмную комиссию СГУГиТ для уточнения.\n")
			}

		}
	}

	response.WriteString("\nВыберите опцию:")
	return response.String()
}

// findPlaceInSpecialty finds the user's position within a specific specialty
func findPlaceInSpecialty(uniqueCode int, specialityAndRemark string) int {
	specialtyName := strings.Split(specialityAndRemark, "/")[0]
	place := 1

	for _, row := range competitionTable {
		currentSpecialty := strings.Split(row.SpecialityAndRemark, "/")[0]
		if currentSpecialty == specialtyName {
			if row.UniqueCodeGis == uniqueCode {
				return place
			}
			place++
		}
	}

	return place
}

// formatSinglePlace formats response for single specialty (kept for backward compatibility)
func formatSinglePlace(place int, row CompetitionTableRow, uniqueCode int) string {
	probability := getAdmissionProbability(place)
	var status string
	if row.ConsentToEnrollment {
		status = "✅ Есть согласие для зачисления"
	} else {
		status = "❌ Нет согласия для зачисления"
	}

	var recommendation string
	if strings.Contains(row.SpecialityAndRemark, "Рекомендован к зачислению") {
		recommendation = "🎯 Рекомендован к зачислению"
	} else if strings.Contains(row.SpecialityAndRemark, "Участвует в конкурсе") {
		recommendation = "📊 Учавствует в конкурсе"
	} else {
		recommendation = "⚠️ Не допущен к конкурсу, недостаточный проходной балл"
	}

	return fmt.Sprintf(
		"📊 Место: %d\n"+
			"📊 Вероятность поступления: %d%%\n"+
			"🔢 Уникальный код: %d\n"+
			"🎯 Приоритет: %d\n"+
			"%s\n"+
			"%s\n"+
			"📝 Специальность: %s\n"+
			"⭐ Общий балл: %d\n"+
			"📈 Балл по достижениям: %d\n"+
			"➕ Дополнительные баллы: %d\n",
		place,
		probability,
		uniqueCode,
		row.PriorityNumber,
		status,
		recommendation,
		strings.Split(row.SpecialityAndRemark, "/")[0],
		row.TotalScore,
		row.TotalScoreAchievments,
		row.ExtraPoints,
	)
}
