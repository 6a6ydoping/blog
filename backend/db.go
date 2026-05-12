package main

import (
	"context"
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var database *sql.DB

func initDB(path string) error {
	var err error
	database, err = sql.Open("sqlite", path+"?_journal=WAL&_timeout=5000")
	if err != nil {
		return err
	}
	if err := migrate(); err != nil {
		return err
	}
	return seed()
}

func migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS posts (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			slug       TEXT    UNIQUE NOT NULL,
			title      TEXT    NOT NULL,
			excerpt    TEXT    NOT NULL DEFAULT '',
			content    TEXT    NOT NULL DEFAULT '',
			category   TEXT    NOT NULL DEFAULT 'progress',
			date       TEXT    NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS quotes (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			text       TEXT NOT NULL,
			author     TEXT NOT NULL DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS settings (
			key        TEXT PRIMARY KEY,
			value      TEXT NOT NULL DEFAULT '',
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`INSERT OR IGNORE INTO settings (key, value) VALUES ('about', '')`,
	}
	for _, s := range stmts {
		if _, err := database.Exec(s); err != nil {
			return err
		}
	}
	return nil
}

func seed() error {
	ctx := context.Background()

	var postCount int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM posts`).Scan(&postCount); err != nil {
		return err
	}
	if postCount == 0 {
		log.Println("seeding initial posts…")
		seedPosts := []PostInput{
			{
				Slug:     "starting-this-journal",
				Title:    "Starting this journal",
				Category: "progress",
				Date:     "2026-05-12",
				Excerpt:  "Every master was once a beginner. This is where I document the journey.",
				Content: `Every master was once a beginner. Every pro was once an amateur.

I decided to start this site to track my growth — in code, sport, knowledge, and mindset.

**What I plan to log here:**
- Weekly progress updates
- Books and articles I finish
- Basketball sessions and stats
- Quotes that hit different
- Hours at the office and what I shipped

The goal is simple: get 1% better every day. If I do that for a year, I'll be 37x better than I am today.

Let's go.`,
			},
			{
				Slug:     "on-discipline",
				Title:    "On discipline",
				Category: "quotes",
				Date:     "2026-05-10",
				Excerpt:  `"Discipline is choosing between what you want now and what you want most." — Abraham Lincoln`,
				Content: `"Discipline is choosing between what you want now and what you want most."
— Abraham Lincoln

This one lives rent-free in my head. Every time I want to skip a workout or cut corners on code review, I come back to this.

The short-term vs long-term tension is real. But the people who win are the ones who consistently choose the future version of themselves over the current comfort.`,
			},
			{
				Slug:     "basketball-week-1",
				Title:    "Basketball — Week 1 log",
				Category: "sport",
				Date:     "2026-05-08",
				Excerpt:  "3 sessions this week. Working on my left hand and defensive footwork.",
				Content: `**Sessions this week:** 3
**Total court time:** ~4.5 hours

**What I worked on:**
- Left-hand dribbling drills (still weak, needs daily reps)
- Defensive slide footwork — staying low is hard when tired
- Mid-range pull-up from the elbow

**Wins:**
- Hit 8/10 free throws in the last session (personal best lately)
- Stayed composed in a 5v5 run, didn't force shots

**Next week focus:** Ball handling under pressure, off-hand layups.`,
			},
			{
				Slug:     "atomic-habits-review",
				Title:    "Atomic Habits — James Clear",
				Category: "books",
				Date:     "2026-05-05",
				Excerpt:  "Finished it. The 1% better every day idea is now part of how I think.",
				Content: `**Rating:** 9/10
**Finished:** May 5, 2026

The core idea: you don't rise to the level of your goals, you fall to the level of your systems.

**Key takeaways for me:**
- Identity-based habits ("I am a reader") beat outcome-based ones ("I want to read more")
- Make good habits obvious, attractive, easy, satisfying
- The Plateau of Latent Potential — results lag behind inputs. Keep going.
- Habit stacking: attach new habits to existing ones

**What I'm applying:**
- After I make coffee → I read 10 pages
- After I sit at my desk → I write one line in this journal
- After basketball → I stretch for 10 minutes`,
			},
			{
				Slug:     "work-week-may-2",
				Title:    "Work log — May week 2",
				Category: "work",
				Date:     "2026-05-11",
				Excerpt:  "Shipped the payment reconciliation service. 43 hours in the office this week.",
				Content: `**Hours in office:** 43
**Week:** May 5–11, 2026

**Shipped:**
- Payment reconciliation microservice in Go (finally done after 3 weeks)
- Integrated with Kafka for event streaming
- Wrote load tests — handles 12k req/s on current hardware

**In progress:**
- Reviewing PR for the new auth middleware
- Performance investigation on the reporting DB queries (slow at scale)

**Learned:**
- Go's sync.Pool can dramatically reduce GC pressure for high-throughput services
- Context propagation patterns I'd been doing slightly wrong for 2 years

**Next week:**
- Start the new card processing module
- Pair session with junior dev on Tuesday`,
			},
		}
		for _, p := range seedPosts {
			_, err := database.ExecContext(ctx,
				`INSERT OR IGNORE INTO posts (slug, title, excerpt, content, category, date) VALUES (?, ?, ?, ?, ?, ?)`,
				p.Slug, p.Title, p.Excerpt, p.Content, p.Category, p.Date,
			)
			if err != nil {
				return err
			}
		}
	}

	var quoteCount int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM quotes`).Scan(&quoteCount); err != nil {
		return err
	}
	if quoteCount == 0 {
		log.Println("seeding initial quotes…")
		seedQuotes := []QuoteInput{
			{Text: "Discipline is choosing between what you want now and what you want most.", Author: "Abraham Lincoln"},
			{Text: "You don't rise to the level of your goals, you fall to the level of your systems.", Author: "James Clear"},
			{Text: "Hard choices, easy life. Easy choices, hard life.", Author: "Jerzy Gregorek"},
			{Text: "The man who moves a mountain begins by carrying away small stones.", Author: "Confucius"},
		}
		for _, q := range seedQuotes {
			_, err := database.ExecContext(ctx, `INSERT INTO quotes (text, author) VALUES (?, ?)`, q.Text, q.Author)
			if err != nil {
				return err
			}
		}
	}

	var aboutVal string
	if err := database.QueryRowContext(ctx, `SELECT value FROM settings WHERE key='about'`).Scan(&aboutVal); err != nil {
		return err
	}
	if aboutVal == "" {
		bio := `I'm a Senior Golang Developer at KMF Bank in Almaty, Kazakhstan. My day-to-day is building reliable, high-performance backend systems — microservices, event-driven architecture, the kind of infrastructure that has to just work.

Outside of work, I play basketball, read as much as I can, and collect quotes that push me to think differently. I believe the best version of yourself is built slowly, through consistent daily effort.

This site is my journal. I log my progress in code, sport, and life — to stay accountable, to reflect, and to document the journey of getting better every single day.`
		_, err := database.ExecContext(ctx, `UPDATE settings SET value=? WHERE key='about'`, bio)
		if err != nil {
			return err
		}
	}

	return nil
}
