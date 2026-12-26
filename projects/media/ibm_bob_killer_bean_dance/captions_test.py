"""Verify the HyperFrames timeline against the editable subtitle file."""

import html
import pathlib
import re
import unittest


def _timecode(seconds: float) -> str:
    """Convert the generated timeline position back to a subtitle timecode."""
    minutes, millis = divmod(round(seconds * 1000), 60000)
    whole, fraction = divmod(millis, 1000)
    return f"00:{minutes:02}:{whole:02},{fraction:03}"


class _CaptionTest(unittest.TestCase):
    """Check that the edit shows one complete card at a time."""

    def test_timeline(self) -> None:
        """Catch missing, overlapping, truncated or misplaced caption cards."""
        folder: pathlib.Path = pathlib.Path(__file__).parent
        page: str = (folder / "index.html").read_text(encoding="utf-8")
        source: str = (folder / "captions.srt").read_text(encoding="utf-8")
        cards: list[tuple[str, str, str]] = re.findall(
            r'class="clip" data-start="([.\d]+)" data-duration="([.\d]+)"'
            r"[^>]*><span>(.*?)</span>",
            page,
        )
        self.assertTrue(cards)
        end: float = 0
        for card, cue in zip(cards, source.strip().split("\n\n"), strict=True):
            start, duration, body = card
            self.assertGreater(float(start), end)
            self.assertGreater(float(duration), 2)
            end = float(start) + float(duration)
            _, interval, *lines = cue.splitlines()
            self.assertEqual(
                f"{_timecode(float(start))} --> {_timecode(end)}", interval
            )
            self.assertEqual(
                [html.unescape(line) for line in body.split("<br>")], lines
            )
        self.assertLess(end, 4178 / 48)
        self.assertGreater(end, 86)


if __name__ == "__main__":
    unittest.main()
