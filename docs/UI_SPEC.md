# Vasu UI — Visual & Interaction Specification
> **Design Language: Premium Soft-Tech.** Inspired by Trupeer.ai. Every frontend component must adhere to these tokens and patterns.

---

## 1. Design Tokens (Colors & Typography)

### Color Palette
| Token | Hex | Usage |
|-------|-----|-------|
| **App Background** | `#F8F9FC` | Main workspace background (soft blue-white) |
| **Card Background** | `#FFFFFF` | Primary container background |
| **Primary Accent** | `#6366F1` | Indigo: Buttons, active states, progress indicators |
| **Success Accent** | `#22C55E` | Emerald: Completed status, "Ready" states |
| **Warning/Error** | `#EF4444` | Red: Failed status, form validation errors |
| **Text (Body)** | `#2F2F2F` | Graphite for high legibility |
| **Text (Secondary)**| `#6B7280` | Gray: Metadata, description text |

### Typography
- **Primary Font**: `Inter` (Sans-serif)
  - `400`: Regular metadata
  - `500`: Standard body text
  - `600`: Semibold for headers and labels
- **Display Font**: `Fraunces` (Serif) — *Optional for Hero sections/Marketing headings*
  - `500`: Sophisticated display titles

### Layout & Shape
- **Corner Radius**: 
  - Containers/Cards: `24px` to `32px` (Squircle aesthetic)
  - UI Controls (Buttons/Inputs): `12px`
  - Badges/Status: `full` (Pill-shaped)
- **Shadows**: 
  - `Soft Shadow`: `0 10px 40px rgba(0, 0, 0, 0.04), 0 2px 10px rgba(0, 0, 0, 0.02)`
  - *Avoid harsh black outlines.*

---

## 2. Component Design

### 2.1 JobSubmitForm (View 1)
- **Drag & Drop Zone**:
  - Dotted/Dashed border in primary indigo.
  - Hover state: Border turns solid with a soft indigo outer glow.
  - Show file name and size immediately upon selection.
- **Form Controls**:
  - `JobType` selector as a high-quality toggle or card-selector (not a standard HTML `<select>`).
  - **Conditional Fields**: Subtitle (SRT) upload only appears if "Overlay" is selected.
  - **Collapsible "Advanced Options"**: Uses a smooth accordion transition (Framer Motion) for JSON config or detailed fields.

### 2.2 LiveStatusCard (View 2)
- **Glassmorphism Layer**:
  - Card should have a subtle backdrop blur if overlapping background mesh gradients.
- **Status Animations**:
  - **Processing**: A subtle breathing pulse on the status icon or a glowing "processing bar".
  - **Transitions**: Smooth scale-up and fade-in when shifting from Queued → Processing → Completed.
- **The "Ready" Look**:
  - When reaching `completed`, show a vibrant green checkmark and a prominent Indigo pill button: "Download Result".

### 2.3 JobHistoryList (View 3)
- **Modern Table Replacement**:
  - Instead of a grid-style table, use a vertical stack of horizontal white cards.
  - Each card contains: Job Icon (Type), Job ID, Status Badge, Timestamp, and Download action.
- **Polling Indicator**:
  - A small, unintrusive dot or progress line that shows when the list is refreshing (auto-polls every 5s).

---

## 3. Interactive Behavior

### Transitions (Framer Motion)
- **Page Transitions**: Simple fade-in and slight upward slide (20px) when navigating.
- **List Items**: Animate items entering/leaving the history list (staggered entry).
- **Hover Effects**: All interactive elements (cards, buttons) should have a slight `scale: 1.02` and shadow increase on hover.

### Responsive Rules
- **Desktop**: 2-column layout (Left: History / Right: Active/Submit).
- **Mobile**: Single column, with Active Job status floating or pinned at the top.

---

## 4. Asset Requirements
- **Library**: `framer-motion` for all physics-based animations.
- **Icons**: `lucide-react` for clean, consistent line iconography.
- **Styling**: `Tailwind CSS` is preferred for rapid token adherence.
