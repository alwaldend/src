"""Assemble Markdown chapters into books and export individual editions."""

_BOOK_TOOL = attr.label(
    default = "//tools/books/cmd/book",
    executable = True,
    cfg = "exec",
)

BookChapterInfo = provider(
    doc = "One chapter in a particular language.",
    fields = {
        "directory": "Logical directory shared by all sections of the chapter.",
        "language": "BCP 47 tag or empty to inherit the book language.",
        "srcs": "Markdown files in reading order.",
        "title": "Display title for navigation.",
    },
)

BookInfo = provider(
    doc = "A format-independent edition and the inputs referenced by its manifest.",
    fields = {
        "manifest": "JSON file with metadata and ordered chapters.",
        "srcs": "Depset of all Markdown files in this edition.",
    },
)

def _chapter_impl(ctx):
    if not ctx.files.srcs:
        fail("a chapter needs at least one Markdown file", attr = "srcs")

    # short_path gives source and generated files the same logical root.
    directory = ctx.files.srcs[0].short_path.rpartition("/")[0]
    for src in ctx.files.srcs:
        if src.owner.package != ctx.label.package or src.extension not in ("md", "markdown"):
            fail("{} must be a Markdown file in the chapter package".format(src.path), attr = "srcs")
        if src.short_path.rpartition("/")[0] != directory:
            fail("chapter sections must share a directory, got {} and {}".format(ctx.files.srcs[0].short_path, src.short_path), attr = "srcs")

    return [
        DefaultInfo(files = depset(ctx.files.srcs)),
        BookChapterInfo(
            directory = directory,
            language = ctx.attr.language.strip(),
            srcs = ctx.files.srcs,
            title = ctx.attr.title.strip(),
        ),
    ]

book_chapter = rule(
    implementation = _chapter_impl,
    doc = "Groups a chapter directory's Markdown sections in reading order.",
    attrs = {
        "language": attr.string(doc = "Optional BCP 47 tag for this translation."),
        "srcs": attr.label_list(mandatory = True, allow_files = [".md", ".markdown"], doc = "Ordered Markdown sections."),
        "title": attr.string(doc = "Optional override for the front matter title, first H1 or target name."),
    },
    provides = [BookChapterInfo],
)

def _book_impl(ctx):
    if not ctx.attr.chapters:
        fail("a book needs at least one chapter", attr = "chapters")
    language = ctx.attr.language.strip()
    if not language or not ctx.attr.title.strip():
        fail("a book needs a nonempty title and language")

    chapters = []
    directories = {}
    srcs = []
    for target in ctx.attr.chapters:
        chapter = target[BookChapterInfo]
        if chapter.language and chapter.language.lower() != language.lower():
            fail("{} language {} does not match book language {}".format(target.label, chapter.language, language))
        if chapter.directory in directories:
            fail("each chapter needs its own directory, got {} and {}".format(directories[chapter.directory], target.label))
        directories[chapter.directory] = target.label
        srcs.extend(chapter.srcs)
        chapters.append({
            "srcs": [src.path for src in chapter.srcs],
            "title": chapter.title,
            "fallback": target.label.name,
        })

    manifest = ctx.actions.declare_file(ctx.label.name + ".book.json")
    draft = ctx.actions.declare_file(ctx.label.name + ".draft.json")
    ctx.actions.write(draft, json.encode_indent({
        "author": ctx.attr.author,
        "chapters": chapters,
        "identifier": ctx.attr.identifier,
        "language": language,
        "title": ctx.attr.title.strip(),
    }) + "\n")
    ctx.actions.run(
        executable = ctx.executable._tool,
        inputs = [draft] + srcs,
        outputs = [manifest],
        arguments = ["manifest", draft.path, manifest.path],
        mnemonic = "BookManifest",
    )
    return [
        DefaultInfo(files = depset([manifest])),
        BookInfo(manifest = manifest, srcs = depset(srcs)),
    ]

book = rule(
    implementation = _book_impl,
    doc = "Assembles a book manifest for one language edition.",
    attrs = {
        "_tool": _BOOK_TOOL,
        "author": attr.string(doc = "Author of this edition."),
        "chapters": attr.label_list(mandatory = True, providers = [BookChapterInfo], doc = "Chapter targets in reading order."),
        "identifier": attr.string(doc = "Unique publication identifier, such as an ISBN URN."),
        "language": attr.string(default = "en", doc = "BCP 47 language tag."),
        "title": attr.string(mandatory = True, doc = "Publication title."),
    },
    provides = [BookInfo],
)

def _epub_impl(ctx):
    edition = ctx.attr.book[BookInfo]
    output = ctx.actions.declare_file(ctx.label.name + ".epub")
    args = ctx.actions.args()
    args.add("epub")
    args.add(edition.manifest)
    args.add(output)
    args.add(ctx.attr.modified)
    ctx.actions.run(
        executable = ctx.executable._tool,
        inputs = depset([edition.manifest], transitive = [edition.srcs]),
        outputs = [output],
        arguments = [args],
        mnemonic = "BookEpub",
        progress_message = "Exporting EPUB %{label}",
    )
    return [DefaultInfo(files = depset([output]))]

book_epub = rule(
    implementation = _epub_impl,
    doc = "Exports a book as a single EPUB 3 file.",
    attrs = {
        "book": attr.label(mandatory = True, providers = [BookInfo], doc = "Edition to export."),
        "modified": attr.string(default = "1980-01-01T00:00:00Z", doc = "UTC modification time in YYYY-MM-DDThh:mm:ssZ format."),
        "_tool": _BOOK_TOOL,
    },
)
