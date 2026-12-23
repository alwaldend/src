## 1. Launch

- [x] 1.1 Test launch, focus and alignment.
- [x] 1.2 Implement launcher branding, title inset and keyboard request.
- [x] 1.3 Verify the packaged icon and runtime behavior.

On Android 15 the title, word count and placeholder all began at x=88.
The launcher displayed the new icon. Opening it after force-stop showed
the keyboard and accepted text without a tap. Returning via a launcher
intent also showed it. After manual dismissal, Clear and Undo left it
closed. The previous build also opened the keyboard on this emulator,
so the original intermittent failure was not reproduced.
