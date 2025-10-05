package main

// import (
// 	"os/exec"
// 	"time"
// )

// func preventSleep() (func(), error) {
// 	cmd := exec.Command("caffeinate") // or "systemd-inhibit", "sleep", "3600"
// 	if err := cmd.Start(); err != nil {
// 		return nil, err
// 	}
// 	return func() {
// 		cmd.Process.Kill()
// 	}, nil
// }

// func main() {
// 	stop, err := preventSleep()
// 	if err != nil {
// 		panic(err)
// 	}
// 	defer stop()

// 	time.Sleep(10 * time.Minute)
// }
