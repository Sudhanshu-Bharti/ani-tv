/** Names the browser tab. Every page draws one: most only learn their title in the browser, after Next's metadata is set. */
export function TabTitle({ name }: { name?: string }) {
  return <title>{name ? `${name} | ani-tv` : "ani-tv"}</title>;
}
