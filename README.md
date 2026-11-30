# MathSheet

**Printable math worksheets in one click, with an answer key.**

MathSheet is a small Windows app for teachers, tutors and parents. Choose a topic, a difficulty and how many questions you want, and the sheet appears on screen ready to save as a print-ready A4 PDF, with a separate answer key page.

![MathSheet](screenshot-app.png)

## What it does

- **Eight topics:** arithmetic, fractions, percentages, linear equations, order of operations, GCD and LCM, powers and roots, geometry.
- **Three difficulty levels** for every topic.
- **5 to 50 questions**, in one, two or three columns.
- **Answer key page** numbered exactly like the worksheet.
- **Set number:** the same number always rebuilds the same sheet, so you can reprint a copy or give a different set to the next class.
- **Works offline.** No account, no sign-up, nothing sent anywhere. The app runs on your own PC.

## Screenshots

| Worksheet | Answer key |
| --- | --- |
| ![Worksheet](screenshot-sheet.png) | ![Answer key](screenshot-answers.png) |

## Running it

1. Download `MathSheet.exe` from the [latest release](../../releases/latest).
2. Double-click it. Windows SmartScreen may warn about a new, unsigned program: choose **More info** then **Run anyway**.
3. Your browser opens the app at a local address on your own computer. Pick your options and press **Download PDF**.

Windows 10 or 11, 64-bit. Nothing to install.

The app stops on its own after 45 minutes without use, or you can close it from the page. The PDF is saved wherever your browser saves downloads.

### Command line

The same program can build a sheet without opening the window:

```
MathSheet.exe --pdf sheet.pdf --topic fractions --level hard --count 24 --columns 2 --seed 481 --title "Fractions Practice"
```

| Option | Meaning |
| --- | --- |
| `--pdf` | Where to write the PDF, then exit |
| `--topic` | `arithmetic`, `fractions`, `percents`, `equations`, `orderops`, `gcdlcm`, `powers`, `geometry` |
| `--level` | `easy`, `medium`, `hard` |
| `--count` | Number of questions, 1 to 60 |
| `--columns` | 1, 2 or 3 |
| `--seed` | Set number; the same seed gives the same sheet |
| `--key` | Include the answer key page (on by default; `--key=false` to leave it out) |
| `--title` | Worksheet title |

## What has been tested

Being straight about it:

- The question generator and the PDF builder are covered by automated tests that check every answer for correctness, that no question repeats inside a sheet, and that the same set number always gives the same sheet. Those tests pass.
- The Windows executable was built for 64-bit Windows but has **not** been run on a real Windows machine yet. The code that opens the browser and hides the console window is the only Windows-specific part.
- The interface was rendered and checked in Chrome from the same source, which is what the screenshots show.
- Sheets with 1, 2 and 3 columns and up to 50 questions were generated and checked as PDFs.

If something misbehaves on your PC, please open an issue with the Windows version and what you clicked.

## Build from source

You need Go 1.21 or newer.

```
go build -o MathSheet.exe .
```

For the Windows binary from another system:

```
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o MathSheet.exe .
```

The fonts bundled with the program are DejaVu Sans, which is free to redistribute under its own licence.

## Licence

MIT. See [LICENSE](LICENSE).

---

## بالعربية

**ماث شيت** برنامج صغير لويندوز لصناعة أوراق عمل رياضيات جاهزة للطباعة في ثوانٍ.

- ثمانية موضوعات: الحساب، الكسور، النسبة المئوية، المعادلات الخطية، ترتيب العمليات، القاسم والمضاعف المشترك، الأسس والجذور، الهندسة.
- ثلاثة مستويات للصعوبة، ومن 5 إلى 50 سؤالًا في عمود أو عمودين أو ثلاثة.
- صفحة إجابات مرقّمة مثل الورقة تمامًا.
- رقم المجموعة: نفس الرقم يعطي نفس الورقة دائمًا.
- يعمل بدون إنترنت، وبدون تسجيل.

شغّل `MathSheet.exe` ثم اضغط **Download PDF**. يعمل على ويندوز 10 و11 (64 بت).

إنشاء أحمد سيد
