# PHASE 4 — PRODUCT DESIGN SYSTEM & UI/UX SPECIFICATION

**Document Type:** Design System & UX Architecture Guideline
**Author:** Head of Design
**Philosophy:** Clarity through reduction. Premium through precision.

---

## 1. Brand Identity

### Company Name
**FuelIQ** (Retained from PRD for immediate market comprehension, styled as **FuelIQ** in UI).

### Logo Concept
A stylized, continuous looping line that forms both a location pin and a mathematical infinity symbol (representing continuous, predictive intelligence). The line has varying weights to imply motion and data flow. Monolinear, geometric, confident.

### Brand Story
"Time is the only fuel you can never refill. FuelIQ exists to give you back the minutes stolen by invisible queues. We don't just map stations; we map time itself."

### Mission
To eliminate the unknown in refueling, transforming a daily frustration into a seamless, predictable transition.

### Vision
To become the predictive intelligence layer for global mobility energy.

### Color System (Design Tokens)
*   **Primary (Action/Positive):** Kinetic Green `#00C853`. Used *only* for the primary CTA and positive status indicators. High energy, high contrast.
*   **Secondary (Brand):** Obsidian Velvet `#1C1C1E`. The primary canvas for Dark Mode. Deep, rich, premium.
*   **Tertiary (Informational):** Glacier Blue `#64B5F6`. Used for hyperlinks, driving time segments, and informational icons.
*   **Status - Queue Low:** Kinetic Green `#00C853` (0-10 mins).
*   **Status - Queue Medium:** Solar Amber `#FFB300` (10-25 mins).
*   **Status - Queue High:** Signal Red `#FF1744` (25+ mins).
*   **Status - Offline/Data Low:** Muted Silver `#8E8E93`.
*   **Surface Light:** Pure White `#FFFFFF`.
*   **Surface Dark - Elevation 1:** Deep Space `#1C1C1E`.
*   **Surface Dark - Elevation 2:** Carbon `#2C2C2E`.
*   **Surface Dark - Elevation 3:** Graphite `#3A3A3C`.

### Typography
**Font Family:** *Inter* (Body) / *SF Pro Display* (iOS Native fallback).
**Type Scale (8px base grid):**
*   **Display 1:** 34px / Bold / -0.5px tracking (Home Screen Hero Time).
*   **Headline 1:** 22px / Semibold / -0.2px tracking (Screen Titles).
*   **Headline 2:** 17px / Semibold / -0.4px tracking (Station Names).
*   **Body:** 15px / Regular / 0px tracking (Primary descriptions).
*   **Caption:** 13px / Regular / 0.1px tracking (Secondary info, timestamps).
*   **Overline:** 11px / Medium / 1.5px tracking UPPERCASE (Labels like "FASTEST OPTION").

### Spacing & Grid
Strict **4px base grid**. All padding, margins, and element sizes are multiples of 4.
*   **Micro:** 4px, 8px (Inline icon spacing).
*   **Small:** 12px, 16px (List item padding).
*   **Medium:** 24px, 32px (Card internal padding, section breaks).
*   **Large:** 48px, 64px (Screen edge margins).

### Elevation & Shadows (Light Mode Only)
In Dark Mode, elevation is conveyed via surface lightening, *not* shadows.
*   **Level 1:** `0px 1px 3px rgba(0,0,0,0.08)` (Cards at rest).
*   **Level 2:** `0px 4px 12px rgba(0,0,0,0.12)` (Hover states, Bottom Sheets).
*   **Level 3:** `0px 8px 24px rgba(0,0,0,0.16)` (Modals, Floating Action Buttons).

### Iconography
Outlined style. 1.5px stroke weight. 24x24px optical square. Rounded line caps and joins. Minimalist (no double outlines or excessive detail).

### Motion Principles
**Physics-based Spring Dynamics.**
*   **Standard Transition:** `duration: 350ms, easing: cubic-bezier(0.25, 0.1, 0.25, 1.0)`.
*   **Entering/Exiting:** `duration: 400ms, easing: cubic-bezier(0.2, 0.9, 0.3, 1.0)` (Fast start, smooth settle).
*   **Micro-interactions:** Scale from `0.95` to `1.0` with 200ms duration.

### Sound & Haptics
*   **UI Select:** Light, sharp tick (API: `HapticFeedback.selectionClick`).
*   **Navigation Start:** Medium impact thud (API: `HapticFeedback.impactOccurred(.medium)`).
*   **Error/Shake:** Heavy impact (API: `HapticFeedback.notificationOccurred(.error)`).
*   **Sound:** Disabled by default. Optional subtle "whoosh" on pull-to-refresh.

---

## 2. Design System Components

### Buttons
*   **Primary (Filled):** Kinetic Green background, Obsidian Velvet text. Height: 50px. Border Radius: 25px (Full pill). Font: 15px Semibold.
*   **Secondary (Outlined):** Transparent background, 1.5px Muted Silver border. White text. Same dimensions.
*   **Ghost:** No border, Muted Silver text. Used in dense lists.
*   **States:** Default, Pressed (Opacity 0.7), Disabled (Opacity 0.4). Minimum touch target: 44x44pt.

### Prediction Card (The Core IP Component)
*   **Purpose:** Visually communicate Total Trip Time vs. Breakdown without cognitive math.
*   **Layout:** Horizontal card. Left side: Station Name + Operator. Center: **The Time Bar**. Right side: Total Time.
*   **The Time Bar:** A segmented horizontal progress bar (Height: 6px, Radius: 3px).
    *   Segment 1 (Glacier Blue): Drive Time.
    *   Segment 2 (Color-coded by Status): Queue Time.
    *   Segment 3 (Muted Silver): Refuel Time.
    *   *Interaction:* Tapping the card expands the bar to show exact minute labels over each segment.

### Station Map Pins
*   **Default:** 32x32px circle with a 4px white/dark border (depending on map theme). Inner fill color represents queue status (Green/Amber/Red).
*   **Selected:** Grows to 40x40px. Adds a soft drop shadow and a pulsing ring animation (1.5s loop).
*   **Clustered:** 48x48px dark circle with white text showing count (e.g., "+4"). No color fill.

### Bottom Sheets
*   **Peek State:** Shows 1.5 cards. Drag handle centered at top (36x4px, Radius 2px, Muted Silver). Covers bottom 35% of screen.
*   **Half State:** Shows 4 items. Covers 60% of screen.
*   **Full State:** Covers 90% of screen. Search bar becomes sticky at top. Native scroll indicator visible.
*   **Backdrop:** When Full, backdrop blurs map by 20px and dims opacity to 20%.

### Skeleton Screens
*   **Style:** Shimmer effect. Base color: Surface Elevation 1. Highlight color: White at 10% opacity moving left-to-right over 1.5s.
*   **Shapes:** Match final component layout (e.g., a circle for an avatar, rounded rectangles for text lines).

### Empty States
*   **Layout:** Centered vertically. Large 80x80px monochrome illustration (line art). 16px padding below. Headline 2 text. 8px padding below. Caption text explaining *why* it's empty and *how to fix it*.

### Permission Screens (Crucial)
*   **Layout:** Full screen. Blurred background of the map.
*   **Copy:** Context-first. "FuelIQ needs your location to find the fastest stations near you."
*   **Visual:** Abstract illustration of a map pin transforming into a clock (tying location to time).
*   **CTA:** "Allow Location" (Primary Button). "Not Now" (Ghost Button, bottom corner).

---

## 3. User Experience Flows

### Splash & Onboarding
*   **Splash:** Logo animates in (draw-on effect, 800ms). Fades to Home.
*   **Onboarding:** Skipped entirely for V1. Defer profile setup until *after* the user sees value. User opens app -> sees map -> prompts location -> gets predictions. Account creation happens when they tap "Navigate" or "Favorite".

### Permission Flow (Sequential, never simultaneous)
1.  **Location (Foreground):** Triggered on first map load.
2.  **Notifications:** Triggered 10 seconds after first successful prediction load. Copy: "Get alerted when your usual station gets crowded."

### Home Screen ("The Glance")
*   **Goal:** Answer "Where should I go?" in < 5 seconds.
*   **Top Bar:** Greeting ("Good Evening, Rahul") aligned left. Avatar aligned right.
*   **Hero Card (Top 15% of screen):**
    *   Overline: "FASTEST OPTION"
    *   Station Name: "IGL Sector 18"
    *   Hero Metric: **24 min** (Display 1 typography, white text).
    *   Sub-text: "Drive 9 · Queue 12 · Fill 3"
    *   CTA: "Start Navigation" (Full width primary button below card).
*   **Map Area:** Takes up remaining 65% of screen. Centered on user. Shows Hero Station pin enlarged, others clustered.
*   **Bottom Sheet (Peek):** Shows #2 and #3 ranked stations as compact Prediction Cards.

### Live Map Experience
*   **Chrome:** Absolute minimum. No search bar floating over the map.
*   **Interaction:** Swiping up on the map exposes the Bottom Sheet. Swiping down hides it.
*   **Live Updates:** When a queue status changes, the pin color transitions smoothly (300ms crossfade), and a subtle "ripple" emanates from the pin.
*   **Traffic Layer:** Off by default. Toggle in a minimal floating pill button (top right).

### Station Detail Screen
*   **Entry:** Bottom Sheet expands to Full State, or user taps a pin and the sheet slides up.
*   **Header:** Station Name (H1). Operator badge (e.g., "Adani" in a pill). Favorite icon (right aligned).
*   **Hero Metric (Reiterated):** 24 min total.
*   **Visual Breakdown:** Three circular progress rings side-by-side.
    *   Ring 1: Drive (Glacier Blue)
    *   Ring 2: Queue (Status Color)
    *   Ring 3: Refuel (Muted Silver)
    *   Center of each ring shows the minutes. *This makes the breakdown instantly scannable.*
*   **Confidence Indicator:** Below rings. "Based on 12 active reports · High Confidence"
*   **Historical Trend:** A minimalist sparkline chart showing queue times for the last 6 hours at this station (helps user understand if it's getting better or worse).
*   **Sticky Footer:** "Navigate via Google Maps" (Primary Button).

### Recommendation Engine UI
*   **Rule:** Never just show a list. Show the *Delta*.
*   **Example:** Station A is closest (2km), Station B is fastest (5km).
*   **UI Treatment on Station B:** Below the Total Time, add a discrete green text tag: `⏱ Saves 18 min vs. nearest`.
*   **UI Treatment on Station A:** Add a muted amber tag: `⏳ 18 min slower than fastest`.

### Feedback Flow
*   **Trigger:** 5 minutes after the user exits the station geofence (detected in background).
*   **Delivery:** Local Push Notification: "How was the queue at IGL Sector 18?"
*   **UI:** Notification expands into a mini-survelliance bottom sheet. No text input required.
*   **Options:** 3 Large Icons: "Shorter than expected" (Thumbs up), "As expected" (Checkmark), "Longer than expected" (Thumbs down).
*   **Interaction:** Single tap. Sheet collapses. Haptic confirmation.

---

## 4. Landing Website Specification

*   **Theme:** Dark mode exclusively. High-end SaaS aesthetic (Linear, Vercel).
*   **Hero Section:**
    *   Left side: Bold headline ("Stop guessing. Start moving."). Subtext. App Store / Play Store badges.
    *   Right side: 3D isometric mockup of an iPhone floating. On the iPhone screen, a stylized, glowing map interface showing the green "Fastest Route" line.
*   **"How it Works" Section:** 3 Steps. Horizontal layout. Large numbers (01, 02, 03). Minimalist icons.
    1. Open app.
    2. See real-time queues.
    3. Save time.
*   **Social Proof:** "Trusted by 50,000 Uber drivers in Delhi." Logo bar of fleet partners.
*   **Footer:** Minimal. Links to Privacy, Terms, Careers.

---

## 5. Fleet Dashboard UI

*   **Aesthetic:** Clean, data-dense but breathable. White background, dark text. Similar to Uber's internal driver dashboard or Linear.
*   **Sidebar:** Slim (60px collapsed, 240px expanded). Icon + Text navigation. Active state: Kinetic Green left border + tinted background.
*   **Top Level View (Operations):**
    *   **KPI Row:** 3 Cards. "Total Downtime Today", "Avg Queue Mins", "Time Saved vs. Unoptimized".
    *   **Main Area:** Interactive map of the city showing fleet vehicle dots (color coded by fuel level or "currently queueing" state).
    *   **Bottom Area:** Data table of "Active Fueling Events" updating in real-time (WebSocket driven).
*   **Analytics Page:** Clean line charts (Recharts default styling). No heavy gridlines. Tooltips on hover.

---

## 6. Admin Dashboard UI

*   **Aesthetic:** Highly functional. Form follows function.
*   **Station Management:** Table view. Columns: ID, Name, Nozzles, Status (Toggle switch inline), Prediction MAE (Color coded red if >5 mins).
*   **Model Accuracy Page:** Scatter plot. X-axis: Predicted Time. Y-axis: Actual Time. Perfect predictions fall on the diagonal line. Allow filtering by City or Station.

---

## 7. Dark Mode Implementation

*   **Rule:** Never use pure black (`#000000`) as a background. It creates excessive contrast causing eye strain on OLED screens.
*   **Base Canvas:** `#0D0D0F` (Deep Space).
*   **Elevation Strategy:** Instead of adding drop shadows, elevate elements by lightening their background color (e.g., Base `#0D0D0F` -> Card `#1C1C1E` -> Modal `#2C2C2E`).
*   **Text Hierarchy:**
    *   Primary Text: `#F5F5F7` (Off-white).
    *   Secondary Text: `#8E8E93` (Silver).
    *   Disabled Text: `#48484A`.
*   **Map Style:** Switch to a custom dark map tileset (e.g., Mapbox Dark v11). Roads are dark gray, buildings are slightly lighter dark gray, text labels are muted silver. Station pins remain vivid (Green/Amber/Red) to pop against the dark canvas.

---

## 8. Accessibility (WCAG AA+)

*   **Color Blindness:** Never rely solely on color to convey queue status. The Time Bar and Map pins must include a distinct icon or pattern. (e.g., Red pin has a small "!" exclamation icon inside; Amber has a clock icon; Green is plain).
*   **Dynamic Type:** All text must scale gracefully up to 200% (XXXL) without clipping. Use Auto Layout/Flexbox. Cards must expand vertically.
*   **VoiceOver/TalkBack:**
    *   Prediction Card reading order: "IGL Sector 18. Total time 24 minutes. 9 minutes driving, 12 minutes in queue, 3 minutes refueling. Button to navigate."
    *   Map pins must have accessible labels based on their current data state.
*   **Reduced Motion:** If OS setting is enabled, disable all spring animations and shimmer effects. Transitions become instant cuts or simple 100ms crossfades.
*   **Touch Targets:** Minimum 44x44pt for *all* interactive elements, regardless of visual size.

---

## 9. Responsive Design Breakpoints

*   **Mobile Portrait:** `< 480px` (Primary design target). Single column. Bottom sheets used extensively.
*   **Mobile Landscape / Small Tablets:** `481px - 768px`. Map takes full width. Bottom sheet becomes a side drawer (slides in from right, 70% width).
*   **Tablet / Desktop:** `769px - 1024px`. Two-column layout. Map on left (60%), List/Details panel on right (40%).
*   **Large Desktop (Fleet/Admin):** `> 1024px`. Full three-column layouts allowed. Sidebars persistent.

---

## 10. UX Copy Guidelines (Microcopy)

*   **Tone:** Direct, confident, helpful. No fluff.
*   **Loading States:** Do not say "Loading...".
    *   Say: "Finding fastest route..."
    *   Say: "Checking queues near you..."
*   **Errors (No connectivity):** "You're offline. Showing last known station times."
*   **Empty State (Favorites):** "No favorites yet. Long-press a station on the map to save it here."
*   **Permission Denied:** "Location access is off. You can still search, but we can't show your fastest options."
*   **Confidence Low:** "Limited data. Predicted time may vary." (Muted silver text).

---

## 11. Figma File Architecture & Handoff

### File Structure
1.  **⚙️ Foundation**
    *   Tokens (Colors, Spacing, Typography)
    *   Grids & Layouts
2.  **🧩 Primitives**
    *   Buttons, Inputs, Icons
3.  **🏗️ Components**
    *   Cards, Bottom Sheets, Map Pins, Modals
    *   *Variant management built-in (e.g., Card > Queue Status > Green/Amber/Red)*
4.  **🧭 Flows**
    *   User flows linked via prototype arrows (e.g., "Main Flow", "Onboarding", "Fleet Auth").
5.  **📱 Pages**
    *   High-fidelity screens comprised of component instances.
6.  **🤖 Dev Handoff**
    *   Redline specs generated automatically via variables.
    *   Interaction notes added as sticky notes on specific components.

### Naming Conventions (Strict BEM-like logic)
*   **Components:** `component/state-variant` -> `Card/Prediction-Active`, `Button/Primary-Disabled`.
*   **Layers:** Grouped logically. `> Header`, `> Content`, `> Footer`.
*   **Variables:** `color/surface/dark/elevation-1`, `typography/headline-1`.

### Handoff Requirements for Engineers
*   **Auto Layout:** 100% of frames must use Auto Layout (Flexbox equivalent). No absolute positioning except for floating action buttons.
*   **Variables:** Colors and typography must be linked to Design Tokens, not hardcoded hex values.
*   **Prototyping:** Key flows (Opening app -> Selecting station -> Navigating) must be prototyped to demonstrate motion easing and bottom sheet physics.
*   **Interactive States:** Every button and card must have `Default`, `Hover` (Desktop), `Pressed`, and `Focused` (Accessibility) variants explicitly designed in the Figma file.