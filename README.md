# cursorhide

Tiny Windows tray-less utility: press **Page Down** to hide the mouse cursor system-wide (it stays hidden even when you move the mouse), press it again to bring it back. **Shift+Page Down** restores the cursor and quits.

Build: `GOOS=windows GOARCH=amd64 go build -ldflags "-H=windowsgui -s -w" -o cursorhide.exe .`
