package command_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const examples = "../../docs/examples"

// copied puts an example with all its files into a new folder.
func copied(t *testing.T, name string) string {
	t.Helper()
	folder := t.TempDir()
	if err := os.CopyFS(folder, os.DirFS(filepath.Join(examples, name))); err != nil {
		t.Fatal(err)
	}
	return folder
}

// put changes one piece of a file, which has to stand there exactly once, and gives the whole text.
func put(t *testing.T, folder, file, old, with string) string {
	t.Helper()
	path := filepath.Join(folder, file)
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(text), old) != 1 {
		t.Fatalf("%q doesn't stand in %s exactly once", old, file)
	}
	made := strings.Replace(string(text), old, with, 1)
	if err := os.WriteFile(path, []byte(made), 0o600); err != nil {
		t.Fatal(err)
	}
	return made
}

// placeOf gives the line and column of the | in a mark, found in the text without it.
func placeOf(t *testing.T, text, mark string) string {
	t.Helper()
	before, after, _ := strings.Cut(mark, "|")
	if strings.Count(text, before+after) != 1 {
		t.Fatalf("%q doesn't stand there exactly once", before+after)
	}
	above := text[:strings.Index(text, before+after)+len(before)]
	return fmt.Sprintf("%d:%d", strings.Count(above, "\n")+1, len(above)-strings.LastIndex(above, "\n"))
}

func TestEveryExampleIsRight(t *testing.T) {
	for name, files := range map[string]int{"chat": 3, "notes": 2, "sharing": 4, "site": 4, "teams": 3, "todo": 2} {
		out, problems, status := run(filepath.Join(examples, name), "check")
		if want := fmt.Sprintf("%d files, no problems\n", files); out != want || problems != "" || status != 0 {
			t.Errorf("%s: got %d, %q and\n%s", name, status, out, problems)
		}
	}
}

// Each change breaks one rule. The mark has a | where the mistake is, and nothing but this mistake is named.
func TestEachRuleHasItsMistake(t *testing.T) {
	for _, try := range []struct{ name, file, old, with, mark, says string }{
		{"a link to no screen", "chat/chats", `press: go room(`, `press: go rooms(`, `go |rooms(`, "there is no screen called rooms"},
		{"a link without its parameter", "chat/chats", `go room(one.chat.id)`, `go room()`, `go |room()`, "room also needs chat: Chat.id"},
		{"a link with another value", "chat/chats", `go room(one.chat.id)`, `go room(one.chat.name)`, `room(|one.chat.name`, "room needs Chat.id for chat, and this is text(1 to 60)"},
		{"a link with one value too many", "sharing/shares", `go publicLink(id)`, `go publicLink(id, id)`, `publicLink(id, |id)`, "publicLink takes 1 value, and this is one more"},
		{"a link to a screen that isn't taken", "sharing/shares", "from bookmarks take { keep }\n", "", `go |keep(id)`, "there is no screen called keep"},
		{"a screen that its domain lacks", "teams/teams", `take { bookmarks }`, `take { bookmarks, wobble }`, `, |wobble }`, "wobble is neither in bookmarks.json nor a screen of bookmarks.cosplay"},
		{"then to no screen", "teams/teams", `then go bookmarks()`, `then go wobble()`, `go |wobble()`, "there is no screen called wobble"},
		{"then without go", "teams/teams", `then go bookmarks()`, `then open bookmarks()`, `then |open`, "go is missing here"},
		{"then behind open", "teams/teams", `open dropTeam(team)`, `open dropTeam(team) then go bookmarks()`, `dropTeam(team) |then`, "nothing more can stand on this line"},
		{"a press that leads nowhere", "notes/notes", `press: open editNote(note)`, `press: open wobble(note)`, `open |wobble(`, "there is no form or confirm called wobble"},
		{"a menu with no such screen", "notes/app", `menu: notes`, `menu: notes, wobble`, `menu: notes, |wobble`, "there is no screen called wobble"},
		{"a menu with a screen that needs something", "sharing/app", `use vue for framework`, "from shares take { sharedPage }\n\napp Sharing\n  menu: sharedPage\n\nuse vue for framework", `menu: |sharedPage`, "sharedPage needs id, so it can't stand in the menu"},

		{"a menu in a frame without one", "notes/app", `layout: workspace`, `layout: site`, `|menu: notes`, "the frame site has no menu"},

		{"an answer nothing gives", "chat/chats", `on NotFound`, `on Refused`, `on |Refused`, "nothing this screen asks for answers Refused"},
		{"an article that is always there has no answer", "site/home", "  main\n    article \"content/start.md\"", "  on NotFound \"Gone.\"\n\n  main\n    article \"content/start.md\"", `on |NotFound`, "nothing this screen asks for answers NotFound"},
		{"no answer at all", "chat/chats", `on NotFound`, `on Wobble`, `on |Wobble`, "Wobble is no answer that can stand here. There are NotFound, Refused and SignedOut"},
		{"an answer twice", "sharing/links", "  on NotFound \"This bookmark isn't there.\"\n", "  on NotFound \"This bookmark isn't there.\"\n  on NotFound \"Gone.\"\n", "  on |NotFound \"Gone.\"", "NotFound stands there twice"},

		{"a row used up without a question", "chat/chats", `"Join" open join(chat.id)`, `"Join" act joinChat(chat.id)`, `act |joinChat(chat.id)`, "joinChat removes a row, so it has to be asked from a confirm"},
		{"a form that removes", "chat/chats", "  field name \"Name\" = mine.chat.name\n  field open \"Everyone may join\" = mine.chat.open\n  button \"Save\" act editChat(mine.chat.id, name, open)", "  button \"Save\" act deleteChat(mine.chat.id)", `"Save" act |deleteChat`, "deleteChat removes a row, so it has to be asked from a confirm"},

		{"a missing value without its if", "sharing/links", `if (link.url != Nothing)`, `if (link.url == Nothing)`, "paragraph |link.url", "link.url can be missing, so it has to stand below if (link.url != Nothing)"},
		{"a question about what is always there", "sharing/shares", "    pageView(archive)\n", "    pageView(archive)\n    if (archive.title != Nothing)\n      paragraph archive.title\n", "if (|archive.title", "archive.title is never missing, so there is nothing to ask"},
		{"an if about something else", "sharing/links", `if (link.url != Nothing)`, `if (link.url != 1)`, `!= |1)`, "Nothing is missing here"},

		{"another caller", "sharing/links", `who: anyone`, `who: member`, `who: |member`, "only anyone can stand here yet"},

		{"no such frame", "sharing/links", `layout: plain`, `layout: wobble`, `layout: |wobble`, "there is no frame wobble. There are workspace, docs, site and plain"},
		{"a slot the frame lacks", "site/guide", `layout: docs`, `layout: site`, `|aside`, "the frame site has no aside"},

		{"rows that can't be chosen", "chat/chats", `among friends.other as name`, `among friends as name`, `among |friends`, "a row of friends has no id of its own to choose by"},
		{"a shown field that isn't there", "chat/chats", `among friends.other as name`, `among friends.other as wobble`, `as |wobble`, "friends.other has no field wobble"},
		{"rows of another table", "teams/bookmarks", "  const teams = load listTeams()\n  field team \"Team\" among teams as name", "  const teams = load listBookmarks()\n  field team \"Team\" among teams as title", `among |teams`, "team needs Team.id, and this is Bookmark.id"},
		{"an id with nothing to choose from", "chat/chats", ` among friends.other as name`, ``, `field |friend `, "friend is User.id, so it needs among and the rows to choose from"},
		{"a choice from nothing", "chat/chats", `among friends.other as name`, `among wobble as name`, `among |wobble`, "no const here is called wobble"},
		{"a choice that shows an id", "chat/chats", `among friends.other as name`, `among friends.other as id`, `as |id`, "a choice can't show User.id"},
		{"a choice for a text", "sharing/shares", `"Message" as textArea`, `"Message" among people.other as name`, `"Message" among |people`, "message is text(0 to 2000), so there is nothing to choose"},
		{"another start value", "chat/chats", `= mine.chat.name`, `= mine.chat.open`, `"Name" = |mine.chat.open`, "name needs text(1 to 60), and this is boolean"},
		{"another start value in a row", "teams/teams", `= member.role`, `= member.user.name`, `= |member.user.name`, "role needs one of reader, editor, and this is text(1 to 200)"},
		{"a field in a row that nothing asks for", "teams/teams", `field role "Role" = member.role act setRole(team, member.user.id, role)`, `field wobble "Role" = member.role act setRole(team, member.user.id, wobble)`, `field |wobble`, "setRole asks for nothing called wobble"},
		{"a field in a row without its start", "teams/teams", `"Role" = member.role act`, `"Role" act`, `"Role" |act`, "= is missing here"},
		{"an opened form without a heading", "chat/chats", "  heading: \"New chat\"\n", "", `|form startChat`, "startChat needs heading: and a title"},

		{"newest of a text", "notes/notes", `sort: changedAt newest, title`, `sort: title newest`, `sort: |title`, "newest needs a time, and title is text(1 to 200)"},
		{"sorting by an id", "notes/notes", `sort: changedAt newest, title`, `sort: id`, `sort: |id`, "a list can't be sorted by Note.id"},
		{"searching in an id", "chat/friends", `search: other.name, other.handle`, `search: other.name, other.id`, `other.name, |other.id`, "search looks in texts, and other.id is User.id"},
		{"searching in no field", "chat/friends", `search: other.name, other.handle`, `search: other.wobble`, `search: |other.wobble`, "a row of listFriends has no field other.wobble"},
		{"newest of loaded rows", "chat/chats", `items chat of others`, `items chat of others newest`, `others |newest`, "newest is for articles here, and a loaded list is sorted with sort:"},
		{"newest without dates", "site/guide", `items one of pages`, `items one of pages newest`, `pages |newest`, "sharing.md in content/docs has no date"},

		{"a part without its value", "sharing/shares", "    pageView(archive)\n", "    pageView()\n", `|pageView()`, "pageView also needs archive: readSharedArchive.answer"},
		{"a part with another value", "sharing/shares", "    pageView(archive)\n", "    pageView(id)\n", `pageView(|id)`, "pageView needs readSharedArchive.answer for archive, and this is Share.id"},
		{"no such part", "sharing/shares", "    pageView(archive)\n", "    wobble(archive)\n", `|wobble(`, "there is no form or part called wobble"},
		{"a question in its place", "chat/chats", "    writeMessage(chat)\n", "    writeMessage(chat)\n    dropChat(chat)\n", "    |dropChat(chat)\n  aside", "dropChat is a question, so a button opens it"},
		{"a form in its place without its value", "chat/chats", "    writeMessage(chat)\n", "    writeMessage()\n", "    |writeMessage()", "writeMessage also needs chat: Chat.id"},
		{"an answer of a list", "sharing/shares", `archive: readSharedArchive.answer`, `archive: listShares.answer`, `archive: |listShares`, "listShares gives rows, so it is listShares.row"},
		{"a row of an answer", "sharing/shares", `archive: readSharedArchive.answer`, `archive: readSharedArchive.row`, `archive: |readSharedArchive`, "readSharedArchive gives no rows"},
		{"no such secret", "sharing/links", `token: ShareLink.token`, `token: ShareLink.wobble`, `ShareLink.|wobble`, "ShareLink.wobble is no type"},

		{"an article that isn't there", "site/home", `"content/questions.md"`, `"content/wobble.md"`, `article |"content/wobble.md"`, "content/wobble.md isn't in the folder of the program"},
		{"a picture that isn't there", "site/home", `"content/library.svg"`, `"content/wobble.svg"`, `picture |"content/wobble.svg"`, "content/wobble.svg isn't in the folder of the program"},
		{"a file outside", "site/home", `"content/questions.md"`, `"../home.md"`, `article |"../home.md"`, "a file is named from the folder of the program, and stands in it"},
		{"a folder that isn't there", "site/changelog", `articles "content/changelog"`, `articles "content/wobble"`, `articles |"content/wobble"`, "content/wobble has no Markdown files"},
		{"the folder of an article that isn't there", "site/guide", `"content/docs/{page}.md"`, `"content/wobble/{page}.md"`, `article |"content/wobble`, "content/wobble has no Markdown files"},
		{"an article by an unknown name", "site/guide", `"content/docs/{page}.md"`, `"content/docs/{wobble}.md"`, `article |"content/docs/{wobble}`, "guide has no parameter wobble"},
		{"a field one article lacks", "site/guide", `column title "Pages"`, `column date "Pages"`, `column |date`, "sharing.md in content/docs has no date"},
		{"a title for the name of an article", "site/changelog", `go change(entry.name)`, `go change(entry.title)`, `change(|entry.title`, "change needs articles.name for entry, and this is text"},

		{"a section in a section", "site/home", "    section \"Questions\"\n", "    section \"Questions\"\n      section \"More\"\n", "      |section \"More\"", "section can't stand in section"},
		{"a list in a card", "site/home", "        paragraph \"Every word on it can be searched.\"\n", "        article \"content/start.md\"\n", "        |article \"content/start.md\"", "article can't stand in card"},
		{"a component for another type", "chat/friends", `column other.handle "Handle"`, `column other.handle "Handle" as relativeTime`, `as |relativeTime`, "relativeTime shows a time, and this is text(3 to 30)"},
		{"no such component", "sharing/links", `as copyField`, `as wobble`, `as |wobble`, "there is no component wobble here. There are relativeTime, link and copyField"},
		{"a component that is no field", "chat/chats", `as textArea`, `as copyField`, `as |copyField`, "there is no component copyField here. There is textArea"},
		{"a component for another field", "chat/chats", "field open \"Everyone may join\"\n", "field open \"Everyone may join\" as textArea\n", "field open \"Everyone may join\" as |textArea", "textArea shows a text, and this is boolean"},
		{"no such list", "chat/chats", `as bubbles`, `as wobble`, `as |wobble`, "there is no component wobble here. There is bubbles"},
		{"a column of an id", "chat/friends", `column other.handle "Handle"`, `column other.id "Handle"`, `column |other.id`, "a column can't show User.id"},
		{"a paragraph of a list", "sharing/shares", "    pageView(archive)\n", "    pageView(archive)\n    paragraph archive.files\n", `paragraph |archive.files`, "a paragraph can't show list(0 to 200) of file"},

		{"a stream that is loaded", "chat/chats", `follow followMessages(chat)`, `load followMessages(chat)`, `load |followMessages`, "followMessages streams, so it is asked with follow"},
		{"a list that is followed", "chat/chats", `load listPeople(chat)`, `follow listPeople(chat)`, `follow |listPeople`, "listPeople doesn't stream, so it is asked with load"},

		{"no such setting", "notes/app", `accent: violet`, `wobble: violet`, `|wobble: violet`, "wobble is no setting. There are accent, corners and spacing"},
		{"no such color", "notes/app", `accent: violet`, `accent: wobble`, `accent: |wobble`, "there is no accent wobble. There are blue, green, orange, red and violet"},
		{"no such ready screen", "notes/app", `ready signIn`, `ready wobble`, `ready |wobble`, "there is no ready screen wobble. There are signIn and signUp"},
		{"a ready screen twice", "notes/app", `ready signUp`, `ready signIn`, "ready |signIn\n  at: \"/sign-up\"", "signIn stands there twice"},
		{"a parameter in the middle of a part", "todo/todos", `"/lists/{inside}"`, `"/lists/list-{inside}"`, `at: |"/lists/list-`, "{inside} has to fill its part of the address, as in /lists/{inside}"},
		{"a parameter with something behind it", "todo/todos", `"/lists/{inside}"`, `"/lists/{inside}-all"`, `at: |"/lists/`, "{inside} has to fill its part of the address, as in /lists/{inside}"},
		{"a parameter twice", "todo/todos", `"/lists/{inside}"`, `"/{inside}/{inside}"`, `at: |"/{inside}`, "{inside} stands in the address twice"},
		{"a sign that routers read", "todo/todos", `"/lists/{inside}"`, `"/lists*/{inside}"`, `at: |"/lists*`, "* can't stand in an address. Letters from a to z, digits, and - _ . ~ can"},
		{"a letter that is sent in another way", "todo/todos", `"/lists/{inside}"`, `"/à-faire/{inside}"`, `at: |"/à-faire`, "à can't stand in an address. Letters from a to z, digits, and - _ . ~ can"},
		{"an address that ends in /", "todo/todos", `"/lists/{inside}"`, `"/lists/{inside}/"`, `at: |"/lists/`, "an address has something between two /, and doesn't end in one"},
		{"an address with a part that is a dot", "todo/todos", `"/lists/{inside}"`, `"/lists/./{inside}"`, `at: |"/lists/.`, "browsers take . out of an address, so nobody gets there"},
		{"an address with a part that is two dots", "todo/todos", `"/lists/{inside}"`, `"/lists/../{inside}"`, `at: |"/lists/..`, "browsers take .. out of an address, so nobody gets there"},
		{"an address of two screens", "sharing/shares", `"/shared/{id}"`, `"/P/{id}"`, `at: |"/P/`, "/P/{id} leads to publicPage already"},
		{"an address of a screen and a ready one", "notes/notes", `at: "/"`, `at: "/sign-in"`, `at: |"/sign-in"`, "/sign-in leads to signIn already"},
		{"a ready screen without an address", "notes/app", "  at: \"/sign-up\"\n", "", `|ready signUp`, "signUp needs at: and its address"},
		{"a ready screen without a tool", "notes/app", "use betterAuth for ready\n", "", "|// What belongs", "ready has no tool. It gets one with use <tool> for ready"},
		{"app in another file", "notes/notes", "form writeNote()", "app Notes\n\nform writeNote()", "|app Notes", "app stands in app.cosplay alone"},
		{"theme in another file", "notes/notes", "form writeNote()", "theme\n\nform writeNote()", "|theme", "theme stands in app.cosplay alone"},
		{"ready in another file", "notes/notes", "form writeNote()", "ready signIn\n  at: \"/in\"\n\nform writeNote()", "|ready signIn", "ready stands in app.cosplay alone"},
		{"a part in app.cosplay", "notes/app", "theme\n", "part logo()\n\ntheme\n", "|part logo", "a part stands in the file of its domain"},
	} {
		t.Run(try.name, func(t *testing.T) {
			example, file := filepath.Split(try.file)
			folder := copied(t, example)
			text := put(t, folder, file+".cosplay", try.old, try.with)
			want := file + ".cosplay:" + placeOf(t, text, try.mark) + ": " + try.says + "\n1 problem in 1 file\n"
			if out, problems, status := run(folder, "check"); out != "" || problems != want || status != 1 {
				t.Errorf("got %q and %d from\n%swant\n%s", out, status, problems, want)
			}
		})
	}
}

func TestTheFrameOfTheAppHoldsForEachScreen(t *testing.T) {
	folder := copied(t, "chat")
	put(t, folder, "app.cosplay", "use vue for framework", "app Chat\n  layout: site\n\nuse vue for framework")
	text := put(t, folder, "chats.cosplay", "// The front half", "// The front half")
	want := "chats.cosplay:" + placeOf(t, text, "|aside") + ": the frame site has no aside\n1 problem in 1 file\n"
	if _, problems, status := run(folder, "check"); problems != want || status != 1 {
		t.Errorf("got %d and %q", status, problems)
	}
	put(t, folder, "chats.cosplay", "  heading: \"Chat\"\n", "  heading: \"Chat\"\n  layout: workspace\n")
	if _, problems, status := run(folder, "check"); status != 0 {
		t.Errorf("with a frame of its own: got %d and %q", status, problems)
	}
}

var pieceOf = regexp.MustCompile(`"[^"\n]*"|\w+|==|!=|[^\s\w"]`)

// Whoever is in the middle of writing has a program with a hole in it. It is looked at all the same.
func TestAProgramWithAHoleIsLookedAt(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(examples, "*", "*.cosplay"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no examples: %v", err)
	}
	for _, file := range files {
		t.Run(filepath.ToSlash(file), func(t *testing.T) {
			t.Parallel()
			folder := copied(t, filepath.Base(filepath.Dir(file)))
			path := filepath.Join(folder, filepath.Base(file))
			text := contents(t, folder)[filepath.Base(file)]
			for _, at := range pieceOf.FindAllStringIndex(text, -1) {
				if err := os.WriteFile(path, []byte(text[:at[0]]+text[at[1]:]), 0o600); err != nil {
					t.Fatal(err)
				}
				if _, problems, status := run(folder, "check"); status > 1 || (status == 1) != (problems != "") {
					t.Errorf("%s without %q at %d: %d\n%s", file, text[at[0]:at[1]], at[0], status, problems)
				}
			}
		})
	}
}

func TestArticlesAreSortedOnlyByDays(t *testing.T) {
	folder := copied(t, "site")
	put(t, folder, "content/changelog/first.md", "date: 2026-11-02", "date: TBD")
	text := put(t, folder, "changelog.cosplay", `column date "Date" as relativeTime`, `column date "Date"`)
	want := "changelog.cosplay:" + placeOf(t, text, "entries |newest") + ": newest needs a time, and date is text. A day is written as in 2026-01-31\n1 problem in 1 file\n"
	if out, problems, status := run(folder, "check"); out != "" || problems != want || status != 1 {
		t.Errorf("got %d, %q and %q", status, out, problems)
	}
}

func TestADayThatIsNotInTheCalendarIsNoDay(t *testing.T) {
	folder := copied(t, "site")
	put(t, folder, "content/changelog/first.md", "date: 2026-11-02", "date: 2026-02-30")
	_, problems, status := run(folder, "check")
	if !strings.Contains(problems, ": newest needs a time, and date is text. A day is written as in 2026-01-31\n") || status != 1 {
		t.Errorf("got %d and %q", status, problems)
	}
}
