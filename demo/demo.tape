# Short README demo: under 30 seconds. Regenerate with `make demo`.
Output assets/demo.gif
Set Shell bash
Set FontSize 15
Set Width 1100
Set Height 820
Set Padding 20
Set Theme "Catppuccin Mocha"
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
