# The README demo. Re-record with `just demo` after the output of decode or encode changes.
Output docs/demo.gif

Require ohm

Set Shell bash
Set FontSize 20
Set Width 1000
Set Height 520
Set Theme "Catppuccin Mocha"
Set TypingSpeed 60ms

# The dev shell's bash shows VHS's default prompt codes literally, so set a plain one off camera.
Hide
Type "PS1='> '; clear"
Enter
Sleep 500ms
Show

Sleep 500ms
Type "ohm decode yellow violet red"
Enter
Sleep 3s

Type "ohm encode 4k7"
Enter
Sleep 5s
