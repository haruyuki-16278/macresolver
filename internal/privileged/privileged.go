package privileged

import "errors"

var (
	ErrNotAdmin             = errors.New("privileged: caller is not an administrator")
	ErrSymlinkDirectory     = errors.New("privileged: directory is a symlink")
	ErrNotOwnerRoot         = errors.New("privileged: directory is not owned by root")
	ErrWritableGroupOrOther = errors.New("privileged: directory is writable by group or other")
	ErrDirectoryACL         = errors.New("privileged: directory has an ACL")
)

type DirectoryState struct {
	Symlink              bool
	OwnerRoot            bool
	WritableGroupOrOther bool
	ACL                  bool
}

type Runner interface {
	Run(name string, args []string, env []string) error
}

// CheckDirectory reports whether a directory is safe for privileged operations.
// It never executes commands; the state is supplied by the caller.
func CheckDirectory(state DirectoryState, admin bool) error {
	if !admin {
		return ErrNotAdmin
	}
	if state.Symlink {
		return ErrSymlinkDirectory
	}
	if !state.OwnerRoot {
		return ErrNotOwnerRoot
	}
	if state.WritableGroupOrOther {
		return ErrWritableGroupOrOther
	}
	if state.ACL {
		return ErrDirectoryACL
	}
	return nil
}
