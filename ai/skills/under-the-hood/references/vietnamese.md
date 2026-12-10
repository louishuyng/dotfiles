# Bản tiếng Việt

The Vietnamese edition is written, not translated, in the register of a good
Vietnamese technical book: clear, exact, and calm. Read `reader.md` and
`writing.md` first; every rule there holds. This file adds what is particular
to Vietnamese.

## Method

1. Read the English chapter until you could explain it without looking.
2. Write each part again in Vietnamese from the figure and the outline.
3. Compare with the English for facts only: none added, none lost, the same
   numbers and the same names.

Markup, code, the labels inside a figure, ids and links stay exactly as they
are. Only the prose is new.

## Register

Written Vietnamese that a senior engineer would put in a book or in careful
internal documentation. Two failures sit on either side of it.

| | Sounds like | Example |
| --- | --- | --- |
| Translated | A machine | "Nó tạo một update. State của bạn không thay đổi cho đến khi lần render kế tiếp." |
| Chatty | A forum post | "Chưa có gì thay đổi cả đâu. Nó chỉ ghi lại một mẩu ghi chú thôi, rồi thả vào hàng đợi." |
| **Right** | A book | "`setState` không gán giá trị mới cho state. Hàm này tạo một đối tượng update, gồm giá trị mới (hoặc hàm cập nhật) và lane, tức độ ưu tiên của update, rồi nối đối tượng đó vào hàng đợi của hook. Đến lần render kế tiếp, React mới áp dụng lần lượt các update trong hàng đợi để tính ra state mới." |

Rules:

- **"bạn" for the reader.** The writer does not appear: no "mình", no "tôi".
  Use "ta" or "chúng ta" only for a thing done together ("ta lần theo một lần
  click"). Never "người dùng" for the reader.
- **No spoken particles at the end of a sentence**: "thôi", "đâu", "cả",
  "luôn", "nhé", "nha", "ha". Connecting words inside the sentence are
  welcome and needed: "vì", "nên", "do đó", "tức là", "trong khi", "nhưng",
  "thì", "mới".
- **No invented or cute nouns.** "đối tượng update", not "mẩu ghi chú".
  "bỏ qua bước render", not "lối tắt".
- **Literal verbs**: tạo, nối vào, đọc, đánh dấu, trả về, lên lịch, so sánh,
  bỏ qua, áp dụng. Software does not "hỏi", "biết tin", "xin", "nằm chờ".
- **Name the subject.** Repeat the noun or the function name instead of
  "nó". Drop the subject only where written Vietnamese normally does.
- **Full sentences.** A sentence has a subject and a predicate. Fragments are
  for figure labels only.

## Calques to avoid

- **"của bạn" after every noun.** English needs "your"; Vietnamese mostly
  does not. Write "state", "handler", not "state của bạn".
- **"một" as the article "a"** before every noun.
- **Passive with "được/bị … bởi".** Make it active: "React gọi lại
  component".
- **"điều này", "việc này" as a subject.** Say what happens: "Nhờ vậy React
  gộp được ba update vào một lần render."
- **Noun chains**: "sự thay đổi của trạng thái" is "state thay đổi".
- **"Bạn có thể thấy rằng", "Cần lưu ý rằng".** Cut and state the fact.

## Terms

Keep in English, in the form the source uses, every word the reader will type
or see in a stack trace: `setState`, hook, fiber, lane, render, commit,
state, props, component, update, root, key, and each glossary term. No
plural form: "ba update", "các hook".

Translate the ordinary words around them. Choose one Vietnamese word for each
and list the choices in `outline.md` under "Từ dùng trong bản Việt" before
writing; give the list to every chapter writer. Typical choices: hàng đợi
(queue), độ ưu tiên (priority), cây (tree), đối tượng (object), bỏ qua
(skip), gộp (batch, as a verb), lên lịch (schedule), lần render (one render).

Define an English term in Vietnamese where it first appears in a chapter:
"lane, tức một bit đánh dấu độ ưu tiên của update". After that, the term
alone.

## Fixed labels

Use these everywhere, so the two editions match part for part.

| English | Vietnamese |
| --- | --- |
| How it works | Cơ chế hoạt động |
| Obvious way | Cách làm trực tiếp |
| Where it breaks | Vấn đề |
| What React does (the tool's name) | Cách React giải quyết |
| What it costs | Đánh đổi |
| Predict, then open | Dự đoán trước khi mở |
| Common mistake | Lỗi thường gặp |
| In your code | Trong code của bạn |
| Next: | Tiếp theo: |
| Summary | Tóm tắt chương |
| Sources · checked on … | Nguồn · đã kiểm tra trên … |
| Not documented. My reading: | Tài liệu không nêu rõ. Theo cách hiểu của người viết: |
| Cheatsheet | Tóm tắt |
| Glossary | Thuật ngữ |
| Preface | Lời nói đầu |

## Review

Read the chapter as a page from a Vietnamese technical book. Any sentence
that sounds translated, and any sentence that sounds like a chat message,
gets rewritten.

The check counts 1.5 Vietnamese syllables as one word, so the budgets hold.
