---
description: Design an Alates website, theme, plugins, and starter articles from a plain-language brief
argument-hint: <describe your website, business, or topic>
---

Using the **alates-studio** skill, design a complete website for `$ARGUMENTS`.

1. If the Alates MCP tools (`alates_apply_site_design` / `alates_create_page`) are connected and the user supplied their subdomain + token (or Go CMS connection), apply the design directly via MCP.
2. Otherwise, output **one single valid JSON code block** following the Hosted Site Design Schema (matching the user's language) with tailored `theme`, `primary_color`, `accent_color`, `hero_title`, `sections_html` (3 `.al-ai-card` items + 1 `.al-ai-quote`), `about_html` (with 2 `<h2>` headings for Compass Outline ToC), `enable_plugins`, and 2 starter `posts`, plus a 1-line instruction to paste it into `https://<subdomain>.alates.org/admin`.
