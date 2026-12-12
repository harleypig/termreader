package config

import "syscall"

// renameInUse are the errors Windows refuses a rename onto the settings
// file with while another process has that file open, as another save
// reading it: ERROR_ACCESS_DENIED and ERROR_SHARING_VIOLATION, which the
// syscall package does not export. Go opens a file without
// FILE_SHARE_DELETE, and a rename onto a file needs delete access to it.
var renameInUse = []error{syscall.ERROR_ACCESS_DENIED, syscall.Errno(32)}

// readInUse are the errors an open of the settings file is tried again on
// (readWhenFree, openWhenFree): ERROR_SHARING_VIOLATION, while another
// process holds the file. Not ERROR_ACCESS_DENIED: it is what a file the
// user may not read gives, every time, and waiting on it made the start
// and the settings screen 2 seconds slower to say so. An open that meets a
// file in the moment another process replaces it can get it too, and then
// fails as any other read error does.
var readInUse = []error{syscall.Errno(32)}
