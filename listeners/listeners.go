package listeners

import (
	laravel "go.laravel.com"

	"app/panel/access"
)

var All = []laravel.Listener{
	laravel.Listen(access.RecordSignIn),
	laravel.Listen(ReportFailedBackup),
}
