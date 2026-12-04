# Short README demo: under 30 seconds. Regenerate with `make demo`.
Output assets/demo.gif
Set Shell bash
Set FontSize 15
Set Width 1100
Set Height 820
Set Padding 20
Set Theme { "name": "Ink", "black": "#0a0a0a", "red": "#f5f5f5", "green": "#d6d6d6", "yellow": "#e8e8e8", "blue": "#bdbdbd", "magenta": "#bdbdbd", "cyan": "#bdbdbd", "white": "#f5f5f5", "brightBlack": "#9a9a9a", "brightRed": "#ffffff", "brightGreen": "#e0e0e0", "brightYellow": "#eeeeee", "brightBlue": "#cccccc", "brightMagenta": "#cccccc", "brightCyan": "#cccccc", "brightWhite": "#ffffff", "background": "#0a0a0a", "foreground": "#d6d6d6", "selection": "#2e2e2e", "cursor": "#f5f5f5" }
Set TypingSpeed 35ms

Hide
Type "source demo/captions.sh && clear"
Enter
Show

Type "crawl-ready --allow-private http://127.0.0.1:8082/"
Sleep 300ms
Enter
Sleep 6s
Screenshot assets/demo.png
Sleep 1s

Type "clear; crawl-ready --allow-private --min-score 70 http://127.0.0.1:8082/ >/dev/null; echo exit $?"
Sleep 300ms
Enter
Sleep 3s

Type "crawl-ready --allow-private --min-score 70 http://127.0.0.1:8081/ | tail -n 1"
Sleep 300ms
Enter
Sleep 4s
