# Language convention

## German

- Proper Umlaute (ä, ö, ü, ß), never ae/oe/ue/ss. This holds everywhere German text appears, commit messages included.
- GitHub issues (titles, bodies, comments, Wayfinder map, tickets, resolution comments, everything on the tracker).
- Commit messages (format: `git-workflow.md`).
- Markdown meant for the user: `README.md`, `GLOSSARY.md`, `docs/adr/`, `docs/*.md` describing the product or domain.
- Text in the app (templates, messages).
- Roles in UI text, `README.md` and `GLOSSARY.md` are gendered with a colon (Mieter:in, Vermieter:in, plural Mieter:innen). Code, environment variables (`VERMIETER_PASSWORD`, `MIETER_WOHNUNG1_PASSWORD`) and URL parameters keep the short form so existing installations keep running.

## English

- Code comments (`.go`, `.html`, any other source file), regardless of the language of the ticket or commit for that change.
- Markdown internal to development and tooling: `AGENTS.md`, `CLAUDE.md`, `docs/agents/`.
- The local agent definitions in `.claude/agents/`.

## Layout of Markdown prose

Write one sentence per line in `README.md` and `GLOSSARY.md`, as a paragraph or a list item (continuation lines of a list item indented). Markdown renders the same, and two tickets that change different sentences of one paragraph no longer conflict on the whole line.
