// Package manifest declares the Resend module (its registry entry).
package manifest

import (
	"context"

	"github.com/kosatka-cms/kosatka/modulekit/manifestkit"
	"github.com/kosatka-cms/kosatka/pkg/i18n"
)

// Name - the module's machine name, and its way of sending's (the Mail
// page saves it as the transport).
const Name = "resend"

// Module - the module's registry entry: no tables, its setting (the API
// key) is kept with the site's mail settings.
func Module() manifestkit.Module {
	return manifestkit.Module{
		Name: Name, Label: i18n.N("Resend"),
		Description: i18n.N("Sends the site's email through the Resend API (resend.com): a way of sending on the Mail page besides SMTP."),
		Category:    manifestkit.CategoryIntegrations,
	}
}

// RegisterSteps registers the module's install step: nothing to write,
// it records the module installed.
func RegisterSteps() {
	manifestkit.RegisterInstall(Name, func(context.Context, manifestkit.InstallEnv) error { return nil })
}
