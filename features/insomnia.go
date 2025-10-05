package features

import (
	"fmt"
	"os/exec"

	"fyne.io/systray"
	"github.com/atarte/tonus-utils/utils"
)

func ToggleInsomniaMode(context *utils.Context, mChecked *systray.MenuItem) {
	println("ToggleInsomniaMode")

	for range mChecked.ClickedCh {
		if mChecked.Checked() {
			fmt.Println("Unchecking")

			if context.StopInsomnia != nil {

				context.StopInsomnia.Process.Kill()
			}

			mChecked.Uncheck()
			// mChecked.SetTitle("Checked")
		} else {
			fmt.Println("Cheking")

			var err error

			fmt.Println(err)

			context.StopInsomnia, err = preventSleep()
			if err != nil {
				panic(err)
			}
			// mChecked.SetTitle("Unchecked")
			mChecked.Check()
		}
	}
}

func preventSleep() (*exec.Cmd, error) {
	println("insomnia mode started")

	cmd := exec.Command("caffeinate") // or "systemd-inhibit", "sleep", "3600"
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	// return func() {
	// 	cmd.Process.Kill()
	// }, nil
	return cmd, nil
}
