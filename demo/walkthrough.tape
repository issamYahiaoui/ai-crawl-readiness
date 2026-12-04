# Walkthrough video, 1 to 3 minutes, with on-screen captions. Regenerate with `make demo`.
Output demo/out/walkthrough.mp4
Set Shell bash
Set FontSize 16
Set Width 1280
Set Height 860
Set Padding 24
Set Theme { "name": "Ink", "black": "#0a0a0a", "red": "#f5f5f5", "green": "#d6d6d6", "yellow": "#e8e8e8", "blue": "#bdbdbd", "magenta": "#bdbdbd", "cyan": "#bdbdbd", "white": "#f5f5f5", "brightBlack": "#9a9a9a", "brightRed": "#ffffff", "brightGreen": "#e0e0e0", "brightYellow": "#eeeeee", "brightBlue": "#cccccc", "brightMagenta": "#cccccc", "brightCyan": "#cccccc", "brightWhite": "#ffffff", "background": "#0a0a0a", "foreground": "#d6d6d6", "selection": "#2e2e2e", "cursor": "#f5f5f5" }
Set TypingSpeed 35ms
Set Framerate 30

Hide
Type "source demo/captions.sh"
Enter
Type "caption '1/7  Open Door checks whether AI crawlers and answer engines can read a page.'"
Enter
Show
Sleep 3s
Type "crawl-ready --version"
Enter
Sleep 4s

Hide
Type "caption '2/7  A single-page app: without JavaScript, crawlers see an empty shell.'"
Enter
Show
Sleep 2s
Type "crawl-ready --allow-private http://127.0.0.1:8082/"
Enter
Sleep 14s

Hide
Type "caption '3/7  A page built for crawlers: every check passes, each with its evidence.'"
Enter
Show
Sleep 2s
Type "crawl-ready --allow-private http://127.0.0.1:8081/ | head -n 40"
Enter
Sleep 16s

Hide
Type "caption '4/7  robots.txt is read per named AI crawler, answer engines and training bots apart.'"
Enter
Show
Sleep 2s
Type "crawl-ready --allow-private http://127.0.0.1:8084/ | head -n 16"
Enter
Sleep 14s

Hide
Type "caption '5/7  JSON for scripts, and a self-contained HTML report for people.'"
Enter
Show
Sleep 2s
Type "crawl-ready --allow-private --format json --html report.html http://127.0.0.1:8083/ | jq -c '{score, checks: [.checks[] | {(.id): .status}] | add}'"
Enter
Sleep 12s

Hide
Type "caption '6/7  Private and internal addresses are refused, cloud metadata included.'"
Enter
Show
Sleep 2s
Type "crawl-ready http://169.254.169.254/latest/meta-data/; echo exit $?"
Enter
Sleep 8s

Hide
Type "caption '7/7  In CI, the GitHub Action fails the build below a minimum score.'"
Enter
Show
Sleep 2s
Type "cat demo/workflow-example.yml"
Enter
Sleep 7s
Type "crawl-ready --allow-private --min-score 80 http://127.0.0.1:8083/ >/dev/null; echo exit $?"
Enter
Sleep 8s
