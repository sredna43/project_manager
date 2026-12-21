# Project Manager (pm)

`pm create` - Create a new project

`pm list` - List all projects

`pm` - Opens TUI

When creating a project, `pm` prints its new location after the TUI exits. A
program cannot change the working directory of its parent shell, so add this
fish wrapper to `~/.config/fish/functions/pm.fish` to automatically `cd` there:

```fish
function pm
    set -l target (command pm $argv)
    set -l pm_status $status
    if test $pm_status -ne 0
        return $pm_status
    end
    if test -n "$target"; and test -d "$target"
        cd -- "$target"
    end
end
```
