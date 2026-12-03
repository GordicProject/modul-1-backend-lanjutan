// Alat uji beban modul 9: 60 mahasiswa (akun mhsNNN) menyerang endpoint
// kelas secara serentak. Token JWT dibuat sendiri dari JWT_SECRET —
// akun mhsNNN memakai password '!' sehingga tidak bisa login lewat API.
//
// Mode:
//
//	-mode crowd       60 mahasiswa berebut IF399 (kuota 5)
//	-mode credits     10 mahasiswa x 12 kelas 3 SKS (batas 24 SKS)
//	-mode swap        20 pasang pindah kelas IF101 <-> IF102 berlawanan arah
//	-mode supervisor   30 mahasiswa serentak assign ke sup01 (kuota 3)
//
// Mode supervisor memakai admin token (-admin-token) dan me-reset
// supervisions + counter sebelum tiap run (-no-reset untuk matikan).
// Diharapkan: 200 OK 3, 409 SUPERVISOR_FULL 27, < 1 detik.
//
// Jalankan dengan server hidup:  go run ./tools/loadtest -mode crowd
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"api-students/app/model"
	"api-students/helper"
)

const (
	baseURL = "http://localhost:8081/api/v1"
	if399ID = 13 // IF399: Kelas Rebutan (kuota 5)
	if101ID = 1  // IF101
	if102ID = 2  // IF102
)

var (
	jwtSecret = flag.String("secret", "", "JWT_SECRET (wajib; jangan commit secret ini)")
	apiBase   = flag.String("base", baseURL, "base URL API")
	mode      = flag.String("mode", "crowd", "crowd | credits | swap | supervisor")
	parallel  = flag.Int("parallel", 1, "jumlah batch (untuk crowd)")
	adminTok  = flag.String("admin-token", "", "admin JWT untuk mode supervisor (default: generate dari -secret)")
	noReset   = flag.Bool("no-reset", false, "mode supervisor: jangan reset supervisions sebelum run")
)

const (
	supID      = 1 // sup01, kuota 3
	supStudents = 30
)

// ---------- token ----------

// loadJWTSecret membaca .env bila flag -secret kosong (khusus development).
func loadJWTSecret() string {
	if *jwtSecret != "" {
		return *jwtSecret
	}
	data, err := os.ReadFile(".env")
	if err != nil {
		fmt.Fprintln(os.Stderr, "gagal membaca .env:", err)
		os.Exit(1)
	}
	re := regexp.MustCompile(`(?m)^JWT_SECRET=(.+)$`)
	if m := re.FindStringSubmatch(string(data)); m != nil {
		return strings.TrimSpace(m[1])
	}
	fmt.Fprintln(os.Stderr, "JWT_SECRET tidak ditemukan di .env")
	os.Exit(1)
	return ""
}

func makeTokens(users []model.User) []string {
	secret := loadJWTSecret()
	m := helper.NewJWTManager(secret, "praktikum-backend", 30*time.Minute)
	tokens := make([]string, len(users))
	for i, u := range users {
		tok, err := m.GenerateAccess(u)
		if err != nil {
			panic(err)
		}
		tokens[i] = tok
	}
	return tokens
}

// studentsNN membuat daftar akun mhsNNN + token.
func loadStudents(count int) ([]model.User, []string) {
	users := make([]model.User, count)
	for i := 1; i <= count; i++ {
		users[i-1] = model.User{
			// mhs001 -> id 11 (seed setelah id 1-10), mhsNNN -> id 10+NNN
			ID:       10 + i,
			Username: fmt.Sprintf("mhs%03d", i),
			Role:     "user",
		}
	}
	return users, nil
}

// ---------- fire (E2: chan<- send-only) ----------

// fire menjalankan n pekerjaan secara serentak dan menghitung hasilnya.
// Setiap goroutine menunggu di depan "gerbang" start yang sama; gerbang
// dibuka setelah SELURUH goroutine siap, sehingga request benar-benar
// berangkat hampir bersamaan.
func fire(n int, job func(i int) string) map[string]int {
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make(chan string, n)

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int, out chan<- string) {
			defer wg.Done()
			<-start
			out <- job(i)
		}(i, results)
	}
	close(start) // buka gerbang
	wg.Wait()    // tunggu SEMUA goroutine selesai
	close(results)

	tally := map[string]int{}
	for r := range results {
		tally[r]++
	}
	return tally
}

// ---------- request HTTP ----------

type apiResult struct {
	status int
	body   []byte
}

func doReq(method, url, token string, body any) apiResult {
	client := &http.Client{Timeout: 30 * time.Second}
	var rd *strings.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		rd = strings.NewReader(string(data))
	} else {
		rd = strings.NewReader("")
	}
	req, err := http.NewRequest(method, url, rd)
	if err != nil {
		return apiResult{status: 0, body: []byte(err.Error())}
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return apiResult{status: 0, body: []byte(err.Error())}
	}
	defer resp.Body.Close()
	data, _ := readAll(resp)
	return apiResult{status: resp.StatusCode, body: data}
}

func readAll(r *http.Response) ([]byte, error) {
	buf := make([]byte, 4096)
	n, err := r.Body.Read(buf)
	for {
		if err != nil {
			return buf[:n], nil
		}
		n, err = r.Body.Read(buf[n:])
	}
}

// parseCode mengekstrak "code" dari body JSON error.
func parseCode(body []byte) string {
	var v struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(body, &v); err == nil && v.Code != "" {
		return v.Code
	}
	return ""
}

func resultLabel(r apiResult) string {
	if r.status == 0 {
		return "ERROR: " + string(r.body)
	}
	if r.status >= 200 && r.status < 300 {
		return fmt.Sprintf("%d OK", r.status)
	}
	code := parseCode(r.body)
	if code != "" {
		return fmt.Sprintf("%d %s", r.status, code)
	}
	return fmt.Sprintf("%d", r.status)
}

// ---------- db check ----------

// psqlQuery menjalankan satu query via pgx (bukan CLI psql) supaya
// tidak bergantung pada prompt password interaktif. Kredensial diambil
// dari env sama dengan server (DB_HOST/PORT/USER/PASSWORD/NAME).
func psqlQuery(query string) string {
	host := envOr("DB_HOST", "localhost")
	port := envOr("DB_PORT", "5432")
	user := envOr("DB_USER", "postgres")
	pass := envOr("DB_PASSWORD", "")
	name := envOr("DB_NAME", "praktikum_backend")
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, pass, host, port, name)
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return fmt.Sprintf("cfg err: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return fmt.Sprintf("conn err: %v", err)
	}
	defer conn.Close(ctx)
	rows, err := conn.Query(ctx, query)
	if err != nil {
		return fmt.Sprintf("query err: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return fmt.Sprintf("row err: %v", err)
		}
		parts := make([]string, len(vals))
		for i, v := range vals {
			parts[i] = fmt.Sprintf("%v", v)
		}
		out = append(out, strings.Join(parts, "|"))
	}
	return strings.Join(out, "\n")
}

// envOr membaca env dengan default.
func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	// fallback: baca dari .env
	data, err := os.ReadFile(".env")
	if err == nil {
		re := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(k) + `=(.+)$`)
		if m := re.FindStringSubmatch(string(data)); m != nil {
			return strings.TrimSpace(m[1])
		}
	}
	return d
}

func enrolledConsistency(courseCode string) string {
	ec := psqlQuery(fmt.Sprintf(`SELECT enrolled_count FROM courses WHERE code='%s'`, courseCode))
	rows := psqlQuery(fmt.Sprintf(`SELECT COUNT(*) FROM enrollments WHERE course_id=(SELECT id FROM courses WHERE code='%s')`, courseCode))
	if ec == rows {
		return fmt.Sprintf("%s enrolled_count=%s baris=%s -> KONSISTEN", courseCode, ec, rows)
	}
	return fmt.Sprintf("%s enrolled_count=%s baris=%s -> TIDAK KONSISTEN", courseCode, ec, rows)
}

// ---------- mode ----------

func main() {
	flag.Parse()

	switch *mode {
	case "crowd":
		runCrowd()
	case "credits":
		runCredits()
	case "swap":
		runSwap()
	case "state":
		runState()
	case "supervisor":
		runSupervisor()
	case "supswap":
		runSupSwap()
	default:
		fmt.Fprintln(os.Stderr, "mode tak dikenal:", *mode)
		os.Exit(1)
	}
}

// C.1: 60 mahasiswa berebut IF399 (kuota 5).
// Diharapkan: 201 OK 5, 409 COURSE_FULL 55, IF399 KONSISTEN.
func runCrowd() {
	resetCourses() // hapus SEMUA enrollment + reset counter + quota IF399=5
	users, _ := loadStudents(60)
	tokens := makeTokens(users)

	t0 := time.Now()
	tally := fire(60, func(i int) string {
		r := doReq("POST", fmt.Sprintf("%s/courses/%d/enroll", *apiBase, if399ID), tokens[i], map[string]any{})
		return resultLabel(r)
	})
	elapsed := time.Since(t0)

	fmt.Println("=== MODE: crowd (60 mahasiswa -> IF399 kuota 5) ===")
	for _, k := range sortedKeys(tally) {
		fmt.Printf("  %s: %d\n", k, tally[k])
	}
	cons := enrolledConsistency("IF399")
	fmt.Println(" ", cons)
	verdict(tally, cons, "COURSE_FULL", 5, 55)
	fmt.Printf("  waktu total: %.2fs\n", elapsed.Seconds())
}

// C.2: 10 mahasiswa x 12 kelas 3 SKS serentak (total 120 request).
// Diharapkan: 201 OK 80, 409 CREDIT_LIMIT_EXCEEDED 40, semua <=24 SKS.
func runCredits() {
	resetCourses() // state bersih: 10 mhs ini mulai dari 0 SKS
	// 10 mhs pertama, 12 kelas id 1..12
	users, _ := loadStudents(10)
	tokens := makeTokens(users)

	// 120 job: (mhs i, kelas j)
	type job struct {
		student int
		course  int
	}
	jobs := make([]job, 0, 120)
	for s := 0; s < 10; s++ {
		for c := 1; c <= 12; c++ {
			jobs = append(jobs, job{s, c})
		}
	}

	t0 := time.Now()
	tally := fire(len(jobs), func(i int) string {
		j := jobs[i]
		r := doReq("POST", fmt.Sprintf("%s/courses/%d/enroll", *apiBase, j.course), tokens[j.student], map[string]any{})
		return resultLabel(r)
	})
	elapsed := time.Since(t0)

	fmt.Println("=== MODE: credits (10 mhs x 12 kelas @3 SKS) ===")
	for _, k := range sortedKeys(tally) {
		fmt.Printf("  %s: %d\n", k, tally[k])
	}
	// cek semua mhs <= 24 SKS
	violation := 0
	for s := 0; s < 10; s++ {
		sks := psqlQuery(fmt.Sprintf(
			`SELECT COALESCE(SUM(c.credits),0) FROM enrollments e JOIN courses c ON c.id=e.course_id WHERE e.user_id=(SELECT id FROM users WHERE username='mhs%03d')`, s+1))
		var n int
		fmt.Sscanf(sks, "%d", &n)
		if n > 24 {
			violation++
			fmt.Printf("  VIOLASI: mhs%03d punya %d SKS\n", s+1, n)
		}
	}
	ok201 := tally["201 OK"]
	full := tally["409 CREDIT_LIMIT_EXCEEDED"]
	verdictC2(ok201, full, violation)
	fmt.Printf("  waktu total: %.2fs\n", elapsed.Seconds())
}

// C.3: 20 pasang (mhs001..020) dari IF101, (mhs021..040) dari IF102,
// berlawanan arah: 1..20 swap 101->102, 21..40 swap 102->101.
// Diharapkan: 200 OK 40, 0 deadlock, IF101 & IF102 KONSISTEN, < 1 detik.
func runSwap() {
	resetCourses()
	seedSwap() // mhs001..020 di IF101, mhs021..040 di IF102
	users, _ := loadStudents(40)
	tokens := makeTokens(users)

	type swapReq struct {
		FromCourseID int `json:"from_course_id"`
		ToCourseID   int `json:"to_course_id"`
	}
	jobs := make([]struct {
		student  int
		from, to int
	}, 40)
	for i := 0; i < 20; i++ {
		jobs[i] = struct {
			student  int
			from, to int
		}{i, if101ID, if102ID} // mhs001..020: 101 -> 102
		jobs[20+i] = struct {
			student  int
			from, to int
		}{20 + i, if102ID, if101ID} // mhs021..040: 102 -> 101
	}

	t0 := time.Now()
	tally := fire(40, func(i int) string {
		j := jobs[i]
		body := swapReq{FromCourseID: j.from, ToCourseID: j.to}
		r := doReq("POST", fmt.Sprintf("%s/enrollments/swap", *apiBase), tokens[j.student], body)
		return resultLabel(r)
	})
	elapsed := time.Since(t0)

	fmt.Println("=== MODE: swap (20 pasang IF101<->IF102 berlawanan) ===")
	for _, k := range sortedKeys(tally) {
		fmt.Printf("  %s: %d\n", k, tally[k])
	}
	c1 := enrolledConsistency("IF101")
	c2 := enrolledConsistency("IF102")
	fmt.Println(" ", c1)
	fmt.Println(" ", c2)
	ok := tally["200 OK"]
	verdictSwap(ok, elapsed)
	fmt.Printf("  waktu total: %.2fs\n", elapsed.Seconds())
}

// C.4/C.6: uji transisi state — drop & swap berlawanan arah.
//
// Setup:
//   - mhs01..05 di IF101 (id 1), mhs06..10 di IF102 (id 2)
//   - mhs11..15 di IF101, mhs16..20 di IF102
//
// 40 request serentak:
//   - mhs01..05:  DROP dari IF101   (DELETE /enrollments?course_id=1)
//   - mhs06..10:  SWAP IF102→IF101  (POST /enrollments/swap)
//   - mhs11..15:  SWAP IF101→IF102  (POST /enrollments/swap)
//   - mhs16..20:  DROP dari IF102   (DELETE /enrollments?course_id=2)
//
// Diharapkan: semua 200 OK, 0 deadlock, IF101 & IF102 KONSISTEN, < 1 detik.
func runState() {
	resetCourses()

	// Seed pre-state:
	//   mhs01..05  -> IF101
	//   mhs06..10  -> IF102
	//   mhs11..15  -> IF101
	//   mhs16..20  -> IF102
	if out := psqlQuery(`
		INSERT INTO enrollments (course_id, user_id)
		SELECT 1, u.id FROM users u
		WHERE (u.username >= 'mhs01' AND u.username <= 'mhs05')
		   OR (u.username >= 'mhs11' AND u.username <= 'mhs15')
	`); strings.Contains(out, "err") {
		fmt.Println("  (seed IF101 gagal:", out, ")")
	}
	if out := psqlQuery(`
		INSERT INTO enrollments (course_id, user_id)
		SELECT 2, u.id FROM users u
		WHERE (u.username >= 'mhs06' AND u.username <= 'mhs10')
		   OR (u.username >= 'mhs16' AND u.username <= 'mhs20')
	`); strings.Contains(out, "err") {
		fmt.Println("  (seed IF102 gagal:", out, ")")
	}
	// Sync enrolled_count dari baris nyata.
	psqlQuery(`UPDATE courses SET enrolled_count = (
		SELECT COUNT(*) FROM enrollments e WHERE e.course_id = courses.id)`)

	// Quota IF101/IF102 cukup besar (minimal 20) agar swap tidak kena kuota.
	psqlQuery(`UPDATE courses SET quota = GREATEST(quota, 25) WHERE id IN (1,2)`)

	users, _ := loadStudents(20)
	tokens := makeTokens(users)

	type job struct {
		student int
		action  string // "drop101","drop102","swap12","swap21"
	}
	jobs := make([]job, 0, 40)
	for i := 0; i < 5; i++ {
		jobs = append(jobs, job{1 + i,  "drop101"})
		jobs = append(jobs, job{6 + i,  "drop102"})
		jobs = append(jobs, job{11 + i, "swap12"})
		jobs = append(jobs, job{16 + i, "swap21"})
	}

	type swapReq struct {
		FromCourseID int `json:"from_course_id"`
		ToCourseID   int `json:"to_course_id"`
	}

	t0 := time.Now()
	tally := fire(len(jobs), func(i int) string {
		j := jobs[i]
		switch j.action {
		case "drop101":
			r := doReq("DELETE", fmt.Sprintf("%s/enrollments?course_id=%d", *apiBase, if101ID), tokens[j.student-1], nil)
			return resultLabel(r)
		case "drop102":
			r := doReq("DELETE", fmt.Sprintf("%s/enrollments?course_id=%d", *apiBase, if102ID), tokens[j.student-1], nil)
			return resultLabel(r)
		case "swap12":
			body := swapReq{FromCourseID: if101ID, ToCourseID: if102ID}
			r := doReq("POST", fmt.Sprintf("%s/enrollments/swap", *apiBase), tokens[j.student-1], body)
			return resultLabel(r)
		case "swap21":
			body := swapReq{FromCourseID: if102ID, ToCourseID: if101ID}
			r := doReq("POST", fmt.Sprintf("%s/enrollments/swap", *apiBase), tokens[j.student-1], body)
			return resultLabel(r)
		}
		return "UNKNOWN"
	})
	elapsed := time.Since(t0)

	fmt.Println("=== MODE: state (drop + swap berlawanan, 40 request) ===")
	for _, k := range sortedKeys(tally) {
		fmt.Printf("  %s: %d\n", k, tally[k])
	}
	c1 := enrolledConsistency("IF101")
	c2 := enrolledConsistency("IF102")
	fmt.Println(" ", c1)
	fmt.Println(" ", c2)
	ok := tally["200 OK"]
	deadlock := 0
	for k, v := range tally {
		if strings.Contains(k, "deadline") || strings.Contains(k, "40P01") {
			deadlock += v
		}
	}
	v := "KONSISTEN"
	if ok != 20 || deadlock > 0 || !strings.Contains(c1, "KONSISTEN") || !strings.Contains(c2, "KONSISTEN") {
		v = "TIDAK KONSISTEN"
	}
	fmt.Printf("  VERDICT: %s (200 OK=%d/20, deadlock=%d, <1s=%v)\n",
		v, ok, deadlock, elapsed < time.Second)
	fmt.Printf("  waktu total: %.2fs\n", elapsed.Seconds())
}

// D.2: 30 mahasiswa serentak assign ke supID (kuota 3).
// Diharapkan: 200 OK 3, 409 SUPERVISOR_FULL 27, counter = 3.
func runSupervisor() {
	tok := *adminTok
	if tok == "" {
		m := helper.NewJWTManager(loadJWTSecret(), "praktikum-backend", 30*time.Minute)
		t, err := m.GenerateAccess(model.User{ID: 2, Username: "hacker", Role: "admin"})
		if err != nil {
			fmt.Fprintln(os.Stderr, "gagal membuat admin token:", err)
			os.Exit(1)
		}
		tok = t
	}

	if !*noReset {
		resetSupervisor()
	}

	t0 := time.Now()
	tally := fire(supStudents, func(i int) string {
		body := map[string]any{"student_user_id": 11 + i} // mhs001..030 -> id 11..40
		r := doReq("POST", fmt.Sprintf("%s/supervisors/%d/assign", *apiBase, supID), tok, body)
		return resultLabel(r)
	})
	elapsed := time.Since(t0)

	fmt.Printf("=== MODE: supervisor (%d mhs -> sup01 id=%d kuota 3) ===\n", supStudents, supID)
	for _, k := range sortedKeys(tally) {
		fmt.Printf("  %s: %d\n", k, tally[k])
	}
	cons := supervisorConsistency(supID)
	fmt.Println(" ", cons)
	ok := tally["200 OK"]
	full := tally["409 SUPERVISOR_FULL"]
	v := "KONSISTEN"
	if ok != 3 || full != supStudents-3 || !strings.Contains(cons, "KONSISTEN") || elapsed > time.Second {
		v = "TIDAK KONSISTEN"
	}
	fmt.Printf("  VERDICT: %s (200 OK=%d/3, SUPERVISOR_FULL=%d/%d, <1s=%v)\n",
		v, ok, full, supStudents-3, elapsed < time.Second)
	fmt.Printf("  waktu total: %.2fs\n", elapsed.Seconds())
}

// resetSupervisor mengosongkan SEMUA supervisions (UNIQUE(user_id) global:
// satu mahasiswa hanya bisa ada di SATU pembimbing, jadi supervisions di
// pembimbing lain pun memblokir assign ke supID), mengembalikan counter
// ke 0 dan kuota supID ke 3 — prasyarat antar-run agar hasil konsisten.
func resetSupervisor() {
	if out := psqlQuery(`DELETE FROM supervisions`); strings.Contains(out, "err") {
		fmt.Println("  (reset hapus supervisions gagal:", out, ")")
	}
	if out := psqlQuery(`UPDATE supervisors SET supervised_count=0`); strings.Contains(out, "err") {
		fmt.Println("  (reset counter gagal:", out, ")")
	}
	if out := psqlQuery(fmt.Sprintf(`UPDATE supervisors SET quota=3 WHERE id=%d`, supID)); strings.Contains(out, "err") {
		fmt.Println("  (reset kuota gagal:", out, ")")
	}
}

// resetCourses mengembalikan state kelas ke pre-state bersih:
// hapus SEMUA enrollment, enrolled_count=0, quota IF399=5.
func resetCourses() {
	if out := psqlQuery(`DELETE FROM enrollments`); strings.Contains(out, "err") {
		fmt.Println("  (reset hapus enrollments gagal:", out, ")")
	}
	psqlQuery(`UPDATE courses SET enrolled_count = 0, version = version + 1`)
	psqlQuery(`UPDATE courses SET quota = 5 WHERE code = 'IF399'`)
}

// seedSwap men-setup pre-state untuk uji swap: mhs01..20 di IF101,
// mhs21..40 di IF102, lalu perbarui counter.
// Catatan: username di DB adalah "mhs01".."mhs40" (2 digit, zero-padded),
// bukan "mhs001" — token loadtest boleh memakai NNN 3 digit karena API
// memakai id, tapi query seed harus cocok dengan username asli.
func seedSwap() {
	if out := psqlQuery(`INSERT INTO enrollments (course_id, user_id)
		SELECT (SELECT id FROM courses WHERE code='IF101'), u.id
		FROM users u WHERE u.username >= 'mhs01' AND u.username <= 'mhs20'`); strings.Contains(out, "err") {
		fmt.Println("  (seed IF101 gagal:", out, ")")
	}
	if out := psqlQuery(`INSERT INTO enrollments (course_id, user_id)
		SELECT (SELECT id FROM courses WHERE code='IF102'), u.id
		FROM users u WHERE u.username >= 'mhs21' AND u.username <= 'mhs40'`); strings.Contains(out, "err") {
		fmt.Println("  (seed IF102 gagal:", out, ")")
	}
	// enrolled_count harus sesuai baris; tanpa ini IncrementEnrolled
	// (UPDATE bersyarat enrolled_count < quota) tidak tahu kondisi sebenarnya.
	if out := psqlQuery(`UPDATE courses SET enrolled_count = (
		SELECT COUNT(*) FROM enrollments e WHERE e.course_id = courses.id)`); strings.Contains(out, "err") {
		fmt.Println("  (sync enrolled_count gagal:", out, ")")
	}
}

func supervisorConsistency(id int) string {
	count := psqlQuery(fmt.Sprintf(`SELECT supervised_count FROM supervisors WHERE id=%d`, id))
	rows := psqlQuery(fmt.Sprintf(`SELECT COUNT(*) FROM supervisions WHERE supervisor_id=%d`, id))
	if count == rows {
		return fmt.Sprintf("sup%d supervised_count=%s baris=%s -> KONSISTEN", id, count, rows)
	}
	return fmt.Sprintf("sup%d supervised_count=%s baris=%s -> TIDAK KONSISTEN", id, count, rows)
}

// D.3.4: 20 pasang (mhs01..20 di sup1, mhs21..40 di sup2) switch
// berlawanan arah serentak. Diharapkan: 200 OK 40, 0 deadlock, KONSISTEN.
func runSupSwap() {
	tok := *adminTok
	if tok == "" {
		m := helper.NewJWTManager(loadJWTSecret(), "praktikum-backend", 30*time.Minute)
		t, err := m.GenerateAccess(model.User{ID: 2, Username: "hacker", Role: "admin"})
		if err != nil {
			fmt.Fprintln(os.Stderr, "gagal membuat admin token:", err)
			os.Exit(1)
		}
		tok = t
	}

	// Reset: mhs01..20 -> sup1, mhs21..40 -> sup2 (prasyarat antar-run).
	resetSupSwap()

	type swReq struct {
		FromSupervisorID int `json:"from_supervisor_id"`
		ToSupervisorID   int `json:"to_supervisor_id"`
		StudentUserID    int `json:"student_user_id"`
	}

	jobs := make([]struct {
		student int
		from, to int
	}, 40)
	for i := 0; i < 20; i++ {
		jobs[i] = struct {
			student int
			from, to int
		}{11 + i, 1, 2}       // mhs01..20: sup1 -> sup2
		jobs[20+i] = struct {
			student int
			from, to int
		}{31 + i, 2, 1}       // mhs21..40: sup2 -> sup1
	}

	t0 := time.Now()
	tally := fire(40, func(i int) string {
		j := jobs[i]
		body := swReq{FromSupervisorID: j.from, ToSupervisorID: j.to, StudentUserID: j.student}
		r := doReq("POST", fmt.Sprintf("%s/supervisors/switch", *apiBase), tok, body)
		return resultLabel(r)
	})
	elapsed := time.Since(t0)

	fmt.Println("=== MODE: supswap (20 pasang sup1<->sup2 berlawanan) ===")
	for _, k := range sortedKeys(tally) {
		fmt.Printf("  %s: %d\n", k, tally[k])
	}
	c1 := supervisorConsistency(1)
	c2 := supervisorConsistency(2)
	fmt.Println(" ", c1)
	fmt.Println(" ", c2)
	ok := tally["200 OK"]
	deadlock := 0
	for k, v := range tally {
		if strings.Contains(k, "deadline") || strings.Contains(k, "40P01") {
			deadlock += v
		}
	}
	v := "KONSISTEN"
	if ok != 40 || deadlock > 0 || !strings.Contains(c1, "KONSISTEN") || !strings.Contains(c2, "KONSISTEN") {
		v = "TIDAK KONSISTEN"
	}
	fmt.Printf("  VERDICT: %s (200 OK=%d/40, deadlock=%d, <1s=%v)\n",
		v, ok, deadlock, elapsed < time.Second)
	fmt.Printf("  waktu total: %.2fs\n", elapsed.Seconds())
}

// resetSupSwap mengembalikan pre-state: mhs01..20 di sup1, mhs21..40 di sup2.
func resetSupSwap() {
	if out := psqlQuery(`DELETE FROM supervisions WHERE supervisor_id IN (1,2)`); strings.Contains(out, "err") {
		fmt.Println("  (reset supervisions gagal:", out, ")")
	}
	if out := psqlQuery(`UPDATE supervisors SET supervised_count=0 WHERE id IN (1,2)`); strings.Contains(out, "err") {
		fmt.Println("  (reset counter gagal:", out, ")")
	}
	if out := psqlQuery(`INSERT INTO supervisions (supervisor_id, user_id)
		SELECT 1, u.id FROM users u WHERE u.username >= 'mhs01' AND u.username <= 'mhs20'`); strings.Contains(out, "err") {
		fmt.Println("  (seed sup1 gagal:", out, ")")
	}
	if out := psqlQuery(`INSERT INTO supervisions (supervisor_id, user_id)
		SELECT 2, u.id FROM users u WHERE u.username >= 'mhs21' AND u.username <= 'mhs40'`); strings.Contains(out, "err") {
		fmt.Println("  (seed sup2 gagal:", out, ")")
	}
	// Kuota dinaikkan >= 25: tiap baris berisi 20 mahasiswa dan sesaat saat
	// swap tujuan menerima +1 (20 -> 21), jadi quota 3 (default seed) akan
	// melanggar CHECK(supervised_count <= quota) dan counter diam-diam
	// tertinggal 0 -> DecrementSupervised berikutnya jadi -1.
	if out := psqlQuery(`UPDATE supervisors SET
		quota = GREATEST(quota, 25),
		supervised_count = (SELECT COUNT(*) FROM supervisions s WHERE s.supervisor_id = supervisors.id)
		WHERE id IN (1,2)`); strings.Contains(out, "err") {
		fmt.Println("  (reset counter/kuota gagal:", out, ")")
	}
}

// ---------- verdict helpers ----------

func sortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func verdict(tally map[string]int, consistency, expectedCode string, expectOK, expectFull int) {
	ok := tally["201 OK"]
	full := tally[fmt.Sprintf("409 %s", expectedCode)]
	verdictLine := "KONSISTEN"
	if ok != expectOK || full != expectFull || !strings.Contains(consistency, "KONSISTEN") {
		verdictLine = "TIDAK KONSISTEN"
	}
	fmt.Printf("  VERDICT: %s (201 OK=%d/%d, 409=%d/%d)\n",
		verdictLine, ok, expectOK, full, expectFull)
}

func verdictC2(ok201, c409, violation int) {
	v := "KONSISTEN"
	if ok201 != 80 || c409 != 40 || violation > 0 {
		v = "TIDAK KONSISTEN"
	}
	fmt.Printf("  VERDICT: %s (201 OK=%d/80, CREDIT_LIMIT_EXCEEDED=%d/40, violation=%d)\n", v, ok201, c409, violation)
}

func verdictSwap(ok int, elapsed time.Duration) {
	v := "KONSISTEN"
	if ok != 40 || elapsed > time.Second {
		v = "TIDAK KONSISTEN"
	}
	fmt.Printf("  VERDICT: %s (200 OK=%d/40, <1s=%v)\n", v, ok, elapsed < time.Second)
}

var _ = http.DefaultClient // jaga import
