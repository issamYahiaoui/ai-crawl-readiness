# Sourced by the tapes before recording. caption clears the screen and prints a
# caption bar that stays on screen while the next command runs.
caption() { clear; printf '\n \033[1;38;5;16;48;5;79m %s \033[0m\n\n' "$*"; }
export PS1='\[\033[38;5;79m\]$\[\033[0m\] '
