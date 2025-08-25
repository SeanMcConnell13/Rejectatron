package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

var version = "dev"

func clear() {
	switch runtime.GOOS {
	case "windows":
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		_ = cmd.Run()
	default:
		fmt.Print("\033[2J\033[H")
	}
}

func pause(msg string) {
	fmt.Print(msg)
	bufio.NewReader(os.Stdin).ReadString('\n')
}

func menu() string {
	clear()
	fmt.Println("┌─────────────────────────────────────────────┐")
	fmt.Println("│                Rejectatron                  │")
	fmt.Println("│        A loving roast of job hunting        │")
	fmt.Println("├─────────────────────────────────────────────┤")
	fmt.Println("│ 1) Resume Grinder (fake ATS score)          │")
	fmt.Println("│ 2) Rejection Roulette                       │")
	fmt.Println("│ 3) Interview Bingo (5x5)                    │")
	fmt.Println("│ 4) Lightning Interview (60s chaos)          │")
	fmt.Println("│ 5) About / License                          │")
	fmt.Println("│ 0) Exit                                     │")
	fmt.Println("└─────────────────────────────────────────────┘")
	fmt.Print("Choose: ")
	in := bufio.NewReader(os.Stdin)
	choice, _ := in.ReadString('\n')
	return strings.TrimSpace(choice)
}

func about() {
	clear()
	fmt.Println("Rejectatron — version:", version)
	fmt.Println("\nOpen Source: MIT License")
	fmt.Println("Source: github.com/SeanMcConnell13/rejectatron")
	fmt.Println("\nThis is a satire tool. If it gives you a bad score,")
	fmt.Println("just assume you’re overqualified.")
	fmt.Println("\nPress Enter to return to menu.")
	bufio.NewReader(os.Stdin).ReadString('\n')
}

func resumeGrinder() {
	clear()
	fmt.Println("=== Resume Grinder (totally real ATS) ===")
	fmt.Println("Paste your resume text below. End with a single line containing only: END")
	in := bufio.NewReader(os.Stdin)
	var lines []string
	for {
		line, _ := in.ReadString('\n')
		line = strings.TrimRight(line, "\r\n")
		if line == "END" {
			break
		}
		lines = append(lines, line)
	}
	text := strings.ToLower(strings.Join(lines, " "))

	penalties := []string{}
	score := 100

	rules := []struct {
		term     string
		penalty  int
		message  string
	}{
		{"passionate", 7, "Docked 7 points for saying 'passionate' (ATS prefers 'mildly enthused')."},
		{"rockstar", 10, "Docked 10 for 'rockstar'—this is an office, not Coachella."},
		{"ninja", 10, "Docked 10 for 'ninja'—sneaky, but HR saw you."},
		{"synergy", 5, "Minus 5 for 'synergy'—too sticky, not enough impact."},
		{"team player", 4, "Minus 4—everyone is a team player until JIRA loads."},
		{"hard worker", 3, "Minus 3 for 'hard worker'—try 'works medium but smart'."},
		{"detail-oriented", 4, "Minus 4—typo spotted in 'detail-oriented' somewhere."},
		{"ai", 2, "Minus 2—legally required to mention AI; we dock you anyway."},
		{"gpt", 2, "Minus 2 for GPT—our CTO is still mad about a prompt."},
		{"motivated", 3, "Minus 3—'motivated' without coffee is unverified."},
		{ "results-driven", 4, "Minus 4 for 'results-driven'—results should be implied, not declared." },
		{ "self-starter", 4, "Minus 4 for 'self-starter'—batteries apparently not included." },
		{ "guru", 8, "Minus 8 for 'guru'—we don’t hire deities without references." },
		{ "thought leader", 7, "Minus 7 for 'thought leader'—please return the TED mic." },
		{ "visionary", 5, "Minus 5 for 'visionary'—we prefer people who can also see bugs." },
		{ "seasoned", 4, "Minus 4 for 'seasoned'—are you peppered or salted?" },
		{ "leverage", 3, "Minus 3 for 'leverage'—try 'use' before your wrist gets tired." },
		{ "utilize", 3, "Minus 3 for 'utilize'—we recommend the shorter cousin 'use'." },
		{ "stakeholder", 2, "Minus 2 for 'stakeholder'—no vampires were consulted." },
		{ "dynamic", 3, "Minus 3 for 'dynamic'—static resumes also apply." },
		{ "fast-paced", 3, "Minus 3 for 'fast-paced'—we pace ourselves slowly through JIRA." },
		{ "agile", 2, "Minus 2 for 'agile'—our sprint is mostly a light jog." },
		{ "scrum", 2, "Minus 2 for 'scrum'—certified in attending standups, are we?" },
		{ "okr", 2, "Minus 2 for 'OKR'—objectives rejected, key results pending." },
		{ "kpi", 2, "Minus 2 for 'KPI'—key penalty indicator triggered." },
		{ "go-getter", 4, "Minus 4 for 'go-getter'—please return what you got." },
		{ "people person", 4, "Minus 4 for 'people person'—we already suspected you weren’t a wolf." },
		{ "proven track record", 5, "Minus 5 for 'proven track record'—evidence missing from appendix." },
		{ "problem solver", 3, "Minus 3 for 'problem solver'—introduce us to a problem you didn’t create." },
		{ "team-oriented", 3, "Minus 3 for 'team-oriented'—orientation complete; team still lost." },
		{ "references available upon request", 6, "Minus 6—mysterious references behind a velvet rope." },
		{ "responsible for", 4, "Minus 4 for 'responsible for'—verbs want action, not custody." },
		{ "duties included", 4, "Minus 4—'duties included' sounds like chores, not impact." },
		{ "objective", 5, "Minus 5 for an 'objective' section—1998 called; it wants its header back." },
		{ "curriculum vitae", 3, "Minus 3 for 'curriculum vitae'—the ATS only speaks Resume-ish." },
		{ "hobbies", 3, "Minus 3 for 'hobbies'—unless one is fixing our build, omit." },
		{ "interests", 3, "Minus 3 for 'interests'—ATS prefers interests in employment." },
		{ "relocation", 2, "Minus 2 for 'relocation'—we relocate feelings, not people." },
		{ "salary", 5, "Minus 5 for 'salary'—you said the quiet part out loud." },
		{ "microsoft office", 4, "Minus 4 for 'Microsoft Office'—advanced in Clippy, are we?" },
		{ "proficient in microsoft office", 5, "Minus 5—proficient in 2007; penalized in 2025." },
		{ "photoshop", 2, "Minus 2 for 'Photoshop'—we’ll edit the offer in post." },
		{ "zoom", 2, "Minus 2 for 'Zoom'—we’re all proficient; our souls are not." },
		{ "slack", 2, "Minus 2 for 'Slack'—we too can send GIFs at work." },
		{ "detail oriented", 4, "Minus 4—'detail oriented' missing its hyphen; gotcha." },
		{ "passion", 3, "Minus 3 for 'passion'—HR flagged it as flammable content." },
		{ "thought-leading", 6, "Minus 6—no leading thoughts without followers." },
		{ "synergies", 5, "Minus 5 for 'synergies'—pluralized jargon, pluralized penalties." },
		{ "ninja rockstar", 12, "Minus 12 combo—'ninja rockstar' triggers the manager alarm." },
		{ "cloud-first", 3, "Minus 3 for 'cloud-first'—we prefer rain-last." },
		{ "best-in-class", 4, "Minus 4 for 'best-in-class'—class dismissed." },
		{ "world-class", 4, "Minus 4 for 'world-class'—passport not checked." },
		{ "bleeding edge", 5, "Minus 5—please apply pressure to bleeding edge." },
		{ "disrupt", 4, "Minus 4 for 'disrupt'—chairs were comfy before you arrived." },
		{ "game changer", 4, "Minus 4 for 'game changer'—the game refused to change." },
		{ "outside the box", 4, "Minus 4—box located; you’re still in it." },
		{ "wear many hats", 4, "Minus 4—hat collection admired, role clarity not." },
		{ "jack of all trades", 5, "Minus 5—master of none clause invoked." },
		{ "fast learner", 3, "Minus 3—fast learner; faster penalty." },
		{ "excellent communication skills", 4, "Minus 4—please communicate fewer clichés." },
		{ "work under pressure", 3, "Minus 3—pressure applied; results pending." },
		{ "detail oriented.", 4, "Minus 4—still missing the hyphen; period doesn’t help." },

	}

	for _, r := range rules {
		count := strings.Count(text, r.term)
		if count > 0 {
			pen := r.penalty * count
			score -= pen
			penalties = append(penalties, fmt.Sprintf("%s (x%d)", r.message, count))
		}
	}

	if len(text) < 400 {
		score -= 8
		penalties = append(penalties, "Minus 8 for brevity—ATS fears concise humans.")
	}
	if !strings.Contains(text, "linkedin") {
		score -= 5
		penalties = append(penalties, "Minus 5—no LinkedIn link; how will we stalk you?")
	}
	if strings.Count(text, "@") == 0 {
		score -= 5
		penalties = append(penalties, "Minus 5—no email detected; carrier pigeon assumed.")
	}

	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	clear()
	fmt.Println("=== Results ===")
	fmt.Printf("ATS Score: %d/100\n\n", score)
	if len(penalties) == 0 {
		fmt.Println("Clean sheet! ATS is confused but impressed.")
	} else {
		for _, p := range penalties {
			fmt.Println("•", p)
		}
	}
	fmt.Println("\nTip: This is parody. You are glorious. Keep shipping.")
	pause("\nPress Enter to return to menu...")
}

func rejectionRoulette() {
	clear()
	fmt.Println("=== Rejection Roulette ===")
	reasons := []string{
		"Our budget evaporated into a mysterious 'platform migration'.",
		"We loved you but need 9–11 years of Kubernetes… for a 2-year-old cluster.",
		"Culture add? Absolutely. Culture budget? Not so much.",
		"We went with an internal candidate named Nep O. Tism.",
		"We pivoted to Web3 for a week and then shut down hiring forever.",
		"Your resume was great, but ATS rejected your font’s vibe.",
		"The hiring manager left to start a mushroom farm. Truly.",
		"We need someone with 15 years of experience in our new tool.",
		"We confused your resume with a PDF manual and filed it under 'printers'.",
		"We hired a consultant to improve the process; phase one: stop hiring.",
		"We loved your vibe, but the CEO’s tarot card said ‘The Fool’ today.",
		"Our ATS misread your résumé as a Chili’s menu, and we went with fajitas instead.",
		"During the panel, you blinked in Morse code for ‘help.’ Compliance flagged it.",
		"We needed someone fluent in Kubernetes *and* Gregorian chant.",
		"Recruiter spilled LaCroix on their laptop; your profile was the only one unsaved.",
		"We had an all-hands about culture and accidentally deleted headcount.",
		"Your résumé was printed double-sided. We only read page one.",
		"The VP said you reminded them of their ex. In a bad way.",
		"We moved the position offshore. To the moon.",
		"The hiring committee pivoted to goats. Actual goats.",
		"Offer was ready, but Finance spent the budget on beanbags and a neon sign.",
		"Your cover letter was too sincere. We’re allergic.",
		"We did a vibe check with the office plant. It wilted.",
		"The CTO thought your GitHub avatar was ‘too confrontational.’",
		"Our AI recruiter mistook your résumé for a phishing attempt.",
		"Apparently your astrological sign is ‘Not a Fit.’",
		"Leadership mandated all new hires be named Kyle. Sorry.",
		"Your skills matched perfectly, but our vibes did not.",
		"Offer got lost in the blockchain. It’s immutable.",
		"We loved you, but Marketing wanted someone ‘more memeable.’",
		"Your résumé had bullet points. Our ATS is a pacifist.",
		"Your references ghosted us… literally, they haunt the office now.",
		"We swapped stacks mid-interview. Now we only hire cobolists.",
		"VP of People said: ‘We already have enough people.’",
		"The role was re-scoped into an unpaid internship for the CFO’s nephew.",
		"You nailed the interview, but our Slack poll voted for bagels instead.",
		"The recruiter forwarded your résumé to their spam folder by instinct.",
		"We need someone with 10+ years of experience… in 2026 technology.",
		"Your answer about teamwork conflicted with our policy of silent suffering.",
		"We replaced this job with a Discord bot named Carl.",

	}
	in := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("[Enter] spin  |  [q] back: ")
		ch, _ := in.ReadString('\n')
		if strings.TrimSpace(ch) == "q" {
			return
		}
		fmt.Println("→", reasons[rand.Intn(len(reasons))])
	}
}

// --- Bingo helpers -----------------------------------------------------------

func truncate(s string, max int) string {
	if len(s) > max {
		if max <= 3 {
			return s[:max]
		}
		return s[:max-3] + "..."
	}
	return s
}

func printBingoCard(title string, card []string) {
	const cellW = 22 // inner width of each cell (tweak if you like)
	border := "+" + strings.Repeat(strings.Repeat("-", cellW+2)+"+", 5)

	center := func(s string, width int) string {
		if len(s) >= width {
			return s
		}
		left := (width - len(s)) / 2
		right := width - len(s) - left
		return strings.Repeat(" ", left) + s + strings.Repeat(" ", right)
	}

	clear()
	fmt.Println(center("🎯 "+title+" 🎯", 5*(cellW+3)+1))
	fmt.Println(border)
	for r := 0; r < 5; r++ {
		fmt.Print("|")
		for c := 0; c < 5; c++ {
			cell := truncate(card[r*5+c], cellW)
			fmt.Printf(" %-*s |", cellW, cell)
		}
		fmt.Println()
		fmt.Println(border)
	}
	fmt.Println("* ‘Competitive’ vs who? Unclear.")
}

// --- Improved Interview Bingo -----------------------------------------------

func interviewBingo() {
	clear()
	fmt.Println("=== Interview Bingo (5×5) ===\n")

	pool := []string{
		"Like a family",
		"We move fast",
		"Work hard/play hard",
		"Greenfield soon",
		"Legacy but charming",
		"Wear many hats",
		"We’re scrappy",
		"Unlimited visibility",
		"Impactful role",
		"Ambiguous requirements",
		"High ownership",
		"We’re iterating",
		"Hypergrowth",
		"Lean team",
		"Best practices incoming",
		"Flexible hours",
		"On-call sometimes",
		"We value autonomy",
		"Great culture",
		"Competitive pay*",
		"Roadmap evolving",
		"Technical debt (manageable)",
		"Blameless postmortems",
		"Flat org",
		"Startup mindset",
		// extras you added
		"Family vibe",
		"We’re still figuring out pay bands",
		"Flat hierarchy*",
		"Unlimited PTO (but…)",
		"We’re like a startup inside a big company",
		"Cross-functional synergies",
		"Always be hustling",
		"Fail fast",
		"Move fast, break hearts",
		"Radical transparency (selectively)",
		"OKRs evolving",
		"Lean but mighty",
		"Do more with less",
		"Shadow IT",
		"Single source of truth (Google Sheet)",
		"Thought leadership opportunity",
		"Continuous improvement loop",
		"360-degree feedback",
		"We’re in stealth mode (still)",
		"AI-powered everything",
		"Data-driven decisions (sometimes)",
		"We reward grit",
		"Bring your whole self (just not loudly)",
		"Path to leadership unclear",
		"Exciting reorg coming",
		"Agile-ish",
		"Collaboration is our superpower",
		"Impact over output",
		"Work-life balance (ish)",
		"Legacy code we ‘cherish’",
	}

	// shuffle and pick 25 unique cells
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	card := append([]string{}, pool[:25]...)
	card[12] = "[ FREE SPACE ]"

	printBingoCard("INTERVIEW BINGO", card)
	pause("\nPress Enter to return to menu...")
}


type qna struct {
	Q string
	A []string
	R int // index of the correct answer in A
}

var questionBank = []qna{
	{"How do you handle ambiguous requirements?",
		[]string{"Clarify & iterate", "Panic", "Make a meme", "Ship vibes"}, 0},
	{"What’s your approach to tests?",
		[]string{"Unit-first", "Only in prod", "None", "Tweet about them"}, 0},
	{"Preferred incident comms?",
		[]string{"Clear channel + roles", "Haikus", "Carrier pigeons", "None"}, 0},
	{"How do you learn a new stack quickly?",
		[]string{"Docs + small project", "Pray", "Buy a course, never watch", "Ask ChatGPT only"}, 0},
	{"What does ‘ownership’ mean?",
		[]string{"Do what’s needed", "File a ticket", "Blame ops", "Ask for permission always"}, 0},
	{"When on-call wakes you at 3am, you…",
		[]string{"Stabilize first, postmortem later", "Add logging for fun", "Blame front-end", "Go back to bed"}, 0},
	{"You join a legacy codebase. First move?",
		[]string{"Add tests around hot paths", "Rewrite everything", "Rename all variables 'data'", "Delete CI"}, 0},
	{"A teammate proposes risky change Friday 4pm?",
		[]string{"Defer to Monday + plan rollback", "Ship it live", "Open Slack thread and vanish", "Approve from phone"}, 0},
	{"Metrics look great, users complain. You…",
		[]string{"Talk to users + trace end-to-end", "Tune dashboards prettier", "Ignore—metrics never lie", "Blame Wi-Fi"}, 0},
	{"Prod bug can’t be reproduced locally. Next?",
		[]string{"Capture prod repro data safely", "Guess randomly", "Reboot everything", "Blame timezone"}, 0},
	{"Roadmap vs. discovery conflict?",
		[]string{"Timebox discovery + adjust plan", "Ignore discovery", "Cancel roadmap", "Hold 19 meetings"}, 0},
	{"How to reduce flaky tests?",
		[]string{"Stabilize env + isolate side effects", "Mark all as skipped", "Retry x100", "Delete CI"}, 0},
	{"Approach to code reviews?",
		[]string{"Kind, specific, actionable", "Nitpick commas only", "LGTM to everything", "Delay 3 days"}, 0},
	{"How to share knowledge best?",
		[]string{"Docs + examples + office hours", "Secret Notion", "GIFs only", "Oral tradition"}, 0},
	{"Tech debt policy?",
		[]string{"Track + pay it down consistently", "Brag about it", "Ignore until rewrite", "Spreadsheet theater"}, 0},
	{"Security report lands mid-sprint?",
		[]string{"Triage severity + patch fast", "Forward to Legal", "Hide it", "Tweet it"}, 0},
	{"You disagree with product on scope.",
		[]string{"Align on outcomes, propose options", "Escalate immediately", "Passive-agree", "Ship a surprise"}, 0},
	{"Estimate unknown work?",
		[]string{"Spike then refine estimate", "Pick a vibe number", "Infinity", "‘Two weeks’"}, 0},
	{"Remote team health check?",
		[]string{"Async updates + explicit norms", "Add more meetings", "Turn cameras on forever", "Mandatory memes only"}, 0},
	{"Incident learning culture?",
		[]string{"Blameless postmortems + actions", "Name and shame", "Delete logs", "Hire a wizard"}, 0},
	{"Rollout risky feature?",
		[]string{"Feature flags + canaries", "Big bang deploy", "YOLO Fridays", "Copy to prod manually"}, 0},
	{"Monitoring philosophy?",
		[]string{"SLOs + alerts on symptoms", "Everything to email", "Pager on INFO logs", "No monitors, just vibes"}, 0},
	{"Handling flaky third-party API?",
		[]string{"Retries, circuit breakers, caching", "Pray", "Ban all vendors", "Thread.sleep(50000)"}, 0},
	{"Data migration approach?",
		[]string{"Backups + dry runs + rollback plan", "Run once in prod", "CSV by hand", "Hope"}, 0},
	{"Managing priorities?",
		[]string{"Value vs. effort tradeoffs visible", "Whoever yells loudest", "Calendar Tetris", "Ignore tickets"}, 0},
	{"Designing for scale?",
		[]string{"Measure, model, load test", "Bigger EC2", "Hope CDN", "Monoliths forever"}, 0},
	{"API versioning stance?",
		[]string{"Versioned + backward compatible", "Breaking master", "Inline TODOs", "Return 200 always"}, 0},
	{"How do you mentor juniors?",
		[]string{"Pairing + feedback + paths", "Assign chores", "Gatekeep", "Send memes"}, 0},
	{"What’s ‘done’?",
		[]string{"Shipped, tested, monitored, documented", "Build passed", "Merged to main", "It compiles"}, 0},
}

// shuffleAnswers returns a new slice with answers shuffled and the updated correct index.
func shuffleAnswers(a []string, correct int) ([]string, int) {
	idxs := rand.Perm(len(a))
	out := make([]string, len(a))
	newCorrect := 0
	for i, src := range idxs {
		out[i] = a[src]
		if src == correct {
			newCorrect = i
		}
	}
	return out, newCorrect
}

func buildQuiz(bank []qna, n int) []qna {
	if n > len(bank) {
		n = len(bank)
	}
	perm := rand.Perm(len(bank))[:n]
	quiz := make([]qna, 0, n)
	for _, i := range perm {
		q := bank[i]
		shuffled, right := shuffleAnswers(q.A, q.R)
		q.A = shuffled
		q.R = right
		quiz = append(quiz, q)
	}
	return quiz
}


func lightningInterview() {
	clear()
	fmt.Println("=== Lightning Interview ===")
	fmt.Println("You have ~60 seconds. Pick answers quickly; they barely matter (just like real life).")
	pause("Press Enter to begin...")

	const questionCount = 6             // tweak for length/replayability
	const totalSeconds = 65             // hard stop
	qs := buildQuiz(questionBank, questionCount)

	score := 0
	start := time.Now()
	in := bufio.NewReader(os.Stdin)

Loop:
	for i, q := range qs {
		clear()
		elapsed := time.Since(start).Seconds()
		remaining := int(totalSeconds - elapsed)
		if remaining <= 0 {
			fmt.Println("Time! Recruiter: “We’ll be in touch.”")
			break
		}
		fmt.Printf("Q%d/%d  (%ds left)\n%s\n", i+1, len(qs), remaining, q.Q)
		for idx, a := range q.A {
			fmt.Printf("  %d) %s\n", idx+1, a)
		}
		fmt.Print("Answer (1-4, or 'q' to bail): ")
		line, _ := in.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "q" {
			break Loop
		}
		var choice int = -1
		switch line {
		case "1", "2", "3", "4":
			choice = int(line[0]-'1')
		default:
			// treat invalid as skip; don’t penalize, just move on
			continue
		}
		if choice == q.R {
			score++
		}
	}

	clear()
	verdicts := []string{
		"Verdict: ‘Strong Maybe.’",
		"Verdict: ‘We’ll circle back.’",
		"Verdict: ‘Great culture add… in Q4.’",
		"Verdict: ‘Team loves you; budget doesn’t.’",
		"Verdict: ‘Offer pending… alignment ritual.’",
	}
	fmt.Printf("You answered %d/%d our way.\n%s\n", score, len(qs), verdicts[rand.Intn(len(verdicts))])
	pause("\nPress Enter to return to menu...")
}


func main() {
	rand.Seed(time.Now().UnixNano())
	for {
		switch menu() {
		case "1":
			resumeGrinder()
		case "2":
			rejectionRoulette()
		case "3":
			interviewBingo()
		case "4":
			lightningInterview()
		case "5":
			about()
		case "0":
			clear()
			fmt.Println("May your inbox be recruiter-rich. 🫡")
			return
		default:
			continue
		}
	}
}
