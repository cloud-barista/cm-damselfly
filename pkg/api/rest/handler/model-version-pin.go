package handler

import (
	"runtime/debug"
	"sync"

	"github.com/rs/zerolog/log"
)

// [Note]
// cm-damselfly supports the tagged model versions up to the version compiled into it (the version in go.mod),
// so that a new cm-beetle/imdl or cm-grasshopper/smdl tag is not used before cm-damselfly is updated and tested with it.
// To support a newer model version, update go.mod (e.g. by goget-model.sh), add the model migrations if needed, and release cm-damselfly.

var (
	compiledModuleVersionsOnce sync.Once
	compiledModuleVersions     map[string]string
)

// compiledModelVersion returns the version of the given module compiled into cm-damselfly (i.e. the version in go.mod).
// It returns false if the build information is unavailable or the version is not a release tag (e.g. a local replace).
func compiledModelVersion(modulePath string) (string, bool) {
	compiledModuleVersionsOnce.Do(func() {
		compiledModuleVersions = map[string]string{}
		info, ok := debug.ReadBuildInfo()
		if !ok {
			return
		}
		for _, dep := range info.Deps {
			version := dep.Version
			if dep.Replace != nil {
				version = dep.Replace.Version
			}
			compiledModuleVersions[dep.Path] = version
		}
		log.Info().Msgf("The tagged model versions are limited to the versions in go.mod: %s %q, %s %q",
			infraModelTagSource.ModulePath, compiledModuleVersions[infraModelTagSource.ModulePath],
			softwareModelTagSource.ModulePath, compiledModuleVersions[softwareModelTagSource.ModulePath])
	})
	version := compiledModuleVersions[modulePath]
	if !releaseVersionPattern.MatchString(version) {
		return "", false
	}
	return version, true
}

// capModelVersions returns the versions which are not newer than maxVersion, keeping their order.
func capModelVersions(versions []string, maxVersion string) []string {
	capped := make([]string, 0, len(versions))
	for _, version := range versions {
		if compareModuleVersions(version, maxVersion) <= 0 {
			capped = append(capped, version)
		}
	}
	return capped
}

// limitToCompiledModelVersion removes the tagged versions newer than the version of the module compiled into cm-damselfly.
func limitToCompiledModelVersion(src modelTagSource, versions []string) []string {
	maxVersion, ok := compiledModelVersion(src.ModulePath)
	if !ok {
		log.Warn().Msgf("The compiled version of %s is unknown. The tagged versions are not limited.", src.ModulePath)
		return versions
	}
	capped := capModelVersions(versions, maxVersion)
	if len(capped) < len(versions) {
		log.Info().Msgf("Limited the tagged versions of %s to %s (the version in go.mod). Excluded: %v",
			src.ModulePath, maxVersion, versions[len(capped):])
	}
	return capped
}
