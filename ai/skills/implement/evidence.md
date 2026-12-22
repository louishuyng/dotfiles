# Evidence in a PR

A PR that changes what a user sees needs evidence a reviewer can check in one
pass: what to do, what to expect, and the screenshot or video that shows it.
Evidence goes in the PR body, never only in a comment or on the ticket. What
to capture and how is in the [evidence](../evidence/SKILL.md) skill; this file
holds the PR layout and the upload.

## When it is required

Any PR that changes a screen, component, text or interaction. Capture it while
you verify, not when you write the PR. If you cannot capture it (no
environment, a flag is off), say why in the PR body.

## One block per scenario

Group the acceptance criteria into scenarios a reviewer can repeat. Each
scenario gets one block:

````markdown
### AC 3: a read-only user sees no Delete button

1. Sign in on staging as a read-only user.
2. Open project Demo.
3. Click the **Settings** tab.

Expected: no **Delete project** button.

https://github.com/user-attachments/assets/<id>
````

- The heading names the AC and the result in plain words.
- Steps are a numbered list, one action per step. Never chain actions with
  arrows or commas on one line.
- Name the user by role, the URL or record, and the exact control in bold.
  Never a password.
- `Expected:` is one line.
- The media URL stands alone on its own line, with a blank line above and
  below. GitHub renders a video player or image only there; inside a bullet it
  renders as a bare link.

Failing or partly passing scenarios go first. Show at most five blocks. Put
the rest under one `<details>` element, with a blank line after `<summary>` so
the Markdown inside still renders:

````markdown
<details>
<summary>AC 9 to 12: filters and Reset</summary>

### AC 9: ...

</details>
````

## Before and after

For a visual change, compare in a table so the two images sit side by side:

```markdown
| Before | After |
|---|---|
| <img src="https://github.com/user-attachments/assets/<id>" width="400"> | <img src="https://github.com/user-attachments/assets/<id>" width="400"> |
```

For a change that ships on more than one platform (iOS and Android, or desktop
and mobile web), put the platforms side by side in one table per scenario:

```markdown
| iOS | Android |
|---|---|
| <img src="https://github.com/user-attachments/assets/<id>" width="320"> | <img src="https://github.com/user-attachments/assets/<id>" width="320"> |
```

Phone screenshots get `width="320"` so two fit the column; desktop frames
alone get `width="860"`. Name the device and OS version, such as
"iPhone 16 Pro, iOS 18.1, Simulator".

## Media in a table

A table cell holds the media itself, never a file name. Use
`<img src="..." width="...">` for a screenshot or a GIF. GitHub plays an MP4
only on its own line, so for a video the cell links to the scenario block that
holds it, such as `[▶ AC 4](#ac-4-sync-now-refreshes-the-list)`.

## Upload to GitHub

GitHub has no API for PR attachments. Upload through the PR page in a browser
signed in to GitHub:

1. Open the PR as a draft: `gh pr create --draft ...`.
2. On the PR page, dispatch a synthetic `paste` event with a `File` built from
   the file's bytes into the comment textarea,
   `textarea[aria-label="Markdown value"]`. One event can carry several files.
3. Wait until the textarea holds a `https://github.com/user-attachments/assets/`
   URL, copy it, and clear the textarea. Do not submit the comment.
4. Put the URLs into the body file and run `gh pr edit <n> --body-file <file>`.
5. Open the PR page and check that every video plays and every image shows.
6. Mark the PR ready: `gh pr ready <n>`.

On GitLab, upload with `glab api projects/:id/uploads -F file=@<path>` and put
the returned Markdown into the MR description.
