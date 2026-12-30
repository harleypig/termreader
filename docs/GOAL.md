# Where termreader is going

This document holds the long-term goal of termreader: what is decided, what is proposed, and what is still open. It is a working document. The owner marks it up, and it changes as decisions are made. Nothing in it is a promise of a date. The three kinds of statement are kept apart: **Decided** sections hold what the owner has decided, **Proposed** sections hold what we suggest and he has not yet accepted, and **Open questions** hold what is still to be studied. A claim about another standard or tool names its source and the date it was read (see *Sources* at the end); a claim that could not be checked says so where it stands.

The goal and everything below were laid out on 2026-12-03.

# The goal

**Don't replace calibre, replace your use of it.**

calibre is a large program for keeping a library of e-books. termreader does not try to become it. It takes over the things one person actually uses such a program for, piece by piece and not all at once, in the hope that others like it enough to use it too. The reader was the basics; it is done enough to read books every day.

# Decided

These are the owner's decisions.

* **The reader keeps working.** First and foremost, termreader must go on opening and reading books as it does today. No step below may break that.
* **Clean room.** To build a feature that another program has, we look at what the feature does, by using the program and reading its documentation, and write it our own way. We do not read its source code.
* **Configurable, and ready out of the box.** Nearly everything can be set, yet someone who just wants to read books needs to set nothing.
* **A simple settings screen.** The settings screen stays simple, with the settings grouped in areas, and an advanced part that just lists the settings fields. No time is spent making the advanced part pretty. Which areas there are is a proposal (see *Settings screen areas* below).
* **Plugins.** Everything goes through the plugin framework except the handling of the configuration and the loader. This boundary probably needs refining (see *Open questions*). A plugin can define its own options. A plugin can take the place of one of the plugins that come with termreader: someone who thinks their way of reading EPUB books is better can replace ours.
* **Scope.** What the goal covers, because these are the things the owner uses the other program for:
  * keeping the library of books;
  * fetching a book's metadata (its title, authors, series, cover and so on) from sources on the network;
  * serving books over the network, so that a reading app on another device can get them;
  * converting a downloaded book that is not an EPUB into one.

  What is not in scope is listed under *Out of scope*.
* **The terminal app is one front end.** Decided on 2026-12-03. The terminal reader is core to the project, but it is only a presentation layer, and the project is built to be as modular as possible.
  * **It can be replaced.** A user may replace it; someone who wants to write their own terminal reader is welcome to. The same seam serves a graphical front end and a web front end later.
  * **What a front end receives.** A front end receives the book's structured text, its stylesheet and configuration. It knows nothing of files or formats. The part below it knows nothing of terminals.
  * **Layout is the front end's**, guided by the stylesheet. In the owner's words: "the creator of the stylesheet is defining how they want it to appear. The code should try to honor the stylesheet, but we make no guaruntees, especially where we don't control the code."
  * **Reading state belongs below the front end**: the place in a book, whether it is completed, and the dates. So reading can stop in one front end and go on in another.
* **The loader is not a plugin.** Decided on 2026-12-14. Like the handling of the configuration, the part that loads plugins sits outside them: something has to decide which plugins load before any of them runs.
* **A book's record uses Dublin Core.** Decided on 2026-12-14. The vocabulary of a book's record is Dublin Core as an EPUB's package document uses it, with EPUB 3's collection properties for series. Fields Dublin Core does not name, such as a cover or which files make up a book, are our own. The reasons (see *Sources*):
  * Dublin Core is small and general. Its core, the Dublin Core Metadata Element Set, has fifteen terms: contributor, coverage, creator, date, description, format, identifier, language, publisher, relation, rights, source, subject, title and type.
  * An EPUB's package document (the OPF file) records the book's metadata as Dublin Core elements. EPUB 3.3 requires at least one `dc:identifier`, `dc:title` and `dc:language`, and allows the other Dublin Core elements. A book's series is a `meta` element with the property `belongs-to-collection`, refined by `collection-type` (for instance `series`) and `group-position` (the book's number in it). The reader already parses the title, creator, language and subject of a package document, and its series (`internal/epub`).
  * OPDS catalogues are Atom feeds over HTTP, and the OPDS 1.2 specification encourages catalogues to carry Dublin Core terms "whenever appropriate", so a server would emit the same terms in its feeds.
  * The other standards looked at are made for other users: MARC and its newer linked-data model BIBFRAME for libraries, ONIX for Books for publishers and sellers, and schema.org's `Book` type (with properties such as `isbn`, `bookFormat`, `bookEdition` and `numberOfPages`). That they hold far more detail than Dublin Core is a judgement from their stated purpose; their fields were not counted.
* **The library is stored in SQLite, and a book stays a file of its own.** Decided on 2026-12-14. The store is SQLite, through a driver written in pure Go. That driver describes itself as a "CGo-free port" of SQLite, so building termreader still needs no C compiler. It is said to add roughly 10 MB to the program; **that size was not measured here.** The owner's condition: "I want the actual book (epub or fb2) to remain as a separate file". The database holds the records; the EPUB or FB2 file is never put inside it. What the records hold, and what is kept beside a book file, are proposed (see *What the store holds, and what stays in the book file* under *Proposed*).
* **How decisions are made.** We lay out what we think; the owner comments or picks another route. A proposal below becomes a decision only when he says so.

# Proposed

None of this is accepted yet. Each item is a suggestion for the owner to take, change or turn down.

## Order of the work

1. **A real library** (see *The library* below).
2. **The plugin framework**, lifted from the seams that exist by then: reading a format, the library's store, a source of metadata. The idea is to build the framework from working parts instead of designing it in the abstract first. **The owner has questioned this step's place in the order and asked for more study**; it is not settled where it goes.
3. **Fetching metadata**, as the first plugins that use the network.
4. **Serving books with OPDS**, the catalogue format that reading apps already speak. A server shares its protocol with #194 - browsing an online catalogue (OPDS), so the two can share the code that reads and writes catalogues.
5. **Conversion, kept narrow**: into EPUB only, and only from the formats the owner actually meets.

## The library

Today the library is a directory of small JSON files, one per book (`book.db/books/`, kept by `internal/db`). Each record holds the book's file path, the place it is read to, the dates it was added and completed, and what the reader took from the book when it was opened: the author, the title, the series and the number in it, the genre and the language.

The proposal is to grow these into records of **books** rather than of files:

* a record holds the title, the authors (more than one), the series and the number in it, tags, identifiers (an ISBN, for instance), a cover, and **which files are that book**, since one book may be kept in several formats;
* the files stay where they are: the library indexes them, and never moves or renames a file unless asked to;
* early on, a **read-only import from an existing calibre library**, so that the two can be used side by side while termreader takes over.

What the fields of a record are called, and where the records are stored, are decided (see *A book's record uses Dublin Core* and *The library is stored in SQLite* under *Decided*).

## What the store holds, and what stays in the book file

The owner asked, on 2026-12-14: "we need to look into how much metadata can actually be stored in the different formats", and "why does calibre store the books with the cover and metadata.opf files separate from the epub file?" Both were studied on 2026-12-29 (#293 - the study; see *Sources*). The findings come first, the proposal after them.

**How much a book file can hold.** Nearly everything that describes the book, in both formats. The reader takes only a small part of it today (`internal/epub`, `internal/fb2text`).

| What a record wants | EPUB: the package document | FB2: the `description` element | What the reader takes today |
|---|---|---|---|
| Title | `dc:title`, one or more | `book-title`, one | one title |
| Authors | `dc:creator`, any number, each with a role and a name to sort by | `author`, one or more, the name in parts (first, middle, last, nickname) | one author, first and last name |
| Translators and others | `dc:contributor`, any number, with a role | `translator`, any number | nothing |
| Series and number | `belongs-to-collection` with `group-position`, any number; the number can have parts, as in `2.2.1` | `sequence`, any number, one inside another; the number is a whole number | one series and its number |
| Subjects, tags | `dc:subject`, any number, any text | `genre`, one or more, from a fixed list; `keywords`, one field of free text | the first subject or genre |
| Language | `dc:language`, one or more | `lang`, one; `src-lang` for the original of a translation | one language, not the original's |
| Identifiers | `dc:identifier`, one or more, which can say it is an ISBN | `isbn`, of the published book the file was made from; `id`, of the FB2 document itself | nothing |
| Description | `dc:description` | `annotation` | nothing |
| Publisher and dates | `dc:publisher`; one `dc:date`, the publication; the date the file was last modified | `publisher`, `city` and `year` of the published book; `date`, when the book was written | nothing |
| Cover | a picture in the file, marked `cover-image`; the mark is optional | `coverpage`, naming one or more pictures in the file | nothing, as a cover |

* The EPUB column is EPUB 3.3. The EPUB 2 package document (OPF 2.0.1) has the same Dublin Core elements but names no field for a series; the reader takes one from a `meta` element named `calibre:series`, which is no part of the standard.
* **Both formats have an open end.** An EPUB can use terms of other vocabularies and can link to a whole record in another format, inside the file or outside it. An FB2 file can hold any number of `custom-info` elements, for "any other information about the book/document that didnt fit in the above groups".
* The table is what the standards allow. **How much of it real books fill in was not measured.**

**What neither format has a field for.** Reading state (the place, completed, the dates), tags that are the reader's own and not the book's, and which files are one book. The open ends could be made to carry the first two, and calibre's viewer does so: it saves bookmarks, highlights and the last read position "in the EPUB file itself". But other programs need not understand what is put there. And a file can say who it is, by an identifier, but not reliably which other files are the same book, since those come and go without it.

**Why calibre keeps files beside the book.** Its manual gives a reason for the record, and none was found for the cover.

* **The record is a backup of the database.** calibre keeps its metadata in one SQLite file, `metadata.db`. In the manual's words: "If this file gets corrupted (a very rare event), you can lose the metadata. Fortunately, calibre automatically backs up the metadata for every individual book in the book's folder as an OPF file." The database can be rebuilt from those files. They are written again "every time metadata is changed".
* **The book file is mostly left alone.** "Normally, metadata is updated only when exporting files from calibre"; a separate command updates the files in place. The manual warns that "different file formats support different amounts of metadata", and some formats it cannot write to at all. It does not give this as the reason for the record beside the book; **that it is one is our reading.**
* **The cover.** The manual names covers together with the book files and `metadata.opf`, and its check of a library reports missing ones. Where the cover file lies and what it is called was not found in the pages read, **nor a reason for keeping it apart from the book.** Our guess is that one picture then serves every format of the book, a cover the user chose is kept without changing the book, and a list of covers can be drawn without opening each book.

**What follows for termreader.** calibre's reason holds for us as well: one database is one thing to lose, where today each record is a file of its own. Its answer fits us less well. calibre copies each book into a folder it manages; our files stay where they are (see *The library* above), so a record beside each book would put our files all over the user's directories. In a calibre library, used side by side with termreader, they could be lost: its manual says not to add files to its folder by hand, "as they may be automatically deleted".

The proposal:

* **The book file keeps what the book says of itself**, and termreader only reads it. It is never changed in passing: not to save a place, a tag or a correction. Writing metadata into a book is something the user asks for, on a file he names. A changed file would also look to the reader like a book made again, since a saved place keeps the size and time of its file.
* **The store holds everything the library needs to work without opening the books**: a copy of what the book says, for lists and searches, and what no book file has a field for: reading state, the user's own tags, the dates a book was added and completed, and which files are that book.
* **A correction stays in the store and wins.** Where the user, or metadata fetched from the network, changes a title or a series, the store keeps that apart from what the book says, so reading the book again does not undo it.
* **The cover stays in the book file.** The store keeps a picture only where the book has none, or the user chose another.
* **Nothing is kept beside the book.** What calibre's files beside the book are for, getting the library back, is done by a copy of all the records in a plain, documented form, kept with the store and written by termreader itself. Unlike calibre's, that copy does not travel with a book moved to another machine; exporting a book together with its record can cover that when it is wanted.

## How plugins run

Studied on 2026-12-30 (#294 - the trial). What was tried and measured is under question 2 of *Open questions*. The proposal:

* **A plugin from outside runs as a WebAssembly module**, by a runtime written in pure Go that is built into termreader. It lets a user put a plugin in place without rebuilding termreader, runs in a browser and under WASI as well as on a desktop, and keeps the plugin away from everything it was not handed. A scripting language would do these things too, but ties every author to that one language; it was not tried.
* **What comes with termreader stays compiled in**, behind the same interface (see *Built-in parsers register like plugins* below). A module is much slower than the same code compiled in. For a small job, such as fetching or reading metadata, that does not matter. For reading a whole book it can be borne on a desktop, and is too slow in a browser or under WASI.
* **A plugin is handed data, not places.** termreader opens the book and hands over its bytes, and fetches a page and hands over the answer. A plugin that needs a directory gets it through Go's `os.Root`, never through the runtime's own way of handing over a directory, which lets a symbolic link lead out of it.
* **A module is prepared once and kept.** The machine code made from it is kept on disk between runs, and a module is loaded only when it is first needed, so a plugin that is not used costs no time at the start.

If the owner agrees, still to be designed are the interface itself, how a plugin asks for the network and the user allows it, and when a plugin that does not come back is stopped. If he turns it down, separate programs are the next best: they should run at full speed (not measured) and can be written in anything, but they do not run in a browser or under WASI, and they can reach everything the user can.

## Built-in parsers register like plugins

The FB2 and EPUB parsers stay compiled into the program, but they register through the same interface an outside plugin uses. So the interface is used from the first day, and a plugin that replaces a parser replaces it in exactly the place ours sits.

## Plugins are off until enabled

Each plugin stays off until the user turns it on, because a plugin is code that can read the library.

## What a parser promises

A plugin that replaces a parser inherits a contract. A saved place in a book is tied to the text the parser hands on, so a different parser may move saved places. The reader already follows a place by its text (a fingerprint of the paragraph and its neighbours), which helps, but the contract must say what a parser promises. The standing rule it builds on is #195 - parsers hand on what the book says, the caller decides what to show.

## Settings screen areas

The grouping in areas is decided; these areas are a proposal. A first grouping of the settings that exist today (from `termreader.conf.example`):

| Area | Settings |
|---|---|
| Library | `useDb` |
| Colours and styles | `textColor`, `backColor`, `readerStyles`, `readerBoxes`, `readerEndMark` |
| Page | `justify`, `readerPages`, `readerMaxWidth`, `readerParagraphSpace`, `readerMargin`, `readerTopLine`, `readerEndSpace` |
| Mouse | `readerMouse`, `readerClickArea` |
| Search | `readerSearch` |

The advanced part lists every setting, each with its field, in one list.

## How a place in a book is recorded

The owner asked, on 2026-12-03: "how about just recording the text at the top left of the screen as the current position?", and then: "Maybe a special case of if the end of file is in the display area, don't change the current position ?"

A saved place is already the paragraph at the top of the screen, with a fingerprint of its text. Only in one case is the top of the screen not where the reader is: at the end of a book, where the text cannot scroll far enough. There the reader follows his special case with one refinement (#228 - the end of a book): a screen that was held at the end does not change the place, and a key that really moves the text does, even with the end still on the screen.

The proposal is that, for the part below the front ends (see *The terminal app is one front end* under *Decided*), a place is only about the text: this paragraph, this many characters in, with the fingerprint. No line number of one front end's layout is kept beside it; a record holds one today, as a fallback. The paragraph alone is not fine enough, because a long paragraph fills a small screen several times.

# Open questions

The owner raised these on 2026-12-03, and the studies under question 4 on 2026-12-14. Each says what is known and what is not. The numbers are kept as first given, so a reference to a question by its number stays good; question 1, an existing way of recording a library of books, is settled (see *A book's record uses Dublin Core* under *Decided*).

## 2. How plugins run

**What a plugin is here.** A plugin is a piece that does one job behind an agreed interface: read a format, fetch metadata, convert a book. termreader calls the interface; it does not need to know how the plugin does the job. That is what lets someone replace one of ours.

**The ways one can run in a Go program.** There are four.

* **Compiled in.** The plugin is Go code built into the program. It is the fastest and simplest way, but installing a plugin means rebuilding termreader.
* **A separate program.** The plugin is a program of its own. termreader starts it and the two talk over its standard input and output. A plugin can be written in any language, and a crash in it does not take the reader down. termreader has to be able to start another program.
* **A WebAssembly module.** The plugin is compiled to WebAssembly and run inside termreader by a runtime written in Go. The module reaches only what termreader gives it.
* **An embedded scripting language.** The plugin is a script that an interpreter inside termreader runs. Nothing to compile, but the plugin is limited to that language and to what termreader exposes to it.

| | To install a plugin | The plugin's author needs | Where it runs | What it can reach |
|---|---|---|---|---|
| Compiled in | rebuild termreader | Go | wherever termreader runs | everything termreader can |
| Separate program | put the program in place | any language | only where a program may start another (see below) | everything the user can |
| WebAssembly module | put the file in place | a compiler that targets WebAssembly | wherever termreader runs (see below) | only what termreader hands it |
| Scripting language | put the script in place | that language | wherever termreader runs | only what termreader exposes |

**The owner's requirement:** a plugin is expected to run wherever Go can run. Will talking between processes work in all those places?

**What is known** (see *Sources*):

* Go builds for many systems: Linux, the BSDs, macOS, Windows, illumos, Solaris, AIX and Plan 9 on desktops and servers, and also Android, iOS, WebAssembly in a browser (`js/wasm`) and WebAssembly under WASI (`wasip1/wasm`). `go tool dist list` prints the full list for the installed Go.
* In a browser and under WASI, Go's standard library cannot start another program at all: starting a process returns "not implemented" (`ENOSYS`) in Go 1.26's `syscall` package for `js` and `wasip1`.
* On iOS, Go's own test code notes that starting a program "might return a permission error" on real devices.
* On Android, Go's test code assumes starting a program works. Android itself, from Android 10, does not let an app run files from its writable home directory, which is where a downloaded plugin program would land.
* So a separate program works on the desktop and server systems, does not work in a browser, under WASI or (in practice) on iOS, and is restricted on Android.
* A WebAssembly runtime written in pure Go, with no C code, keeps Go's cross-compilation. The one checked has an interpreter with no code specific to any system, "therefore … can be used for any compilation target available for Go". By default it gives a module no access to files. A module can call only the functions the runtime hands it, so it reaches the network only if termreader gives it a way to.

**What was tried.** The owner's answer, on 2026-12-14, took WebAssembly "as a spike": to be tried before it is decided. That was done on 2026-12-30 (#294 - the trial), with the runtime wazero v1.12.0. One small job, reading the title and authors of an FB2 book, was compiled both into a program and into a module. The code is on the branch `spike/294-wasm`, at commit `9cd7f0ee7790bcce06a796b0ba809a811151d816`, in `spike/wasm-plugin`; its README lists the command behind each result below. Every figure is from one machine: an Intel i9-14900HX, Linux, Go 1.26.8.

**Where the runtime builds and runs.** The runtime has two engines. The *compiler* turns the module into machine code; the *interpreter* is far slower and has no code specific to any system.

| | Compiles | Links to a program | Ran here | Engine |
|---|---|---|---|---|
| Linux on amd64 | yes | yes | yes | compiler or interpreter |
| `js/wasm` | yes | yes | yes, in Node 24 and in headless Chrome 160 | interpreter only |
| `wasip1/wasm` | yes | yes | yes, under Node's WASI and under wazero itself | interpreter only |
| Android on arm64 | yes | yes | no | interpreter only, by its source |
| Android on amd64, 386 and arm | yes | no: "requires external (cgo) linking" | no | interpreter only, by its source |
| iOS on arm64 and amd64 | yes | no: "requires external (cgo) linking" | no | interpreter only, by its source |

* The host program compiled for every one of the targets `go tool dist list` names, and linked for all of them but the Android and iOS ones marked "no". That was with cgo off. The refusal to link is Go's and not the runtime's: on iOS the same program without the runtime is refused in the same words.
* On `js/wasm` and `wasip1/wasm`, asking for the compiler stops the program ("unsupported architecture"). The runtime's default choice falls back to the interpreter by itself.
* **Not run: Android and iOS.** This machine has no Android device or emulator and no Android NDK, and Go needs `clang` and Apple's SDK, so in practice a Mac, to link for iOS. Running it would take a phone or an emulator for Android, with the NDK for the targets that did not link, and for iOS a Mac with Xcode and a device or simulator. That the compiler is not used on either is read from the list of systems in the runtime's source.
* macOS, Windows and the BSDs were compiled for and not run here; the runtime's project says it tests them.

**What it costs.**

* **Size.** Linking the runtime makes termreader itself 4.4 MB larger (11.9 MB to 16.4 MB), or 3.0 MB with debugging information left out (9.0 MB to 12.0 MB). The module is 3.4 MB, or 1.0 MB compressed with gzip, because each module built with Go carries Go's own run-time code.
* **Time.** The range of five runs each, except where the text says otherwise:

| | Compiled in | Module, compiler | Module, interpreter |
|---|---|---|---|
| Prepare the module, once per run of the program | nothing | 875 to 899 ms; 35 ms when its machine code was kept on disk | 83 to 101 ms |
| Start a copy of it | nothing | 2.5 to 2.9 ms | 8.4 to 8.6 ms |
| One call: title and authors | 0.02 ms | 0.26 to 0.28 ms | 7.1 to 7.2 ms |
| One call: walk the whole of a 1 MB book | 18 ms | 218 to 225 ms | 6.7 to 6.9 s |

* So a module took 12 to 14 times as long as the same code compiled in where the compiler ran it, and more than 350 times as long where the interpreter did. The whole-book call only walks the XML; a real parser does more.
* **Inside WebAssembly it is slower again.** In Chrome and in Node, in a single run each, reading the title and authors took about 0.1 s, and walking a book of 100 kB took 2.2 to 2.3 s, against 12 to 16 ms for the same code compiled in there. A book of 1 MB would by that take over 20 seconds. In a browser the browser's own WebAssembly engine could run the module in place of the runtime; that was not tried.
* **What the author installs.** Go, and nothing else: `GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared` made the module. The author also has to follow a convention for passing data in and out of the module's memory, a few dozen lines that termreader could supply. TinyGo, another Go compiler that aims at small programs, was not installed here, so what size it would give is not known. It needs Go as well, and for Debian and Ubuntu its instructions are to download a package (189 MB) and install it with `sudo`. Other languages were not tried.

**What a module can reach.** Tried with modules that attempt each thing, with the same result from both engines:

* **Handed nothing**, it read no file ("open /etc/passwd: Bad file number"), wrote none, started no program and saw no environment variables.
* **The network.** Its attempt to connect to a listener on the same machine failed ("connect: Connection refused"), and the listener saw no connection. That refusal comes from Go's library inside the module, which has no real network there. What shows that no module could do better is the list of functions a module asks its host for: here that is the WASI set, which has none for opening a connection. A module that asked for one function more, to fetch from the network, was not started at all until the program supplied it; then it read what the listener sent.
* **Handed one directory** to read, it read the file in it, could not write, and could not climb out with `../`. But with the runtime's own `WithReadOnlyDirMount` **it read a file outside the directory through a symbolic link** inside it, and the runtime's documentation warns that the directory can be escaped. With the same directory handed over through Go's `os.Root`, the link was refused.
* **A module that fails** does not take the program down: one that panicked, and one in an endless loop, both ended with an error the program could report. Stopping the loop needs a setting that is off by default, and which its documentation says costs a little time; the figures above are without it.

**Where it stands.** WebAssembly does what the owner's requirement asks as far as it could be tried: in a browser, under WASI and on Linux. On phones it is known only to build, and for most of them not to the last step. It also answers the trust question, provided termreader is careful in what it hands over. The price is speed, above all where only the interpreter runs. What we suggest is under *How plugins run* in *Proposed*. **This is not decided.**

## 3. Where "not a plugin" ends

Decided: the handling of the configuration and the loader are not plugins (see *Plugins* and *The loader is not a plugin* under *Decided*). Open: whether anything else must sit outside plugins, such as the reader's screen, the library's store, or the code that saves a place in a book, and how a plugin's own options reach the configuration without the configuration handling knowing about each plugin.

Partly answered on 2026-12-03 (see *The terminal app is one front end* under *Decided*): the reader's screen is one front end, which a user may replace, and the code that saves a place in a book sits below the front ends, not in one of them. Whether either of them is a plugin is still open.

## 4. Storage

Decided: SQLite, with each book kept as a file of its own (see *The library is stored in SQLite* under *Decided*). The two studies the owner asked for, on how much metadata each format holds and why a library keeps files beside a book, are done, and what they lead to is proposed (see *What the store holds, and what stays in the book file* under *Proposed*). Open, once he has taken or changed that: what form the copy of the records takes and when it is written, and whether a cover the store keeps is in the database or a file next to it.

## 5. One program or several, and the name

Open: one program with subcommands (a `serve` command, for instance) or a reader and a server as two programs. Either way the name "termreader" fits a server badly.

The owner, on 2026-12-14: "we can make programs interact, but we should be careful about how we choose which to go with (embedded in an existing program or create a new one)."

# Out of scope

* Sending books to and syncing with reading devices.
* Downloading news.
* An editor for the inside of a book.

The last two were not asked for; they come in only if the owner asks.

# How this document changes

A proposal moves to *Decided* when the owner says so, with the date it was decided. An open question moves to *Proposed* when it has been studied and we have a suggestion, or straight to *Decided* when the owner settles it. What is turned down is removed, or moved to *Out of scope* if it should not be suggested again.

# Sources

Each was read on 2026-12-03, except where a later date is given.

* EPUB 3.3, W3C Recommendation 13 January 2026: <https://www.w3.org/TR/epub-33/>, the `metadata` element (required `dc:identifier`, `dc:title`, `dc:language`; the optional Dublin Core elements) and the `belongs-to-collection`, `collection-type` and `group-position` properties.
* DCMI Metadata Terms: <https://www.dublincore.org/specifications/dublin-core/dcmi-terms/>, the fifteen terms of the Dublin Core Metadata Element Set.
* OPDS Catalog 1.2: <https://specs.opds.io/opds-1.2>, its introduction (Atom and HTTP) and *Relationship Between Atom and Dublin Core Metadata*.
* MARC Standards, Library of Congress: <https://www.loc.gov/marc/>.
* BIBFRAME, Library of Congress: <https://www.loc.gov/bibframe/>.
* ONIX for Books, EDItEUR: <https://www.editeur.org/8/ONIX/>.
* schema.org `Book`: <https://schema.org/Book>.
* Go 1.26.8: `go tool dist list`; `src/syscall/syscall_js.go` and `src/syscall/syscall_wasip1.go` (`StartProcess` returns `ENOSYS`); `src/internal/testenv/exec.go` (`tryExec`, on iOS and Android).
* Installing Go from source, its list of systems: <https://go.dev/doc/install/source>.
* Android 10 behaviour changes, *Removed execute permission for app home directory*: <https://developer.android.com/about/versions/10/behavior-changes-10>.
* A WebAssembly runtime written in Go: <https://github.com/tetratelabs/wazero/blob/f534ce28f525a3b596b34fd7888cf3c8602f226f/README.md> (the interpreter and the systems tested) and `config.go` at the same commit (`WithFSConfig`: "By default, no file access is allowed").
* A SQLite driver written in Go, v1.64.0: <https://pkg.go.dev/modernc.org/sqlite>.

For the trial under question 2, *How plugins run*, each read on 2026-12-30:

* wazero v1.12.0, commit `2ab480b55fa408d6b35df97fe32a60d08bd6e201`: <https://github.com/tetratelabs/wazero/blob/2ab480b55fa408d6b35df97fe32a60d08bd6e201/README.md> (the two engines); at the same commit `internal/platform/platform.go` (`compilerPlatformSupports`, the systems the compiler runs on), `fsconfig.go` (`WithDirMount` and `WithReadOnlyDirMount`, on escaping the directory) and `config.go` (`WithCloseOnContextDone`, on stopping a module and its cost).
* Go 1.26.8: `src/net/net_fake.go` ("Fake networking for js/wasm and wasip1/wasm") and `misc/ios/README` (linking and running on iOS).
* *Extensible Wasm Applications with Go*, on modules that stay loaded between calls (`-buildmode=c-shared`): <https://go.dev/blog/wasmexport>.
* Installing TinyGo 0.45.0 on Linux: <https://tinygo.org/getting-started/install/linux/>; the size of its package from <https://github.com/tinygo-org/tinygo/releases/tag/v0.45.0>.

For *What the store holds, and what stays in the book file*, each read on 2026-12-29:

* EPUB 3.3, as above: *Metadata section* (the Dublin Core elements, `meta`, the last modified date, `link`), the `cover-image` property, and in *Meta properties vocabulary* `role`, `file-as`, `identifier-type`, `belongs-to-collection` and `group-position`.
* Open Packaging Format 2.0.1, the package document of EPUB 2: <https://idpf.org/epub/20/spec/OPF_2.0.1_draft.htm>, its metadata section. A search of its text for "series" found nothing.
* The FictionBook 2 schema, from the repository of its author, Dmitry Gribov: <https://github.com/gribuser/fb2/blob/14b5fcc672c9b7bca436c7d5c1b7c87b5e75bde7/FictionBook.xsd> (`description`, `title-infoType`, `authorType`, `sequenceType`) and `FictionBookGenres.xsd` at the same commit (the list of genres). FB2 has no standard from a standards body; this schema is the source.
* The calibre user manual, version 9.21.0:
  * *The Graphical User Interface*, <https://manual.calibre-ebook.com/gui.html>: the note under *Library maintenance* (the backup as an OPF file).
  * *calibredb*, <https://manual.calibre-ebook.com/generated/en/calibredb.html>: `backup_metadata`, `restore_database`, `embed_metadata`, `check_library` and `data_files`.
  * *Frequently Asked Questions*, <https://manual.calibre-ebook.com/faq.html>: *Where are the book files stored?* (`metadata.db`; not adding files by hand).
  * *The E-book viewer*, <https://manual.calibre-ebook.com/viewer.html>: what is saved in an EPUB file.
  * *Editing e-book metadata*, <https://manual.calibre-ebook.com/metadata.html>: read for a reason for the separate cover; none found.
