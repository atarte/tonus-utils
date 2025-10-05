package features

import (
	"golang.org/x/crypto/ssh"
)

func IsTvOn(ssh *ssh.Session) (bool, error) {
	print("zzz")
	test := ssh.Stdout

	err := ssh.Run("echo 'pow <DEVICEADDRESS>' | cec-client -s -d 1")

	// cmd := exec.Command("caffeinate") // or "systemd-inhibit", "sleep", "3600"
	// if err := cmd.Start(); err != nil {
	print(err.Error())

	if err != nil {
		return false, err
	}

	println("a")
	println(test)
	println("a")
	return true, nil
}
