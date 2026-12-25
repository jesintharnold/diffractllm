// Runs before the first paint, so the page never flashes in the wrong mode. A separate file and not
// an inline script, because the content security policy allows no inline code.
;(function () {
  var KEY = 'diffractllm.theme'
  var light = window.matchMedia('(prefers-color-scheme: light)')
  var choice = 'dark'
  try {
    choice = JSON.parse(localStorage.getItem(KEY)) || choice
  } catch {
    // storage is blocked or holds something else: keep the default
  }

  function apply() {
    var theme = choice === 'system' ? (light.matches ? 'light' : 'dark') : choice
    document.documentElement.dataset.theme = theme
  }

  apply()
  light.addEventListener('change', apply)
  window.addEventListener('diffractllm:theme', function (event) {
    choice = event.detail
    apply()
  })
})()
