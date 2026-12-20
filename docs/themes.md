# Themes

Open [`/config/themes`](http://localhost:3000/config/themes) on your running app
to compare all ten themes in light and dark using the same cards as the digest.
Hover or Tab to preview interaction styles, or expand a sample to see the title
divider. Themes change colors only. Digest pages follow your browser's light
or dark preference.

Set [`ui.theme`](config.md#appearance-ui) to a theme ID below. Omit the setting
or use `default` to keep the original look. Unknown or retired IDs fail config
validation, so replace any old `family-accent` name before restarting. A new
theme applies to newly generated digests; saved archives keep their original look.

| ID | Look |
| :--- | :--- |
| `default` | Original gray or slate surfaces, blue links, and orange selection. |
| `paper` | Parchment, warm brown, and oxblood links. |
| `ink` | High-contrast black, white, and gray. |
| `terminal` | Phosphor green with amber selection. |
| `orchard` | Lilac and deep plum with amber selection. |
| `harbor` | Sea-glass and deep maritime teal. |
| `kiln` | Terracotta, warm porcelain, and a cool green selection. |
| `blueprint` | Periwinkle and indigo with gold selection. |
| `marquee` | Raspberry and citrus. |
| `solstice` | Sunflower and olive. |
