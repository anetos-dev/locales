<p align="center">
  <img alt="Anetos" src=".github/assets/anetos-logo-neutral.svg" width="240">
</p>

# Anetos locales

Translations of [Anetos](https://anetos.dev)'s own messages: validation
messages, error pages, login messages, date and number formats, the
pages and emails `anetos make:auth` writes, the text of the
single-page apps `anetos new --frontend` writes, and the org pages of
`anetos make:orgs` and `make:crud --org`. One folder per locale:

| Locale | Language | Status |
|---|---|---|
| `bn` | বাংলা (Bangla) | needs a review by a native speaker |
| `es` | español (Spanish) | needs a review by a native speaker |
| `fr` | français (French) | needs a review by a native speaker |

## Using a translation

In an Anetos app:

```sh
go tool anetos locale:add fr
go run . locale:check
```

`locale:add` copies `fr/framework.yaml`, and each of `fr/auth.yaml`,
`fr/spa.yaml`, `fr/spa-auth.yaml`, `fr/orgs.yaml` and
`fr/org_resources.yaml` whose English file the app has (`make:auth`'s
pages, a single-page app's text and account pages, `make:orgs`' pages
and the org resources' people cards), into
the app's `locales/fr/`, with the keys of the app's English file. From
then on the files are the app's: change any message there. `locale:add
fr` again (with `--force`) replaces them with this repository's latest.

Your app's own text (its pages and emails) is yours to translate: add the
same keys as in `locales/en/` to `locales/fr/`.

## Files

Each folder has:

- `framework.yaml`: the keys of the framework's English catalog
  ([`i18n/locales/en.yaml`](https://github.com/anetos-dev/anetos/blob/main/i18n/locales/en.yaml)):
  `validation.*`, `http.*`, `binding.*`, `auth.social_*`, `ai.*`,
  `format.*` (month and day names, CLDR date patterns, the currency
  pattern, the language's own name) and `relative.*`.
- `auth.yaml`: the keys of `make:auth`'s English text
  ([`locale.yaml.tmpl`](https://github.com/anetos-dev/anetos/blob/main/cli/internal/scaffold/templates/auth/locale.yaml.tmpl)),
  with `auth.labels.*`, the fields' names in validation messages ("The
  email field is required."), lowercase as they read mid-sentence.
- `spa.yaml`: the keys of the single-page apps' English text
  ([`spa.yaml.tmpl`](https://github.com/anetos-dev/anetos/blob/main/cli/internal/scaffold/templates/spa-common/locales/spa.yaml.tmpl)):
  the layout, the home and error pages.
- `spa-auth.yaml`: the keys of their account pages
  ([`spa-auth.yaml.tmpl`](https://github.com/anetos-dev/anetos/blob/main/cli/internal/scaffold/templates/auth/spa-common/locales/spa-auth.yaml.tmpl)).
  Many are `auth.yaml`'s too, and must read the same: a web app gets
  them from `auth.yaml`; an API app with a single-page app, from
  `spa-auth.yaml`, beside the API's part of `auth.yaml`.
- `orgs.yaml`: the keys of `make:orgs`' English text
  ([`locale.yaml.tmpl`](https://github.com/anetos-dev/anetos/blob/main/cli/internal/scaffold/templates/orgs/locale.yaml.tmpl)):
  the org pages, the roles' names and the errors; an API project's
  English file has a part of them. The framework's own emails about
  orgs (`orgs.invitation.*`, `orgs.notice.*`) are in `framework.yaml`.
- `org_resources.yaml`: the keys of `make:crud --org`'s people,
  invitation and token cards
  ([`resources.yaml.tmpl`](https://github.com/anetos-dev/anetos/blob/main/cli/internal/scaffold/templates/crud/org/resources.yaml.tmpl)).
  Each kind's own text (`projects.yaml`) is the app's.

Placeholders (`{label}`, `{0}`, `{count}`) stay as they are; plural
messages need the [CLDR plural categories](https://www.unicode.org/cldr/charts/latest/supplemental/language_plural_rules.html)
the language uses; date patterns and names follow the language's
[CLDR data](https://cldr.unicode.org).

## Adding or fixing a language

1. Copy a folder to the new locale's name (a BCP 47 tag: `de`, `pt-BR`)
   and translate every message.
2. Run the check, which compares every folder with the English messages
   of the framework, of `make:auth` and of the single-page apps:

   ```sh
   go test ./...
   ```

   It fails on missing keys, different placeholders, missing plural
   forms, plural forms the language doesn't use, and month or day lists
   of the wrong length.
3. Open a pull request. Say whether you are a native speaker; we merge a
   new language after a native speaker has reviewed it.

Everyone taking part follows the
[code of conduct](https://github.com/anetos-dev/.github/blob/main/CODE_OF_CONDUCT.md).

The check builds against a checkout of
[anetos-dev/anetos](https://github.com/anetos-dev/anetos) next to this
one (`../anetos`, the `replace` in `go.mod`).

## License

Apache-2.0, as Anetos.
