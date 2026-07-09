# 📄 PDF Generation Engine

The `fflow pdf` command is a highly advanced typesetting and document generation engine. It seamlessly converts Source Code (with syntax themes), Markdown, CSV, and Images into professional-grade PDFs using intelligent layout heuristics.

---

## 🎨 Built-in Formatting Presets

The fastest way to achieve production-ready output is by using the `--preset` flag. Presets automatically inject complex typographic rules tailored to your document's purpose. All presets fully support `--lang` localization (`en` / `ru`).

| Preset | Ideal Use Case | Styling & Behavior |
| :--- | :--- | :--- |
| `AcademicReport` | University reports, Drafts | 14pt Arial, 20mm margins, 1.5 line spacing. Auto-generates captions like "Table - X" or "Figure - Y". |
| `ScientificArticle` | Journals (VAK/RINC) | 12pt Times New Roman, right-aligned table headers, strict margin adherence. |
| `SourceCode` | Pull Requests, Archiving | 9pt Courier, gray code blocks `(240,240,240)`, minimal 10mm padding, disabled captions. |
| `ServerLogs` | Audit trails, Traces | Landscape orientation, dense 7pt font, extremely narrow margins. |
| `Cheatsheet` | Quick references, Notes | Multi-column friendly (via margins), 6pt font, high data density. |
| `A4Portrait` | Standard text files | Default standard A4 behavior. |
| `A4Landscape`| Wide CSVs | Rotates page to fit wide data arrays. |
| `A3DataHeavy` | Massive datasets | Uses A3 paper size in Landscape. Table columns stretch aggressively. |
| `PhotoAlbum` | Galleries | Centers images, injects metadata captions at the bottom. |

---

## ⚙️ Granular Configuration Flags

Every parameter defined by a preset can be overridden via CLI flags.

### 📐 Layout & Dimensions
| Flag | Description | Default |
| :--- | :--- | :--- |
| `--orientation` | Page orientation (`portrait`, `landscape`). | `portrait` |
| `--page-size` | Standard page sizes (`A3`, `A4`, `A5`, `Letter`). | `A4` |
| `--margin` | Base margin in millimeters. | `10.0` |
| `--margin-left` | Left margin override. | - |
| `--margin-top` | Top margin override. | - |
| `--margin-right`| Right margin override. | - |
| `--margin-bottom`| Bottom margin override. | - |

### 🔤 Typography
| Flag | Description | Default |
| :--- | :--- | :--- |
| `--font-family` | Base font family (`Arial`, `Times`, `Courier`). | `Arial` |
| `--font-size` | Base font size (pt). | `12.0` |
| `--line-spacing`| Multiplier for line heights (e.g., `1.5`). | `1.2` |
| `--text-color` | RGB text color (e.g., `0,0,0`). | `0,0,0` |

### 💻 Code Blocks & Syntax
| Flag | Description |
| :--- | :--- |
| `--code-font-family` | Monospace font for code blocks (`Courier`). |
| `--code-font-size` | Specific font size for source code. |
| `--code-bg-color` | RGB background for code blocks (e.g., `245,245,245`). |
| `--code-padding` | Padding inside the code block (mm). |

### 📊 Tables (CSV)
| Flag | Description |
| :--- | :--- |
| `--table-border` | Show cell borders (boolean). |
| `--table-header-bg` | RGB background for header rows. |
| `--table-stretch-width`| Force table to stretch across page width (boolean). |
| `--table-padding` | Cell padding (mm). |
| `--table-header-align` | Header alignment (`L`, `C`, `R`). |

### 🖼️ Images & Captions
| Flag | Description |
| :--- | :--- |
| `--image-align` | Alignment of images (`L`, `C`, `R`). |
| `--caption-enable` | Enable auto-captions for tables/images (boolean). |
| `--caption-align` | Alignment of captions. |
| `--caption-font-size`| Font size for captions. |

---

## 💡 Examples

**1. Generate an Academic Report in Russian from Markdown files:**
```bash
fflow pdf -e .md --preset AcademicReport --lang ru -o report.pdf
```

**2. Generate a Source Code PDF with customized colors:**
```bash
fflow pdf -e .go --preset SourceCode --code-bg-color "200,200,200" -o backend_code.pdf
```
