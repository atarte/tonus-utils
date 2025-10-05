package utils

import (
	"fmt"
	"os"

	"golang.org/x/crypto/ssh"
)

func GetSshSession(sshConfig *Ssh) (*ssh.Session, error) {
	// Get auth method
	auth, err := getSshKey(sshConfig.PrivateKeyPath)
	if err != nil {
		return nil, err
	}

	// if u, err = user.Current(); err == nil {
	//     keyCallback, err = knownhosts.New(path.Join(u.HomeDir, "/.ssh/known_hosts"))
	// }
	// if err != nil {
	// }
	// keyCallback, err = knownhosts.New("/etc/ssh/known_hosts")

	// ssh.NewPublicKey()

	// ssh.HostKeyCallback
	// need to do it properly

	// ssh client config
	config := &ssh.ClientConfig{
		User:            sshConfig.User,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Auth: []ssh.AuthMethod{
			auth,
		},
	}

	// dial SSH connection

	conn, err := ssh.Dial("tcp", fmt.Sprintf("%s:%s", sshConfig.Address, sshConfig.Port), config)
	if err != nil {
		return nil, err
	}

	// Open SSH session
	return conn.NewSession()
}

func getSshKey(privateKeyPath string) (ssh.AuthMethod, error) {
	// private key for auth
	key, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, err
	}

	// create signer for auth
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, err
	}
	// define auth method
	return ssh.PublicKeys(signer), nil
}

// func getPublicKey() (ssh.PublicKey, error) {
// 	// public key
// 	key, err := os.ReadFile(publicKeyPath)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// create signer for auth
// 	signer, err := ssh.ParsePrivateKey(key)
// 	if err != nil {
// 		return nil, err
// 	}
// 	// define auth method
// 	return ssh.PublicKeys(signer), nil
// }
