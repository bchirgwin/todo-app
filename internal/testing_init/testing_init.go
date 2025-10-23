// package testing_init func init changes working directory
// to the root of project
//
// This is useful when loading testdata files or other paths relative to project-root
//
// example:
//
//	testfile: c:\\my-project\cmd\examples\defer\internal\content
//  default-working-dir: c:\\my-project\cmd\examples\defer\internal\content
//	init-wd: c:\\my-project\

package testing_init

import (
	"os"
	"path"
	"runtime"
)

func init() {
	_, filename, _, _ := runtime.Caller(0)
	dir := path.Join(path.Dir(filename), "..", "..")
	err := os.Chdir(dir)
	if err != nil {
		panic(err)
	}
}
