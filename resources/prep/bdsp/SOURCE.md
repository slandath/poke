# Source: Brilliant Diamond and Shining Pearl battle data

Game prep (spec 12) reads the two files in this folder:

| File | Upstream file |
| --- | --- |
| `league.txt` | [`leagues/bdsp.txt`](https://github.com/domtronn/nuzlocke.data/blob/baf5df5a00b5f0772a9e5c9867ec9fe6b2891278/leagues/bdsp.txt) |
| `routes.txt` | [`routes/bdsp.txt`](https://github.com/domtronn/nuzlocke.data/blob/baf5df5a00b5f0772a9e5c9867ec9fe6b2891278/routes/bdsp.txt) |

- **Upstream:** [domtronn/nuzlocke.data](https://github.com/domtronn/nuzlocke.data) by domtronn
- **Commit:** `baf5df5a00b5f0772a9e5c9867ec9fe6b2891278` (the files were last edited upstream on 2021-12-26)
- **Copied:** 2026-12-31. The first commit that adds these files has them byte for byte as upstream. Every later change is listed below, each in its own commit.
- **License:** the upstream repository has no license. poke is public and MIT-licensed, and the owner chose to copy the data with credit anyway (spec 12, decision 1). Every game prep page credits the upstream repository. This folder is not covered by poke's MIT license.

## Format

`league.txt` holds the rosters. `--<id>|<name>|<type>|<link>#<location>` starts a battle, an optional `==key:value|key:value` line under it sets flags (only `double:true` is read), and each row after it is `pokemon|level|move1,…,move4|ability|held-item|starter`. Species and moves are PokeAPI slugs. `starter` names the **player's** starter type (`grass`, `fire` or `water`) that the row appears for; a blank `starter` means the row always appears. Lines starting with `#` are section headings.

`routes.txt` gives the story order. Its battle lines are `--<location>|<id>|<type>|<name>`, top to bottom. Its other lines (wild encounters) aren't read.

## Local changes

1. **Added Barry's Route 201 battle** (`b0`), the first battle of the story: his starter alone at Lv 5, the one strong against yours, with the same moves as his Lv 9 starter on Route 203. Upstream starts at Route 203. Battle line added to `routes.txt` as the first battle.
2. **Saturn's first battle is at Lake Valor** (`sat1`). Upstream has "Vallor Cavern" in `league.txt` and "Valor Cavern" in `routes.txt`; both now say "Lake Valor".
3. **Mars & Jupiter is a double battle** (`mnj`): added `==double:true` under its header, the flag line other `nuzlocke.data` league files already use for double battles.
4. **Fixed the "Valley Windoworks" typo** in Mars's first battle line in `routes.txt` (`mars1`), which game prep shows as the location. It now says "Valley Windworks", like the encounter line above it. (Agent decision: not in spec 12's list of proposed fixes.)
