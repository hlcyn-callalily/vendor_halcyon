package generator

import (
	"fmt"
	"strings"

	"android/soong/android"
)

func halcyonExpandVariables(ctx android.ModuleContext, in string) string {
	halcyonVars := ctx.Config().VendorConfig("halcyonVarsPlugin")

	out, err := android.Expand(in, func(name string) (string, error) {
		if halcyonVars.IsSet(name) {
			return halcyonVars.String(name), nil
		}
		if name == "genDir" || name == "in" || name == "out" || name == "location" || strings.HasPrefix(name, "location ") {
			return fmt.Sprintf("$(%s)", name), nil
		}
		return halcyonVars.String(name), nil
	})

	if err != nil {
		ctx.PropertyErrorf("%s: %s", in, err.Error())
		return ""
	}

	return out
}
