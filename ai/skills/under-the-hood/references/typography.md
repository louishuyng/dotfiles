# Page and type

`book.css` sets every value below. Do not restyle a page; write markup that
uses these styles. This file says what the styles are for, so that the page
you write lets them work.

## The reading column

| What | Value | Why |
| --- | --- | --- |
| Line length | 68 characters | Longer lines lose the eye on the way back |
| Body text | 17px, 28px line (30px in Vietnamese) | Vietnamese stacks marks above vowels and needs the room |
| Inline code | 0.875 of the text around it | Function names appear in most sentences; they must not look like footnotes |
| Paragraph gap | 16px | A paragraph is one idea; the gap shows where one ends |
| Section gap | 56px, heading 22px semibold | A reader who scans sees each part start |
| Figures | Up to 960px, wider than the text | The diagram is the anchor of the chapter |

## Rules for the page you write

1. **One paragraph, one idea, at most five lines on a desktop screen.** A
   paragraph that runs longer hides two ideas; split it.
2. **Break the grey.** No more than two paragraphs in a row without
   something to look at: an aid, a code block, a list, a callout.
3. **Headings say what the section answers.** "Why not assign the state at
   once?" beats "Design".
4. **Lists are for parallel items**, three or more. Steps in order are an
   `<ol>`. Two items are a sentence.
5. **Code font for every name the reader could type**: functions, fields,
   files, values. Nothing else.
6. **Emphasis is rare.** `<em>` marks a term on the line that defines it.
   `<strong>` is for the label of a step. No bold sentences.
7. **Tables only for facts with two or more attributes.** A table with one
   column of text is a list.
8. **Never put a heading directly above another heading**, or end a section
   with a lone heading and a code block. Say one sentence first.

## The rhythm of a chapter

Seen from far away, a chapter alternates text and things to look at:

1. Title, the scene, the answer.
2. The stepped figure.
3. "How it works": paragraph, aid, paragraph, paragraph or callout.
4. The decision table.
5. Code with numbered notes.
6. The predict question.
7. Summary, the line that leads to the next chapter, sources.

If two neighbours in this list are both plain text for more than a screen,
add an aid or cut words.
