# stdout - handle the stdout/stderr stream

**contact**: [Guillaume Boulant](mailto:gboulant@gmail.com?subject=dingo-stdrw)

The stdout package provides tools to handle the stdout and stderr
streams. A typical use case is to redirect the standard output (stdout)
toward an other writable stream, like a file for example. For example,
you may define code implementations that use a standard `fmt.Print` to
print message on standard output, and use the stdout redirection to a
file to keep trace of the messages printed.
