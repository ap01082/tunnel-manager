/**
 * 复制文本到剪贴板，兼容非 HTTPS 环境（如局域网 IP 访问）
 */
export function copyText(text: string, onSuccess?: () => void) {
  if (navigator.clipboard && window.isSecureContext) {
    navigator.clipboard.writeText(text).then(() => {
      onSuccess?.()
    }).catch(() => fallbackCopy(text, onSuccess))
  } else {
    fallbackCopy(text, onSuccess)
  }
}

function fallbackCopy(text: string, onSuccess?: () => void) {
  const ta = document.createElement('textarea')
  ta.value = text
  ta.style.position = 'fixed'
  ta.style.left = '-9999px'
  document.body.appendChild(ta)
  ta.select()
  try {
    document.execCommand('copy')
    onSuccess?.()
  } catch {
    // silent fail
  }
  document.body.removeChild(ta)
}
