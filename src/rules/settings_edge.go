package rules

import "os"

func readSettings(path string) ([]byte, error) { return os.ReadFile(path) }
