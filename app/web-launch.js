// Only this one-time loopback page is used to identify the new browser tab.
// The URL comes from the Go navigation handler, never from location.search.
(() => {
  const link = document.getElementById('destination')
  if (!link || link.protocol !== 'https:' || location.hostname !== '127.0.0.1') return
  let done = false
  function proceed() {
    if (done) return
    done = true
    location.replace(link.href)
  }
  const timer = setTimeout(proceed, 2450)
  window.addEventListener('pagehide', () => { done = true; clearTimeout(timer) }, {once: true})
  fetch(location.pathname + '/ready', {cache: 'no-store'}).then(proceed, proceed)
})()
