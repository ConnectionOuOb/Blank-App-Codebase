import en from "@/messages/en.json";
import zhTW from "@/messages/zh-TW.json";

export type Locale = "en" | "zh-TW";
export type Messages = typeof en;

const catalogs: Record<Locale, Messages> = {
  en,
  "zh-TW": zhTW,
};

export function messagesFor(locale: Locale): Messages {
  return catalogs[locale];
}

export function detectLocale(): Locale {
  if (typeof navigator === "undefined") {
    return "en";
  }
  return navigator.language.toLowerCase().startsWith("zh") ? "zh-TW" : "en";
}
