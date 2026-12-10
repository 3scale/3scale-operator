package helper

import (
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestEnvVarReconciler(t *testing.T) {
	sliceCopy := func(a []corev1.EnvVar) []corev1.EnvVar {
		return append(a[:0:0], a...)
	}

	envVarAB := []corev1.EnvVar{
		{
			Name:  "A",
			Value: "valueA",
		},
		{
			Name:  "B",
			Value: "valueB",
		},
	}

	envVarA := []corev1.EnvVar{
		{
			Name:  "A",
			Value: "valueA",
		},
	}

	envVarB := []corev1.EnvVar{
		{
			Name:  "B",
			Value: "valueB",
		},
	}

	envVarBA := []corev1.EnvVar{
		{
			Name:  "B",
			Value: "valueB",
		},
		{
			Name:  "A",
			Value: "valueA",
		},
	}

	envVarAB2 := []corev1.EnvVar{
		{
			Name:  "A",
			Value: "valueOther",
		},
		{
			Name:  "B",
			Value: "valueB",
		},
	}

	cases := []struct {
		testName          string
		existingEnvVar    []corev1.EnvVar
		desiredEnvVar     []corev1.EnvVar
		expectedResult    bool
		expectedNewEnvVar []corev1.EnvVar
	}{
		{"NothingToReconcile", sliceCopy(envVarAB), sliceCopy(envVarAB), false, sliceCopy(envVarAB)},
		{"MissingEnvVar", sliceCopy(envVarB), sliceCopy(envVarAB), true, sliceCopy(envVarBA)},
		{"UpdatedEnvVar", sliceCopy(envVarAB), sliceCopy(envVarAB2), true, sliceCopy(envVarAB2)},
		{"RemovedEnvVar", sliceCopy(envVarAB), sliceCopy(envVarB), true, sliceCopy(envVarB)},
		{"EmptyExisting", nil, sliceCopy(envVarA), true, sliceCopy(envVarA)},
	}

	for _, tc := range cases {
		t.Run(tc.testName, func(subT *testing.T) {
			existing := sliceCopy(tc.existingEnvVar)
			update := EnvVarReconciler(tc.desiredEnvVar, &existing, "A")
			if update != tc.expectedResult {
				subT.Fatalf("result failed, expected: %t, got: %t", tc.expectedResult, update)
			}
			if !reflect.DeepEqual(existing, tc.expectedNewEnvVar) {
				subT.Fatal(cmp.Diff(existing, tc.expectedNewEnvVar))
			}
		})
	}
}

func TestTlsCertPresentWithClient(t *testing.T) {
	const (
		secretName     = "system-database"
		crNamespace    = "apimanager-ns"
		otherNamespace = "operator-ns"
	)

	populatedSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      secretName,
			Namespace: crNamespace,
		},
		Data: map[string][]byte{
			"DB_SSL_CA":   []byte("ca-data"),
			"DB_SSL_CERT": []byte("cert-data"),
			"DB_SSL_KEY":  []byte("key-data"),
		},
	}

	emptyValuesSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      secretName,
			Namespace: crNamespace,
		},
		Data: map[string][]byte{
			"DB_SSL_CA":   {},
			"DB_SSL_CERT": {},
			"DB_SSL_KEY":  {},
		},
	}

	cases := []struct {
		testName           string
		secret             *corev1.Secret
		pathSslEnvVar      string
		namespace          string
		databaseTLSEnabled bool
		expected           string
	}{
		{
			testName:           "Returns CA path when cert present and TLSEnabled",
			secret:             populatedSecret,
			pathSslEnvVar:      "DATABASE_SSL_CA",
			namespace:          crNamespace,
			databaseTLSEnabled: true,
			expected:           "/tls/ca.crt",
		},
		{
			testName:           "Returns cert path when cert present and TLSEnabled",
			secret:             populatedSecret,
			pathSslEnvVar:      "DATABASE_SSL_CERT",
			namespace:          crNamespace,
			databaseTLSEnabled: true,
			expected:           "/tls/tls.crt",
		},
		{
			testName:           "Returns key path when cert present and TLSEnabled",
			secret:             populatedSecret,
			pathSslEnvVar:      "DATABASE_SSL_KEY",
			namespace:          crNamespace,
			databaseTLSEnabled: true,
			expected:           "/tls/tls.key",
		},
		{
			testName:           "Empty when TLSDisabled",
			secret:             populatedSecret,
			pathSslEnvVar:      "DATABASE_SSL_CA",
			namespace:          crNamespace,
			databaseTLSEnabled: false,
			expected:           "",
		},
		{
			testName:           "Empty when secret value empty",
			secret:             emptyValuesSecret,
			pathSslEnvVar:      "DATABASE_SSL_CA",
			namespace:          crNamespace,
			databaseTLSEnabled: true,
			expected:           "",
		},
		{
			testName:           "Empty when unknown EnvVar",
			secret:             populatedSecret,
			pathSslEnvVar:      "SOME_UNKNOWN_ENV_VAR",
			namespace:          crNamespace,
			databaseTLSEnabled: true,
			expected:           "",
		},
		{
			// Regression test: secret lives in the APIManager CR namespace, not the
			// operator's own namespace. Looking it up under any other namespace
			// (e.g. the operator's namespace in a cluster-wide install) must fail
			// to find the secret and return "".
			// See https://redhat.atlassian.net/browse/THREESCALE-16965
			testName:           "Empty when secret looked up in wrong namespace",
			secret:             populatedSecret,
			pathSslEnvVar:      "DATABASE_SSL_CA",
			namespace:          otherNamespace,
			databaseTLSEnabled: true,
			expected:           "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.testName, func(subT *testing.T) {
			fakeClient := fake.NewClientBuilder().WithScheme(scheme.Scheme).WithObjects(tc.secret).Build()
			result := tlsCertPresentWithClient(fakeClient, tc.pathSslEnvVar, secretName, tc.namespace, tc.databaseTLSEnabled)
			if result != tc.expected {
				subT.Fatalf("result failed, expected: %q, got: %q", tc.expected, result)
			}
		})
	}
}
