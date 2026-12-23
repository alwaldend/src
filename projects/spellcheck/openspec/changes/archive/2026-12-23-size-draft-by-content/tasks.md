## 1. Android editor

- [x] 1.1 Reproduce the keyboard resize.
- [x] 1.2 Implement the bounded field and icon controls.
- [x] 1.3 Verify keyboard, scrolling and clipboard behavior.

On Android 15 the editor and supporting row measured 495 pixels both
before and after opening the keyboard. Five lines measured 561 pixels.
Ten and twelve lines measured 891 pixels. Copying, clearing and pasting
restored all twelve lines. The empty field showed the paste icon again.
