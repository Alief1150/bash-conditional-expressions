package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type screen int

const (
	homeScreen screen = iota
	numberScreen
	fileScreen
	studentScreen
	gradeScreen
	serviceScreen
	practicumScreen
	auditScreen
)

type keyMap struct {
	Up     key.Binding
	Down   key.Binding
	Enter  key.Binding
	Back   key.Binding
	Quit   key.Binding
	Tab    key.Binding
	Run    key.Binding
	Export key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		Up:     key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "naik")),
		Down:   key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "turun")),
		Enter:  key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "pilih/proses")),
		Back:   key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "kembali")),
		Quit:   key.NewBinding(key.WithKeys("ctrl+c", "q"), key.WithHelp("q", "keluar")),
		Tab:    key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "field berikutnya")),
		Run:    key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "jalankan")),
		Export: key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "simpan hasil")),
	}
}

type menuItem struct {
	Title string
	Desc  string
	GoTo  screen
}

type studentInfo struct {
	Nama   string
	NIM    string
	Kelas  string
	Matkul string
	Dosen  string
	NIP    string
}

type model struct {
	keys         keyMap
	help         help.Model
	current      screen
	menuIndex    int
	focusIndex   int
	menu         []menuItem
	inputs       map[screen][]textinput.Model
	result       string
	status       string
	width        int
	height       int
	student      studentInfo
	serviceIndex int
}

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Padding(0, 1)
	boxStyle   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)
	menuStyle  = lipgloss.NewStyle().PaddingLeft(1)
	activeItem = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	labelStyle = lipgloss.NewStyle().Bold(true).Width(22)
	statusOK   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	statusBad  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
	hintStyle  = lipgloss.NewStyle().Faint(true)
)

func initialModel() model {
	m := model{
		keys: newKeyMap(),
		help: help.New(),
		current: homeScreen,
		menu: []menuItem{
			{"Latihan 1", "Klasifikasi angka: positif, negatif, atau nol", numberScreen},
			{"Latihan 2", "Cek file: ada, dapat dibaca, dan tidak kosong", fileScreen},
			{"Latihan 3", "Validasi nama mahasiswa + echo dan printf", studentScreen},
			{"Latihan 4", "Penilaian mahasiswa berbasis nilai akhir", gradeScreen},
			{"Latihan 5", "Menu case: start / stop / status", serviceScreen},
			{"Studi Kasus", "Validasi folder pengumpulan dan tugas.sh", practicumScreen},
			{"Gabungan Audit", "Audit log dengan regex, pipeline, dan laporan", auditScreen},
		},
		inputs:  map[screen][]textinput.Model{},
		status:  "Siap. Pilih modul lalu tekan Enter.",
		student: studentInfo{"Alief Athallah Putra", "2407421016", "TMJ 4A", "Pemrograman Perangkat Keras", "Ariawan Andi Suhandana, S.Kom., M.T.I.", "198501292010121003"},
	}

	m.inputs[numberScreen] = []textinput.Model{newInput("Masukkan angka bulat", "mis. -10")}
	m.inputs[fileScreen] = []textinput.Model{newInput("Masukkan path file", "mis. /tmp/data.txt")}
	m.inputs[studentScreen] = []textinput.Model{newInput("Masukkan nama mahasiswa", "mis. Budi")}
	m.inputs[gradeScreen] = []textinput.Model{newInput("Masukkan nilai (0-100)", "mis. 86")}
	m.inputs[serviceScreen] = []textinput.Model{}
	m.inputs[practicumScreen] = []textinput.Model{newInput("Masukkan path folder pengumpulan", "mis. ./pengumpulan")}
	m.inputs[auditScreen] = []textinput.Model{
		newInput("Masukkan file log", "mis. /var/log/syslog"),
		newInput("Masukkan kata kunci", "mis. ERROR"),
	}
	m.inputs[numberScreen][0].Focus()
	return m
}

func newInput(prompt, placeholder string) textinput.Model {
	ti := textinput.New()
	ti.Prompt = prompt + ": "
	ti.Placeholder = placeholder
	ti.CharLimit = 256
	ti.Width = 48
	return ti
}

func (m model) Init() tea.Cmd { return textinput.Blink }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tea.KeyMsg:
		if key.Matches(msg, m.keys.Quit) {
			return m, tea.Quit
		}
		if key.Matches(msg, m.keys.Back) && m.current != homeScreen {
			m.toHome()
			return m, nil
		}
		if m.current == homeScreen {
			switch {
			case key.Matches(msg, m.keys.Up):
				if m.menuIndex > 0 { m.menuIndex-- }
			case key.Matches(msg, m.keys.Down):
				if m.menuIndex < len(m.menu)-1 { m.menuIndex++ }
			case key.Matches(msg, m.keys.Enter):
				m.current = m.menu[m.menuIndex].GoTo
				m.focusIndex = 0
				m.focusCurrent()
				m.status = "Modul aktif. Isi data lalu tekan r atau Enter."
			}
			return m, nil
		}

		if m.current == serviceScreen {
			switch msg.String() {
			case "left", "h", "up", "k":
				if m.serviceIndex > 0 { m.serviceIndex-- }
				m.status = "Pilih aksi service lalu tekan Enter."
			case "right", "l", "down", "j":
				if m.serviceIndex < 2 { m.serviceIndex++ }
				m.status = "Pilih aksi service lalu tekan Enter."
			case "enter", "r":
				m.result = runService([]string{"start", "stop", "status"}[m.serviceIndex])
				m.status = "Aksi service selesai dihitung."
			case "e":
				m.status = m.exportResult()
			}
			return m, nil
		}

		switch {
		case key.Matches(msg, m.keys.Tab):
			m.nextFocus()
			return m, nil
		case key.Matches(msg, m.keys.Run) || key.Matches(msg, m.keys.Enter):
			m.result, m.status = m.runCurrent()
			return m, nil
		case key.Matches(msg, m.keys.Export):
			m.status = m.exportResult()
			return m, nil
		}
	}

	if inputs, ok := m.inputs[m.current]; ok {
		cmds := make([]tea.Cmd, len(inputs))
		for i := range inputs {
			inputs[i], cmds[i] = inputs[i].Update(msg)
		}
		m.inputs[m.current] = inputs
		return m, tea.Batch(cmds...)
	}

	return m, nil
}

func (m *model) toHome() {
	m.current = homeScreen
	m.focusIndex = 0
	m.blurAll()
	m.result = ""
	m.status = "Kembali ke menu utama."
}

func (m *model) blurAll() {
	for scr, ins := range m.inputs {
		for i := range ins { ins[i].Blur() }
		m.inputs[scr] = ins
	}
}

func (m *model) focusCurrent() {
	m.blurAll()
	if ins, ok := m.inputs[m.current]; ok && len(ins) > 0 {
		ins[m.focusIndex].Focus()
		m.inputs[m.current] = ins
	}
}

func (m *model) nextFocus() {
	ins, ok := m.inputs[m.current]
	if !ok || len(ins) == 0 { return }
	ins[m.focusIndex].Blur()
	m.focusIndex = (m.focusIndex + 1) % len(ins)
	ins[m.focusIndex].Focus()
	m.inputs[m.current] = ins
}

func (m model) View() string {
	header := titleStyle.Render("TUI Praktikum Shell — Ekspresi & Test") + "\n" + hintStyle.Render(
		fmt.Sprintf("Nama: %s | NIM: %s | Kelas: %s", m.student.Nama, m.student.NIM, m.student.Kelas),
	)

	if m.current == homeScreen {
		return boxStyle.Width(max(70, m.width-4)).Render(header + "\n\n" + m.viewMenu() + "\n\n" + m.viewFooter())
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		m.viewActiveScreen(),
		"",
		m.viewResult(),
		"",
		m.viewFooter(),
	)
	return boxStyle.Width(max(80, m.width-4)).Render(content)
}

func (m model) viewMenu() string {
	var b strings.Builder
	b.WriteString("Pilih modul:\n")
	for i, item := range m.menu {
		line := fmt.Sprintf("  %d. %s — %s", i+1, item.Title, item.Desc)
		if i == m.menuIndex {
			b.WriteString(activeItem.Render("> " + line) + "\n")
		} else {
			b.WriteString(menuStyle.Render("  " + line) + "\n")
		}
	}
	return b.String()
}

func (m model) viewActiveScreen() string {
	titles := map[screen]string{
		numberScreen:    "Latihan 1 — Klasifikasi Angka",
		fileScreen:      "Latihan 2 — Validasi File",
		studentScreen:   "Latihan 3 — Validasi Nama Mahasiswa",
		gradeScreen:     "Latihan 4 — Penilaian Mahasiswa",
		serviceScreen:   "Latihan 5 — Menu Case",
		practicumScreen: "Studi Kasus — Validasi Pengumpulan Tugas",
		auditScreen:     "Gabungan Komprehensif — Audit Log",
	}

	var b strings.Builder
	b.WriteString(titleStyle.Render(titles[m.current]) + "\n")
	b.WriteString(hintStyle.Render(screenHint(m.current)) + "\n\n")

	if m.current == serviceScreen {
		choices := []string{"start", "stop", "status"}
		for i, c := range choices {
			label := fmt.Sprintf("[%s]", c)
			if i == m.serviceIndex {
				b.WriteString(activeItem.Render(label) + " ")
			} else {
				b.WriteString(label + " ")
			}
		}
		return b.String()
	}

	for _, in := range m.inputs[m.current] {
		b.WriteString(in.View() + "\n")
	}
	return b.String()
}

func (m model) viewResult() string {
	statusLine := labelStyle.Render("Status") + ": "
	if strings.HasPrefix(strings.ToLower(m.status), "hasil") || strings.Contains(strings.ToLower(m.status), "tersimpan") || strings.Contains(strings.ToLower(m.status), "selesai") || strings.Contains(strings.ToLower(m.status), "siap") {
		statusLine += statusOK.Render(m.status)
	} else if strings.HasPrefix(strings.ToLower(m.status), "error") {
		statusLine += statusBad.Render(m.status)
	} else {
		statusLine += m.status
	}

	resultBody := m.result
	if strings.TrimSpace(resultBody) == "" {
		resultBody = "Belum ada hasil."
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		statusLine,
		labelStyle.Render("Hasil")+":",
		boxStyle.Width(max(70, m.width-12)).Render(resultBody),
	)
}

func (m model) viewFooter() string {
	short := []key.Binding{m.keys.Up, m.keys.Down, m.keys.Enter, m.keys.Tab, m.keys.Run, m.keys.Export, m.keys.Back, m.keys.Quit}
	if m.current == serviceScreen {
		short = []key.Binding{m.keys.Up, m.keys.Down, m.keys.Enter, m.keys.Export, m.keys.Back, m.keys.Quit}
	}
	return m.help.ShortHelpView(short)
}

func (m model) runCurrent() (string, string) {
	switch m.current {
	case numberScreen:
		return solveNumber(m.inputs[numberScreen][0].Value())
	case fileScreen:
		return solveFile(m.inputs[fileScreen][0].Value())
	case studentScreen:
		return solveStudentName(m.inputs[studentScreen][0].Value())
	case gradeScreen:
		return solveGrade(m.inputs[gradeScreen][0].Value())
	case practicumScreen:
		return solvePracticum(m.inputs[practicumScreen][0].Value())
	case auditScreen:
		return solveAudit(m.inputs[auditScreen][0].Value(), m.inputs[auditScreen][1].Value())
	default:
		return "", "Belum ada proses yang dijalankan."
	}
}

func solveNumber(raw string) (string, string) {
	raw = strings.TrimSpace(raw)
	if !regexp.MustCompile(`^-?[0-9]+$`).MatchString(raw) {
		return "", "Error: input harus berupa bilangan bulat."
	}
	n, _ := strconv.Atoi(raw)
	if n > 0 {
		return fmt.Sprintf("Input angka: %d\nKlasifikasi : bilangan positif", n), "Hasil klasifikasi angka selesai."
	}
	if n < 0 {
		return fmt.Sprintf("Input angka: %d\nKlasifikasi : bilangan negatif", n), "Hasil klasifikasi angka selesai."
	}
	return "Input angka: 0\nKlasifikasi : nol", "Hasil klasifikasi angka selesai."
}

func solveFile(path string) (string, string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", "Error: path file tidak boleh kosong."
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Sprintf("Path: %s\n- File tidak ditemukan.", path), "Error: file tidak ada."
	}
	if info.IsDir() {
		return fmt.Sprintf("Path: %s\n- Path adalah direktori, bukan file biasa.", path), "Error: objek bukan file biasa."
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Sprintf("Path: %s\n- File ada, tetapi tidak dapat dibaca.", path), "Error: file tidak dapat dibaca."
	}
	_ = f.Close()
	if info.Size() == 0 {
		return fmt.Sprintf("Path: %s\n- File ada dan dapat dibaca, tetapi kosong.", path), "Hasil validasi file selesai."
	}
	return fmt.Sprintf("Path: %s\n- File ada\n- File dapat dibaca\n- File tidak kosong\nStatus: valid", path), "Hasil validasi file selesai."
}

func solveStudentName(name string) (string, string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", "Error: nama mahasiswa tidak boleh kosong."
	}
	result := fmt.Sprintf("echo   -> Halo, %s!\nprintf -> Selamat datang, %s. Semoga praktikum berjalan lancar.", name, name)
	return result, "Hasil validasi nama selesai."
}

func solveGrade(raw string) (string, string) {
	raw = strings.TrimSpace(raw)
	if !regexp.MustCompile(`^[0-9]+$`).MatchString(raw) {
		return "", "Error: nilai harus berupa angka bulat 0-100."
	}
	nilai, _ := strconv.Atoi(raw)
	if nilai < 0 || nilai > 100 {
		return "", "Error: nilai harus berada pada rentang 0-100."
	}
	grade := "E"
	status := "Tidak Lulus"
	switch {
	case nilai >= 85:
		grade, status = "A", "Lulus"
	case nilai >= 75:
		grade, status = "B", "Lulus"
	case nilai >= 65:
		grade, status = "C", "Lulus"
	case nilai >= 50:
		grade, status = "D", "Lulus Bersyarat"
	}
	return fmt.Sprintf("Nilai akhir : %d\nGrade       : %s\nStatus      : %s\n\nCatatan: skema A-E ini dipakai sebagai template karena deck tidak memuat rubrik PNJ rinci.", nilai, grade, status), "Hasil penilaian mahasiswa selesai."
}

func runService(action string) string {
	switch action {
	case "start":
		return "Pilihan: start\nKeluaran: Layanan berhasil dijalankan."
	case "stop":
		return "Pilihan: stop\nKeluaran: Layanan berhasil dihentikan."
	default:
		return "Pilihan: status\nKeluaran: Status layanan: aktif dan siap digunakan."
	}
}

func solvePracticum(folder string) (string, string) {
	folder = strings.TrimSpace(folder)
	if folder == "" {
		return "", "Error: nama folder tidak boleh kosong."
	}
	info, err := os.Stat(folder)
	if err != nil || !info.IsDir() {
		return fmt.Sprintf("Folder: %s\nError: folder tidak ditemukan atau bukan direktori.", folder), "Error: folder tidak valid."
	}
	tugas := filepath.Join(folder, "tugas.sh")
	st, err := os.Stat(tugas)
	if err != nil {
		return fmt.Sprintf("Folder: %s\nError: file tugas.sh tidak ada di dalam folder.", folder), "Error: tugas.sh tidak ditemukan."
	}
	if st.IsDir() {
		return fmt.Sprintf("Folder: %s\nError: tugas.sh ada, tetapi bukan file biasa.", folder), "Error: objek tugas.sh bukan file biasa."
	}
	if st.Mode()&0111 == 0 {
		return fmt.Sprintf("Folder: %s\nFile  : %s\nError : file tidak memiliki izin eksekusi.", folder, tugas), "Error: tugas.sh tidak executable."
	}
	return fmt.Sprintf("Folder: %s\nFile  : %s\nStatus: siap dinilai\n\nOperator ekuivalen shell: -d, -e, -f, -x, !, dan percabangan if.", folder, tugas), "Hasil studi kasus selesai."
}

func solveAudit(logFile, keyword string) (string, string) {
	logFile = strings.TrimSpace(logFile)
	keyword = strings.TrimSpace(keyword)
	if logFile == "" || keyword == "" {
		return "", "Error: file log dan kata kunci wajib diisi."
	}
	data, err := os.ReadFile(logFile)
	if err != nil {
		return "", "Error: file log tidak dapat dibaca."
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	keywordLower := strings.ToLower(keyword)
	var matched []string
	var errors []string
	ipRx := regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	ips := map[string]int{}
	field1 := map[string]int{}

	for idx, line := range lines {
		if strings.Contains(strings.ToLower(line), keywordLower) {
			matched = append(matched, fmt.Sprintf("%d: %s", idx+1, line))
		}
		if regexp.MustCompile(`(?i)error`).MatchString(line) {
			errors = append(errors, fmt.Sprintf("%d: %s", idx+1, line))
		}
		for _, ip := range ipRx.FindAllString(line, -1) {
			ips[ip]++
		}
		fields := strings.Fields(line)
		if len(fields) > 0 {
			field1[fields[0]]++
		}
	}

	ipList := rankMap(ips)
	fieldList := rankMap(field1)
	previewHead := strings.Join(sliceOrAll(lines, 0, 10), "\n")
	previewTail := strings.Join(lastN(lines, 10), "\n")
	reportDir := filepath.Join(os.Getenv("HOME"), "laporan_audit_tui")
	_ = os.MkdirAll(reportDir, 0o755)
	reportFile := filepath.Join(reportDir, "laporan_audit_tui_"+time.Now().Format("20060102_150405")+".txt")

	report := strings.Builder{}
	report.WriteString("=== HEADER LAPORAN AUDIT ===\n")
	report.WriteString(fmt.Sprintf("User           : %s\n", os.Getenv("USER")))
	report.WriteString(fmt.Sprintf("Home Directory : %s\n", os.Getenv("HOME")))
	report.WriteString(fmt.Sprintf("File Log       : %s\n", logFile))
	report.WriteString(fmt.Sprintf("Kata Kunci     : %s\n", keyword))
	report.WriteString(fmt.Sprintf("Waktu Analisis : %s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	report.WriteString("=== JUMLAH TOTAL BARIS ===\n")
	report.WriteString(fmt.Sprintf("%d\n\n", len(lines)))
	report.WriteString("=== 10 BARIS PERTAMA ===\n" + previewHead + "\n\n")
	report.WriteString("=== 10 BARIS TERAKHIR ===\n" + previewTail + "\n\n")
	report.WriteString("=== HASIL PENCARIAN KATA KUNCI ===\n" + joinOrPlaceholder(matched) + "\n\n")
	report.WriteString("=== BARIS ERROR (REGEX) ===\n" + joinOrPlaceholder(errors) + "\n\n")
	report.WriteString("=== DETEKSI IP ADDRESS (REGEX) ===\n" + joinOrPlaceholder(ipList) + "\n\n")
	report.WriteString("=== 5 POLA TERATAS BERDASARKAN FIELD PERTAMA ===\n" + joinOrPlaceholder(sliceOrAll(fieldList, 0, 5)) + "\n")
	_ = os.WriteFile(reportFile, []byte(report.String()), 0o644)

	result := fmt.Sprintf(
		"Ringkasan Audit\n"+
			"User            : %s\n"+
			"Environment Var : HOME=%s | USER=%s\n"+
			"Positional setara: file log dan kata kunci\n"+
			"Total baris     : %d\n"+
			"Jumlah keyword  : %d\n"+
			"Jumlah ERROR    : %d\n\n"+
			"Top IP:\n%s\n\n"+
			"Top field pertama:\n%s\n\n"+
			"Laporan tersimpan: %s\n\n"+
			"Contoh shell yang ekuivalen:\n"+
			"grep -in -- '%s' '%s' | head\n"+
			"grep -Eo '([0-9]{1,3}\\.){3}[0-9]{1,3}' '%s' | sort | uniq -c | sort -nr\n"+
			"grep -En 'ERROR|Error|error' '%s' > hasil.txt &\n"+
			"jobs ; fg ; history ; !123",
		os.Getenv("USER"), os.Getenv("HOME"), os.Getenv("USER"), len(lines), len(matched), len(errors),
		joinOrPlaceholder(sliceOrAll(ipList, 0, 5)), joinOrPlaceholder(sliceOrAll(fieldList, 0, 5)), reportFile,
		keyword, logFile, logFile, logFile,
	)
	return result, "Hasil audit log selesai dan laporan tersimpan."
}

func rankMap(m map[string]int) []string {
	if len(m) == 0 {
		return nil
	}
	type kv struct { K string; V int }
	pairs := make([]kv, 0, len(m))
	for k, v := range m { pairs = append(pairs, kv{k, v}) }
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].V == pairs[j].V { return pairs[i].K < pairs[j].K }
		return pairs[i].V > pairs[j].V
	})
	out := make([]string, 0, len(pairs))
	for _, p := range pairs {
		out = append(out, fmt.Sprintf("%d %s", p.V, p.K))
	}
	return out
}

func sliceOrAll[T any](in []T, start, end int) []T {
	if start >= len(in) { return []T{} }
	if end > len(in) { end = len(in) }
	return in[start:end]
}

func lastN[T any](in []T, n int) []T {
	if n >= len(in) { return in }
	return in[len(in)-n:]
}

func joinOrPlaceholder(lines []string) string {
	if len(lines) == 0 { return "(tidak ada data)" }
	return strings.Join(lines, "\n")
}

func screenHint(s screen) string {
	switch s {
	case numberScreen:
		return "Gunakan operator numerik untuk menentukan positif, negatif, atau nol."
	case fileScreen:
		return "Logika ekuivalen shell: -e, -r, dan -s."
	case studentScreen:
		return "Validasi string kosong dan tampilkan keluaran dengan echo serta printf."
	case gradeScreen:
		return "Template nilai berbasis integer 0-100 dengan percabangan berjenjang."
	case serviceScreen:
		return "Implementasi konsep case untuk pilihan start, stop, dan status."
	case practicumScreen:
		return "Validasi -d, -e, -f, -x dan pesan kesalahan informatif."
	case auditScreen:
		return "Modul ini meniru tugas final: parameter, env var, regex, pipeline, redirection, dan laporan."
	default:
		return ""
	}
}

func (m model) exportResult() string {
	if strings.TrimSpace(m.result) == "" {
		return "Error: belum ada hasil untuk disimpan."
	}
	dir := filepath.Join(os.Getenv("HOME"), "tui_shell_exports")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "Error: gagal membuat folder export."
	}
	file := filepath.Join(dir, fmt.Sprintf("hasil_%s_%s.txt", strings.ToLower(strings.ReplaceAll(m.menu[m.menuIndex].Title, " ", "_")), time.Now().Format("20060102_150405")))
	if m.current != homeScreen {
		file = filepath.Join(dir, fmt.Sprintf("hasil_screen_%d_%s.txt", m.current, time.Now().Format("20060102_150405")))
	}
	if err := os.WriteFile(file, []byte(m.result), 0o644); err != nil {
		return "Error: gagal menyimpan hasil."
	}
	return "Hasil tersimpan di " + file
}

func max(a, b int) int {
	if a > b { return a }
	return b
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error menjalankan TUI:", err)
		os.Exit(1)
	}
}
