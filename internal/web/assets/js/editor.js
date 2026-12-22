// Görsel düzenleyici: Gizle (düz kapatma), Pikselleştir, Kutu, Ok, Metin; geri al.

import { $, promptDialog, toast } from './core.js';
import { arrowHead, blockSize, clampRect, pixelateData, rectFrom } from './pixel.js';

/* ---------- görsel düzenleyici (pikselleştirme, kutu) ---------- */

const editor = { img: null, ops: [], tool: 'redact', drag: null, resolve: null };

export function openImageEditor(blob) {
  return new Promise((resolve) => {
    const url = URL.createObjectURL(blob);
    const img = new Image();
    img.onload = () => {
      URL.revokeObjectURL(url);
      Object.assign(editor, { img, ops: [], drag: null, resolve });
      const c = $('#editor-canvas');
      c.width = img.naturalWidth;
      c.height = img.naturalHeight;
      drawEditor();
      setTool('redact');
      $('#dlg-editor').showModal();
    };
    img.onerror = () => { URL.revokeObjectURL(url); toast('Görsel açılamadı', true); resolve(null); };
    img.src = url;
  });
}

export function setTool(t) {
  editor.tool = t;
  document.querySelectorAll('#editor-tools button').forEach((b) => b.classList.toggle('on', b.dataset.tool === t));
}

// pixelateRegion: tuvaldeki bölgeyi pixel.js'in saf hesabıyla pikselleştirir.
export function pixelateRegion(ctx, r, W, H) {
  const box = clampRect(r, W, H);
  if (!box) return;
  const data = ctx.getImageData(box.x, box.y, box.w, box.h);
  pixelateData(data.data, data.width, data.height, blockSize(W, H));
  ctx.putImageData(data, box.x, box.y);
}

const RED = '#ff3b30';

// drawOp: tek işlemi tuvale uygular (gizle, pikselleştir, kutu, ok, metin).
function drawOp(ctx, op, W, H, lw) {
  if (op.tool === 'pixel') return pixelateRegion(ctx, op, W, H);
  if (op.tool === 'redact') { ctx.fillStyle = '#1d1d1b'; ctx.fillRect(op.x, op.y, op.w, op.h); return; }
  ctx.strokeStyle = RED;
  ctx.fillStyle = RED;
  ctx.lineWidth = lw;
  if (op.tool === 'box') return ctx.strokeRect(op.x, op.y, op.w, op.h);
  if (op.tool === 'arrow') return drawArrow(ctx, op, lw);
  if (op.tool === 'text') drawText(ctx, op, W, H);
}

function drawArrow(ctx, op, lw) {
  const [a, b] = arrowHead(op.x1, op.y1, op.x2, op.y2, lw * 5);
  ctx.lineCap = 'round';
  ctx.beginPath();
  ctx.moveTo(op.x1, op.y1);
  ctx.lineTo(op.x2, op.y2);
  ctx.stroke();
  ctx.beginPath();
  ctx.moveTo(op.x2, op.y2);
  ctx.lineTo(a.x, a.y);
  ctx.lineTo(b.x, b.y);
  ctx.closePath();
  ctx.fill();
}

// drawText: okunurluk için kırmızı zemin üzerine beyaz yazı; (x, y) sol üst köşe.
function drawText(ctx, op, W, H) {
  const size = Math.max(16, Math.round(Math.max(W, H) / 45));
  ctx.font = `600 ${size}px -apple-system, "Helvetica Neue", sans-serif`;
  ctx.textBaseline = 'top';
  const pad = Math.round(size / 3);
  const w = ctx.measureText(op.text).width + pad * 2;
  ctx.fillRect(op.x, op.y, w, size + pad * 2);
  ctx.fillStyle = '#ffffff';
  ctx.fillText(op.text, op.x + pad, op.y + pad);
}

export function drawEditor(preview) {
  const c = $('#editor-canvas');
  const ctx = c.getContext('2d', { willReadFrequently: true });
  const W = c.width, H = c.height;
  ctx.clearRect(0, 0, W, H);
  ctx.drawImage(editor.img, 0, 0);
  const lw = Math.max(4, Math.round(Math.max(W, H) / 200));
  for (const op of editor.ops) drawOp(ctx, op, W, H, lw);
  if (!preview) return;
  ctx.save();
  if (preview.tool === 'arrow') {
    drawArrow(Object.assign(ctx, { strokeStyle: RED, fillStyle: RED, lineWidth: lw }), preview, lw);
  } else {
    ctx.setLineDash([lw * 2, lw * 2]);
    ctx.lineWidth = Math.max(2, lw - 1);
    ctx.strokeStyle = preview.tool === 'box' ? RED : '#2f6fdb';
    ctx.strokeRect(preview.x, preview.y, preview.w, preview.h);
  }
  ctx.restore();
}

export function canvasPoint(e) {
  const c = $('#editor-canvas');
  const r = c.getBoundingClientRect();
  return { x: (e.clientX - r.left) * (c.width / r.width), y: (e.clientY - r.top) * (c.height / r.height) };
}

export function finishEditor(result) {
  const r = editor.resolve;
  editor.resolve = null;
  $('#dlg-editor').close();
  if (r) r(result);
}

export function wireEditor() {
  const c = $('#editor-canvas');
  c.addEventListener('pointerdown', (e) => {
    if (editor.tool === 'text') { addText(canvasPoint(e)); return; }
    c.setPointerCapture(e.pointerId);
    editor.drag = canvasPoint(e);
  });
  c.addEventListener('pointermove', (e) => {
    if (editor.drag) drawEditor(opFrom(editor.tool, editor.drag, canvasPoint(e)));
  });
  c.addEventListener('pointerup', (e) => {
    if (!editor.drag) return;
    const op = opFrom(editor.tool, editor.drag, canvasPoint(e));
    editor.drag = null;
    if (bigEnough(op)) editor.ops.push(op);
    drawEditor();
  });
  $('#editor-tools').addEventListener('click', (e) => { if (e.target.dataset.tool) setTool(e.target.dataset.tool); });
  $('#editor-undo').addEventListener('click', () => { editor.ops.pop(); drawEditor(); });
  $('#editor-cancel').addEventListener('click', () => finishEditor(null));
  $('#dlg-editor').addEventListener('cancel', (e) => { e.preventDefault(); finishEditor(null); });
  $('#editor-save').addEventListener('click', () => {
    if (!editor.ops.length) { finishEditor(null); return; }
    drawEditor();
    const used = new Set(editor.ops.map((o) => o.tool));
    const marked = used.has('box') || used.has('arrow') || used.has('text');
    const reason = [used.has('redact') && 'gizleme', used.has('pixel') && 'pikselleştirme', marked && 'işaretleme']
      .filter(Boolean).join(', ');
    c.toBlob((blob) => finishEditor(blob ? { blob, reason } : null), 'image/png');
  });
}

// opFrom: sürüklemeden işlem: ok iki nokta, diğerleri dikdörtgen.
function opFrom(tool, a, b) {
  if (tool === 'arrow') return { tool, x1: a.x, y1: a.y, x2: b.x, y2: b.y };
  return { tool, ...rectFrom(a, b) };
}

function bigEnough(op) {
  if (op.tool === 'arrow') return Math.hypot(op.x2 - op.x1, op.y2 - op.y1) >= 8;
  return op.w >= 4 && op.h >= 4;
}

async function addText(p) {
  const text = await promptDialog({ title: 'Görsele not', placeholder: 'ör. burası taşıyor', ok: 'Ekle' });
  if (!text) return;
  editor.ops.push({ tool: 'text', x: p.x, y: p.y, text });
  drawEditor();
}
