// Package resend - the Resend module of Kosatka: the site's email sent
// through the Resend API (resend.com), a way of sending on the Mail page
// besides the engine's SMTP. Importing the package registers it:
//
//	import _ "github.com/kosatka-cms/kosatka-module-resend"
//
// (app module add github.com/kosatka-cms/kosatka-module-resend writes the
// import).
package resend

import (
	"time"

	"github.com/kosatka-cms/kosatka-module-resend/manifest"
	"github.com/kosatka-cms/kosatka-module-resend/translations"
	"github.com/kosatka-cms/kosatka/modulekit"
	"github.com/kosatka-cms/kosatka/pkg/i18n"
)

// SettingAPIKey - the transport's setting holding the API key.
const SettingAPIKey = "api_key"

// The module and its way of sending register themselves when the package
// is imported: a site's own binary imports it ("app module add" writes
// kosatka_modules.go).
func init() {
	modulekit.Register(modulekit.Registration{
		Module:  manifest.Module(),
		Steps:   manifest.RegisterSteps,
		Wire:    Wire,
		Catalog: translations.FS,
	})
	modulekit.AddMailTransport(Transport())
}

// Transport - the module's way of sending: the API key (RESEND_API_KEY
// sets it from the server's environment, and then the Mail page can't
// change it).
func Transport() modulekit.MailTransport {
	return modulekit.MailTransport{
		Name: manifest.Name, Module: manifest.Name, Title: "Resend",
		Fields: []modulekit.MailTransportField{{
			Name: SettingAPIKey, Label: i18n.N("API key"),
			Help:   i18n.N("A key of the Resend account allowed to send email (resend.com/api-keys). The sender address must be of a domain verified there."),
			Secret: true, Required: true, Env: "RESEND_API_KEY",
		}},
		New: func(values map[string]string, from string, timeout time.Duration) (modulekit.MailSender, error) {
			return NewSender(values[SettingAPIKey], from, timeout), nil
		},
	}
}

// Wire - nothing to wire: the way of sending is the module's part.
func Wire(modulekit.Deps) modulekit.Parts { return modulekit.Parts{} }
