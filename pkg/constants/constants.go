package constants

const (
	// ConfigMap is the default name for the operator configuration ConfigMap
	ConfigMap = "trustyai-service-operator-config"

	// AuthAnnotationKey is the annotation key used to enable authentication
	AuthAnnotationKey = "security.opendatahub.io/enable-auth"

	// DefaultCABundleKey is the default key name for CA bundle data in ConfigMaps
	DefaultCABundleKey = "ca-bundle.crt"

	// ODH/OpenShift CA bundle constants
	ODHTrustedCABundle          = "odh-trusted-ca-bundle"
	ODHTrustedCABundleKey       = "ca-bundle.crt"
	OpenshiftServingCABundleKey = "service-ca.crt"
)
