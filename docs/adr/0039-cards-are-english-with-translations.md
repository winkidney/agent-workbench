# ADR 0039: Assistant cards are English, with optional translations; set up starts in the user's language

- Date: 2026-12-09
- Status: accepted; amends 0014 (decision 4, the default language) and 0015 (what a card says)

## Context

An assistant's card (its name, description, what it can do, requests to try) is written once by its author, in `assistant.toml`. The catalog's cards were written in Simplified Chinese, so a user who set up in English saw Chinese cards, and an author had no way to offer more than one language. Set up also chose 简体中文 unless the user changed it, whatever their browser or computer was set to.

## Decision

1. **The card's base text is English.** `name`, `description`, `capabilities` and `examples` at the top of `assistant.toml` are English.
2. **Translations are optional tables.** `[translations."zh-Hans"]` and `[translations."zh-Hant"]` hold the same four keys, each optional. The workbench shows the card in the language set up chose (Settings → Assistants), taking each field from the translation where it has one and from the English otherwise. The catalog's list shows its entries the same way. Another language's table is refused, and a translated field has the same limits as the English one.
3. **The owner's text still wins.** Card text in `settings.toml` replaces the author's in every language. Changing the card on the page writes `settings.toml` for a catalog's assistant (as before) and for any card shown translated, so the author's English and translations stay as written.
4. **Set up starts in the user's language.** The page preselects the language from the browser's (`zh-TW`, `zh-HK`, `zh-MO` and Hant scripts: 繁體中文; other Chinese: 简体中文; anything else: English); `assistant` set up from the command line uses the computer's locale. A saved choice is never changed: repositories set up before the language was saved keep 简体中文, as they had.

## Consequences

- Catalog authors write English and may add translations; the create-assistant skill writes the base card in English and a translation in the user's language when it is not English.
- Moss's own card is written by the workbench in the set-up language (ADR 0014) and is unchanged.
- Changing the language reloads the cards.
