"""Generate a transparent HyperFrames title track from the dance subtitles."""

import datetime
import html
import pathlib
import sys


def _seconds(timestamp: str) -> float:
    """Convert a SubRip timecode to seconds on the HyperFrames timeline."""
    time: datetime.time = datetime.time.fromisoformat(timestamp)
    return (
        time.hour * 3600
        + time.minute * 60
        + time.second
        + time.microsecond / 1e6
    )


def _cards(subtitles: str) -> str:
    """Escape the text while preserving timing and line breaks for each card."""
    cards: list[str] = []
    blocks: list[str] = subtitles.strip().split("\n\n")
    for index, block in enumerate(blocks, start=1):
        _, timing, *lines = block.splitlines()
        start, end = map(_seconds, timing.split(" --> "))
        body: str = "<br>".join(map(html.escape, lines))
        cards.append(
            f'<div id="cue-{index}" class="clip" data-start="{start:.3f}" '
            f'data-duration="{end - start:.3f}" data-track-index="0">'
            f"<span>{body}</span></div>"
        )
    return "\n      ".join(cards)


def _main() -> None:
    """Write the self-contained HTML composition into the build directory."""
    template, source, output = map(pathlib.Path, sys.argv[1:])
    page: str = template.read_text(encoding="utf-8")
    cards: str = _cards(source.read_text(encoding="utf-8"))
    output.write_text(
        page.replace("<!-- captions -->", cards), encoding="utf-8"
    )


if __name__ == "__main__":
    _main()
