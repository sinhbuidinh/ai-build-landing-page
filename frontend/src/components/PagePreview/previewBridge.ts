/**
 * This script is injected into the preview iframe.
 * It adds hover highlighting and click-to-select for element-level editing.
 */
export const BRIDGE_SCRIPT = `
(function() {
  if (window.__bridgeActive) return;
  window.__bridgeActive = true;

  var highlighted = null;
  var selected = null;
  var originalOutline = '';
  var originalBg = '';

  var style = document.createElement('style');
  style.textContent = \`
    .__bridge-hover { outline: 2px dashed #6366f1 !important; outline-offset: 2px !important; cursor: pointer !important; }
    .__bridge-selected { outline: 2px solid #6366f1 !important; outline-offset: 2px !important; background-color: rgba(99,102,241,0.05) !important; }
  \`;
  document.head.appendChild(style);

  function getSelector(el) {
    if (!el || el === document.body) return 'body';
    if (el.id) return '#' + el.id;
    var parts = [];
    var current = el;
    while (current && current !== document.documentElement) {
      var tag = current.tagName.toLowerCase();
      if (current.id) {
        parts.unshift('#' + current.id);
        break;
      }
      var parent = current.parentElement;
      if (!parent) break;
      var siblings = Array.from(parent.children).filter(c => c.tagName === current.tagName);
      var idx = siblings.indexOf(current);
      if (siblings.length > 1) {
        parts.unshift(tag + ':nth-of-type(' + (idx + 1) + ')');
      } else {
        parts.unshift(tag);
      }
      current = parent;
    }
    return parts.join(' > ');
  }

  document.addEventListener('mouseover', function(e) {
    var el = e.target;
    if (!el || el === document.body || el === document.documentElement) return;
    if (highlighted && highlighted !== el) {
      highlighted.classList.remove('__bridge-hover');
    }
    if (el !== selected) {
      el.classList.add('__bridge-hover');
      highlighted = el;
    }
  }, true);

  document.addEventListener('mouseout', function(e) {
    var el = e.target;
    if (el) el.classList.remove('__bridge-hover');
  }, true);

  // Use bubble phase (false) so in-page controls (slider buttons, links, etc.) receive the click first.
  // The bridge still runs after and records the selected element for the editor.
  document.addEventListener('click', function(e) {
    var el = e.target;
    if (!el || el === document.body || el === document.documentElement) return;

    if (selected) selected.classList.remove('__bridge-selected');
    el.classList.add('__bridge-selected');
    selected = el;

    var selector = getSelector(el);
    var outerHTML = el.outerHTML.slice(0, 500);
    window.parent.postMessage({ type: 'ELEMENT_SELECTED', selector: selector, outerHTML: outerHTML }, '*');
  }, false);

  window.addEventListener('message', function(e) {
    if (e.data && e.data.type === 'DESELECT') {
      if (selected) selected.classList.remove('__bridge-selected');
      selected = null;
    }
  });
})();
`;
