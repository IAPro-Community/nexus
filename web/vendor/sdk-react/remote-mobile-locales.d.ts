export interface MobileLocale { readonly lang:string; readonly copy:Readonly<Record<string,string>>; }
export const defaultCopy:Readonly<Record<string,string>>;
export const mobileLocales:Readonly<Record<"en"|"pt"|"es",MobileLocale>>;
export function mobileLocale(languages:readonly string[]|undefined):MobileLocale;
