//go:build (linux || freebsd) && (ignore || windows || !netgo)

package main

type LibHelp struct {
	in     string
	out    string
	action string
}

var slhelp = make(map[string]LibHelp)
var categories = make(map[string][]string)

func buildStandardLib() {

	resetNamespaceRegistrationWindow()
	resetStdCategoryLocalFunctions()
	buildInternalLib()
	buildArgsLib()
	buildPackageLib()
	buildStringLib()
	buildRegexLib()
	buildOsLib()
	buildSumLib()
	buildDateLib()
	buildMathLib()
	buildListLib()
	buildMapLib()
	buildArrayLib()
	buildINILib()
	buildFileLib()
	buildNotifyLib()
	buildConversionLib()
	buildWebLib()
	buildAuthLib()
	buildNetworkLib()
	buildSystemLib()
	buildDbLib()
	buildHtmlLib()
	buildImageLib()
	buildTuiLib()
	buildRtuiLib()
	buildErrorLib()
	buildYamlLib()
	buildZipLib()
	buildGzipLib()
	buildUuidLib()
	buildSmtpLib()
	buildCronLib()
	buildFfiLib()
	buildMetricsLib()

	if err := initializeStdNativeSymbols(); err != nil {
		panic(err)
	}

}
