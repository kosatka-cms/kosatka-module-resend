# Resend

The site's email through the [Resend](https://resend.com) API for
[Kosatka](https://github.com/kosatka-cms/kosatka): a way of sending on the
Mail page besides SMTP.

The engine sends email through an SMTP server itself, and Resend takes
mail over SMTP too (`smtp.resend.com`). This module sends through
Resend's HTTP API instead.

## Install

A site with modules from outside the engine builds its own binary
(`kosatka.Main`); `app module add` adds this one to it:

```bash
app module add github.com/kosatka-cms/kosatka-module-resend
go build -o app .
```

The module is enabled once the site runs the binary with it; it has no
tables. See [Using modules](https://kosatka-cms.github.io/kosatka/modules/using-modules/).

## Settings

On **Configuration → Mail** choose *Resend* under *How to send*, enter
the API key - a key of the Resend account allowed to send email - and a
sender address of a domain verified in Resend. The key is never shown
again; it is kept with the site's mail settings, sealed with its key
(`SECRETS_KEY`).

From the server's environment instead - then the Mail page shows it but
can't change it:

```bash
RESEND_API_KEY=re_...
EMAIL_FROM_ADDRESS="Site <noreply@example.com>"
```

With the module disabled on the Modules page, no email goes through
Resend, and the Mail page says so. Uninstalling it forgets the key.

See [Email](https://kosatka-cms.github.io/kosatka/guides/mail/) for the
rest: the site's emails, their texts, the test email and the log.

## Releases

Each `vX.Y.Z` tag on main publishes a
[GitHub release](../../releases) with notes from the merged pull
requests (`.github/workflows/release.yml`). A site with the module sees
a newer release on its status report; a release fixing a security issue
has a `## Security` section in its notes, and sites mark it as a
security update.

## License

[MIT](LICENSE)
