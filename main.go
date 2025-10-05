package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"

	"fyne.io/systray"
	"github.com/atarte/tonus-utils/features"
	"github.com/atarte/tonus-utils/utils"
	"golang.org/x/crypto/ssh"
)

var (
	config  *utils.Config
	context *utils.Context

	sshSession *ssh.Session

	stopInsomnia *exec.Cmd
)

func main() {
	// Get app config
	config := utils.LoadConfig()
	println("Config")
	fmt.Printf("%+v\n", config)

	// Context ???

	// // Init ssh session
	// sshSession, err := utils.GetSshSession(&config.Ssh)
	// if err != nil {
	// 	println(err.Error())
	// 	return
	// }

	// err = sshSession.Run("aplay /usr/share/sounds/alsa/Front_Center.wav")
	// if err != nil {
	// 	println(err)
	// 	return
	// }

	systray.Run(onReady, onExit)

}

func onReady() {

	// println("init ssh session")
	// sshSession, err := utils.GetSshSession()
	// if err != nil {
	// 	println(err.Error())
	// 	return
	// }

	// println("launchinf command")

	// features.IsTvOn(sshSession)

	// app
	img, err := PNGToBytes("icons/icon90butBigger.png")

	// systray.SetIcon(icon.Data)
	if err == nil {
		systray.SetTemplateIcon(img, img)
	}
	// systray.SetTitle("Awesome App")
	systray.SetTooltip("Tonus utils")

	systray.AddMenuItem("Tray opened count", "Tray opened count")

	systray.AddSeparator()

	mChecked := systray.AddMenuItemCheckbox("Insomnia mode", "Toggle insomnia mode to disable computer sleep", false)
	systray.AddSeparator()
	// quit
	mQuit := systray.AddMenuItem("Quit", "Quit the whole app")

	// Sets the icon of a menu item.
	// mQuit.SetIcon(icon.Data)
	// mQuit.SetIcon("icon/icon90.png")

	// if err == nil {
	// 	mQuit.SetIcon(img)
	// }

	go func() {
		for range mQuit.ClickedCh {
			fmt.Println("Requesting quit")
			systray.Quit()
		}
	}()

	// insomia mode

	go features.ToggleInsomniaMode(context, mChecked)
}

func PNGToBytes(path string) ([]byte, error) {
	// Open the PNG file
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Decode the image using the `image` package
	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	// Encode the image to PNG format in memory
	var buf bytes.Buffer
	err = png.Encode(&buf, img)
	if err != nil {
		return nil, fmt.Errorf("failed to encode image to PNG: %w", err)
	}

	return buf.Bytes(), nil
}

func onExit() {
	// clean up here
}
