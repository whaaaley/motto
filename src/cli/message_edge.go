package cli

import "os"

func readMessage(path string) ([]byte, error) { return os.ReadFile(path) }
