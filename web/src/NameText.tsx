interface Props {
  children: string;
  /** The code of the language of the name, if it is known. A screen reader needs it to read the name well. */
  language?: string;
}

/**
 * Shows a name from the data. Use it for every such name, because the name can be in another language than the page.
 * The browser takes the direction from the letters of the name, and the text around the name does not change it.
 */
export function NameText({ children, language }: Props) {
  return <bdi lang={language}>{children}</bdi>;
}
