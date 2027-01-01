// A name in a tree can be in any language, so this list has nothing to do with the languages of the interface.

// Every code of ISO 639-1. The browser knows the names of the languages.
const codes = (
  "aa ab ae af ak am an ar as av ay az ba be bg bi bm bn bo br bs ca ce ch co cr cs cu cv cy da de dv dz ee el en eo " +
  "es et eu fa ff fi fj fo fr fy ga gd gl gn gu gv ha he hi ho hr ht hu hy hz ia id ie ig ii ik io is it iu ja jv ka " +
  "kg ki kj kk kl km kn ko kr ks ku kv kw ky la lb lg li ln lo lt lu lv mg mh mi mk ml mn mr ms mt my na nb nd ne ng " +
  "nl nn no nr nv ny oc oj om or os pa pi pl ps pt qu rm rn ro ru rw sa sc sd se sg si sk sl sm sn so sq sr ss st su " +
  "sv sw ta te tg th ti tk tl tn to tr ts tt tw ty ug uk ur uz ve vi vo wa wo xh yi yo za zh zu"
).split(" ");

// A new tree starts with these, and every list begins with them (TRE-009).
export const firstMainLanguage = "uk";
export const firstSecondLanguage = "en";

export interface NameLanguage {
  code: string;
  name: string;
}

/** Lists the languages with their names in the language of the page. */
export function nameLanguages(pageLanguage: string): NameLanguage[] {
  // Chromium has no name for about 50 of these languages. The user can still choose them by their codes.
  const names = new Intl.DisplayNames(pageLanguage, { type: "language", fallback: "none" });
  const all = codes.map((code) => ({ code, name: names.of(code) ?? code }));

  // The browser gives some languages the same name, such as Akan for "ak" and "tw". The code makes them different.
  const count = new Map<string, number>();
  for (const { name } of all) {
    count.set(name, (count.get(name) ?? 0) + 1);
  }
  const different = all.map(({ code, name }) => ({ code, name: count.get(name) === 1 ? name : `${name} (${code})` }));

  const order = new Intl.Collator(pageLanguage);
  const first = [firstSecondLanguage, firstMainLanguage];
  const hasNoName = ({ code, name }: NameLanguage) => Number(code === name);
  return different.sort(
    (a, b) =>
      first.indexOf(b.code) - first.indexOf(a.code) || hasNoName(a) - hasNoName(b) || order.compare(a.name, b.name),
  );
}

/** A tree can have a language that is not in the list, because the server knows only the form of a code. */
export function nameOfLanguage(pageLanguage: string, code: string): string {
  return (
    nameLanguages(pageLanguage).find((language) => language.code === code)?.name ??
    new Intl.DisplayNames(pageLanguage, { type: "language" }).of(code) ??
    code
  );
}
