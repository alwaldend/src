## Decisions

Normalize only tar directory entries before calling `os.Root.MkdirAll`.
The root still enforces path containment. Other tar entry types keep their
existing path handling.
