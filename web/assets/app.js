/* Pearl & Shellcraft Export Legality Organizer — the local interface.
 *
 * Every rule lives in the Go package behind /api. This file asks and draws; it
 * judges nothing itself, so there is no second copy of a size minimum or a
 * hard stop to drift out of step with the tested one. Numbers go to the
 * server exactly as typed, and the server parses them.
 *
 * Everything is built with createElement and textContent, never innerHTML:
 * a supplier's name or a note goes into the page as text, not markup. */
(function () {
  "use strict";

  /* ---------- helpers ---------- */

  function el(tag, className, text) {
    var node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined && text !== null) node.textContent = String(text);
    return node;
  }
  function clear(node) { while (node.firstChild) node.removeChild(node.firstChild); }
  function byId(id) { return document.getElementById(id); }
  function add(parent) { for (var i = 1; i < arguments.length; i++) if (arguments[i]) parent.appendChild(arguments[i]); return parent; }
  var uid = 0;
  function nextId(prefix) { uid += 1; return prefix + "-" + uid; }

  function flash(message, level) {
    var box = byId("flash");
    box.textContent = message || "";
    if (level) box.setAttribute("data-level", level); else box.removeAttribute("data-level");
    box.hidden = !message;
    if (message && level === "bad") box.scrollIntoView({ block: "nearest" });
  }
  function fail(err) { flash(err && err.message ? err.message : String(err), "bad"); }

  function api(method, path, body) {
    var options = { method: method, headers: {} };
    if (body !== undefined) { options.headers["Content-Type"] = "application/json"; options.body = JSON.stringify(body); }
    return fetch(path, options).then(function (response) {
      return response.json().then(function (payload) {
        if (!response.ok) throw new Error((payload && payload.error) || ("the tool returned " + response.status));
        return payload;
      }, function () { throw new Error("the tool returned " + response.status + " with an unreadable answer"); });
    });
  }

  // "Today" is read at the moment it is used, never cached from page load.
  function today() {
    var d = new Date();
    return d.getFullYear() + "-" + String(d.getMonth() + 1).padStart(2, "0") + "-" + String(d.getDate()).padStart(2, "0");
  }

  function option(select, value, label, selected) {
    var o = el("option", null, label);
    o.value = value; // always explicit: a missing value submits the label text
    if (selected) o.selected = true;
    select.appendChild(o);
    return o;
  }

  function field(labelText, control, hint) {
    var wrap = el("div", "field");
    if (!control.id) control.id = nextId("f");
    var label = el("label", null, labelText);
    label.setAttribute("for", control.id);
    if (hint) { label.appendChild(document.createTextNode(" ")); label.appendChild(el("span", "hint", hint)); }
    return add(wrap, label, control);
  }
  function input(type, value, placeholder) {
    var i = el("input");
    i.type = type;
    i.value = value || "";
    if (placeholder) i.placeholder = placeholder;
    i.autocomplete = "off";
    return i;
  }
  function selectOf(pairs, value) {
    var s = el("select");
    pairs.forEach(function (p) { option(s, p[0], p[1], p[0] === value); });
    return s;
  }

  var LEVEL_LABEL = {
    stop: "STOP: cannot be exported",
    open: "OPEN: find out or record something first",
    conditions: "No stop found in this tool's rules. The conditions below apply.",
    ok: "check passed", note: "note"
  };
  var CHIP = { stop: "red", open: "amber", conditions: "green", ok: "green", note: "grey" };

  function chip(level, text) { return el("span", "chip " + (CHIP[level] || "grey"), text || level); }

  function sourceLine(keys) {
    if (!keys || !keys.length || !state) return null;
    var p = el("span", "src");
    keys.forEach(function (k, i) {
      var s = state.sources[k];
      if (!s) return;
      if (i) p.appendChild(document.createTextNode(" · "));
      p.appendChild(document.createTextNode(s.ref));
    });
    return p;
  }

  function mmText(tenths) { return (Math.floor(tenths / 10)) + "." + (tenths % 10) + " mm"; }
  function centsText(c) { return "US$ " + Math.floor(c / 100).toLocaleString("en-US") + "." + String(c % 100).padStart(2, "0"); }
  function gramsText(g) { return Math.floor(g / 1000) + "." + String(g % 1000).padStart(3, "0") + " kg"; }

  /* ---------- state ---------- */

  var state = null;
  var currentShipment = "";
  var declarationSource = null; // null (the chosen draft) or {kind:"sealed", seq}

  function speciesByKey(key) {
    if (!state) return null;
    for (var i = 0; i < state.species.length; i++) if (state.species[i].key === key) return state.species[i];
    return null;
  }

  function load() {
    return api("GET", "/api/state").then(function (s) {
      state = s;
      byId("data-file").textContent = s.dataFile;
      byId("data-file-full").textContent = s.dataFile;
      byId("cites-floor").textContent = s.citesListFloor;
      byId("rules-asof").textContent = s.rulesAsOf;
      var banner = byId("chain-banner");
      banner.hidden = s.verify.ok;
      banner.textContent = s.verify.ok ? "" : "The sealed record in your data file is damaged: " + s.verify.problem + " Restore the file from your backup copy. Nothing more can be sealed until the chain checks out.";
      drawProducts();
      drawCites();
      drawShipmentPick();
      drawLog();
      drawRules();
      byId("set-name").value = s.settings.exporterName;
      byId("set-company").value = s.settings.company;
      byId("set-address").value = s.settings.address;
    });
  }

  /* ---------- tabs ---------- */

  var tabs = Array.prototype.slice.call(document.querySelectorAll("[data-tab]"));
  function show(name) {
    tabs.forEach(function (b) {
      var on = b.getAttribute("data-tab") === name;
      b.setAttribute("aria-pressed", on ? "true" : "false");
      byId("panel-" + b.getAttribute("data-tab")).hidden = !on;
    });
    flash("");
    if (name === "declaration") drawDeclaration();
  }
  tabs.forEach(function (b) { b.addEventListener("click", function () { show(b.getAttribute("data-tab")); }); });

  /* ---------- the material editor (used by the quick check and by products) ---------- */

  // materialEditor builds one material's fields and its live verdict.
  // initial: a stored material, or null. onRemove: optional.
  function materialEditor(initial, onRemove) {
    var m = initial || {};
    var box = el("div", "material");
    var head = add(el("div", "mhead"), el("span", "mtitle", "Shell or pearl material"));
    if (onRemove) {
      var rm = el("button", "linkbtn", "Remove this material");
      rm.type = "button";
      rm.addEventListener("click", function () { onRemove(box); });
      head.appendChild(rm);
    }
    box.appendChild(head);

    var species = el("select");
    option(species, "", "Not in the list: I will type the name", !m.speciesKey);
    state.species.forEach(function (sp) { option(species, sp.key, sp.common + " (" + sp.scientific + ")", sp.key === m.speciesKey); });
    var name = input("text", m.name, "for example: kapis, gold-lip MOP, abalone");
    var part = selectOf([["shell", "Shell, mother-of-pearl, capiz panel or inlay"], ["pearl", "Loose or set pearl"]], m.part || "shell");
    var source = selectOf([["", "Choose one"], ["wild", "Gathered from the wild"], ["cultured", "Cultured or farmed"], ["unknown", "Not known"]], m.source || "");
    var evidence = selectOf([["", "Choose one"], ["measured", "I measured it"], ["supplier-declared", "The supplier declared it in writing"]], m.sizeEvidence || "");
    var bfarRef = input("text", m.bfarRef, "letter, email or reference number");
    var bfarDate = input("date", m.bfarDate);
    var sizesHost = el("div", "sizes");
    var verdict = el("div", "mverdict");
    verdict.setAttribute("aria-live", "polite");

    var sizeInputs = {};
    var shownKey = null;
    var resolvedKey = m.speciesKey || null;
    var firstResolve = !!initial;

    function drawSizes(key, keep) {
      if (key === shownKey) return;
      var old = keep ? null : sizeInputs;
      shownKey = key;
      sizeInputs = {};
      clear(sizesHost);
      var sp = speciesByKey(key);
      if (!sp || !sp.sizes || !sp.sizes.length) return;
      if (old && Object.keys(old).some(function (b) { return old[b].value; })) {
        // The species changed: a size typed for the old one does not carry over.
        sizesHost.appendChild(el("p", "hint", "The species changed, so the size you typed was cleared. Its minimum is measured differently."));
      }
      var row = el("div", "row2");
      sp.sizes.forEach(function (s) {
        var initialValue = keep && m.sizesTenthsMM && m.sizesTenthsMM[s.basis] ? (m.sizesTenthsMM[s.basis] / 10).toFixed(1) : "";
        var i = input("text", initialValue, "mm, e.g. 85 or 85.5");
        i.inputMode = "decimal";
        i.addEventListener("change", function () { check(false); });
        sizeInputs[s.basis] = i;
        row.appendChild(field("Smallest whole shell, " + s.basis + " (mm)", i, "minimum " + mmText(s.minTenthsMM)));
      });
      sizesHost.appendChild(row);
      sizesHost.appendChild(field("How is the size known?", evidence));
      sizesHost.appendChild(el("p", "hint", "Measure the whole shell before it was cut, not the finished piece. If the product uses many shells, give the smallest one."));
    }

    function value() {
      var sizes = {};
      Object.keys(sizeInputs).forEach(function (b) { if (sizeInputs[b].value.trim()) sizes[b] = sizeInputs[b].value; });
      return {
        speciesKey: species.value, name: name.value, part: part.value, source: source.value,
        sizes: sizes, sizeEvidence: Object.keys(sizeInputs).length ? evidence.value : "",
        bfarRef: bfarRef.value, bfarDate: bfarRef.value.trim() ? bfarDate.value : ""
      };
    }

    // nameChanged: a retyped name may now mean another species, so it is
    // resolved without the old size first; the size is re-sent only if the
    // species stayed the same.
    function check(nameChanged) {
      var v = value();
      if (!v.speciesKey && !v.name.trim()) { clear(verdict); return; }
      var probing = nameChanged === true && !v.speciesKey && Object.keys(v.sizes).length > 0;
      if (probing) { v.sizes = {}; v.sizeEvidence = ""; }
      api("POST", "/api/check", v).then(function (a) {
        var key = a.match && a.match.key ? a.match.key : null;
        if (key !== resolvedKey) {
          resolvedKey = key;
          var restoring = firstResolve; // a saved material's own size, shown again on opening it
          firstResolve = false;
          drawSizes(key, restoring);
          if (restoring && Object.keys(sizeInputs).length) return check(false);
        } else if (probing) return check(false);
        firstResolve = false;
        drawAssessment(verdict, a);
      }, function (err) {
        clear(verdict);
        verdict.appendChild(add(el("div", "verdict unknown"), el("div", "k", "Cannot judge yet"), el("div", "sub", err.message)));
      });
    }

    species.addEventListener("change", function () { resolvedKey = species.value || null; drawSizes(resolvedKey, false); check(false); });
    name.addEventListener("change", function () { check(true); });
    [part, source, evidence, bfarRef, bfarDate].forEach(function (c) { c.addEventListener("change", function () { check(false); }); });

    var bfar = el("details", "more");
    add(bfar, el("summary", null, "BFAR's written answer, for an \"ask BFAR\" result"),
      el("p", "hint", "Only BFAR can clear a species this tool does not know, a cultured giant clam, or a natural pearl. Record their written answer here. It does not lift a hard stop."),
      add(el("div", "row2"), field("BFAR reference", bfarRef), field("Date of BFAR's answer", bfarDate)));
    if (m.bfarRef) bfar.open = true;

    add(box,
      add(el("div", "row2"), field("Species", species), field("Name as you know it", name, "optional when chosen from the list")),
      add(el("div", "row2"), field("What part is used", part), field("Where it came from", source)),
      sizesHost, bfar, verdict);

    drawSizes(resolvedKey, true);
    if (initial) check(false);
    return { node: box, value: value };
  }

  function drawAssessment(host, a) {
    clear(host);
    var v = add(el("div", "verdict " + (a.level === "stop" ? "no" : a.level === "open" ? "unknown" : "yes")),
      el("div", "k", a.label),
      el("div", "v", LEVEL_LABEL[a.level] || a.level));
    if (a.level === "conditions") v.appendChild(el("div", "sub", "This is not a clearance. BFAR decides; this tool only checks the rules it holds."));
    var list = el("ul", "reasons");
    a.findings.forEach(function (f) {
      var li = el("li", "f-" + f.level);
      add(li, chip(f.level, f.level === "ok" ? "passed" : f.level), document.createTextNode(" " + f.text), sourceLine(f.sources));
      list.appendChild(li);
    });
    v.appendChild(list);
    host.appendChild(v);
  }

  var quick = null;
  function drawQuickCheck() {
    var host = byId("check-editor");
    clear(host);
    quick = materialEditor(null, null);
    host.appendChild(quick.node);
  }

  /* ---------- products ---------- */

  var editingProduct = null; // id, or null for a new product
  var productEditors = [];

  function worst(levels) {
    if (levels.indexOf("stop") >= 0) return "stop";
    if (levels.indexOf("open") >= 0) return "open";
    return "conditions";
  }

  function drawProducts() {
    var host = byId("product-list");
    clear(host);
    byId("product-empty").hidden = state.products.length > 0;
    state.products.forEach(function (p) {
      var checks = state.productChecks[p.id] || [];
      var card = el("div", "pcard");
      var head = add(el("div", "phead"), el("h3", null, p.name), chip(worst(checks.map(function (a) { return a.level; })),
        { stop: "stop", open: "open", conditions: "no stop found" }[worst(checks.map(function (a) { return a.level; }))]));
      card.appendChild(head);
      var ul = el("ul", "plain");
      checks.forEach(function (a) {
        add(ul, add(el("li"), chip(a.level, a.level === "conditions" ? "no stop found" : a.level), document.createTextNode(" " + a.label + " · " + a.material.source + " · " + a.material.part)));
      });
      card.appendChild(ul);
      var row = el("div", "btnrow tight");
      var edit = el("button", "btn ghost small", "Edit");
      edit.type = "button";
      edit.addEventListener("click", function () { openProduct(p); });
      var del = el("button", "btn ghost small danger", "Delete");
      del.type = "button";
      del.addEventListener("click", function () {
        if (!window.confirm("Delete " + p.name + "? Sealed shipments keep their own copy.")) return;
        api("DELETE", "/api/product?id=" + encodeURIComponent(p.id)).then(function () { flash("Deleted " + p.name + ".", "ok"); return load(); }).catch(fail);
      });
      add(row, edit, del);
      card.appendChild(row);
      host.appendChild(card);
    });
  }

  function addMaterialEditor(m) {
    var host = byId("product-materials");
    var ed = materialEditor(m, function (node) {
      if (productEditors.length === 1) { flash("A product needs at least one material.", "bad"); return; }
      productEditors = productEditors.filter(function (e) { return e.node !== node; });
      host.removeChild(node);
    });
    productEditors.push(ed);
    host.appendChild(ed.node);
  }

  function openProduct(p) {
    editingProduct = p ? p.id : null;
    productEditors = [];
    clear(byId("product-materials"));
    byId("product-name").value = p ? p.name : "";
    byId("product-form-title").textContent = p ? "Edit " + p.name : "Add a product";
    byId("product-new").hidden = !p;
    (p ? p.materials : [null]).forEach(addMaterialEditor);
    if (p) byId("product-form-title").scrollIntoView({ block: "start" });
  }

  byId("product-add-material").addEventListener("click", function () { addMaterialEditor(null); });
  byId("product-new").addEventListener("click", function () { openProduct(null); });
  byId("product-save").addEventListener("click", function () {
    var body = { id: editingProduct || "", name: byId("product-name").value, materials: productEditors.map(function (e) { return e.value(); }) };
    api("PUT", "/api/product", body).then(function (res) {
      var msg = "Saved " + res.product.name + ".";
      if (res.sealedWithOldValues.length) {
        msg += " Already sealed with the old materials: " + res.sealedWithOldValues.join(", ") + ". Their sealed record is unchanged. If it was wrong, seal a correction from the Shipments tab.";
      }
      flash(msg, res.sealedWithOldValues.length ? "warn" : "ok");
      openProduct(null);
      return load();
    }).catch(fail);
  });

  /* ---------- CITES ---------- */

  function citesRow(key, label) {
    var rec = null;
    state.cites.forEach(function (c) { if (c.key === key) rec = c; });
    var row = el("div", "crow");
    var status;
    if (!rec) status = chip("open", "not checked");
    else if (rec.listValidFrom < state.citesListFloor) status = chip("open", "old list: check again");
    else status = chip(rec.appendix === "I" ? "stop" : "ok", rec.appendix === "not-listed" ? "not listed" : "Appendix " + rec.appendix);
    add(row, add(el("div", "chead"), el("strong", null, label), status));
    var app = selectOf([["", "Choose"], ["not-listed", "Not listed"], ["I", "Appendix I"], ["II", "Appendix II"], ["III", "Appendix III"]], rec ? rec.appendix : "");
    var from = input("date", rec ? rec.listValidFrom : "");
    var on = input("date", rec ? rec.checkedOn : "");
    var note = input("text", rec ? rec.note : "", "optional: the entry as printed, or where you read it");
    var todayBtn = el("button", "linkbtn", "Checked today");
    todayBtn.type = "button";
    todayBtn.addEventListener("click", function () { on.value = today(); });
    var save = el("button", "btn ghost small", "Save check");
    save.type = "button";
    save.addEventListener("click", function () {
      api("PUT", "/api/cites", { key: key, label: label, appendix: app.value, listValidFrom: from.value, checkedOn: on.value, note: note.value })
        .then(function () { flash("CITES check saved for " + label + ".", "ok"); return load(); }).catch(fail);
    });
    add(row, add(el("div", "row3"), field("What the list says", app), field("List valid from", from, "printed on the list"), field("You checked on", on)),
      field("Note", note), add(el("div", "btnrow tight"), save, todayBtn));
    return row;
  }

  function drawCites() {
    var used = {}, order = [];
    Object.keys(state.productChecks).forEach(function (id) {
      state.productChecks[id].forEach(function (a) {
        if (a.level === "stop" && !a.cites) return; // a stopped material needs no CITES check
        if (!used[a.citesKey]) { used[a.citesKey] = a.species ? a.species.common + " (" + a.species.scientific + ")" : a.label; order.push(a.citesKey); }
      });
    });
    var host = byId("cites-used");
    clear(host);
    order.forEach(function (k) { host.appendChild(citesRow(k, used[k])); });
    byId("cites-used-empty").hidden = order.length > 0;
    var other = byId("cites-other");
    clear(other);
    state.species.forEach(function (sp) {
      if (!used[sp.key] && sp.kind !== "stop") other.appendChild(citesRow(sp.key, sp.common + " (" + sp.scientific + ")"));
    });
  }

  /* ---------- shipments ---------- */

  var lineRows = [];

  function drawShipmentPick() {
    var pick = byId("shipment-pick");
    clear(pick);
    option(pick, "", "New shipment", currentShipment === "");
    var found = false;
    state.shipments.forEach(function (s) {
      var tag = s.sealedSeq ? (s.changedSinceSeal ? " · sealed #" + s.sealedSeq + ", changed since" : " · sealed #" + s.sealedSeq) : s.ready ? " · ready to seal" : " · " + s.stops + " stop(s), " + s.open + " open";
      option(pick, s.shipment.id, s.shipment.ref + tag, s.shipment.id === currentShipment);
      found = found || s.shipment.id === currentShipment;
    });
    if (!found) currentShipment = "";
    pick.value = currentShipment;
    openShipment();
  }

  function shipmentById(id) {
    for (var i = 0; i < state.shipments.length; i++) if (state.shipments[i].shipment.id === id) return state.shipments[i];
    return null;
  }

  function lineRow(line) {
    var row = el("div", "lrow");
    var prod = el("select");
    option(prod, "", "Choose a product", !line);
    state.products.forEach(function (p) { option(prod, p.id, p.name, line && line.productId === p.id); });
    var pieces = input("text", line ? String(line.pieces) : "", "e.g. 1,200");
    pieces.inputMode = "numeric";
    var kg = input("text", line && line.netGrams ? (line.netGrams / 1000).toFixed(3) : "", "e.g. 36.5");
    kg.inputMode = "decimal";
    var fob = input("text", line && line.fobCents ? (line.fobCents / 100).toFixed(2) : "", "e.g. 4,800.00");
    fob.inputMode = "decimal";
    var rm = el("button", "linkbtn", "Remove line");
    rm.type = "button";
    var rec = { node: row, value: function () { return { productId: prod.value, pieces: pieces.value, netKg: kg.value, fobUSD: fob.value }; } };
    rm.addEventListener("click", function () { lineRows = lineRows.filter(function (r) { return r !== rec; }); row.parentNode.removeChild(row); });
    add(row, field("Product", prod), add(el("div", "row3"), field("Pieces", pieces), field("Net weight (kg)", kg, "optional"), field("FOB value (US$)", fob, "optional")), rm);
    return rec;
  }

  function openShipment() {
    var sum = shipmentById(currentShipment);
    var s = sum ? sum.shipment : {};
    byId("sh-ref").value = s.ref || "";
    byId("sh-buyer").value = s.buyer || "";
    byId("sh-dest").value = s.destination || "";
    byId("sh-date").value = s.loadingDate || "";
    byId("sh-pol").value = s.portOfLoading || "";
    byId("sh-pod").value = s.portOfDischarge || "";
    byId("sh-delete").hidden = !sum;
    var host = byId("sh-lines");
    clear(host);
    lineRows = [];
    (s.lines && s.lines.length ? s.lines : [null]).forEach(function (l) { var r = lineRow(l); lineRows.push(r); host.appendChild(r.node); });
    drawVerdict();
  }

  byId("shipment-pick").addEventListener("change", function () { currentShipment = byId("shipment-pick").value; declarationSource = null; flash(""); openShipment(); });
  byId("sh-add-line").addEventListener("click", function () { var r = lineRow(null); lineRows.push(r); byId("sh-lines").appendChild(r.node); });
  byId("sh-save").addEventListener("click", function () {
    var body = { id: currentShipment, ref: byId("sh-ref").value, buyer: byId("sh-buyer").value, destination: byId("sh-dest").value,
      loadingDate: byId("sh-date").value, portOfLoading: byId("sh-pol").value, portOfDischarge: byId("sh-pod").value,
      lines: lineRows.map(function (r) { return r.value(); }).filter(function (l) { return l.productId || l.pieces.trim(); }) };
    api("PUT", "/api/shipment", body).then(function (saved) {
      currentShipment = saved.id;
      flash("Saved shipment " + saved.ref + ".", "ok");
      return load();
    }).catch(fail);
  });
  byId("sh-delete").addEventListener("click", function () {
    var sum = shipmentById(currentShipment);
    if (!sum || !window.confirm("Delete the draft " + sum.shipment.ref + "? Anything already sealed stays in the sealed record.")) return;
    api("DELETE", "/api/shipment?id=" + encodeURIComponent(currentShipment)).then(function () { currentShipment = ""; flash("Draft deleted.", "ok"); return load(); }).catch(fail);
  });

  var lastEval = null;

  function drawVerdict() {
    var host = byId("shipment-verdict");
    clear(host);
    lastEval = null;
    if (!currentShipment) return;
    api("GET", "/api/evaluate?id=" + encodeURIComponent(currentShipment)).then(function (ev) {
      lastEval = ev;
      clear(host);
      var cls = ev.stops.length ? "no" : ev.ready ? "yes" : "unknown";
      var v = add(el("div", "verdict " + cls), el("div", "k", "Shipment " + ev.shipment.ref),
        el("div", "v", ev.stops.length ? ev.stops.length + " material stop(s): this shipment cannot go as it is" : ev.ready ? "Every check this tool holds is met. Ready to seal." : ev.blockers.length + " open item(s) before it can be sealed"));
      if (ev.ready) v.appendChild(el("div", "sub", "Ready to seal means the paper you recorded is complete. It is not BFAR's clearance."));
      var ul = el("ul", "reasons");
      ev.stops.forEach(function (t) { add(ul, add(el("li"), chip("stop", "stop"), document.createTextNode(" " + t))); });
      ev.blockers.forEach(function (t) { add(ul, add(el("li"), chip("open", "open"), document.createTextNode(" " + t))); });
      v.appendChild(ul);
      host.appendChild(v);

      host.appendChild(el("h3", "sub", "Materials, product by product"));
      ev.lines.forEach(function (lv) {
        var pc = el("div", "pcard");
        pc.appendChild(add(el("div", "phead"), el("h4", null, lv.productName), el("span", "muted", lv.line.pieces.toLocaleString("en-US") + " pcs")));
        lv.assessments.forEach(function (a) { var h = el("div"); drawAssessment(h, a); pc.appendChild(h); });
        host.appendChild(pc);
      });
      host.appendChild(add(el("p", "muted"), document.createTextNode("Totals: " + ev.totals.pieces.toLocaleString("en-US") + " pcs · " + gramsText(ev.totals.netGrams) + " · FOB " + centsText(ev.totals.fobCents))));

      host.appendChild(el("h3", "sub", "Document set"));
      host.appendChild(el("p", "hint", "Taken from BFAR's ECC application form (FN-FCS-016, 2024) and FAO No. 233-1, plus what each material needs. A paper counts only when you record its number or where it is filed. Only a paper marked \"if it applies\" can be marked not needed, and only with a reason."));
      ev.documents.forEach(function (d) { host.appendChild(docCard(ev, d)); });

      host.appendChild(sealBox(ev));
    }).catch(fail);
  }

  function docCard(ev, d) {
    var card = el("div", "dcard" + (d.done ? " done" : ""));
    var e = d.evidence || {};
    add(card, add(el("div", "phead"), el("h4", null, d.item.title),
      chip(d.done ? "ok" : "open", d.done ? (e.status === "not-needed" ? "not needed" : "held") : (d.item.conditional ? "if it applies" : "missing"))),
      el("p", "hint", d.item.why), sourceLine(d.item.sources));
    var choices = [["", "Not recorded"], ["provided", "I hold it"]];
    if (d.item.conditional) choices.push(["not-needed", "Not needed for this shipment"]);
    var status = selectOf(choices, e.status || "");
    var ref = input("text", e.reference, "number, or where it is filed");
    var date = input("date", e.date);
    var supplier = input("text", e.supplier, "who sold it to you");
    var origin = input("text", e.origin, "e.g. Roxas City, Capiz");
    var reason = input("text", e.reason, "who said so, and when");
    var held = add(el("div"), add(el("div", "row2"), field("Reference", ref), field("Document date", date)),
      d.item.needsSource ? add(el("div", "row2"), field("Supplier", supplier), field("Where gathered or farmed", origin)) : null);
    var na = field("Why it is not needed", reason);
    function sync() { held.hidden = status.value !== "provided"; na.hidden = status.value !== "not-needed"; }
    status.addEventListener("change", sync);
    sync();
    var save = el("button", "btn ghost small", "Save");
    save.type = "button";
    save.addEventListener("click", function () {
      api("PUT", "/api/evidence", { shipmentId: ev.shipment.id, key: d.item.key, status: status.value, reference: ref.value, date: date.value,
        supplier: supplier.value, origin: origin.value, reason: reason.value })
        .then(function () { flash("Saved: " + d.item.title + ".", "ok"); return load(); }).catch(fail);
    });
    add(card, field("Status", status), held, na, add(el("div", "btnrow tight"), save));
    return card;
  }

  function sealBox(ev) {
    var box = el("div", "seal");
    box.appendChild(el("h3", "sub", "Seal this shipment"));
    if (ev.sealedSeq) {
      box.appendChild(el("p", ev.changedSinceSeal ? "warnline" : "hint", ev.changedSinceSeal
        ? "Sealed as entry " + ev.sealedSeq + ", but the draft has changed since. The sealed record still shows what was sealed. Seal a correction if the change matters."
        : "Sealed as entry " + ev.sealedSeq + ". The draft matches what was sealed."));
    } else {
      box.appendChild(el("p", "hint", "Sealing writes this evaluation, the declaration wording and every reference into the sealed record. After that it cannot be edited, only corrected by a new entry."));
    }
    var reason = input("text", "", ev.sealedSeq ? "what this correction changes (required)" : "optional note");
    var btn = el("button", "btn primary", ev.sealedSeq ? "Seal a correction" : "Seal shipment");
    btn.type = "button";
    btn.disabled = !ev.ready;
    btn.addEventListener("click", function () {
      api("POST", "/api/seal", { shipmentId: ev.shipment.id, reason: reason.value }).then(function (r) {
        flash("Sealed as entry " + r.seq + (r.supersedes ? ", replacing entry " + r.supersedes : "") + ".", "ok");
        return load();
      }).catch(fail);
    });
    add(box, field(ev.sealedSeq ? "Correction reason" : "Note", reason), add(el("div", "btnrow tight"), btn));
    if (!ev.ready) box.appendChild(el("p", "hint", "The seal button stays off until every stop and open item above is cleared."));
    return box;
  }

  /* ---------- declaration ---------- */

  function drawDeclaration() {
    var host = byId("declaration");
    clear(host);
    if (declarationSource && declarationSource.kind === "sealed") {
      // Fetched each time it is drawn, so a correction sealed since is shown on the old copy.
      api("GET", "/api/entry?seq=" + declarationSource.seq).then(function (e) {
        clear(host);
        var line = "Sealed entry " + e.seq + ", recorded " + e.recordedAt + " · SHA-256 " + e.hash;
        if (e.supersedes) line += " · Correction of entry " + e.supersedes + ": " + e.reason;
        renderDeclaration(host, e.body, line, e.supersededBy);
      }).catch(fail);
      return;
    }
    if (!currentShipment) { host.appendChild(el("p", "empty", "No shipment chosen. Choose or save one on the Shipments tab first.")); return; }
    api("GET", "/api/evaluate?id=" + encodeURIComponent(currentShipment)).then(function (ev) { clear(host); renderDeclaration(host, ev, null); }).catch(fail);
  }

  function kv(dl, k, v) { add(dl, add(el("div"), el("dt", null, k), el("dd", null, v || "(not given)"))); }

  function renderDeclaration(host, ev, sealedLine, supersededBy) {
    var doc = el("article", "decl");
    if (supersededBy) {
      doc.appendChild(el("p", "draft", "SUPERSEDED: entry " + supersededBy + " corrected this record. Do not send this copy; print entry " + supersededBy + " instead."));
    }
    if (!ev.ready) {
      doc.appendChild(el("p", "draft", "DRAFT: NOT A DECLARATION. " + ev.stops.length + " stop(s) and " + ev.blockers.length + " open item(s) remain. Clear them on the Shipments tab."));
    }
    add(doc, el("h3", "dtitle", ev.declarationTitle), el("p", "layout", ev.layoutNote));
    if (sealedLine) doc.appendChild(el("p", "sealedline", sealedLine));
    else if (ev.ready) doc.appendChild(el("p", "sealedline", ev.sealedSeq && !ev.changedSinceSeal
      ? "The current draft. It matches sealed entry " + ev.sealedSeq + ": open that entry from the Sealed record tab to print the sealed copy."
      : "The current draft. It has not been sealed in this form: seal it on the Shipments tab before you send it."));
    var dl = el("dl", "dgrid");
    kv(dl, "Exporter", [ev.exporter.exporterName, ev.exporter.company].filter(Boolean).join(", "));
    kv(dl, "Address", ev.exporter.address);
    kv(dl, "Buyer", ev.shipment.buyer);
    kv(dl, "Destination", ev.shipment.destination);
    kv(dl, "Shipment reference", ev.shipment.ref);
    kv(dl, "Approximate loading", ev.shipment.loadingDate);
    kv(dl, "Port of loading", ev.shipment.portOfLoading);
    kv(dl, "Port of discharge", ev.shipment.portOfDischarge);
    doc.appendChild(dl);

    doc.appendChild(el("h4", null, "Materials"));
    var wrap = el("div", "tablewrap");
    wrap.tabIndex = 0;
    wrap.setAttribute("role", "region");
    wrap.setAttribute("aria-label", "Materials declared");
    var t = el("table", "breakdown stack");
    var thead = el("thead"), hr = el("tr");
    ["Product", "Species", "Source", "Smallest shell", "CITES", "Rule checked"].forEach(function (h) { hr.appendChild(el("th", null, h)); });
    add(t, add(thead, hr));
    var tb = el("tbody");
    ev.lines.forEach(function (lv) {
      lv.assessments.forEach(function (a) {
        var tr = el("tr");
        var sizes = a.material.sizesTenthsMM ? Object.keys(a.material.sizesTenthsMM).map(function (b) { return mmText(a.material.sizesTenthsMM[b]) + " " + b; }).join(", ") : "";
        if (sizes && a.material.sizeEvidence) sizes += " (" + a.material.sizeEvidence + ")";
        var cites = a.cites ? (a.cites.appendix === "not-listed" ? "Not listed" : "Appendix " + a.cites.appendix) + ", list valid from " + a.cites.listValidFrom + ", checked " + a.cites.checkedOn : "not checked";
        var rules = [];
        (a.species ? a.species.sources : []).forEach(function (k) { if (state.sources[k]) rules.push(state.sources[k].ref); });
        [[lv.productName + " · " + lv.line.pieces + " pcs", "Product"], [a.label, "Species"], [a.material.source + ", " + a.material.part, "Source"],
          [sizes || "no size rule", "Smallest shell"], [cites, "CITES"], [rules.join("; ") || "not in this tool's data", "Rule checked"]].forEach(function (c) {
          var td = el("td", null, c[0]);
          td.setAttribute("data-label", c[1]);
          tr.appendChild(td);
        });
        tb.appendChild(tr);
      });
    });
    t.appendChild(tb);
    wrap.appendChild(t);
    doc.appendChild(wrap);

    doc.appendChild(el("h4", null, "Documents held"));
    var ul = el("ul", "plain docs");
    ev.documents.forEach(function (d) {
      var e = d.evidence;
      var text = d.item.title + ": " + (!e ? "NOT HELD" : e.status === "not-needed" ? "not needed (" + e.reason + ")" :
        e.reference + ", dated " + e.date + (e.supplier ? "; supplier " + e.supplier + ", from " + e.origin : ""));
      ul.appendChild(el("li", d.done ? null : "missingdoc", text));
    });
    doc.appendChild(ul);
    add(doc, el("p", "statement", ev.statement),
      el("p", "muted", "Rules as checked on " + ev.rulesAsOf + ". CITES checks accepted only against lists valid from " + ev.citesListFloor + " or later. Prepared " + ev.today + "."),
      add(el("div", "sign"), el("div", "line", "Signature over printed name"), el("div", "line", "Date")));
    host.appendChild(doc);
  }

  byId("print").addEventListener("click", function () { window.print(); });

  /* ---------- sealed record ---------- */

  function drawVerify(v) {
    var host = byId("verify-result");
    clear(host);
    host.appendChild(add(el("div", "verdict " + (v.ok ? "yes" : "no")), el("div", "k", "Hash chain"),
      el("div", "v", v.ok ? (v.entries ? "All " + v.entries + " entries check out" : "No entries yet") : "Broken at entry " + v.badSeq),
      el("div", "sub", v.ok ? "Each entry's hash was recomputed from its content and the entry before it." : v.problem)));
  }

  function drawLog() {
    drawVerify(state.verify);
    var host = byId("log");
    clear(host);
    byId("log-empty").hidden = state.log.length > 0;
    if (!state.log.length) return;
    var wrap = el("div", "tablewrap");
    wrap.tabIndex = 0;
    wrap.setAttribute("role", "region");
    wrap.setAttribute("aria-label", "Sealed entries");
    var t = el("table", "breakdown stack");
    var hr = el("tr");
    ["Entry", "Sealed at", "Shipment", "Status", "Note or reason", "Hash", ""].forEach(function (h) { hr.appendChild(el("th", null, h)); });
    add(t, add(el("thead"), hr));
    var tb = el("tbody");
    state.log.forEach(function (r) {
      var tr = el("tr", r.supersededBy ? "old" : null);
      var status = r.supersededBy ? "superseded by entry " + r.supersededBy : r.supersedes ? "current, replaces entry " + r.supersedes : "current";
      [["#" + r.seq, "Entry"], [r.recordedAt.replace("T", " ").replace("Z", " UTC"), "Sealed at"], [r.ref, "Shipment"], [status, "Status"], [r.reason || "", "Note or reason"], [r.hash.slice(0, 16) + "…", "Hash"]].forEach(function (c) {
        var td = el("td", c[1] === "Hash" ? "mono" : null, c[0]);
        td.setAttribute("data-label", c[1]);
        tr.appendChild(td);
      });
      var td = el("td");
      td.setAttribute("data-label", "");
      var b = el("button", "btn ghost small", "View declaration");
      b.type = "button";
      b.addEventListener("click", function () { declarationSource = { kind: "sealed", seq: r.seq }; show("declaration"); });
      td.appendChild(b);
      tr.appendChild(td);
      tb.appendChild(tr);
    });
    t.appendChild(tb);
    wrap.appendChild(t);
    host.appendChild(wrap);
  }

  byId("verify").addEventListener("click", function () {
    api("GET", "/api/verify").then(function (v) { drawVerify(v); flash(v.ok ? "Chain checked: no break found." : "Chain broken: " + v.problem, v.ok ? "ok" : "bad"); }).catch(fail);
  });

  /* ---------- rules & settings ---------- */

  function drawRules() {
    var tb = byId("species-table").querySelector("tbody");
    clear(tb);
    state.species.forEach(function (sp) {
      var tr = el("tr");
      var kind = { stop: "Hard stop", "stop-if-wild": "Stop if wild", size: "Minimum size", "ask-bfar": "Ask BFAR" }[sp.kind];
      var first = el("td");
      add(first, el("strong", null, sp.common), el("span", "sub2", sp.scientific), chip(sp.kind === "size" ? "ok" : sp.kind === "ask-bfar" ? "open" : "stop", kind));
      first.setAttribute("data-label", "Species");
      var sizes = (sp.sizes || []).map(function (s) { return mmText(s.minTenthsMM) + " " + s.basis + " (printed: " + s.printed + ")"; }).join("; ");
      var cells = [[sp.rule + (sp.note ? " " + sp.note : ""), "What the rule says"], [sizes || "none", "Minimum size"],
        [sp.sources.map(function (k) { return state.sources[k] ? state.sources[k].ref : k; }).join("; "), "Source"]];
      tr.appendChild(first);
      cells.forEach(function (c) { var td = el("td", null, c[0]); td.setAttribute("data-label", c[1]); tr.appendChild(td); });
      tb.appendChild(tr);
    });
    var host = byId("sources");
    clear(host);
    var ul = el("ul", "plain sources");
    Object.keys(state.sources).sort().forEach(function (k) {
      var s = state.sources[k];
      var a = el("a", null, s.ref);
      a.href = s.url;
      a.rel = "noreferrer noopener";
      a.target = "_blank";
      add(ul, add(el("li"), a, document.createTextNode(" — " + s.title + " (" + s.date + "). " + s.checked)));
    });
    host.appendChild(ul);
  }

  byId("set-save").addEventListener("click", function () {
    api("PUT", "/api/settings", { exporterName: byId("set-name").value, company: byId("set-company").value, address: byId("set-address").value })
      .then(function () { flash("Details saved.", "ok"); return load(); }).catch(fail);
  });

  load().then(function () { drawQuickCheck(); openProduct(null); }).catch(fail);
})();
