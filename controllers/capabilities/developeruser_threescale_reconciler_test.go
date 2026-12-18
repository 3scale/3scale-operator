package controllers

import (
	"context"
	"testing"

	capabilitiesv1beta1 "github.com/3scale/3scale-operator/apis/capabilities/v1beta1"
	"github.com/3scale/3scale-operator/pkg/reconcilers"
	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestDeveloperUserThreescaleReconciler_getPassword(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := capabilitiesv1beta1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	const (
		userNamespace   = "userNs"
		secretNamespace = "otherNs"
		secretName      = "password-secret"
		password        = "s3cr3t"
	)

	tests := []struct {
		name       string
		secret     *corev1.Secret
		wantErr    bool
		wantPasswd string
	}{
		{
			name: "secret in the DeveloperUser's own namespace is used",
			secret: &corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{
					Name:      secretName,
					Namespace: userNamespace,
				},
				Data: map[string][]byte{
					capabilitiesv1beta1.DeveloperUserPasswordSecretField: []byte(password),
				},
			},
			wantPasswd: password,
		},
		{
			name: "secretRef.Namespace is ignored, secret in that namespace is not found",
			secret: &corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{
					Name:      secretName,
					Namespace: secretNamespace,
				},
				Data: map[string][]byte{
					capabilitiesv1beta1.DeveloperUserPasswordSecretField: []byte(password),
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseReconciler := reconcilers.NewBaseReconciler(
				context.Background(),
				fake.NewClientBuilder().WithRuntimeObjects(tt.secret).WithScheme(scheme).Build(),
				scheme, nil, logr.Logger{}, nil, nil,
			)

			userCR := &capabilitiesv1beta1.DeveloperUser{
				ObjectMeta: metav1.ObjectMeta{
					Namespace: userNamespace,
				},
				Spec: capabilitiesv1beta1.DeveloperUserSpec{
					PasswordCredentialsRef: corev1.SecretReference{
						Name:      secretName,
						Namespace: secretNamespace,
					},
				},
			}

			s := &DeveloperUserThreescaleReconciler{
				BaseReconciler: baseReconciler,
				userCR:         userCR,
			}

			got, err := s.getPassword()
			if (err != nil) != tt.wantErr {
				t.Fatalf("getPassword() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.wantPasswd {
				t.Errorf("getPassword() = %q, want %q", got, tt.wantPasswd)
			}
		})
	}
}
