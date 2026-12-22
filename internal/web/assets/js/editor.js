// Görsel düzenleyici: Gizle (düz kapatma), Pikselleştir, Kutu; geri al.

import { $, toast } from './core.js';
import { blockSize, clampRect, pixelateData, rectFrom } from './pixel.js';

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

export function drawEditor(preview) {
  const c = $('#editor-canvas');
  const ctx = c.getContext('2d', { willReadFrequently: true });
  const W = c.width, H = c.height;
  ctx.clearRect(0, 0, W, H);
  ctx.drawImage(editor.img, 0, 0);
  const lw = Math.max(3, Math.round(Math.max(W, H) / 300));
  for (const op of editor.ops) {
    if (op.tool === 'pixel') pixelateRegion(ctx, op, W, H);
    else if (op.tool === 'redact') { ctx.fillStyle = '#1d1d1b'; ctx.fillRect(op.x, op.y, op.w, op.h); }
    else { ctx.strokeStyle = '#ff3b30'; ctx.lineWidth = lw; ctx.strokeRect(op.x, op.y, op.w, op.h); }
  }
  if (preview) {
    ctx.save();
    ctx.setLineDash([lw * 2, lw * 2]);
    ctx.lineWidth = Math.max(2, lw - 1);
    ctx.strokeStyle = preview.tool === 'box' ? '#ff3b30' : '#2f6fdb';
    ctx.strokeRect(preview.x, preview.y, preview.w, preview.h);
    ctx.restore();
  }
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
    c.setPointerCapture(e.pointerId);
    editor.drag = canvasPoint(e);
  });
  c.addEventListener('pointermove', (e) => {
    if (!editor.drag) return;
    drawEditor({ tool: editor.tool, ...rectFrom(editor.drag, canvasPoint(e)) });
  });
  c.addEventListener('pointerup', (e) => {
    if (!editor.drag) return;
    const r = rectFrom(editor.drag, canvasPoint(e));
    editor.drag = null;
    if (r.w >= 4 && r.h >= 4) editor.ops.push({ tool: editor.tool, ...r });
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
    const reason = [used.has('redact') && 'gizleme', used.has('pixel') && 'pikselleştirme', used.has('box') && 'işaretleme']
      .filter(Boolean).join(', ');
    c.toBlob((blob) => finishEditor(blob ? { blob, reason } : null), 'image/png');
  });
}
