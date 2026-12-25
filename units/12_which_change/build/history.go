package main

// edit changes one file. Without old, the file gets the text new. Without both,
// it is deleted.
type edit struct {
	file, old, new string
	to             string // a new name for the file
}

type commit struct {
	date, author, message string
	tag                   string // for this commit
	edits                 []edit
}

const (
	ines  = "Ines"
	bram  = "Bram"
	yusuf = "Yusuf"
)

const (
	index   = "content/index.txt"
	lessons = "content/lessons.txt"
	courses = "content/courses.txt"
	form    = "content/form.txt"
	concert = "content/concerts.txt"
	contact = "content/contact.txt"
)

const programText = `// Command site makes the pages in public/ from the texts in content/.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	files, err := filepath.Glob("content/*.txt")
	if err != nil {
		stop(err)
	}
	if err := os.MkdirAll("public", 0o755); err != nil {
		stop(err)
	}
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			stop(err)
		}
		name := strings.TrimSuffix(filepath.Base(file), ".txt") + ".html"
		if err := os.WriteFile(filepath.Join("public", name), []byte(page(string(text))), 0o644); err != nil {
			stop(err)
		}
	}
	fmt.Println(len(files), "pages in public/")
}

func stop(err error) {
	fmt.Fprintln(os.Stderr, "site:", err)
	os.Exit(1)
}
`

const pageText = `package main

import (
	"html"
	"strings"
)

// page makes a page from a text. The first line is the title.
func page(text string) string {
	title, body, _ := strings.Cut(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var b strings.Builder
	b.WriteString("<!doctype html>\n<title>" + html.EscapeString(title) + "</title>\n")
	b.WriteString("<h1>" + html.EscapeString(title) + "</h1>\n")
	for _, part := range strings.Split(strings.TrimSpace(body), "\n\n") {
		b.WriteString("<p>" + links(html.EscapeString(part)) + "</p>\n")
	}
	return b.String()
}
`

const linkText = `package main

import "regexp"

var link = regexp.MustCompile(` + "`" + `\[([^\]]+)\]\(([^)]+)\)` + "`" + `)

// links turns [words](address) into a link.
func links(text string) string {
	return link.ReplaceAllString(text, ` + "`" + `<a href="$2">$1</a>` + "`" + `)
}
`

var history = []commit{
	{"2026-01-12T10:05:00", ines, "The site of the school, with our own small program", "", []edit{
		{file: ".gitignore", new: "public/\n"},
		{file: "go.mod", new: "module example.org/site\n\ngo 1.22\n"},
		{file: "main.go", new: programText},
		{file: "page.go", new: pageText},
		{file: "links.go", new: linkText},
		{file: index, new: "Quay Lane Music School\nWe teach children and adults, beginners and others.\n\n[Lessons](lessons.html)\n\n[Concerts](concerts.html)\n\n[Contact](contact.html)\n"},
		{file: lessons, new: "Lessons\nPiano, violin, guitar and drums. One lesson takes 30 or 45 minutes.\n\nYou can try it first. A trial lesson costs nothing.\n\n[Sign up for a trial lesson](form.html#trial)\n"},
		{file: form, new: "Form\nPlease write to office@example.org with your name and your instrument.\n\nA trial lesson: say which afternoon suits you.\n"},
		{file: concert, new: "Concerts\nWinter concert: 30 January, 18:00, in the old fire station.\n"},
		{file: contact, new: "Contact\nQuay Lane 7, second floor. The bell is broken, please knock.\n"},
	}},
	{"2026-01-19T09:12:00", bram, "The bell works again", "", []edit{
		{file: contact, old: " The bell is broken, please knock.", new: ""},
	}},
	{"2026-02-02T17:40:00", ines, "The winter concert is over", "", []edit{
		{file: concert, old: "Winter concert: 30 January, 18:00, in the old fire station.", new: "Spring concert: 24 April, 18:00, in the old fire station."},
	}},
	{"2026-03-02T11:30:00", ines, "Prices for 2026", "march", []edit{
		{file: lessons, old: "One lesson takes 30 or 45 minutes.", new: "A lesson of 30 minutes costs 24, one of 45 minutes 33."},
	}},
	{"2026-03-05T15:02:00", bram, "New teacher for the drums", "", []edit{
		{file: lessons, old: "Piano, violin, guitar and drums.", new: "Piano, violin and guitar. Drums with Malu, new since March."},
	}},
	{"2026-03-09T09:20:00", yusuf, "Say which language the pages are in", "", []edit{
		{file: "page.go", old: `<!doctype html>\n<title>`, new: `<!doctype html>\n<html lang=\"en\">\n<title>`},
	}},
	{"2026-03-10T14:11:00", ines, "Opening hours of the office", "", []edit{
		{file: contact, old: "second floor.", new: "second floor. The office is open from 14:00 to 18:00."},
	}},
	{"2026-03-16T10:45:00", ines, "Call the page Courses\n\nThe orchestra and the choir are on it now, and they are not lessons.\n", "", []edit{
		{file: lessons, old: "Lessons\nPiano", new: "Courses\nPiano", to: courses},
		{file: courses, old: "You can try it first.", new: "Orchestra on Tuesday, choir on Thursday, both at 19:00.\n\nYou can try it first."},
		{file: index, old: "[Lessons](lessons.html)", new: "[Courses](courses.html)"},
	}},
	{"2026-03-18T16:30:00", bram, "Parking", "", []edit{
		{file: contact, old: "18:00.\n", new: "18:00.\n\nPlease do not park in front of the bakery.\n"},
	}},
	{"2026-03-23T09:05:00", yusuf, "Read the pages on a phone", "", []edit{
		{file: "page.go", old: `<html lang=\"en\">\n`, new: `<html lang=\"en\">\n<meta name=\"viewport\" content=\"width=device-width\">\n`},
	}},
	{"2026-03-26T13:50:00", ines, "The choir needs tenors", "", []edit{
		{file: courses, old: "both at 19:00.", new: "both at 19:00. The choir would like more tenors."},
	}},
	{"2026-03-30T10:10:00", ines, "Friendlier words for the trial lesson", "", []edit{
		{file: courses, old: "You can try it first. A trial lesson costs nothing.", new: "Not sure yet? The first lesson is on us."},
		{file: courses, old: "[Sign up for a trial lesson]", new: "[Book your first lesson]"},
	}},
	{"2026-04-02T15:15:00", bram, "Closed over Easter", "", []edit{
		{file: index, old: "beginners and others.\n", new: "beginners and others.\n\nThe school is closed until 12 April.\n"},
	}},
	{"2026-04-07T08:58:00", yusuf, "The program for the spring concert", "", []edit{
		{file: concert, old: "fire station.\n", new: "fire station.\n\nThe orchestra plays Grieg, the beginners play what they like.\n"},
	}},
	{"2026-04-13T09:01:00", bram, "Open again", "", []edit{
		{file: index, old: "The school is closed until 12 April.\n\n", new: ""},
	}},
	{"2026-04-14T17:55:00", yusuf, "Put a menu on each page", "", []edit{
		{file: "page.go", old: "\tfor _, part := range", new: "\tb.WriteString(menu())\n\tfor _, part := range"},
	}},
	{"2026-04-15T10:20:00", ines, "The concert starts at 18:30", "", []edit{
		{file: concert, old: "24 April, 18:00", new: "24 April, 18:30"},
	}},
	{"2026-04-15T16:05:00", bram, "Lost: one blue scarf", "", []edit{
		{file: contact, old: "bakery.\n", new: "bakery.\n\nA blue scarf waits for its owner in the office.\n"},
	}},
	{"2026-04-16T09:10:00", yusuf, "Add the file with the menu\n\nI forgot it on Tuesday.\n", "", []edit{
		{file: "menu.go", new: `package main

// menu is the line with the links to all pages.
func menu() string {
	return links("<p>[Home](index.html) [Courses](courses.html) [Concerts](concerts.html) [Contact](contact.html)</p>\n")
}
`},
	}},
	{"2026-04-20T11:11:00", ines, "Tickets for the concert", "", []edit{
		{file: concert, old: "what they like.\n", new: "what they like.\n\nNo tickets, but a hat at the door.\n"},
	}},
	{"2026-04-27T10:00:00", ines, "Thank you for a full fire station", "", []edit{
		{file: concert, old: "Spring concert: 24 April, 18:30, in the old fire station.\n\nThe orchestra plays Grieg, the beginners play what they like.\n\nNo tickets, but a hat at the door.\n", new: "Thank you for a full fire station on 24 April! The next concert is in July.\n\n[Pictures](pictures.html)\n"},
		{file: "content/pictures.txt", new: "Pictures\nThe pictures of the spring concert hang in the office.\n"},
	}},
	{"2026-05-04T14:25:00", bram, "The scarf has gone home", "", []edit{
		{file: contact, old: "\nA blue scarf waits for its owner in the office.\n", new: ""},
	}},
	{"2026-05-11T09:35:00", ines, "The pictures are down again", "", []edit{
		{file: "content/pictures.txt"},
	}},
	{"2026-05-12T18:20:00", yusuf, "Repair what Ms Oduya wrote about\n\nThe concert page still pointed to the pictures, and they are down. If there\nis no such page, it is plain text from now on.\n", "", []edit{
		{file: "links.go", old: "import \"regexp\"", new: "import (\n\t\"os\"\n\t\"regexp\"\n\t\"strings\"\n)"},
		{file: "links.go", old: "// links turns [words](address) into a link.\nfunc links(text string) string {\n\treturn link.ReplaceAllString(text, `<a href=\"$2\">$1</a>`)\n}\n",
			new: "// links turns [words](address) into a link, if there is such a page.\nfunc links(text string) string {\n\treturn link.ReplaceAllStringFunc(text, func(found string) string {\n\t\tparts := link.FindStringSubmatch(found)\n\t\twords, address := parts[1], parts[2]\n\t\tif _, err := os.Stat(\"content/\" + strings.TrimSuffix(address, \".html\") + \".txt\"); err != nil {\n\t\t\treturn words\n\t\t}\n\t\treturn `<a href=\"` + address + `\">` + words + `</a>`\n\t})\n}\n"},
	}},
	{"2026-05-18T10:40:00", ines, "Summer concert", "", []edit{
		{file: concert, old: "The next concert is in July.", new: "The summer concert is on 3 July, 19:00, in the park."},
	}},
	{"2026-05-21T15:33:00", bram, "The office is open on Friday, too", "", []edit{
		{file: contact, old: "from 14:00 to 18:00.", new: "from 14:00 to 18:00, on Friday until 16:00."},
	}},
	{"2026-06-01T09:15:00", ines, "Prices for the autumn", "", []edit{
		{file: courses, old: "costs 24, one of 45 minutes 33.", new: "costs 25, one of 45 minutes 35."},
	}},
	{"2026-06-08T17:10:00", yusuf, "Put the year at the end of each page", "", []edit{
		{file: "page.go", old: "\treturn b.String()", new: "\tb.WriteString(\"<p>Quay Lane Music School, 2026</p>\\n\")\n\treturn b.String()"},
	}},
	{"2026-06-15T12:00:00", bram, "Malu teaches the big drum, too", "", []edit{
		{file: courses, old: "new since March.", new: "from the small one to the big one."},
	}},
	{"2026-06-22T10:30:00", ines, "If it rains on 3 July", "", []edit{
		{file: concert, old: "in the park.", new: "in the park. If it rains, in the fire station."},
	}},
	{"2026-07-06T09:45:00", ines, "It did not rain", "", []edit{
		{file: concert, old: "The summer concert is on 3 July, 19:00, in the park. If it rains, in the fire station.", new: "The summer concert was in the park, and it did not rain."},
	}},
	{"2026-07-13T16:20:00", bram, "Closed in August", "", []edit{
		{file: contact, old: "until 16:00.", new: "until 16:00. It is closed in August."},
	}},
	{"2026-08-31T10:00:00", ines, "Open again after the summer", "", []edit{
		{file: contact, old: " It is closed in August.", new: ""},
	}},
}
