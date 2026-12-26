# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **New Version Notification**:
  - dodb checks GitHub for a newer release at launch and once a day, and shows a notification with a link to the download page. It appears once per release; a badge next to the logo stays until you update. Nothing is downloaded or installed automatically, and development builds do not check.
- **Follow Foreign Keys in the Data Grid**:
  - Foreign key cells have a link that opens the referenced table filtered to that row, also in the cell's right-click menu. Composite keys filter on every column, and a key containing `NULL` has no link.
  - A back button returns to the previous table with its page, sorting, search and filters restored.
  - Staged edits trigger the usual confirmation before they are discarded.
- **Visual Query Plans**:
  - **Explain** in the SQL console shows the plan as a tree with each step's estimated rows and cost, and marks full table scans and the costliest step. The query is only planned, not run. Available for PostgreSQL, MySQL, MariaDB and SQLite.
  - **Explain Analyze** (PostgreSQL) runs a `SELECT` in a read-only transaction with a 60-second limit and shows actual rows and the time spent in each step. It also marks wrong row estimates and data spilled to disk.

### Changed

- **Easier Connection Dialog**:
  - The dialog is available in Thai, with larger text and controls, a show-password button, and one menu per group in place of five small icons.
  - Pressing Enter in a field connects. A missing host or database file is pointed out instead of the button doing nothing, and results appear next to the buttons.
  - Switching database engine updates only the default values and keeps what you typed.

### Fixed

- **Connection Dialog**:
  - The theme and language can be changed from the dialog, which covers the header buttons until a connection is made.
  - The first connection on a new install is saved and opened in one step instead of failing with "has not been saved yet".
- **Update Check in About**:
  - It now compares version numbers with the latest published release. It used to take the first Git tag, so 0.4.11 was told to "update" to the mistyped tag `v4.0.8`.
  - The release link opens in the default browser from the desktop app.

### Security

- Upgraded transitive `semver` to 6.3.2 and 7.8.6 (GHSA-rfgr-cjwv-66j6).

## [0.4.11] - Unreleased

### Changed

- **Signed and Notarized Builds from a Local Mac**:
  - `scripts/build-macos.sh` now signs the `.dmg` as well as the `.app` when `APPLE_SIGNING_IDENTITY` is set, so `spctl -t install` accepts it.
  - Notarization can use a `notarytool` keychain profile (`APPLE_KEYCHAIN_PROFILE`), so no password is in the environment or shell history. `APPLE_ID` / `APPLE_PASSWORD` / `APPLE_TEAM_ID` still work for CI.
  - After stapling, the build runs `spctl -a -t install` on the DMG. See `docs/SIGNING.md`.

## [0.4.9] - 2026-11-11

### Added

- **Schemas and Views in the Sidebar**:
  - Tables are grouped into collapsible schemas.
  - Views and materialized views (Postgres), and views on MySQL/MariaDB, SQL Server and SQLite, are listed under each schema in their own collapsible sections. Views never join a multi-selection, so batch truncate/drop cannot reach them.
  - Views open in a read-only grid. Their menu offers Open Definition in SQL, Drop View / Drop Materialized View, and Refresh / Refresh Concurrently for materialized views.
  - SQL autocomplete suggests views, tagged `[View]`, with their columns.
- **Thai Locale** updates.

### Changed

- **Readable ERD Export for Large Schemas**:
  - The exported diagram no longer copies the on-screen layout (a wide, shallow strip with many tables). Tables are re-packed to fit the page, and tables linked by foreign keys are placed next to each other so relationship lines stay short.
  - Cards with more than 10 columns show key columns (PK, then FK) first, followed by a `+ N more columns` row. The Data Dictionary still lists every column.
  - When the overview would be too small to read, the Print / PDF report adds detail pages at a readable size. On detail pages, an FK whose target table is on another page shows `→ target_table` in place of the type.
  - Relationship lines now run from the FK column row to the referenced column row, with end dots. Long table and column names are shortened with `…` instead of overflowing the card.
  - PNG / JPG export uses the new overview layout.

### Fixed

- **App Freeze on Print / PDF Export**:
  - Fixed the app hanging on "Preparing Print Sheet..." with large schemas (e.g. 77 tables) without the macOS print panel ever appearing. The print stylesheet now undoes the app shell's fixed, full-viewport `html`/`body`, and the Data Dictionary uses multi-column flow instead of a CSS grid, which WebKit is very slow to split into pages.
  - Print now triggers once: the native print panel in the desktop app, and `window.print()` only in browser dev mode (`print_window` now reports whether the host handled it).
  - The print content is no longer removed on a 2.5 s timer while the print panel may still be using it. It is cleared when printing finishes or the next print starts.
  - The diagram is passed to the print page as a Blob URL instead of a multi-MB data URL.
  - The export dialog shows its spinner before the heavy work starts, Cancel stays clickable during export, and the busy state always resets after an error.
- **Blank Pages in the Printed Report**:
  - Each diagram page is sized to fit inside the macOS print panel's own margins, so the bottom of the image no longer spills onto a mostly blank extra page.
- **Header Drag Region**:
  - Fixed window drag-region issues in the header by updating `overflow` and `-webkit-app-region` properties.

### Security

- **Resolved Open Dependabot Alerts**:
  - Upgraded `next`, `eslint-config-next` and `maplibre-gl`, and refreshed vulnerable transitive packages (`sharp`, `zod`, `js-yaml`, `source-map-js`, `brace-expansion`).
  - Moved pnpm overrides to `pnpm-workspace.yaml` (pnpm 11 ignores `pnpm.overrides` in `package.json`); `minimatch` is overridden to 11, `fast-glob` is replaced with `tinyglobby`, and Monaco is bundled instead of loaded from jsDelivr, with its vendored DOMPurify patched to 3.4.17.
  - Set the MapLibre worker URL explicitly so GeoJSON layers still render with MapLibre v6.

## [0.4.4] - 2026-09-03

### Added

- **Clean Monolingual Context Menu & Accurate Cell Targeting**:
  - Bound cell context menu directly to the exact target cell value (`cellValue`), ensuring 100% accuracy on clicked fields without index mismatches or truncation.
  - Standardized all context menu actions to strictly follow the active application language (`en` or `th`), eliminating confusing mixed-language labels in parentheses.
  - Fixed context menu coordinate positioning so it opens immediately adjacent to the cursor at any row position without excessive bottom displacement.
- **macOS App Icon Redesign (Native White Squircle Dock Tile)**:
  - Upgraded the macOS application icon to comply with Apple's Human Interface Guidelines (macOS Big Sur+ Squircle standard with soft ambient drop shadows and subtle inner rim lighting).
  - Placed the DoDB elephant mascot onto a clean Apple White/Silver gradient tile for a native, premium look in the macOS Dock, while keeping the Windows icon (`build/windows/icon.ico`) transparent.
- **Scroll Position Preservation on Sort & Data Reload**:
  - Maintained both vertical (`scrollTop`) and horizontal (`scrollLeft`) scroll positions when sorting columns or updating rows in both the DataGrid and SQL Result Table, ensuring seamless in-place data updates without jarring jumps back to the top of the table.

## [0.4.3] - 2026-09-03

### Added

- **Discard Query Confirmation Guard on Sidebar Table Selection**:
  - Added an intelligent SQL template detection helper (`isAutoGeneratedSql`) to recognize whether the SQL editor contains standard default templates (such as `SELECT * FROM <table> LIMIT 50;`, `SELECT 1;`, or empty state) vs customized, user-written queries.
  - Implemented a minimalist confirmation dialog (`DiscardQueryModal`) that warns before overwriting customized SQL when selecting a table from the sidebar explorer.
  - Included a **Keep SQL (คงคำสั่งเดิม)** option to preserve written queries while updating the active table context, as well as a **Discard (ละทิ้ง)** option to replace with the new table's default query.
  - Added full bilingual support (Thai & English) for the discard prompt.

- **SQL Auto-Limit (Safe Query Mode)**:
  - Added an intelligent Safe Query Mode helper (`sqlLimitHelper.ts`) that automatically attaches a safe `LIMIT` clause to unbounded `SELECT` statements, preventing app crashes and memory saturation on high-record tables (e.g. `SELECT * FROM table;` with millions of rows).
  - Added an Auto-Limit selector dropdown on the SQL Console toolbar (`Limit: 100`, `500`, `1,000 (Default)`, `5,000`, `10,000`, `No Limit`).
  - Added a subtle status notice badge when results are capped by Auto-Limit, with a one-click **Run without limit (รันแบบไม่จำกัด)** option to fetch raw results on demand.
  - Automatically leaves queries with existing `LIMIT`/`FETCH FIRST`, as well as non-SELECT statements (`INSERT`, `UPDATE`, `DELETE`, `DDL`, `PRAGMA`), completely untouched.
- **SQL Result Table UI Pagination & Direct CSV Export**:
  - Implemented smart UI pagination for SQL query results (`50`, `100 (Default)`, `250`, `500`, `All` per page) with page navigation controls (`«`, `‹`, page indicator, `›`, `»`), eliminating UI freezing and DOM memory lag when rendering thousands of rows.
  - Added direct **Download .csv** export button on the SQL results toolbar, allowing instant spreadsheet exports.
- **Light Mode Monaco Syntax Themes**:
  - Added dedicated syntax themes for Light Mode: `dodb Light`, `VS Light`, `GitHub Light`, and `Solarized Light`.
  - Stored separate user preferences for dark and light editor themes (`dodb_monaco_theme_dark` and `dodb_monaco_theme_light`).
- **Centered Global Quick Search & Balanced Header Layout**:
  - Rebuilt top header navigation using a 3-column CSS Grid (`1fr auto 1fr`) to keep the Quick Search bar (`⌘K`) centered across all resolutions.
  - Relocated server latency status pill into the right action toolbar group.

### Fixed

- **Light Mode SQL Editor Theme Reset Bug**:
  - Fixed an issue where switching to Light Mode caused the syntax theme dropdown to reset/fall back to `Monokai` because light themes were missing from the `<select>` options.
  - Fixed hardcoded fallback to `"light"` that prevented selecting and previewing custom editor themes in light mode.
- **Query History Scope & Current Database Filtering**:
  - Resolved an issue where `executeStatements` in `SqlConsole` captured a stale empty string for `activeDatabase` on initial mount, resulting in history entries being saved without database attribution and causing the "No history yet" empty state under the Current database tab.
  - Bound history execution entries directly to `activeDatabaseRef.current` to guarantee accurate database attribution.
  - Hardened history filtering and clearing logic to be case-insensitive, trimmed, and backwards-compatible with legacy records so previous queries remain accessible.
- **Query History Drawer Layout & Alignment**:
  - Fixed search input icon (`Search`) rendering outside the input field by scoping it with a dedicated container wrapper.
  - Corrected input padding and alignment for both the search icon and the clear query button (`X`).
  - Restored transparent borderless styling and smooth hover effects for the history drawer's close button (`X`).
- **SQL Console Toolbar Clean UI**:
  - Streamlined the text selection badge in the SQL toolbar into a clean, minimal status indicator matching the design system.

---

## [0.4.2] - 2026-09-02

### Added

- **Native macOS Application Menu & Custom Event Dispatching**:
  - Implemented a complete native macOS menu bar with App, File, Edit, View, Window, and Help menus using the Wails v3 application menu API (`cmd/dodb/menu.go`).
  - Integrated native macOS keyboard shortcuts (`⌘,` for Settings, `⌘N` for New Connection, `⌘T` for SQL Console, `⌘W` for Close Tab, etc.) hooked directly via window event dispatching to the frontend.
  - Added dedicated Help menu entries including "Check for Updates..." and "About DoDB".
- **In-App Version Update Checker**:
  - Integrated GitHub Releases API updater (`ui/src/utils/updater.ts`) to automatically and on-demand check for newer DoDB releases.
  - Added interactive update notification banner, release notes viewer, direct download triggers, and "Ignore this version" option in the **About Modal** (`ui/src/components/AboutModal.tsx`).
  - Added complete bilingual localization (Thai & English) for update states, versions, and action buttons (`ui/src/utils/i18n.ts`).
- **Retina DMG Drag-and-Drop Installer Background**:
  - Added automated Swift script (`scripts/generate-dmg-background.swift`) to dynamically render clean, high-resolution retina installer backgrounds for macOS disk images (`.dmg`).

### Fixed

- **Eliminated GIS MultiPolygon & Geometry False Positives**:
  - Resolved an issue where large numeric strings, Session IDs, Snowflake IDs (e.g. `178801910900000005`), BigInt IDs, and timestamps were incorrectly recognized as GIS spatial geometries or MultiPolygons.
  - Implemented fast rejection (`/^\d+$/`) in `isGisData` and `parseWkbHex` to immediately discard pure numeric values.
  - Upgraded `parseWkbHex` with strict byte-level OGC/EWKB validation: verified valid byte orders (`00` Big-Endian or `01` Little-Endian), constrained type codes to valid ranges (1–7), rejected undefined EWKB flag bits, and validated coordinate finiteness (`Number.isFinite`).
  - Enforced complete payload consumption check (`offset === buffer.length`) and verified minimum points/rings for MultiPolygons, Polygons, and LineStrings to prevent corrupted/empty geometry shapes.
  - Hardened `isGeometryColumn` with boundary-aware regex to prevent misidentifying non-geometry columns (such as `coordinator_id`).

## [0.4.1] - 2026-09-02

### Added

- **Comprehensive Internationalization for ERD Export & Print Modal**:
  - Added full bilingual support (Thai & English) for the entire **Export & Print Schema Modal** (`ErdExportModal`).
  - Localized report content choices (Full 2-Page Report, Diagram Only, Data Dictionary Only), paper size, orientation, scope selector, resolution scales, background styles, and all action triggers.
- **Security Utilities & Safe HTML Rendering**:
  - Added dedicated security module (`ui/src/utils/security.ts`) featuring `escapeHtml`, `sanitizeUrl`, and `sanitizeHtmlForPreview`.
  - Enforced strict iframe sandboxing (`sandbox=""`) and Content-Security-Policy (`default-src 'none'`) in the Content Editor HTML preview to prevent unauthorized script execution and same-origin access.
  - Sanitized Markdown preview links to strictly block dangerous URL schemes (`javascript:`, `data:`).
  - Replaced dynamic database string injection in GIS Map Viewer popups with safe DOM nodes and `textContent`.
  - Sanitized and escaped all table, column, and schema identifiers in ERD Data Dictionary print exports.

### Changed

- **Constrained Table Column Max-Width & Truncation**:
  - Implemented a consistent `320px` maximum column width across both **SQL Console** and **Visual Query Builder** results tables to prevent long text (e.g. descriptions, slugs, JSON) from stretching horizontally across the screen.
  - Applied clean text truncation with ellipsis (`...`) and `min-width: 0` flexbox constraints.
  - Added full value tooltip previews on cell hover, while retaining instant double-click and badge click shortcuts to open the full Monaco text editor.
- **Visual Query Builder Styling & UX Overhaul**:
  - Refined table node cards, badge pills, and connection handles with professional, low-fatigue contrast.
  - Upgraded floating canvas toolbox to a frosted glass pill with blur backdrop.
  - Enhanced steps navigation guide and bottom result DataGrid zebra striping.

### Fixed

- **Browser & Webview Window Zoom Prevention**:
  - Prevented window-level zoom commands (`Cmd/Ctrl +`, `Cmd/Ctrl -`, `Cmd/Ctrl 0`, and Numpad keys) that distorted application layout, fixed headers, and canvas coordinates.
  - Blocked trackpad pinch-to-zoom, Ctrl+mousewheel zoom, and macOS WebKit gestures, preserving user-configured UI scale settings.
  - Added `user-scalable=no` and `maximum-scale=1.0` viewport restrictions.
- **React Flow Fast Refresh Warning Suppression**:
  - Memoized node and edge type configurations and added an error filter for React Flow warning code `#002` across `VisualQueryBuilder`, `SchemaDiagram`, and `ForeignKeysEditor`, silencing console warning spam during Next.js Turbopack HMR.

## [0.4.0] - 2026-09-01

### Added

- **Smart Content Type Detection & Rich Content Editor**:
  - Automatically identifies whether cell values or columns contain **Markdown**, **HTML**, **JSON**, or **Plaintext** based on heuristics, column names (e.g. `content`, `body`, `notes`, `description`, `summary`), and data formats.
  - Adds compact, intuitive type badges (`MD`, `JSON`, `HTML`, `TXT`) directly in data grid and SQL console cells, accompanied by header title tags / counts where applicable.
  - Launches a powerful Monaco-based modal text editor on button click, double-click, or right-click context menu (`Open in Text Editor`).
  - Supports switching content types (`Markdown | HTML | JSON | Plaintext`) on the fly.
  - **Fullscreen Focus Mode**: Toggle fullscreen to focus solely on drafting and editing expansive text, with word, character, and line count statistics.
  - **Split / Preview View**: Live preview renderer for Markdown and HTML (with asset/image tags safely bypassed for clean, text-centric editing).
  - **JSON Prettify, Minify & Validation**: Built-in JSON formatting, minification, and real-time syntax error validation.
  - Keyboard shortcut `⌘Enter` / `Ctrl+Enter` to quickly apply edits.

### Fixed

- **Boolean Inline Editing & Type Coercion**:
  - Resolved an issue where inline boolean edits in MySQL/MariaDB (which use `tinyint(1)` or `bit`) and PostgreSQL were erroneously coerced to string `'true'` / `'false'`, preventing successful updates.
  - Improved `coerceCellValue` to prioritize boolean types (`bool`, `boolean`, `tinyint(1)`, `bit`) before generic numeric integer matches, guaranteeing native boolean primitives are sent.
  - Added dedicated inline `<select>` dropdown editor for boolean fields in DataGrid, SQL Console, and Row Edit Modals.
  - Styled visual boolean badge pills (`true` in green, `false` in subtle neutral/gray) for clear readability.

---

## [0.3.8] - 2026-08-31

### Added

- **In-App Soft Reload (`⌘R` / `Ctrl+R` / `F5`)**:
  - Intercepts reload shortcuts globally to prevent destructive full-page browser reloads that cause connection drops.
  - Automatically triggers an in-app soft reload that refreshes active table data, table lists, and database lists while keeping the active connection completely intact.
  - Displays a clean, non-intrusive feedback toast (`Data refreshed (⌘R)`). Hard reload remains accessible via `⌘ + Shift + R` / `Ctrl + Shift + R`.
- **Persistent Connection & View Recovery Across Browser Reloads**:
  - Automatically reconnects to the last active profile upon page refresh without disconnecting to a blank state.
  - Restores both the active database and the active table seamlessly from local storage.
  - Manual disconnect cleanly purges cached session keys to present the connection dialog when desired.
- **Database Charset & Collation Configuration**:
  - Added support for selecting Character Set / Encoding and Collation when creating new databases on MySQL, MariaDB, and PostgreSQL.
  - Includes presets for MySQL/MariaDB (`utf8mb4` with `utf8mb4_unicode_ci`, `utf8mb4_0900_ai_ci`, `utf8mb4_thai_520_w2`, `utf8mb4_bin`, `utf8mb4_general_ci`, plus `utf8mb3`, `latin1`, `ascii`, `binary`) and PostgreSQL (`UTF8`, `LATIN1`, `SQL_ASCII`, `WIN1252`, `EUC_JP` with collation choices).
  - Dedicated **Create Database Modal** featuring live DDL SQL preview, copy SQL button, and keyboard `Esc` closing.
  - Quick `+` button directly in the sidebar database section header to launch database creation with auto-switch upon success.

### Changed

- **Minimalist Toast & Status Bar Redesign**:
  - Removed loud green/red borders, glowing outlines, and reddish background cards from status messages and toasts in DataGrid and SQL Console.
  - Adopted a clean, neutral card styling (`border: 1px solid var(--border-medium)`) with subtle status icons for a distraction-free, native look.
- **Admin Panel Create Database Layout**:
  - Streamlined the inline database creation form into a unified, balanced row (`Database Name` | `Charset/Encoding` | `Collation` | `Create Database`).
  - Removed redundant action buttons to reduce visual noise.

### Fixed

- **Friendly MySQL / Database Add Row Error Reporting**:
  - Replaced raw, screen-overflowing database error strings with clean, human-readable error summaries and a persistent Error Details modal so users can inspect and copy full error traces.
  - Preserved pending draft rows and error contexts across table and view navigation so work is never lost.

---

## [0.3.7] - 2026-08-29

### Added

- **Dialect-Aware SQL Dump & Restore**:
  - Every SQL dump is now written in the dialect of the connection it came from. Session flags are emitted per engine — `SET NAMES utf8mb4` / `SET FOREIGN_KEY_CHECKS` for MySQL/MariaDB, `PRAGMA foreign_keys` for SQLite, and nothing privileged for PostgreSQL.
  - PostgreSQL dumps deliberately avoid `SET session_replication_role`, which requires superuser and fails on managed instances (RDS, Cloud SQL, Supabase).
- **Complete Table Structure in Dumps**: `CREATE TABLE` is now generated by the shared DDL builder, so dumps carry primary keys, `AUTO_INCREMENT` / `GENERATED BY DEFAULT AS IDENTITY` / SQLite `AUTOINCREMENT`, unique and secondary indexes, `ENGINE=InnoDB`, and the PostGIS extension line where needed.
- **Order-Independent Restore**: Foreign keys are collected and emitted as an `ALTER TABLE ... ADD CONSTRAINT` section at the end of the file, so tables can be restored in any order without elevated privileges. SQLite keeps them inline, since it cannot add constraints after the fact.
- **PostgreSQL Sequence Reset**: Dumps end with `setval()` statements that move identity/serial sequences past the restored rows, so the first insert after a restore no longer fails with a duplicate key.
- **Self-Identifying Dumps**: Files carry a `-- DODB-Dialect:` header that the import wizard reads to warn about a dialect mismatch before a single statement runs.
- **Dump Flavour Indicator**: The Admin dump panel now shows which SQL flavour will be produced next to the file format selector (e.g. `File Format · PostgreSQL`).

### Changed

- **Shared Dialect Helpers**: Introduced `toDialect()` and `sqlLiteral()` in the DDL builder and adopted them across the Admin panel, DataGrid, SQL Console, Visual Query Builder, Sidebar Explorer, Table Structure modal, and the visual SQL builder, replacing six hand-rolled copies of the same dialect ternary and value-escaping expression.
- **macOS Minimum Version**: Raised to Sonoma 14.0 (from Big Sur 11.0) in the Cask, the release workflow, and `Info.plist`.

### Fixed

- **SQL Export Ignored the Database Engine**: Exporting from PostgreSQL produced a MySQL-only script whose first statement aborted the import with `ERROR: unrecognized configuration parameter "foreign_key_checks" (SQLSTATE 42704)`. Identifier quoting, session flags, and DDL now all follow the source connection.
- **Dumps Contained No Schema**: The column fetch unwrapped the wrong response shape, so `Full` and `Schema Only` dumps silently emitted no `CREATE TABLE` at all and `INSERT` column lists fell back to the keys of the first row.
- **Backslash Corruption on MySQL/MariaDB**: String values were escaped for quotes only. Because MySQL treats `\` as an escape character, any value containing a backslash was mangled — in dumps, in _Copy as SQL INSERT_, in DataGrid and SQL Console inline edits committed to the live database, and in Visual Query Builder filter values.
- **Schema-Qualified Table Names in Dumps**: `DROP TABLE` and `CREATE TABLE` quoted `public.users` as a single identifier (`"public.users"`) instead of quoting each part.
- **False Dialect-Mismatch Warning**: A MySQL dump imported into a MariaDB connection always raised a mismatch banner, because the dump's `mysql` fingerprint was compared against the profile's `mariadb` type without normalisation.

---

## [0.3.6] - 2026-08-28

### Added

- **Native 2-Page Executive Schema Report**:
  - Direct zero-dependency vector canvas rendering with paper size presets (`A4`, `A3`, `US Letter`, `Fit`) and orientation (`Landscape`, `Portrait`).
  - **Page 1 (Architecture Diagram)**: High-resolution visual entity relationship map with database metadata banner and keys legend.
  - **Page 2 (Executive Data Dictionary)**: Detailed schema specifications including table summaries, column data types, primary keys, and foreign key reference matrix.
- **Transparent PNG Export Mode**:
  - Transparent background option for PNG that automatically strips background fills, dot grids, title banners, and watermark/copyright text for clean embedding into Figma, Keynote, PowerPoint, and documentation.
- **Topological Sugiyama Auto-Layout**:
  - Upgraded ERD auto-layout algorithm with dependency hierarchy layering (Root/Parent tables on the left, Core entities in the middle, Child/Junction tables on the right).
  - Cross-reduction sorting to drastically minimize edge crossings and zigzag relationship lines.
  - Dynamic vertical stacking based on actual column count to eliminate table overlapping.
- **Seamless Canvas & Sidebar Selection**:
  - Multi-table selection via `Command + Click` (Mac) / `Ctrl + Click` (Win/Linux) on the left sidebar, or `Shift + Click` directly on canvas table cards.
  - Automatically synchronizes selection with the Export modal.
- **Smart Relationship Edge Filtering**:
  - Automatically omits relationship lines when exporting a single standalone table.
  - For multi-table exports, only draws relationship lines where both source and target tables are included in the export scope.
- **Visual Query Builder - GROUP BY Support**:
  - Added support for `GROUP BY` clause and aggregation functions (`COUNT`, `SUM`, `AVG`, `MIN`, `MAX`) across visual query builder.

### Fixed

- **Connection Explorer Folder Persistence**: Fixed connection folder collapse state to persist reliably without auto-expanding on reload.
- **React Flow Edge Handle Warning (#008)**: Added fallback handle bridges for all table columns to eliminate React Flow handle connection errors when columns are truncated in compact mode.
- **Suppressed Browser Header/Footer in Print & PDF**: Configured zero-margin print stylesheet with internal body padding to remove browser URL headers (`http://localhost:...`), document titles, and timestamps from generated PDFs.

---

## [0.3.5] - 2026-08-28

### Added

- **Horizontal Scroll Retention in DataGrid**: Preserves horizontal scroll position when sorting, filtering, or refreshing data across wide tables with many columns.
- **Non-Destructive Loading Indicator**: Added a slim, animated top loading bar in the DataGrid that keeps the table mounted and prevents layout collapse during data reloads.
- **Production Build Hardening**: Added `-tags production` to all macOS/Windows compilation scripts to disable devtools and secure production runtime binaries.
- **Indexes Editor Enhancements**: Improved index creation workflow with clearer tooltips and refined styling.

### Fixed

- **Scroll Left Jump on Sort**: Fixed an issue where clicking a column header on the right side of a scrolled table caused the horizontal scroll to jump back to `0` (far left).
- **Auto-Scroll Behavior on Table Switch**: Automatically resets scroll position cleanly to the top-left `(0, 0)` only when changing tables or switching databases.

---

## [0.3.3] - 2026-08-28

### Added

- **Multi-Table Foreign Key Management**: Added interactive sub-tabs in the Foreign Keys designer with single-click `+` constraint creation, column pairing controls, and real-time React Flow visual relationship linking.
- **Custom Monaco Editor Themes**: Added built-in dark themes (`Monokai` by default, `Dracula`, `One Dark`, `dodb-dark`, and `VS Dark`) with toolbar switcher and `localStorage` persistence.
- **SQL Console Quick-Select**: Clicking a table in the database sidebar while on the SQL Console automatically populates a dialect-quoted `SELECT * FROM <table> LIMIT 50;` query directly into Monaco.
- **Collapsible Canvases & Sidebars**:
  - **Schema Diagram**: Added column collapse toggle on individual table cards and collapsible left tables drawer to maximize the canvas workspace.
  - **Visual Query Builder**: Added collapsible tables sidebar for distraction-free visual query construction.
- **Enhanced GIS Map Viewer & MultiPolygon Support**:
  - Full decoding support for PostGIS EWKB Hex binary strings (SRID 4326).
  - WKT parser upgrade with nested parenthesis depth-tracking for complex MultiPolygons and polygon holes.
  - Dynamic vector layer synchronization with auto-fit bounds on feature updates.
  - Interactive polygon click popup and hover states.

### Changed

- **MapLibre GL Stability**: Pinned `maplibre-gl` to stable `v5.24.0` with optimized pure expression layer filters.

### Fixed

- **GIS MultiPolygon Rendering**: Resolved an issue where MultiPolygon shapes in WKT and EWKB formats failed to parse or render on the map canvas.
- **React Flow Warning #002**: Fixed dynamic node types object recreation by memoizing `nodeTypes` outside component lifecycle in Schema Diagram and Foreign Key Editor.

---

## [0.3.1] - 2026-08-27

### Added

- **Dialect-Aware SQL Generation**: Automatic database driver detection (MySQL/MariaDB, PostgreSQL, SQLite) for table and column identifier quoting (backticks `` ` `` for MySQL, double quotes `"` for PostgreSQL).
- **Windows Inno Setup Installer**: Native `.exe` setup package with custom branding and installation wizard.
- **Configurable SQL Query History**: Persistent query log with customizable retention limit (50, 100, 200, 500, or unlimited), search filters, and single-click rerun.
- **Export Formats**: Enhanced SQL INSERT dump, CSV, and JSON streaming export with automatic schema-aware column quoting.

### Changed

- **Framework Migration**: Ported desktop application core from Tauri/Rust to Wails v3 + Go (`pgx`, `go-sql-driver/mysql`, `modernc.org/sqlite`) for faster native startup and smaller memory footprint.
- **Animated Floating Action Docks**: Converted transaction commit bars and status messages into modern floating docks across DataGrid and SQL Console.
- **Optimized GIS Map Viewer**: Simplified offline/online vector tile management powered by MapLibre GL.

### Fixed

- **MySQL Error 1064**: Fixed SQL generation syntax error in MySQL caused by hardcoded PostgreSQL double-quote identifier escaping in `UPDATE`, `DELETE`, `INSERT`, and DDL statements.
- **Hydration Warning**: Resolved Next.js SSR hydration warnings on document body and sidebar panels.

---

## [0.2.4] - 2026-08-26

### Added

- Multi-row batch deletion and rollback in DataGrid.
- Spatial GeoJSON/WKT auto-detection and geometry preview modal.

### Fixed

- Fixed connection pooling timeouts during heavy import operations.

---

## [0.2.3] - 2026-08-25

### Added

- Visual ER Diagram auto-layout and relationship highlighting.
- PostGIS spatial column inspector.

---

## [0.2.0] - 2026-08-20

### Added

- **Visual SQL Query Builder**: Interactive canvas for composing multi-table queries with draggable table nodes, join connections, and where-clause filters.
- **Monaco SQL Console**: IntelliSense autocomplete, query formatting, and multi-statement runner.
- **Connection Profile Manager**: Encrypted credential storage using AES-256-GCM.

---

## [0.1.0] - 2026-08-10

### Added

- Initial release of **dodb** with PostgreSQL, MariaDB, MySQL, and SQLite support.
- Virtual DataGrid with inline editing and staged commits.
- Dark and Light theme support.
