# Print My Proxy · Foil Edition 1.9

Independent Windows x64 build of [Print My Proxy](https://github.com/alex-taxiera/proxy-print). Modified under AGPL-3.0. No affiliation with upstream or Wizards of the Coast.

## Install

Download [PrintMyProxy-Foil.exe](https://github.com/shane1762/PrintMyProxy-Foil/releases/latest/download/PrintMyProxy-Foil.exe) from this repository. Use a writable folder on a PC with Microsoft Edge WebView2. No browser tab required. The executable is unsigned by Windows Authenticode. Update manifests use a separate Ed25519 key.

## Deck library

Open **Decks → Library** or launch with saved projects. Use **Open editor** to start a new layout or turn off **Open library on startup** to go straight to the editor.

Search by project, card or folder. Filter by sync status, foil or print date. Star favorites, browse backups and use the three-dot menu to rename, duplicate, move to a folder, archive, restore or delete a local project. Archived projects stay out of automatic checks and Sync All.

Linked projects show commander art and color identity when available. Existing decks can pick these up during a successful check. New Archidekt imports use the source folder. Sync dates start with new imports and saved refreshes. Choose **Mark printed today** to record the last print date manually. Library organization and print dates are local to this installation.

## Sharper Windows interface

Foil Edition now requests native per-monitor DPI rendering for text, controls and previews. The window adjusts to the display scale when launched or moved between monitors. Restart after updating to activate the new display settings.

PDF resolution, print dimensions, saved projects and artwork are unchanged.

## Sync All

Open **Decks → Saved projects → Sync All** to check every linked project. Expand any project for details, then choose **Apply all** to save eligible updates together. Cancel leaves saved projects unchanged.

MPCFill fronts and backs stay with matching cards through printing and foil changes. Projects that would lose custom art are skipped for individual review. Unsaved edits, inaccessible sources and missing printings also prevent a project from updating. Unlinked projects and previous backups are excluded.

Each updated project gets a separate **before sync** backup. Sync only reads from Archidekt. Private decks require an active session.

## Browse your Archidekt account

Choose **Decks → My Archidekt decks → Sign in to Archidekt**. Use your Archidekt username and password in the Windows prompt. Social sign-in is unsupported. The app sends credentials directly to Archidekt and never saves the password. Optional **Remember this session** protects the session token with Windows DPAPI for your user account. Sign in again when the session expires.

Search your public, unlisted and private decks by name or folder. Select several and choose **Import selected** to create separate local projects. Choose **Open** to edit or **Review sync** for an existing project. Sync only reads from Archidekt. The same session supports private links and startup checks.

**Sign out** removes the local session. Imported projects stay on this PC and may appear in project exports. Card printing IDs are sent to Scryfall for artwork. This integration uses an unofficial API and may change.

You can also paste an Archidekt deck URL into an empty decklist field. Private URLs require an active account session. URL imports prioritize the printing stored in Archidekt over the default language setting.

Paste an Archidekt text export with *F* or ★F★ finish markers. Fronts-only is the default. Foils start on a fresh page. Right-click a card and choose **Change print** then **MPCFill** for alternate art from mpcfill.com. Save projects before closing.

## Linked decks

Use **Save linked project** after importing a URL. Reopen it in Projects. **Refresh from Archidekt** checks only the selected deck. Inspect the preview and choose **Apply changes**, then **Save changes to project**. Refresh never edits Archidekt. Projects live in this Windows profile. Export projects to back them up or move them. The export includes linked deck IDs and titles.

For earlier projects, open **Link existing deck**, paste the URL and choose **Preview link**. Legacy matches use printing IDs, names and MPCFill queries. Review them carefully. Unmatched local cards remain and can duplicate newly added cards. Linked refreshes match by source card, row, printing and finish. When quantity falls, custom copies get priority. Removed artwork remains in a separate before-sync project.

## Saved deck checks

Open **Decks** to see which saved Archidekt projects need syncing. Foil Edition checks saved links at startup. Use **Check all** to check again or turn off **Check on startup** to check manually.

Changes to quantities, printings and foil finishes count. Moving cards and choosing MPCFill art do not. Backups appear separately. Inaccessible decks show as unavailable.

Checking leaves your saved projects untouched. Choose **Review changes**, then **Apply changes** and **Save changes to project** when ready.

## How updates work

The app checks this repository on startup and hourly while running. Use **Foil 1.9 · Updates** to check manually, inspect versions and notes, or roll back to a verified backup. Rollback runs a protected copy. Choose No at the next launch to resume normal updates. Legacy 1.2 may still download an update and report a blocked installation during rollback. It only stages a higher build with a verified signature and matching SHA-256. Save and choose Restart and update, or close and reopen. The previous file is retained with a .previous suffix. Existing 1.1 installations can use the public win/channel.json in %LOCALAPPDATA%\\PrintMyProxyFoil. New builds include the channel.

The workflow checks stable releases daily at 12:23 UTC, on main pushes and on manual runs. For v2.4.8 we retain post-release commit 30c9876e3ea982c9a22f7f86f0883b0ab21eff5b, which contains the artwork picker changes used by this edition. New stable versions are resolved to commit IDs. The patch is checked and applied in a clean checkout. A failed patch, test, build or signature check prevents publication. Review failed Actions runs and update foil.patch if upstream has moved the relevant code. Tests reduce regression risk but cannot guarantee compatibility. Changes exclusive to the upstream Tauri shell require porting to this WebView2 host.

Only the publish job can write releases. It runs independently of the upstream build. Store the base64 PKCS#8 signing key in the FOIL_KEY Actions secret. Never commit the private key. The public channel file and the corresponding key must match. Keep workflow write access limited to trusted maintainers. Re-enable scheduled runs if GitHub pauses them for inactivity.

## Reproduce

Use the repository revision and upstream revision listed in a release. Clone upstream into original, check out that upstream SHA and run bash tools/build.sh from this repository on Linux with Node 24, Go 1.25+, Git, npm and GITHUB_RUN_ID set to the decimal build number. For local tests, copy RELEASE.md to win/notes.txt and put the upstream package version in win/upstream.txt. The result is in out. Releases also provide modified application source. The Go host and automation are in this repository. License notices are included under notices.
