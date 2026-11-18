//go:build !windows

package skills

import "os"

func createSkillLink(target, path string) error {
	return os.Symlink(target, path)
}
