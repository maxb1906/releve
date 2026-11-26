// Filtre texte et cases à cocher, sans dépendance.
(function () {
  var q = document.getElementById('q');
  var boxes = document.querySelectorAll('input[data-type]');
  function apply() {
    var term = (q && q.value || '').toLowerCase();
    var allowed = {};
    boxes.forEach(function (b) { allowed[b.getAttribute('data-type')] = b.checked; });
    document.querySelectorAll('tr[data-s]').forEach(function (tr) {
      var okText = !term || tr.getAttribute('data-s').indexOf(term) >= 0;
      var t = tr.getAttribute('data-t');
      var okType = !t || boxes.length === 0 || allowed[t] !== false;
      tr.style.display = okText && okType ? '' : 'none';
    });
  }
  if (q) q.addEventListener('input', apply);
  boxes.forEach(function (b) { b.addEventListener('change', apply); });
})();
