# Print My Proxy · Foil Edition 6.2

Independent Windows x64 build of [Print My Proxy](https://github.com/alex-taxiera/proxy-print). Modified under AGPL-3.0. No affiliation with upstream or Wizards of the Coast.

## Install

Download [PrintMyProxy-Foil.exe](https://github.com/shane1762/PrintMyProxy-Foil/releases/latest/download/PrintMyProxy-Foil.exe) from this repository. Use a writable folder on a PC with Microsoft Edge WebView2. No browser tab required. The executable is unsigned by Windows Authenticode. Update manifests use a separate Ed25519 key.

## Foil Edition 6.2 · Deck preparation and printing

Open a saved deck and choose Prepare. Review the proposed changes, save the deck after applying edits and check one printed proof at 100% before a full run.

- Prepare My Deck checks linked lists, image quality, readability, art, recipes and helpers. Choose a profile or customize individual steps. Stop and restart an unchanged job to resume from its last 20-card checkpoint. Locked art, uploaded fronts and existing color edits are protected. Use Sync to review list changes separately.
- Artwork opens Change print. Group matching illustrations, hide retro art when alternatives exist, measure candidates and sort by quality, readability, vibrance or deck consistency. Run the analysis in Review for a color reference. Unlock a manually chosen printing to change it again.
- Restore offers cleanup, artwork protection, optional local 2× or 4× enlargement, bleed and a split preview. Keep the original project backup. Restore original uses a local copy and upscaling cannot recover missing detail.
- Layout adds Shift-drag selection, edge snapping, alignment, distribution, copy, paste, duplication, size, bleed and cut controls. Check the exact PDF for partial or rotated layouts. The standard trim is 63 × 88 mm. Extended guides stop at card boundaries. Leave clearance for bleed.
- Foil lets you select by rule or individual card, preview reflections, try a texture and apply color adjustments. The reflection stays on screen. Use physical foil stock for shimmer.
- Tokens can subtract loose copies, create writable helpers and pair different same-finish faces. Check quantities and pairings before printing.
- Feedback records ratings by printer, paper and finish. Compare an optional cropped scan and review suggested adjustments or the best-rated settings before applying. Scanner and lighting differences affect estimates.
- Choose Simple, Standard or Advanced navigation. Advanced allows moving and resizing the sidebar. Jobs and recovery are under Production. Ctrl+K searches, Ctrl+Shift+P opens tools and Ctrl+P opens print. Use backslash in Enhance to compare with the original.

Existing decks remain compatible. Local preferences, recovery data and ratings stay on this device. Keep separate backups of projects and original uploads. If a view fails, use the Windows title-bar recovery menu. The updater checks a backup before installation. Updates and rollbacks require signed executable hashes and signed release details. This retires direct rollback to version 1.2.

## Foil Edition 6.1 · Editing and production

Open a saved deck to see Enhance, Review and Queue. Save the project after applying edits. The Windows updater checks a local backup before installing. Keep a separate backup before moving to an older version because 6.0 cannot render new masks or crops.

- Enhance opens a full-screen editor with a filmstrip, ratings and flags. Select a thumbnail for single-card editing. Use the arrow keys to navigate, Ctrl+Shift+C/V to copy and paste, and backslash to compare. Scroll to zoom and drag to pan. Try the clipping controls or click either half of the advanced histogram.
- Auto Enhance adds Authentic, Vibrant, Premium, Matte compensation and Foil optimized treatments and a strength control. Review the sheet before applying. All pending edits across cards commit together.
- Selective masks adds brush, eraser, polygon, linear and radial gradients, sampled color ranges, feathering, inversion and estimated art windows. Each front supports eight masks. Check unusual frames manually.
- Recipes and crop saves reusable front adjustments. Assign by default, paper, finish, deck, type or card. The most specific match wins. Preview assignments before applying. Export recipes as JSON. Crop affects the entire front.
- Artwork learns locally from Change print and accepted suggestions. Review or clear learned preferences, favor artists, avoid frames and exclude unwanted art. Rerun Preference ranking after editing a rule.
- Queue groups saved copies and replacements into batches. Reorder, pause, move or remove copies, then prepare compatible sheets together. Print jobs tracks submissions, physical confirmation and assembly separately.
- Production → Calibration wizard adds density and vertical feed trims, highlight correction, and portable measured settings for matching stock and finish. Driver settings remain local. Print a verification sheet at actual size.
- Review filters fronts by quality, changes, finish and approval. Double-click to edit. Changing art, adjustments, finish or print settings can invalidate approval. Check final PDF proofs when overriding colors or paper.

Interrupted Enhance edits can be offered for recovery when reopening the same deck with matching artwork. GPU-assisted clipping overlays have a software fallback. Color, readability, cost and calibration results are estimates.

## Foil Edition 6.0 · Deck Studio

Open a deck to see the new toolbar. Save after applying edits. Existing decks, print settings and custom art carry forward from 5.9.

- Cards brings filtering and paged thumbnails to Organize. Jump directly between artwork, color, sheets, boxes and print preparation.
- Artwork → Preference ranking scores alternatives with adjustable weights and named profiles. Readability leads by default. Retro frames rank last. Enable suggestions after Archidekt import to review candidates.
- Inspect → Analyze deck estimates text size, contrast, clutter, mana and power box clarity. Adjust the ruler against a physical measurement for a size preview.
- Enhance → Advanced color adds independent adjustments for the whole card, artwork, frame and text box. Try the histogram, eight color bands, curve, history and preset transfer. Hold original to compare.
- Inspect also compares cards against the deck average, a chosen card, a saved deck or a scan. Review selected color corrections before applying. Replace low-resolution artwork separately.
- Simulate compares papers, lighting, finishes and foil reflections. View a card or a nine-slot sheet. Color, legibility and frame boundaries are estimates. Check a physical proof before a large run.
- Reprints compares saved decks against confirmed prints. Skip cosmetic changes, flag damage, check spares or combine pending replacements across decks. PDF exports alone do not establish ownership.
- Accessories adds side-loading boxes, panel fonts, borders, PNG, a full-size PDF and separate SVG cut, score and glue groups. Turn off guides for artwork-only files. Print at actual size and test folds on plain paper first.

## Foil Edition 5.9 · Print quality and automation

Print Studio → Print preview → Color Adjustments. Choose Show original or press the backslash key to switch between the source image and your edits. Your adjustments stay intact. Right-click a card in Organize or Print preview for individual edits.

- Auto Enhance calculates adjustments separately for each front. Choose Natural, Balanced, Vivid or Custom. Review the results before applying. Save the project to keep them.
- Nine-variation test sheet creates a numbered comparison PDF for one card. Try the treatment series or a single slider. Print at actual size, then choose a favorite to preview, save as a paper preset or apply to the deck.
- Artwork and frame masks estimate the frame style. Verify showcase, extended and borderless layouts. Use Custom mask to correct the rectangle. Frame detection and text protection are approximate.
- Automatic border matching normalizes dark edges or matches a neutral reference through the bleed. Review skipped and unusual borders before printing.
- Print Studio → Interactive sheets → Multi-deck Print Builder. Select additional decks, include suggested tokens or queued replacements, compare paper and ink estimates, then export the PDFs and assembly map. The open deck is included.
- Artwork upgrades → Upgrade All Below Threshold. Review estimated candidate scores, choose preservation filters and approve changes. Known watermarks are excluded. Unmarked images can still contain logos. Locked fronts and local originals stay protected.
- Production → Guided run → Paper & color → Physical print comparison and correction. Export one proof, scan the trimmed card, review the estimated correction and save the paper profile. Check a fresh proof before printing a full deck.
- Print Entire Deck is available from Print preview and Production. Choose stock and color for each finish, preview the front sheets and send the deck, either finish or a test page. Check Print Jobs after any interruption. Completed preparation passes can be recovered with the same deck and settings.

Back up your library before updating from 5.8. Existing adjustments and saved presets remain usable. Regenerate older PDFs to include new edits. Screen previews cannot reproduce the physical foil finish.

## Foil Edition 5.8 · Live color adjustments

Open Print Studio → Print preview → Color Adjustments with a deck loaded.

- Move vibrance, saturation, shadows, highlights, contrast, brightness, warmth and gamma sliders for a live preview.
- Choose Side by side for the calibrated baseline and the adjusted front. In Split, drag across the card to move the divider.
- Sheet shows the current front layout, including a standard nine-card grid. Page through regular and foil sheets. Click cards to select individual copies across sheets.
- Choose Entire deck, Selected cards, Regular only or Foil only. Apply replaces the selected fronts’ color settings. Save the project to retain edits. Backs and original artwork stay untouched.
- Save and recall named ET-8550 color presets by paper on this device. Select the matching printer stock separately.
- Reset to original previews the result without the new adjustments. Apply to commit the reset or Cancel to discard the draft. Existing paper calibration stays in effect.
- Warnings count pixels with newly clipped RGB channels in the reduced preview. The preview estimates color, not the physical finish, printer driver or full-resolution restoration. Check a single proof before printing a deck.

Print preflight now includes the finish grade. Color edits travel with saved cards, project bundles and recovery snapshots. Regenerate already exported jobs to include new colors. Back up your library before updating from 5.7.

## Foil Edition 5.7 · Artwork, assembly and replacements

- Print Studio → Artwork upgrades (Alt+2). Check one front or review a whole deck. Same illustration only requires matching provider IDs and increased measured resolution. Compare alternatives with the slider. Local files and locked cards are protected. The review checks up to four candidate files per card. Repeat an interrupted deck review to resume.
- Print Studio → Borders & quality. Reconstruct borders samples the four edges, rebuilds solid frames and mirrors borderless images. Simulate independent horizontal and vertical cutting errors up to 1 mm. Inspect artwork and text before a batch. Edge and quality scores are estimates.
- Print Studio → Interactive sheets (Alt+1). Analyze borders, compare eight presets, then accept or discard. Ctrl-click to select multiple cards. Drag to swap across pages, lock pages, fill gaps with compatible queued replacements, save positions and export PDFs with an assembly map. Regular and foil stock stay separate. Restore positions with the same deck, queue and paper.
- Library → Deck completion. Choose a saved deck to track approvals, assigned authentic cards, printed copies, cuts, sleeves, imported tokens, box and accessories. Download a checklist or prepare outstanding prints. Confirm actual physical changes manually.
- Designer → Card designer. Choose Replace artwork, Replace entire card or Design from scratch. Adjust rectangular, rounded, oval and arched masks, retain original pixel scale, reorder template layers and save a personal version. Edit in Designer is available from Organize and Print preview.
- Print Studio → Card backs. Front only is the default for interactive sheets. Assign universal, deck or individual backs. Existing backs and known reverse faces take priority. Reverse pages mirror columns for a long-edge flip. Test offsets on copy paper first.
- Production → Replacement manager (Alt+3). Right-click in Organize or Print preview to queue a replacement. Review reasons, saved artwork and stock across decks. Confirm only after replacing the physical copy. A changed deck must be reviewed again.
- Designer → Deck boxes → Matching accessory package. Export the selected single-sheet box, divider, commander card, labels, decklist and optional reference cards together. A full-net PNG must be cropped to match the unfolded pattern. Print at actual size. Use Token box for a separate token package.

Settings search and per-deck workspace recall are included. A damaged cached thumbnail is discarded on read. If the page crashes, right-click the Windows title bar and choose Recover workspace. Review drafts in History → Recovery. Confirm job status before retrying any print. Back up your library before updating from 5.6.

## Foil Edition 5.6 · From artwork to finished deck

- Print Studio → Quality inspector scores both faces and flags possible clipping, low resolution, uneven borders, missing backs, repeated art and paper or driver mismatches. Automatic repairs only add bleed to eligible unlocked local images. Review the preview and rescan after changes.
- Print Studio → Deck themes compares Classic, Premium and Theme match. Rank official and personal prints by set, artist, frame, land cycle and optional color samples. Pin cards, save priorities and resume interrupted matching. Results depend on available metadata and thumbnails.
- Production → Calibration wizard creates a baseline and verification PDF. Import upright scans or use WIA. Compare the results before saving a printer, stock and finish profile for Prepare deck. Dimensional adjustment is optional. Check the 100 mm ruler with a physical ruler and print at actual size.
- Print Studio → Precision layout places one to nine single-sided cards in millimeters. Mark previously printed positions, lock, rotate, move and center selections, then preview the generated PDF. Use intact stock in the same orientation. Test feed alignment on copy paper first.
- Library → My card versions adds tags, folder paths, favorites, recent use, duplicate front detection, resolution filters and original file relinking. Explicit deck preferences take priority over theme and global choices. Locked artwork stays protected.
- Library → Proxy inventory tracks loose copies, locations and condition separately from saved deck assignments. Review the pull list and download a checklist before preparing missing cards. Confirm physical moves manually.
- Designer → Deck boxes adds a token box, fold allowance, panel cropping, sampled colors, symbols, subtitles, glue guides, matching labels and JSON template exchange. Check the flat pattern and test fit before using final stock.
- The workflow bar links import through print. Dots indicate visited steps. Move or resize the sidebar under View, use Focus or full screen, and drag an Organizer card onto a different open deck tab to confirm a copy. Dashboard is under Home and Card database is under Library.

Back up your workspace before updating. Settings and projects carry forward from 5.5. Custom papers may require manual driver setup. Check actual paper size, print at 100% with borderless off and verify physical results before a full run.

## Foil Edition 5.5 · Workflow and automation

Save open work before updating. The project format stays the same. The launcher verifies a local backup before replacement and keeps the previous executable for rollback. Keep a separate copy of your personal artwork.

- Library → My decks → Prepare & Print starts a working copy. Set Automatic, Assisted or Manual in Production → Prepare deck. Assisted is the default. Automatic uses the synchronized mainboard, checks inventory, suggests or applies eligible print changes and builds a proof with separate finishes. Review protected changes, missing images, stock and final output. A physical print still needs confirmation. Use the optimizer for locked layouts.
- Studio → Change print gallery adds source, treatment, artist, expansion, border and resolution filters, recent choices, favorites and synchronized zoom to 800%. Open it from Change print or Organize. Provider labels and quality scores are estimates. Back up changes before applying them across decks.
- Production → Optimizer groups standard card faces by stock, finish and border group. Fill empty spaces offers individual compatible queue entries, replacements, basics and token projects. Review the assembly PDF and optional mirrored backs. Locked layouts stay separate.
- Studio → Borders & quality adds three repair levels for scans, a working image budget and interrupted batch recovery. Compare against the original and check unusual borders, text and cropping. Edge and skew detection are estimates. Repeat the same selection and settings to reuse staged images.
- Production → Tokens shows suggested helpers, sources and adjustable quantities by type. In Prepare deck, enable automatic helper filling to use free standard deck positions. Generated reminders may require additional rules references.
- Library → Upgrade center compares saved decks, physical assignments, Archidekt, your last confirmed print batch and saved revisions. Preview missing cards or artwork changes, export a swap checklist, save a version or restore a checkpoint.
- Designer → Card templates supports both faces, draggable layers, crop controls, snap guides, text fitting, mana labels, reusable templates and CSV generation into My card versions. Start with a name column. Artwork is shared within a batch.
- Production → Print simulation compares two stocks with material test scores. Print a three-sample comparison PDF at 100%. Costs extrapolate from one selected front, editable prices and the number of regular and foil sheets. These are estimates, with no physical foil simulation.

Pin tools to the toolbar or use Simple view. Ctrl+Shift+P searches commands. Workspace preferences provides interface sizing and library inspection. Large galleries now render a sliding window of results. Repeatedly interrupted drafts can be inspected in Recovery.

## Foil Edition 5.4 · Intelligent Print Studio

Save your current work before updating. Existing projects use the same format. The updater checks the local backup before replacing the app and keeps the previous executable for rollback.

- Production → Prepare deck → Artwork adds optional weighted print suggestions. Set priorities by card role, exclude sets or artists, match basic lands and review proposed changes. Preference learning is optional. Watermark warnings use provider metadata and can miss visible marks.
- Studio → Borders & quality edits edges on either face. Choose original, black, mirror, stretch, blur, edge match or a custom color. Compare rounded corners and simulated cutting errors on screen. Restore stored originals from the same tool.
- Studio → Sheet Editor adds six views, cross-sheet drag, range selection, copy and paste, and row, column and sheet locks. Use Preview with cut lines to confirm final placement and partially filled pages.
- Borders & quality also adds detail and color presets for individual cards, a selection, a finish or the deck. Regions are estimated from standard frames. Check unusual frames and custom art at high zoom before applying.
- Library → Archidekt live compares linked decks, tracks changes and opens Deck Upgrade. Scheduled checks run while the app is open. Automatic import of new decks is opt-in. A missing remote deck does not delete a local copy.
- Production → Material tests creates a repeatable Letter target. Print at 100%, then scan upright and crop to the sheet edges. Compare paper samples with consistent scanner settings. RGB and contrast estimates are relative, not calibrated measurements.
- Designer → Deck boxes adds six construction choices, custom measurements, a single-sheet fit check and assembly instructions. Check the flat template for lid and base or token pieces. Proof on copy paper before using cardstock.
- Designer → Commander companion creates editable deck notes, interaction prompts, token reminders and trackers in six PDF layouts. Check generated suggestions against the cards before play.

Use Ctrl+Shift+P to find commands. Workspace preferences adds interface sizing, configurable shortcuts, library checks and temporary batch cleanup. Dashboard diagnostics includes local error counts. Keep an independent backup of irreplaceable artwork.

## Foil Edition 5.3 · Precision and automation

Start in Dashboard or use Deck tools above the workspace. Save open edits before updating. The previous executable is retained for rollback.

- Library → Organize adds six 3 × 3 layout modes. Compare layout reports page counts and estimated color mismatch between adjacent edges. Lock an optimizer position within its finish, prioritize leaders and basic lands, and review before applying. Applying a compact proposal clears earlier color breaks. Save the deck to keep its order.
- Production → Verify sheet compares a saved job or PDF with a Windows WIA scan or imported image. Use an upright Letter or A4 sheet cropped to the paper edges. Inspect displacement, pitch, skew, color drift, suspected streaks or clipping. Keep a front to compare a long-edge back. Measurements are estimates. Confirm paper, printer and scanner alignment before correcting offsets and print another proof.
- Designer → Upload my own art now suggests whole card or illustration, estimates a frame window and focuses on image detail. Adjust placement, extend the background, try extended art or borderless top, save a template per face or apply to matching copies. Review name and rules text before committing, especially on unusual frames.
- Card database searches exact names across the library, Scryfall and MPCFill. Check owned copies, history, cached faces and deck usage. Choose a front for one copy, selected saved decks or selected decks and future Archidekt imports. Backs and locked cards stay protected. Review unlocked personal versions before replacing them.
- Library → Physical deck shows available authentic cards, printed assignments, spare suggestions and possible loans. Track storage, export assembly instructions and record verification history. Confirm actual transfers in Physical collection.
- Ctrl+P → Cutting adds a Swingline Ingento simulator on supported standard fronts. Select a smart cutting mode to play through strokes, calibrate the screen ruler, check guide positions and compare blade error with the smallest gutter. Confirm dimensions on a sample sheet.
- Dashboard groups deck actions, pins and recent tools. Ctrl+K also searches commands. Undo and redo include changes to sheet grouping. Paper preferences are remembered separately by finish.
- Dashboard → Performance and diagnostics adds three preview profiles, local diagnostic export and cache checks. Production generates PDFs page by page. On reopening after an interrupted session, an available draft can load as a recovered copy in an empty editor. Review Recovery for remaining drafts. Print completion always needs confirmation.

The existing project format is retained. From 5.3 onward, the Windows launcher defers a pending update if the app has not confirmed a verified local backup. Allow time and free disk space for large collections. Keep a separate backup of valuable files.

## Foil Edition 5.2 · Prepare Deck

Open Home → Prepare deck or Production → Prepare deck. Choose your current project, a saved deck or an Archidekt link. Pick Quick Test for a sample or choose Standard Deck, Premium Deck, Foil Deck, Deck Upgrade, Complete Package or Custom. Preparing a deck stops for review before printing.

- Review Archidekt changes individually, accept both sides of a suggested swap or choose additions and removals separately. Check optional boards separately, export a checklist and revisit saved revisions.
- Choose a resolution target, review cached art and search Scryfall and MPCFill for replacements. Locked and custom images stay protected. Provider availability and image quality vary. Retry missing sources when connected.
- Choose a theme or frame style and refine set and artist preferences by card role. Compare candidates and review outliers before applying changes.
- Review the generated PDF with zoom, rulers, trim guides and back alignment. Select a card to compare, replace, remove or change its cut marks, then regenerate the proof. Shared lines can remain for adjacent cards. Print what you see opens a separate confirmation.
- Use Paper Lab to keep printer, paper and finish settings together and restore previous settings. Check the Windows driver for unsupported options, especially on holographic and custom stock.
- Check physical copies before printing. Track condition, location and deck assignments in Library → Physical collection. Review available spares before committing to a print batch.
- Compare regular and foil color estimates with an optional scan and save corrections per profile. Check one physical sample at 100% scale before a full run. Screen color, physical zoom, guides and costs are estimates.
- Review grouped sheets, select partial runs and save jobs. Complete Package includes companion jobs for tokens when available, a deck box, dividers and references.

Artwork work runs in the background with progress, cancellation and working-copy recovery. The workspace remembers the last view and limits offscreen thumbnail rendering. Review cache limits in Settings. Keep a backup before updating.

## Foil Edition 5.1.2 · Sheet grouping in Organize

- Open Library → Organize or Print Studio → Organize. Filter the grid by finish. Print foil only and Print regular only open the corresponding batch for review. Each button shows the current page count.
- Choose Same border color for a close match or Similar border colors for a wider match. The app samples the trimmed edges of loaded artwork, separately for foil and regular cards. Review swatches and page counts before applying. Missing images form a separate group. More groups can use more paper.
- Apply grouping sets sheet breaks for Print Studio, PDF and deck production. Save changes to keep them. Undo grouping restores the previous order during this session. Finish only removes the color breaks. Re-run grouping after artwork changes.
- Organize draws reduced thumbnails near the viewport and releases offscreen canvases. Opening a saved project reads distinct image records in small batches. These changes reduce resource use while browsing large decks. The reported WebView2 renderer termination has not been reproduced.

Save open edits before updating. The updater retains the previous executable.

## Foil Edition 5.1.1 · Custom artwork

- Choose Designer → Upload my own art or right-click a card in Print Studio and choose Change print → Upload my own art. The shortcut opens the selected copy and face.
- Choose Front or Back, then select or drop a PNG, JPEG or WebP file up to 48 MB. Whole card replaces the entire face. Art window only uses an adjustable rectangle to preserve the surrounding frame and text.
- Fill crops to size, Fit keeps the full image with black padding, and Stretch matches both dimensions. Adjust zoom and position in the live preview. Use artwork without bleed for whole cards. The app adds the print margin automatically.
- Apply updates only that copy and locks its artwork for sync. Save the project to keep it. Start with a front if the project is empty.

Save open edits before updating. The updater retains the previous executable.

## Foil Edition 5.1 · Artwork, deck management and print planning

- Library → My card versions accepts multiple files or a folder. Review filename matches, bleed estimates, low-resolution images and duplicate warnings before importing. Name matching uses the current project and saved decks. Use folders to organize variants. Apply a version across unlocked saved copies with confirmation.
- Library → My decks includes grid and list views, commander or uploaded covers, tags, folders, favorites, dates, pending changes and physical progress. Right-click a deck to open its overview. Physical collection and the existing Decks tools remain available.
- Studio → Image editor adds outline detection, four-point perspective correction, border trimming, regional sharpening and denoising, side-by-side proofs and saved adjustment presets. Check the corners before applying a shared crop.
- Production → Tokens analyzes the active deck, estimates quantities, lists source cards and shows shared or printed copies by name. Choose artwork, pair backs and fill open positions in deck order or save a separate token project for the optimizer.
- Production → Optimizer combines saved projects by stock and finish, including changes-only selections. Compare estimated costs, prepare PDF jobs or print. History keeps page and position references for sorting and confirming successful sheets. Use Guided run for duplex work.
- Studio → Quality inspector checks both faces for resolution, detail, compression, dimensions, darkness, edge risks, duplicate artwork and missing images. Results are estimates. Automatic repair only adds bleed to clearly bare local artwork marked as already having bleed.
- Designer adds original frames, cost symbols, more card types, artist and collector fields, custom set glyphs and two-sided personal versions. Capture the reverse, design the front, then save the pair to My card versions.
- Designer → Deck boxes adds thickness and accessory allowances, color identity, wraparound artwork, rotating previews and matching printable dividers and ID cards.

Save open edits before updating. Existing projects and paper profiles use the same local storage. ZIP backups retain personal artwork, layouts, jobs and settings. Choose Production when restoring those items. Review print settings and verify a test sheet at actual size. The updater retains the previous executable.

## Foil Edition 5.0 · Personal card library and production

- Home, Library, Studio, Designer, Production, History and Settings organize the desktop. Use Appearance in Settings for light, dark or OLED.
- Open Library → My card versions. Choose a linked card or enter a new name. Give the version a label, choose a PNG, JPEG or WebP front and optional back, then save. Files stay in the local database. Add a copy, apply a locked replacement or set a preference. Save the project after editing.
- Standard front-only 3×3 Quick Print, Studio selections and Production share the calibrated 63 × 88 mm renderer. Specialty layouts and advanced cutting retain their own controls. Preview before printing and use actual size. Select any number of cards in Studio and optionally compact them onto fresh sheets.
- Production → Print runs supports ranges, changes, unprinted cards, finish filters and damaged copies. Register intact dry sheets by label, stock and finish. Mark occupied positions before refeeding. Reuse prints margin guides only. Check the leading edge and correct the record after any failed print.
- Production → Calibration adds scale, registration, tone and edge measurements, a combined adjustment and a verification PDF. Use matching scan settings. Compare residuals before saving a profile.
- Library → Deck changes compares saved projects with confirmed physical copies. Sync and save first. Allocate spares once across decks, export a checklist and combine replacements by finish. Only confirm after the entire physical change is complete.
- Studio → Gallery adds weighted artwork preferences, set exclusions, artist and land preferences, optional learning and personal versions. Review proposed swaps before applying.
- Home shows completion, printed quantities, costs and material estimates. Enter your sleeve, box and retail assumptions in the calculator.
- History → Recovery → ZIP backup includes personal images, templates, sheet layouts, versions and preferences under Production. Restore that category only from a trusted backup. Settings and personal library entries in the backup replace their corresponding local data. A safety ZIP is made first. Choose a synced folder for optional extra copies. Folder access depends on the Windows web runtime. Manage retention in that folder separately.

Save open projects before updating. The updater keeps the previous executable for rollback. Retain a ZIP before moving computers.

## Foil Edition 4.9 · Sheet Editor and workspace

- In Sheet Editor, drag to swap, right-click to move between sheets, lock a card or blank, or pack unlocked cards. Choose regular or foil, then click any cards across sheets. Print selected, export or preview keeps each 63 × 88 mm position with trim guides. Empty sheets are skipped. Ctrl+P previews a selection while this grid is open. Production and normal Quick Print retain deck order.
- Standard Copy Paper is a separate Letter preset in Sheet Editor, Quick Print and Production. It uses Plain Paper, rear feed, high quality, 100% size and Thick Paper off. Use a single sheet to check alignment.
- Gallery searches official and MPCFill artwork. Filter by terms and estimated PPI, save favorites, compare four synchronized close-ups and apply to matching copies in selected projects.
- Choose set priorities and a basic land set, or use themed presets. Match linked cards by Oracle identity. Optional import suggestions require approval. Locked cards stay unchanged.
- Undo and redo project edits and layout changes with Ctrl+Z and Ctrl+Y. Versions stores up to 25 local snapshots per project for visual comparison and restoration. Save the project after editing. Unsaved projects share a temporary workspace.
- Deck box creates six-panel tuck boxes with a folding preview, optional QR, logos, test outlines, separate score and cut lines and tiled or wide-format PDF. Measure the sleeved stack and proof the fit before using expensive paper.
- Image editor adjusts framing, borders, bleed and tone on selected fronts. Apply creates locked local copies. Original image references are retained locally.
- Workspace presets control sheet rendering and cache size. Build in background saves a selection to Print Jobs. Pause between cards or restart an interrupted build. One background run at a time.
- Saved project tabs, toolbar shortcuts, density, sidebar width, simple mode and floating in-app previews are available in Workspace and Sheet Editor.

Layouts, workspace preferences, templates, favorites, edit originals and versions are device-local. Existing project backups do not transfer these extras. Use separate regular and foil runs. Check paper, feed and 100% scale before printing.

## Foil Edition 4.8 · Production

- Open Production for an optional five-step workflow from saved projects or Archidekt through artwork checks, accessories, paper and final review. Export one PDF or save passes in Print Jobs. Print everything confirms each pass. Ctrl+P remains available.
- Compare Original, Enhanced, Ultra and Automatic rendering with linked magnification. Low-resolution originals can use the local upscaler. Proof text before printing. Save the paper profile to reuse restoration in normal printing.
- Designer creates reusable backs from artwork, logos, borders and text. Assign to one card, commanders, a linked deck or project. Existing and known functional backs are protected by default. Save the project after assignment.
- Use Designer for custom tokens, emblems, helpers, counters, lands, reminders and playtest fronts. Import rules by card name. Templates are local to this device.
- Paper & color adds independent regular and laminated adjustments, RGB, highlights and software ink density. Compare four illustrative papers or load a simple RGB matrix ICC for preview only. Configure device color management in the driver.
- Scanner correction aligns upright images after edge detection. Enter the actual DPI for estimated dimensions. Check the suggested base tone on a single proof before saving.
- Analyze deck suggests quantities, counters and reminders. Review missing metadata, generated placeholders and repeatable effects. Queue approved copies for sheet completion or include them in the current run.
- Artwork → Art studio includes deck themes, set and basic land matching, promo exclusion and commander exceptions. Review alternatives before applying. Theme preferences stay on this device.

Production uses standard 63 × 88 mm cards. Manual duplex uses mirrored long-edge back passes with explicit project backs. Check feed direction, page order and alignment on a test sheet. The wizard uses its own shared-edge or spaced layout. Use Ctrl+P for calibrated custom layouts.

## Foil Edition 4.7 · Workflow and recovery

- Ctrl+P shows selected-sheet cost, preflight issues, resizable Live layout and clickable card views. Preview sheets renders the final PDF. Save batch PDF uses the same entire batch, including Smart Cutting. Sheet ranges control printing. Advanced / PDF keeps the separate project layout.
- Recovery → Offline artwork automatically caches active and saved deck faces, resumes online, retries failures and reports cache size. Clearing cached images pauses automatic downloads.
- Artwork → Art studio → Artwork priorities ranks official options by treatment, source printing and high-resolution flag. Set global or deck rules, a preferred basic land set, English and border filters and a measured PPI floor. Review and approve replacements.
- Refresh from Archidekt supports per-copy decisions, local face locks, printing comparisons and a physical pull list. Optional queue replacement covers pending copies after sync and allows for spares. Save single-deck refreshes before using the queue.
- Collection → Manage physical copies tracks spares, locations, transfers, damage and discards. Choose an exact matching pending destination. Print Queue can suggest shared copies.
- Print Queue → Automatic sheet completion ranks saved front copies by finish and category. Save tokens, emblems and helpers as projects first. Review each suggestion before adding it.
- Print Jobs stores Quick Print batches locally, including PDF and cutting guides. Resume after checking the queue. Mark successful sheets and enter cumulative usage separately. Sending alone never confirms a sheet. Delete old jobs to free space.
- Recovery → ZIP backup includes a Production restore category for jobs, inventory, materials, cutting profiles and preferences. Local backups default to weekly while running, keeping two. Download a ZIP before changing PCs. Existing job IDs are retained. Credentials and Windows driver tickets stay on the original PC. Future updates can back up before restart.

## Foil Edition 4.6 · Smart Cutting

Open Ctrl+P → Cutting on a standard portrait 3 × 3 fronts-only Letter or A4 batch. Original preserves existing output. The four optional modes target 63 × 88 mm. Smart Cutting applies to Quick Print, its preview and Save cutting PDF. Advanced / PDF keeps the project layout.

- Speed shares edges. Balanced and Precision add 1 and 2 mm gutters. Adaptive chooses 0, 0.5, 1 or 2 mm per continuous boundary after Analyze artwork edges. Unknown neighbors use 2 mm. Preview and apply or undo the suggested order within each sheet. Deck order, selected artwork, paired backs and finish groups are unchanged.
- Check the calibration PDF at actual size with borderless off. Enter both red bar measurements, offsets and finished card sizes. Measured loss sets a minimum gap. Settings are local per paper. Verify the full-length fence and spacer on your cutter. The suggested 88 and 25 mm dimensions are adjustable. Leave stacking off unless verified for your stock and cutter.
- Customize exterior marks and follow the cutting assistant or save a guide for each sheet. Four outer trims plus separate strip cuts take 12 strokes on a shared-edge sheet, or eight with three strips stacked. Gutters require additional cuts. Blank positions remain in the grid. Compare selected sheets by time, turns, stop changes, material cost and edge risk. Estimates depend on your measurements.

## Foil Edition 4.5 · Materials and costs

Open Ctrl+P → Materials & costs for the selected batch. Use Advanced / PDF → Costs for the whole job and per-deck totals.

- Save your pack price and quantity for each paper, laminate and ink. These override the existing USD estimates. Clear a price to restore its fallback. Enter paper counts under Quality & paper inventory. Enter laminate stock under Purchase prices and supplies. Disable laminate for pre-foiled paper.
- Set measured mL per printed side. The starting 0.5 mL is an editable planning assumption. Ink costs use the flat side rate until you enter an ink pack price and volume.
- Review cost per card, sheet and job, capacity for repeat jobs, and shortages. Only tracked paper and film constrain capacity. Fronts-only suggestions compare orientation and spare slots by finish. Check margins before changing layout.
- Check Scryfall prices for linked printings or enter the singles total. Incomplete quotes show a subtotal and require a manual total to compare. Shipping and taxes are excluded.
- After Quick Print, confirm total sheets used, any wasted sheets and actual laminate usage. Waste is a subset of usage. Closing or skipping leaves inventory unchanged. The latest 200 loss entries stay on this PC. PDFs and deck packages do not consume stock.

## Foil Edition 4.4 · Complete deck package

Open a deck and choose Accessories → Deck package. Choose your commander image, review the suggested token quantities and save one PDF. Uncheck sections you already printed.

- Deck and token fronts use the current artwork, including MPCFill swaps. Regular and foil copies start on separate sheets. Review Tokens & emblems for missing results, quantities and alternate artwork.
- Make a two-piece commander tuck box. Measure the sleeved stack with tokens, add 2–3 mm clearance and choose a depth of 25–86 mm. Test on plain paper first. Cut solid lines, score dashed folds, join side tabs, then glue the overlapping bottom flaps.
- Type combos and interactions for pocket reference cards. Leave the field blank for a token-source list or write-in template.
- Include an oversized commander display, four dividers and life and commander-damage trackers.
- Optional QR codes link the box, display and dividers to a single linked Archidekt deck. Anyone scanning can see the link. Private decks still require permission.

Print at actual size, single-sided on Letter or A4. The package uses 63 × 88 mm card fronts and a fixed layout without print-profile corrections. Use Print Studio for calibrated output or backs. Exporting a package does not mark the deck printed.

## Foil Edition 4.3 · Artwork management

Open Artwork → Art studio for the active deck.

- Find alternatives checks official Scryfall prints first. MPCFill remains available when no other matching official print is found. Select Scryfall to stay official only.
- Choose Borderless or extended art only to search both treatments together.
- Opening the studio online checks frame and creator consistency and finds missing double-faced backs from the current Scryfall printing or linked deck data. Locks and existing backs are respected. Save the project to keep repairs.
- Use Compare → Full-screen gallery and the arrow keys to compare alternatives. Approve choice stages a selection for Apply approved.
- Prefer in deck or Prefer across decks remembers a proposed printing for a linked card. Deck rules take priority.
- Upgrade deck from saved rules checks the entire deck. Only sharper saved choices replace unlocked linked fronts below 300 PPI. Local uploads are skipped.
- Save deck offline downloads the current fronts and backs and checks local storage. Save the project as well. Repeat after changing artwork or clearing the cache. Searches require internet access.

## Foil Edition 4.2 · Scanner calibration

Open Print Studio → Calibration and choose the paper profile.

- In Finishing, save the new target and print it at 100% on both sides with long-edge flip. Scan each side upright at 300 dpi in color. Choose Scan front or Scan back with Windows, or import PNG or JPEG. Use a dark backing around the page for automatic cropping. If the scanner cannot see the edges, crop to the page manually.
- Review alignment, suspected horizontal banding and weak color warnings. These are visual checks, not a nozzle diagnosis. Check the printer before calibrating a poor print.
- Choose measured RGB curves for fine correction from seven grays or use the simpler six-patch estimate. Test one sheet. Scanner exposure and color corrections can affect results.
- In Scan comparison, choose a loaded front and scan the matching printed card upright on white. Add a scan of an authentic copy of the same artwork for a physical reference. The app compares brightness, contrast and channel averages, and offers a conservative paper adjustment. Verify cropping and artwork before applying.
- Save and apply commits the draft. Finishing keeps up to ten prior calibration states per profile on this PC. Quick Print suggests a new proof after 90 days or a change to recorded paper or driver settings.

Direct acquisition uses Windows Image Acquisition. Select a WIA-compatible scanner in the Windows dialog. Scans are processed locally. Calibration history stores settings only.

## Foil Edition 4.1 · Print quality

In Print Studio open Calibration → Quality and select a paper. Choose Auto optimize or turn on individual controls. Save and apply keeps your choice with this paper. Ctrl+P also has a per-paper switch under Quality & paper inventory.

- Adaptive color gently opens dark midtones and brings out muted colors. Edge sharpening targets fine detail and the black adjustment deepens dark neutrals. Processing affects printed fronts and leaves saved artwork unchanged.
- Review each front’s estimated score out of 100, source resolution and warnings. Scores use detail, usable resolution and clipped tones. An intentional solid background can score lower.
- Compare the source with optimized output and an approximate paper simulation. Check a physical proof before printing a deck. The simulation is illustrative and does not replace an ICC profile.
- Enable higher-resolution artwork lookup separately. For supported Scryfall JPEGs the app tries the same printing and face as a PNG. For low-resolution MPCFill fronts it checks up to two higher-DPI candidates with the same name and compares their pixels. Visual matches can be imperfect. Review Preview sheets. Local and locked artwork are excluded from replacement.
- Save a nine-sample PDF, print it at actual size, and pick the best letter on the Quality tab. Keep the Epson driver settings consistent.
- Finishing supports the Swingline ClassicCut Lite 12-inch and Hello Hobby 13-inch trimmers.

## Foil Edition 4.0 · Printing and cutting

Open Print Studio → Calibration, select the paper and choose Finishing. Save and apply keeps the settings on this computer.

- Save the two-page ET-8550 calibration PDF. Print both faces of one sheet at 100%, with long-edge flip, borderless off and the intended paper settings. Measure the 100 mm bar before continuing.
- Scan each face upright at 300 dpi in color. Crop exactly to the page edges without automatic skew or color corrections. Load the front and back PNG or JPEG files to calculate translation and rotation for both faces. Check the draft and choose Use calculated alignment. You can copy alignment between profiles of the same sheet size.
- The front scan alone gives a starting estimate for paper color from six patches. It replaces brightness, contrast, saturation and warmth for that paper. Scanner behavior affects the result. Check a proof under neutral light.
- Set guides and automatic bleed fits nine standard cards with thin black trim marks in the margins for a straight sliding trimmer. Set alignment first. Cut strips before separating the individual cards. Trim to the selected card dimensions.
- For selective holo, adjust the rectangular artwork window per paper. Print the film template on ordinary paper at actual size. Use it as a pattern to cut transparent adhesive film and apply the pieces to dry prints. Optional brightening affects only the window on foil fronts. Group cards with similar frames.

Quick Print reads saved finishing settings for compatible paper sizes. Check the generated sheet preview and one physical proof before a large job.

## Foil Edition 3.9 · Smarter deck management

Open Decks → Library → Print queue to review saved projects.

- See matching physical copies in other decks and duplicates in the queue. Matching checks both faces and finish. Sharing is optional and keeps the largest quantity needed by one deck. Only printed copies count toward ownership.
- Only last sync additions selects pending copies added by each linked deck’s latest applied change in 3.9. Save the project after an individual sync. First imports and older syncs have no addition markers.
- Enable MPCFill reuse to carry an unambiguous custom front across decks for the same printing. Explicit art rules take priority. Conflicting choices, hidden art and official-only preferences are respected.
- Combined jobs pack decks together by finish. Fill open spaces adds eligible pending cards to partly full fronts-only sheets. Review the queue and sorting guide before printing.
- New Archidekt imports and syncs carry Scryfall token suggestions into the queue. Open Accessories to review artwork and quantities.

Ctrl+P accepts sheet ranges and can send a test sheet before the remaining selection. For saved fronts-only projects, mark sent cards as printed after inspecting them. Paper inventory confirmation is separate.

## Foil Edition 3.8 · Quick Print

Press Ctrl+P, choose paper and print. Mixed jobs start with regular sheets and pause for you to load foil stock. Each finish remembers its own paper, including the switch between Letter and A4.

- Preview the generated sheets without sending a job. Reprint a sheet, the last batch in the dialog or just the cards you select.
- Quick Print checks the ET-8550 queue and driver before sending. Known paper and layout conflicts stop the job. Other reported differences prompt for review. Some Epson settings remain unverified.
- Queue alerts depend on Windows. Ink warnings appear only when reported by the driver.
- Open **Quality & paper inventory** for optional sharpening of low-resolution images and a sheet count for each paper. Confirm the number used after printing, including any wasted sheets. Leave the count blank to skip tracking.

## Foil Edition 3.7 · Quick Print

Load your cards and click Print or press Ctrl+P. Pick Canon, Koala, Astrobrights or Crowned and click Print. The app remembers the last paper sent and chooses a single installed ET-8550 automatically. If you have multiple ET-8550 queues, choose one once.

- No calibration wizard is required. The app uses compatible saved settings or requests job-only settings from Epson. Canon and Koala can reuse one matte capture. Hidden options such as Vivid, High quality and Thick Paper depend on the driver. Windows defaults stay unchanged.
- Load the selected stock in the rear feeder. Crowned uses A4, the others use Letter. Check Thick Paper separately if Epson only exposes a global switch.
- Quick Print uses one stock for every page, keeping foil grouping and page order. Advanced / PDF retains the existing checks, PDF export, preview and separate foil controls.
- Known paper or feed conflicts and critical preflight issues stop the job. A successful submission means Windows accepted the job. Check the queue before retrying.

## Foil Edition 3.6 · Epson paper setup

In Print Studio → Calibration → Driver, select the ET-8550. Use Set up four papers… for Canon, Koala, Astrobrights and Crowned Blue Core. Save each step or skip it. Koala can copy Canon’s driver capture. Select the paper you want and Save and apply before building your preview. Recopy separate finish profiles if needed.

- Auto Configure requests supported job options and tries the Epson controls for High quality, bidirectional printing off, Custom → Advanced → Color Controls, and EPSON Vivid (Standard for Crowned). Wait for the assistant, review the selections and confirm any open Epson dialogs. Results depend on the installed driver and accessible controls.
- The Thick Paper target is on for Crowned and off for the other three. Only job-level settings are automated. If Epson exposes it only under Maintenance → Extended Settings, check it manually and restore the previous value after printing.
- Learn settings… compares a manual capture with your previous capture or defaults and checks whether the driver retains it. Private settings stay in a protected local capture. A private change does not identify a specific option.
- Diagnostics lists current and available Windows options. Expand results to compare requested and reported values. Green means matched, yellow means unverified and red means different. Test a page before printing a full batch. Existing captures remain available.

## Foil Edition 3.5 · Epson Auto setup

Open Print Studio → Calibration → Driver on a built-in Canon, Koala, Astrobrights or Crowned Blue Core preset. Select the Epson printer. Check driver reads Windows capabilities and current settings without printing. Auto setup requests the stock settings, including EPSON Vivid with Thick Paper off for the three Letter papers, or EPSON Standard with Thick Paper on for Crowned A4.

- When Windows confirms every checked field, setup can skip the driver dialog. Otherwise the assistant tries to select recognized English controls inside the job dialog. Allow a few seconds, review missing settings, check borderless is off and click OK. Cancel keeps the prior capture.
- Save and apply, then try one page from Print preview. Driver diagnostics shows reported fields, differences and unknowns. A fully automatic capture is rechecked before printing and blocked if verification fails. An assisted capture relies on your review for options Windows cannot read.
- Native settings are scoped to the job and released on completion or cancellation. The assistant never changes system preferences. If Thick Paper only appears under global Extended Settings, check it manually and restore it afterwards. The separate Printing preferences button still edits Windows defaults.
- Existing presets are preserved. Run Auto setup to enable these checks on each one. Recopy independent foil and regular profiles after saving. Windows PowerShell and accessible Epson controls are required for assistance. Manual configuration remains available.

## Foil Edition 3.4 · Guided ET-8550 setup

Open Print Studio → Calibration, choose your paper and open Driver. Select the ET-8550 and Use recommended settings… to prefill the Epson dialog. Review the options, choose your color mode, then OK and Save and apply. Windows defaults stay unchanged by the capture. Existing presets stay intact until you save.

- Canon Double-Sided Matte and Koala 250 GSM use Letter, Premium Presentation Paper Matte, High and EPSON Vivid as starting points. Once one is saved you can copy its driver settings to the other on the same printer. This is an independent copy. Each keeps its own color adjustments and offsets.
- Astrobrights 110 lb Index uses Letter, Plain Paper, High and EPSON Vivid. Test one sheet for ink spread.
- Crowned Blue Core 313 GSM uses A4, Premium Photo Paper Semi-Gloss, High and EPSON Standard as a starting point. Check Thick Paper and Envelopes separately in Epson Extended Settings. It may affect other jobs.
- Setup requests portrait, one copy, color, single-sided, 100% scale and high quality where supported. Rear Paper Feeder and media are requested when Windows exposes matching names and fields. Check the actual settings in the dialog, including borderless off. The app cannot select or read private color modes by name. Use More Options → Color Correction → Custom → Advanced → Color Controls.
- Use Print preview → Print test before a batch. Recopy saved presets to any independent regular or foil profiles you want to update.

## Foil Edition 3.3 · Native Windows printing

Set up each paper once in Print Studio → Calibration → Driver. Select the printer, click Configure Epson driver…, choose the Epson settings and confirm with OK. Save and apply links this configuration to the paper. The separate Printing preferences button edits Windows defaults.

- For EPSON Vivid, use More Options → Color Correction → Custom → Advanced → Color Controls inside the driver. Choose your paper size and feed, single-sided, one copy, 100% scale and borderless off. Color mode reminder is only a label.
- Open Print / PDF → Print preview. Load the indicated stock. Direct print buttons immediately submit to the captured printer. Print test sends only the first page of that finish. Regular and foil batches have separate buttons so you can switch paper. A new batch includes its first page even if you printed a test.
- To use different paper presets, copy a configured preset to each finish in Foils → Print profiles. These are independent copies. Recopy after changing the capture, or select Follow editor.
- Compare public settings with Windows defaults before printing. Driver-private fields are preserved as a block. The app cannot read back the Vivid label. Check a test print. If Windows rejects a capture or the printer or driver changes, unlink and capture again.
- Captures are protected by Windows for this user on this PC. They are omitted from portable backups. Native printing rasterizes the generated PDF up to 600 dpi, preserves the page size and clips to printable margins. The standard dialog and Save PDF remain available and use their own settings.
- A queued job does not confirm a physical print. Stopping cannot recall sheets already printed. Check the Windows queue before retrying.

## Foil Edition 3.2 · Paper presets and color calibration

Open Print Studio → Calibration or Settings → ET-8550 printer profiles.

- Start with Astrobrights 110 lb Index, Canon double-sided matte, Koala 250 GSM or Crowned. Edit a preset or enter a unique name and choose Save as new. Save and apply activates the selected preset. Turn off adjustments before deleting an active custom preset.
- The Driver tab remembers a preferred Windows printer and opens its Printing preferences. Set the actual Epson mode and select or create Epson presets there. The media, feed, quality and color mode in the app are reminders. They do not change Windows defaults. Confirm the printer and settings in the final print dialog.
- The preview flags scale, two-sided printing, common paper mismatches and borderless form names when Windows reports them. Driver-specific settings may be hidden. Use Actual size (100%) and disable borderless expansion.
- Compare Original and Adjusted side by side. Adjust brightness, contrast, saturation, vibrance, shadows, black point, gamma, warmth and sharpening. Use Only this artwork for a correction shared by matching copies in this paper preset. The source artwork stays unchanged.
- Under Calibration, select a card and save the nine-sample PDF. A is the original, B–C change saturation, D–F change vibrance and G–I lift shadows. Print at 100%, check the 50 mm line and compare dry samples. Choose a letter to replace the current adjustments, then Save and apply.
- Regular and foil profiles remain independent copies. Choose Follow editor under Foils → Print profiles to use the active preset. Printer backups include the new presets and artwork adjustments.

## Foil Edition 3.1 · Print from your deck

Open Print Studio and select Print / PDF. Review preflight, then choose a destination.

- Test page 1 prepares just the first PDF page without recording an export or a physical print. In duplex layouts this is only one side.
- Print preview opens the generated PDF with cutting guides and finish grouping intact. Choose Print… and review your printer, page range, paper and scale. You can also print from the PDF toolbar or save the file for Acrobat.
- Save PDF keeps the existing export workflow. Use this for very large jobs or if your WebView2 runtime cannot show PDFs.

Selected cards, separate finishes and combined queues use the same preflight options. A full preview prepares a PDF and records it like an export where history is enabled. Only confirm physical copies after checking the printed sheets.

Use matching paper sizes and Actual size (100%). Disable borderless expansion and Fit. Measure a test card before printing a full deck.

## Foil Edition 3.0 · Desktop redesign

- Start on Home with recent decks, Archidekt changes and print statistics. Choose Customize to show or hide sections.
- Collapse the sidebar, switch between light and dark themes, and use the bell to review activity and progress. Windows remembers the window size and position.
- Press Ctrl+K to search saved decks, folders and card names. Settings lists navigation shortcuts and brings together printer profiles, backups and updates.
- Open Print Studio and press Alt+O to organize cards. Resize thumbnails, drag cards within the same finish, or right-click to inspect a card, change artwork or move it. Save the project to keep edits.
- Inspect high-resolution artwork and zoom the sheet preview up to 400%. Print Queue handles multi-deck jobs.
- Collection counts copies marked printed in saved projects, including archived decks. It excludes automatic sync backups. Exporting a PDF alone does not add copies.

## Advanced foil management in Foil Edition 2.9

Open Foils in the sidebar. No rules or brightness boost are enabled by default.

- Cards lets you toggle individual copies or select a filtered group. Follow import follows the source finish even when a rule matches. Use rules clears a manual choice. Save your project to keep overrides. Archidekt refresh and Sync All preserve overrides for matching copies.
- Rules sets device-wide preferences for new linked imports and syncs. Commander and basic land choices take priority over rarity. The optional preset foils commanders and mythics, makes rares and basic lands regular, and follows Archidekt for the rest. For older projects, load deck details first, then apply rules to the open deck.
- Print profiles stores separate regular and foil settings. Copy an ET-8550 preset, capture the editor layout, adjust color or save a calibration chart. Test foil under your laminate before picking a sample. Holographic brightness compensation starts at zero. Set Windows driver options manually.
- Separate PDFs exports the open project as regular or foil through preflight. Load the matching layout first if the paper sizes or print modes differ. Loading changes the editor layout. Combined PDFs use the current layout and apply the appropriate color settings per page.
- In Sheet preview, select a foil page to simulate holographic laminate and adjust the tilt. Simulation is illustrative and excluded from the PDF. Costs itemizes regular stock, foil stock, laminate and ink. Set laminate to zero for pre-foiled paper.

## Advanced artwork management in Foil Edition 2.8

Open Artwork → Art studio with a project loaded. Select the linked deck, filter the cards, then choose Find alternatives. Compare candidates at full resolution, approve individual copies or the whole set, and use Apply approved. Save the project afterward.

- Bulk searches use exact card names on MPCFill or the first page of Scryfall printings. Highest DPI first uses reported MPCFill resolution. The Below 300 PPI filter also checks the actual replacement before applying it and skips images that do not improve resolution.
- Store artist, creator, frame, style or set, minimum MPCFill DPI and official-only preferences per linked deck. Official only limits front selections to Scryfall and preserves existing swaps. The global official-only setting takes priority. Prefer this land remembers a linked basic land for new copies. Review recent searches or clear them in My gallery.
- Lock individual copies or a filtered group to protect their artwork during swaps and sync. Archidekt still controls quantities and finishes. Removing a card from the source deck can still remove that copy.
- Check consistency compares available frame and creator information and deck preferences. Metadata and filenames can be incomplete. Compare visually before approving. The viewer supports fit, 100% and 200% with scrolling.

## Print preflight in Foil Edition 2.7

Generate PDF, Print Center exports and combined print jobs now open a review before saving. Review the warnings and choose Continue to PDF. Missing or unreadable artwork and clipped cards block export until corrected.

- Inspect the selected artwork for decode failures and resolution problems. Retry failed images, reset alignment or switch to fronts only where appropriate. In the editor, review higher-resolution MPCFill suggestions for low-resolution fronts and apply a replacement. Searches use the card name and respect hidden art and official-only mode.
- Check duplicates, linked quantities, foil choices and missing double-faced reverses. New Archidekt imports store reference details. Choose Compare with Archidekt for older projects or a live comparison without syncing. Restore a finish or reverse in the editor. Partial jobs use the full project for linked quantity checks.
- Zoom in on regular and foil pages with an adjustable printer margin. This layout preview omits cut guides and PDF backgrounds. Check your final PDF before printing.
- Costs shows sheet counts, unused positions, paper, ink and laminate estimates, with totals per card and deck. Shared sheets are split by occupied positions. Duplex uses two ink charges per sheet. Edit USD rates and safe margin on this device. Starting estimates use $0.55 per sheet, $9.99 per 36 laminate sheets, $0.10 ink per printed side and a 3 mm margin. Set laminate to zero when using pre-foiled stock.

## Complete Backup & Recovery

Open **Recovery → ZIP backup → Export library ZIP**. Alongside projects, print records, presets and layout, the ZIP carries remembered artwork, favorite creators, hidden images, filters, ET-8550 profiles, queue selections, deck versions and recovery drafts. Save active edits first. Run **Offline artwork → All saved projects → Prepare offline** to include available images. Account credentials stay on this device.

**Choose ZIP to restore** previews the categories and project name conflicts. Projects and presets default to numbered copies when names collide. Optional settings, artwork, printer profiles and queue selections replace the selected categories. Imported history follows renamed copies and uses the same local retention limits. Queue restoration checks each card’s image and finish. Unmatched selections are skipped and print confirmations reset.

Before importing or restoring a version the app writes a local safety ZIP. If the write fails the restore stops. **Preview safety ZIP** lets you bring back selected categories. **Download safety ZIP** saves the snapshot separately. The next restore replaces that local snapshot. Keep an external copy. Earlier ZIPs still work, including Scryfall images saved under URL-based filenames.

## Recovery and offline access

**Recovery** keeps local drafts separate from saved projects. Card edits autosave after 650 ms of inactivity. Use Save to update the library and make a project available for sync and queue changes. Clearing a deck keeps its preceding draft. Draft recording pauses after image failures. Check the recovery indicator before closing.

Use Ctrl+Z and Ctrl+Y or the Recovery buttons for up to 50 card edits within the editor session. The history covers slot contents, artwork swaps, order, backs and finishes. Settings, image processing and library operations are outside editor undo.

Use **Save checkpoint** before an experiment. Versions include project saves, earlier deck states, sync changes and deleted decks. Keep up to 20 versions and five drafts per project name. **Restore copy** creates a new library entry without overwriting an open deck. History starts with this release. Versions share the image cache.

**Offline artwork** checks the editor, a project or the library. Use **Prepare offline** while connected, then verify the count. Archidekt updates, new artwork searches and missing downloads still require internet. Clearing local app storage can remove the cache and recovery data.

Use **ZIP backup** to export saved projects, print records, folders, presets, layout and available artwork. Save edits and prepare all projects offline first. Restore from a trusted ZIP to import numbered copies of existing names. Sign-in data is excluded.

## Deck accessories

Open a deck and choose **Accessories**. The app checks Scryfall relationships using linked Archidekt printings, including cards with MPCFill swaps. It can also recognize standard Scryfall image URLs. Check the list for missing or optional tokens, emblems and helpers. Select **Find** to search Scryfall or **Search MPCFill** for custom tokens. Official-only mode hides MPCFill.

Suggested quantities start at one per producer copy up to ten, or one per emblem or helper. Adjust counts, set zero to skip, choose artwork and mark foils. **Add to print queue** creates a new separate project in the Accessories folder each time and appends it to your queue. Open **Decks → Print queue** to export the combined PDF. The original deck stays unchanged.

**Box labels** starts with your commander’s current artwork when available. Choose any card, adjust the crop, edit the title and subtitle, and measure your box before selecting a front, spine or custom size. Save a separate PDF with trim marks and print at actual size. Labels use the current page size and active ET-8550 adjustments.

## ET-8550 print profiles

Open **ET-8550** and choose Crowned Blue Core, Crowned Holographic, Canon Double-Sided Matte, Koala 250 GSM or Test Print. Crowned profiles start on A4. The others start on US Letter. These are neutral starting points, not measured ICC profiles.

Use **Layout → Copy current editor layout** to keep custom margins, print mode, card dimensions, guide settings, spacing, offsets and export quality. **Driver** stores reminders for the Epson print dialog. Match those settings manually when printing the PDF.

**Calibration** makes a nine-sample PDF from a card or the built-in chart. Choose brightness and saturation or contrast and sharpening. Print at actual size, measure the 50 mm line, allow the ink to dry, then select the preferred letter with the same starting settings. Use **Adjustments** to fine-tune warmth and the other controls.

**Save and apply** stores the profile on this device and loads its layout. The dot next to ET-8550 indicates an active profile. Adjustments affect exported card images, including queue jobs and backs. Source art and the editor grid stay unchanged. **Turn off adjustments** keeps the current page layout.

## Artwork and print quality

Right-click a linked card and choose **Change print**. **This copy** keeps the swap in the project. **This deck** or **All decks** changes matching copies in the editor and remembers the choice for future Archidekt imports and new copies during sync. Use **Remember current art** to save a default without changing other copies. Save your project to keep edits. Existing saved projects are never rewritten in the background.

**Artwork → My gallery** lists local defaults, favorite MPCFill creators and hidden art. Deck choices take precedence. Hide and restore individual results, compare two images side by side within a source, or prioritize a frame. MPCFill uses reported DPI and frame names among loaded results. Official only uses Scryfall and skips MPCFill defaults. Selecting MPCFill turns that filter off. Preferences stay on this device.

**Artwork → Print quality** checks the open project in the selected print mode. Review estimated PPI, aspect ratio, possible cropping, wide borders, repeated images, missing faces, download failures and excessive bleed. Use **Change print** beside a loaded face to replace it. Estimates assume ⅛ inch margins for MPCFill. Rescan after downloads and verify with a test print.

## Multi-deck print queue

Open **Decks → Library → Print queue** to add pending cards or individual reprints across saved projects. **Print all pending** replaces the selection with all pending copies from eligible decks. Archived projects, backups and a project with unsaved edits are excluded.

Review sheet savings and the sheet map, then choose **Export combined PDF**. The queue packs regular copies together and starts foil copies on fresh sheets using your current editor settings. **Save sorting guide** creates a separate Letter PDF listing each card's deck, page, row, column, face and finish.

After checking all physical copies, use **Mark queue printed** and confirm. A combined export adds a PDF entry to each participating deck without marking it printed. For partial jobs, use each project's Print center. Queue selections are stored locally.

## Print center

Open **Print center** on a saved deck. The **Changes** tab preselects new and replaced copies. **Print Only Changes** exports that selection to a PDF using your current settings. Regular and foil cards stay on separate sheets. Use **All cards** to reprint individual copies and **Remove** to track extras to take out of the deck.

After checking the physical cards, choose **Mark selected printed** and confirm. Use **Select whole deck** to establish a starting point for an existing printed deck. A v1.9 print date alone cannot identify the artwork you printed.

**History** logs PDF exports for saved layouts and confirmed physical changes locally. You can select matching copies from an earlier job or undo your last physical update. The library shows pending counts and a pending prints filter.

## Deck library

Open **Decks → Library** or launch with saved projects. Use **Open editor** to start a new layout or turn off **Open library on startup** to go straight to the editor.

Search by project, card or folder. Filter by sync status, foil or print date. Star favorites, browse backups and use the three-dot menu to rename, duplicate, move to a folder, archive, restore or delete a local project. Archived projects stay out of automatic checks and Sync All.

Linked projects show commander art and color identity when available. Existing decks can pick these up during a successful check. New Archidekt imports use the source folder. Sync dates start with new imports and saved refreshes. Confirm physical copies in Print center to record the print date. Library organization and print dates are local to this installation.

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

The app checks this repository on startup and hourly while running. Use **Foil 6.2 · Updates** to check manually, inspect versions and notes, or roll back to a verified backup. Rollback runs a protected copy. Choose No at the next launch to resume normal updates. Legacy 1.2 may still download an update and report a blocked installation during rollback. It only stages a higher build with a verified signature and matching SHA-256. Save and choose Restart and update, or close and reopen. The previous file is retained with a .previous suffix. Existing 1.1 installations can use the public win/channel.json in %LOCALAPPDATA%\\PrintMyProxyFoil. New builds include the channel.

The workflow checks stable releases daily at 12:23 UTC, on main pushes and on manual runs. For v2.4.8 we retain post-release commit 30c9876e3ea982c9a22f7f86f0883b0ab21eff5b, which contains the artwork picker changes used by this edition. New stable versions are resolved to commit IDs. The patch is checked and applied in a clean checkout. A failed patch, test, build or signature check prevents publication. Review failed Actions runs and update foil.patch if upstream has moved the relevant code. Tests reduce regression risk but cannot guarantee compatibility. Changes exclusive to the upstream Tauri shell require porting to this WebView2 host.

Only the publish job can write releases. It runs independently of the upstream build. Store the base64 PKCS#8 signing key in the FOIL_KEY Actions secret. Never commit the private key. The public channel file and the corresponding key must match. Keep workflow write access limited to trusted maintainers. Re-enable scheduled runs if GitHub pauses them for inactivity.

## Reproduce

Use the repository revision and upstream revision listed in a release. Clone upstream into original, check out that upstream SHA and run bash tools/build.sh from this repository on Linux with Node 24, Go 1.25+, Git, npm and GITHUB_RUN_ID set to the decimal build number. For local tests, copy RELEASE.md to win/notes.txt and put the upstream package version in win/upstream.txt. The result is in out. Releases also provide modified application source. The Go host and automation are in this repository. License notices are included under notices.
