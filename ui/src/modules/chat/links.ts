// What a link or image in agent output may do. The window is a WebView:
// a relative link resolves against the app's own origin (a dead page), and a
// remote image would be fetched as soon as it renders, telling a server that
// the chat was read.

/** Links that open in the browser; anything else (a path, a relative
 *  link) is shown as plain text. */
export function opensInBrowser(href: string): boolean {
  return /^(https?:|mailto:)/i.test(href.trim());
}

/** Only images embedded in the text itself are shown. */
export function imageAllowed(src: string): boolean {
  return /^data:image\/(png|jpe?g|gif|webp);/i.test(src.trim());
}
