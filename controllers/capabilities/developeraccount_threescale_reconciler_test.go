package controllers

import (
	"testing"

	capabilitiesv1beta1 "github.com/3scale/3scale-operator/apis/capabilities/v1beta1"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// getAdminUserPassword must only ever look up the admin user's password
// secret in the DeveloperAccount CR's own namespace, regardless of what
// PasswordCredentialsRef.Namespace says.
func TestDeveloperAccountThreescaleReconciler_getAdminUserPassword(t *testing.T) {
	const (
		crNamespace     = "testNamespace"
		secretNamespace = "otherNamespace"
		secretName      = "testAdminUserSecret"
		password        = "s3cr3t"
	)

	tests := []struct {
		name    string
		secret  *corev1.Secret
		wantErr bool
	}{
		{
			name: "secret in the DeveloperAccount CR's own namespace is read",
			secret: &corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{Name: secretName, Namespace: crNamespace},
				Data:       map[string][]byte{capabilitiesv1beta1.DeveloperUserPasswordSecretField: []byte(password)},
			},
		},
		{
			name: "passwordCredentialsRef.Namespace is ignored, secret in that namespace is not found",
			secret: &corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{Name: secretName, Namespace: secretNamespace},
				Data:       map[string][]byte{capabilitiesv1beta1.DeveloperUserPasswordSecretField: []byte(password)},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			devAccountCR := &capabilitiesv1beta1.DeveloperAccount{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testCR",
					Namespace: crNamespace,
				},
			}

			adminUserCR := &capabilitiesv1beta1.DeveloperUser{
				Spec: capabilitiesv1beta1.DeveloperUserSpec{
					PasswordCredentialsRef: corev1.SecretReference{
						Name:      secretName,
						Namespace: secretNamespace,
					},
				},
			}

			r := &DeveloperAccountThreescaleReconciler{
				BaseReconciler: getOpenAPIBaseReconciler(tt.secret, devAccountCR),
				resource:       devAccountCR,
			}

			got, err := r.getAdminUserPassword(adminUserCR)
			if (err != nil) != tt.wantErr {
				t.Fatalf("getAdminUserPassword() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != password {
				t.Errorf("getAdminUserPassword() = %q, want %q", got, password)
			}
		})
	}
}
