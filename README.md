# Pearl & Shellcraft Export Legality Organizer

Part of **[Open MSME](https://sreenivas-sadhu-prabhakara.github.io/openmsme/)**: free, open-source tools for micro and small businesses in India and the Philippines.

## What it does

For each product, you name the shell and pearl materials in it. The tool checks each species against the Philippine Fisheries Code (RA 8550 as amended by RA 10654) and BFAR's shell orders, and then:

- **identifies the species** from the name you use ("kapis", "capiz shell", "windowpane oyster"), ignoring case, spaces and punctuation. A name it does not know is answered "not in this tool's data: ask BFAR", never "allowed". A name that covers several species with different rules ("mother-of-pearl", "pearl oyster", "top shell") has to be narrowed down; if it is none of them (a freshwater or Akoya pearl, say), it is "ask BFAR" like an unknown name. Close misspellings are offered as suggestions, never applied on their own.
- **stops** coral (raw or worked), triton and helmet shells, wild giant clams, Tridacna crocea, CITES Appendix I species, wild CITES-listed molluscs, and shell below its minimum size. A typed name containing "coral", "triton", "helmet", "tridacna" or "hippopus" stops too.
- **asks for the size** of the smallest whole shell where a minimum exists, in millimetres, and how it was measured (outside, inside or diameter). It never mixes those, and never rounds 79.95 mm up to 80.
- **asks for a CITES check** for every species. The tool holds no CITES status of its own. You record what the appendices valid from 5 March 2026 or later say, and a check against an older list counts as not done.
- **builds the document set** for the shipment: the boxes on BFAR's Export Commodity Clearance application form, the regular-ECC papers of FAO No. 233-1, and what each material adds (CITES permit, farmed-pearl permit, culture-registration papers, one proof of legal source per species, a catch certificate for an EU destination). A paper counts only when you record its number or where it is filed. Only papers that apply in some cases can be marked "not needed", and only with a reason.
- **prints a buyer legality declaration**. It is stamped DRAFT while anything is open.
- **seals** a finished shipment into an append-only, hash-chained record (SHA-256, version-tagged `pscl-entry-v1`) that keeps the snapshot of every material, size, CITES check and paper reference it relied on. Editing a product or a CITES check afterwards does not change the sealed record. The tool names the sealed shipments that used the old values. A correction is a new entry that names the one it replaces and gives a reason; the declaration printed from a replaced entry is stamped SUPERSEDED. The **Check the chain** action recomputes every hash and names the entry where the chain breaks.

## Who it's for

Capiz (windowpane oyster) shellcraft, mother-of-pearl and pearl-jewellery makers and exporters in the Philippines, especially those who prepare their own export papers and get asked by buyers for proof of legal sourcing.

## The named rules it implements

Every rule lives in one file, `internal/legality/rules.go`. The interface shows the source of every answer.

| Rule | What the tool does with it | Source (read on) |
|---|---|---|
| RA 8550 as amended by RA 10654, Sec. 96: ban on coral exploitation and exportation | Coral of any kind, raw or processed, is a hard stop | [lawphil.net, RA 10654](https://lawphil.net/statutes/repacts/ra2015/ra_10654_2015.html) (2026-12-22, second-checked; section number confirmed 2026-12-29) |
| RA 10654, Sec. 102: rare, threatened or endangered species (CITES Appendix I, II, III) | Appendix I stops; wild Appendix II/III stops; cultured Appendix II/III needs a CITES export permit | same (2026-12-29) |
| RA 10654, Sec. 105: export in violation of the Code | Shown with every verdict | same (2026-12-29) |
| RA 10654, Sec. 110: shellfish below the minimum size | Below-minimum shell stops | same (2026-12-29) |
| FAO No. 157 (1986): kapis, *Placuna placenta* | Minimum 80 mm diameter; gathering permit asked for as proof of source | [BFAR Summary of Export Regulations](https://www.bfar.da.gov.ph/wp-content/uploads/2021/06/Summary-of-Export-Regulations.pdf) (uploaded June 2021; 2026-12-22, second-checked) |
| FAO No. 11 (1935): marine mollusca | Gold-lip 190 mm outside / 140 mm inside; black-lip 110 / 90 mm (second-checked). Rough top shell 75 mm diameter, Hirose 50 mm, green snail 90 mm (read 2026-12-29, not second-checked). Smooth top shell "80 cm" as printed: treated as a misprint, answer is "ask BFAR" | same |
| FAO No. 158: genus Triton (Charonia) and Cassis | Hard stop | same (second-checked) |
| FAO No. 168 (1990) | Wild *T. gigas*, *T. derasa*, *H. porcellanus* and other giant clams stop; cultured stock needs BFAR's written answer; CITES-listed molluscs only if cultured | same (second-checked) |
| FAO No. 168-2 (1996) | Suspended the order that allowed *Tridacna crocea*: hard stop | same (second-checked) |
| FAO No. 93 (1970): export of pearls | Farmed pearls need a special permit; a natural pearl is "ask BFAR" | same (2026-12-29) |
| FAO No. 145 (1984): Auxiliary Invoice before transporting shell | In the document set | same (2026-12-29) |
| FAO No. 233-1 (2011): ECC classes and requirements | Regular-ECC papers for captured vs cultured wildlife; EU catch certificate | same (2026-12-29) |
| BFAR form FN-FCS-016 issue 02, effective 23 Oct 2024: ECC application form | Section F "Requirements submitted" is the base document set | [BFAR](https://www.bfar.da.gov.ph/wp-content/uploads/2024/10/FN-FCS-016-ECC-Application-Form-issue02.pdf) (2026-12-29) |
| BFAR ECCAS, the online export-clearance system launched 4 Dec 2026 | The ECC line points to it; no public portal address was found | [GMA News](https://www.gmanetwork.com/news/money/economy/1012133/bfar-launches-digital-export-clearance-system/story/) (2026-12-22, second-checked) |
| CITES appendices after CoP20, in force 5 March 2026 | No CITES status is built in; checks against lists older than 2026-03-05 are refused as out of date | [ITTC](https://ittcnet.org/insights/cites-cop20-amendments-permit-requirements-2026/) (2026-12-22; cites.org itself could not be read by the builder) |
| FAO No. 208 (2001): rare, threatened and endangered species | **Not held.** Every verdict says so | BFAR summary |

## Install and run

You need Go 1.25 or newer. The tool uses the standard library only.

```sh
go build
./pearl-shellcraft-export-legality -addr 127.0.0.1:8080 -data ./pearl-shellcraft-export-legality-data.json
```

Open http://127.0.0.1:8080. Run the tests with `go test ./...`.

**Your data.** Everything is in the one data file named by `-data`, written atomically with permissions `0600`. Only your user account on that computer (and an administrator of it) can read it. It holds your suppliers, buyers, shipments and document references. Nothing is sent anywhere: the tool makes no outbound network connection. The tool refuses to open a file that is empty, cut off or not its own, rather than starting a new register over it. Keep a backup copy elsewhere. The hash chain shows that a past entry was changed, but it cannot undo the change.

## Scope and accuracy: what it does NOT do

- It is **not a permit and does not file anything**. The buyer declaration is in **this tool's own working layout**, not a form prescribed by BFAR, CITES or anyone else. Check what your buyer and BFAR require.
- It **holds no CITES status**. Every species needs your own check against the current appendices. It does not hold BFAR's FAO No. 208 list.
- Most shell orders come from **BFAR's summary uploaded in June 2021**. Later amendments may be missing. A species not in its list is "ask BFAR", never "allowed".
- Whether a worked, non-food shell product needs a health certificate, pre-shipment inspection or EU catch certificate is left to BFAR. Those papers can be marked "not needed" only with a recorded reason.
- It does not compute BFAR fees, does not assemble the **Special ECC** (samples, trade fairs, personal use), and does not check the importing country's own rules.
- "Tamper-evident" means only this: the hash chain detects a changed, removed or reordered sealed entry. Someone with write access to the file could still replace the whole file with a different but self-consistent chain. Keep your own backup or printed copies to compare against.
- One data file on one machine. It does not sync between devices.
- It does not make anyone compliant. It shows which rule each answer came from, so you can check it with BFAR.

Related Open MSME tools: [First-Export Documentation Kit](https://sreenivas-sadhu-prabhakara.github.io/first-export-documentation-kit/), [Wholesale Linesheet Generator](https://sreenivas-sadhu-prabhakara.github.io/wholesale-linesheet-generator/), [Living-Wage Craft Pricing Calculator](https://sreenivas-sadhu-prabhakara.github.io/living-wage-craft-pricing-calculator/).

MIT licence.
