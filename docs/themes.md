# Themes

Open [`/config/themes`](http://localhost:3000/config/themes) on your running app to see every pair in light and dark. No dev image needed.

## Default

Omit [`ui.theme`](config.md#appearance-ui) or set it to `default` for the original palette: light gray or dark slate, with blue links and an orange selection.

## Families and accents

Theme names are `family-accent`. The family sets the backgrounds; the accent colors links and focus. Every family works with every accent.

| Family | Light and dark surfaces |
| :--- | :--- |
| `paper` | Parchment and dark coffee |
| `slate` | Cool blue-gray |
| `dusk` | Lavender and deep violet |
| `ink` | White, gray, and charcoal |
| `moss` | Pale green and deep forest |
| `clay` | Peach and dark terracotta |

| Accent | Color |
| :--- | :--- |
| `amber` | Gold |
| `ember` | Red-orange |
| `fern` | Green |
| `glacier` | Ice blue |
| `indigo` | Blue-violet |
| `plum` | Purple |
| `rose` | Pink |
| `teal` | Blue-green |

Moss + Teal → set `ui.theme` to `moss-teal` and restart. Your browser picks light or dark when you read a digest.
